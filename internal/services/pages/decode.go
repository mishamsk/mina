package pages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mishamsk/mina/internal/services"
)

var (
	customPageIDPattern = regexp.MustCompile(`^custom_[a-z][a-z0-9_]*$`)
	widgetIDPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	widgetWidths        = []string{"full", "narrow", "wide"}
)

// decodedPage is a definition plus each widget's typed configuration, in widget order.
type decodedPage struct {
	Definition
	configs []widgetConfig
}

// Decode checks one complete page definition document — JSON shape, nulls, unknown properties, IDs, title, widget
// kinds, configurations and composition — without consulting stored entities. Relative filter dates resolve against now.
// A rejection is an invalid request whose message starts with the indexed field, such as widgets[0].config.period_count.
func Decode(data []byte, now time.Time) (Definition, error) {
	page, err := decode(data, now)
	return page.Definition, err
}

func (row StoredPage) decode(now time.Time) (decodedPage, error) {
	page, err := decode(row.Definition, now)
	if err == nil && page.ID != row.ID {
		return decodedPage{}, fmt.Errorf("stored under a different page ID than its id %q", page.ID)
	}
	return page, err
}

func decode(data []byte, now time.Time) (decodedPage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var document any
	if err := decoder.Decode(&document); err != nil || decoder.More() {
		return decodedPage{}, services.InvalidRequest("page definition must be one JSON object")
	}
	values, ok := document.(map[string]any)
	if !ok {
		return decodedPage{}, services.InvalidRequest("page definition must be one JSON object")
	}
	root := object{values: values}
	if err := root.only("id", "title", "primary_widget", "widgets"); err != nil {
		return decodedPage{}, err
	}
	id, err := root.text("id", true)
	if err != nil {
		return decodedPage{}, err
	}
	if !slices.Contains(builtinPageIDs, *id) && !customPageIDPattern.MatchString(*id) {
		return decodedPage{}, invalid("id", "must be a built-in page ID or match ^custom_[a-z][a-z0-9_]*$")
	}
	if slices.Contains(builtinPageIDs, *id) && !catalogued(*id) {
		return decodedPage{}, invalid("id", fmt.Sprintf("page %q does not accept a stored definition", *id))
	}
	title, err := root.text("title", true)
	if err != nil {
		return decodedPage{}, err
	}
	if strings.TrimSpace(*title) == "" || strings.ContainsFunc(*title, unicode.IsControl) {
		return decodedPage{}, invalid("title", "must be nonblank plain text")
	}
	primary, err := root.text("primary_widget", false)
	if err != nil {
		return decodedPage{}, err
	}
	items, err := root.array("widgets")
	if err != nil {
		return decodedPage{}, err
	}
	if len(items) == 0 {
		return decodedPage{}, invalid("widgets", "must hold at least one widget")
	}
	var raw struct {
		Widgets []struct {
			Config json.RawMessage `json:"config"`
		} `json:"widgets"`
	}
	page := decodedPage{Definition: Definition{ID: *id, Title: *title, PrimaryWidget: primary, Widgets: make([]Widget, 0, len(items))}}
	for index, item := range items {
		widget, config, err := decodeWidget(fmt.Sprintf("widgets[%d]", index), item, page.ID, now)
		if err != nil {
			return decodedPage{}, err
		}
		if slices.ContainsFunc(page.Widgets, func(existing Widget) bool { return existing.ID == widget.ID }) {
			return decodedPage{}, invalid(fmt.Sprintf("widgets[%d].id", index), "must be unique within the page")
		}
		page.Widgets = append(page.Widgets, widget)
		page.configs = append(page.configs, config)
	}
	if primary != nil && !slices.ContainsFunc(page.Widgets, func(widget Widget) bool { return widget.ID == *primary }) {
		return decodedPage{}, invalid("primary_widget", "must name a widget on the page")
	}
	if err := checkPlacement(page); err != nil {
		return decodedPage{}, err
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return decodedPage{}, services.InvalidRequest("page definition must be one JSON object")
	}
	for index := range page.Widgets {
		compacted := &bytes.Buffer{}
		if err := json.Compact(compacted, raw.Widgets[index].Config); err != nil {
			return decodedPage{}, err
		}
		page.Widgets[index].Config = compacted.Bytes()
	}
	return page, nil
}

func decodeWidget(path string, item any, pageID string, now time.Time) (Widget, widgetConfig, error) {
	values, ok := item.(map[string]any)
	if item == nil {
		return Widget{}, nil, invalid(path, "must not be null")
	}
	if !ok {
		return Widget{}, nil, invalid(path, "must be an object")
	}
	widget := object{path: path, values: values}
	if err := widget.only("id", "kind", "width", "config"); err != nil {
		return Widget{}, nil, err
	}
	id, err := widget.text("id", true)
	if err != nil {
		return Widget{}, nil, err
	}
	if !widgetIDPattern.MatchString(*id) {
		return Widget{}, nil, invalid(widget.field("id"), "must match ^[a-z][a-z0-9_]*$")
	}
	kind, err := widget.text("kind", true)
	if err != nil {
		return Widget{}, nil, err
	}
	spec, ok := widgetKinds[*kind]
	if !ok {
		return Widget{}, nil, invalid(widget.field("kind"), fmt.Sprintf("unsupported widget kind %q", *kind))
	}
	width, err := widget.text("width", false)
	if err != nil {
		return Widget{}, nil, err
	}
	if width != nil && !slices.Contains(widgetWidths, *width) {
		return Widget{}, nil, invalid(widget.field("width"), "must be full, narrow or wide")
	}
	config, err := widget.object("config")
	if err != nil {
		return Widget{}, nil, err
	}
	decoded, err := spec.decode(config, pageID, now)
	if err != nil {
		return Widget{}, nil, err
	}
	return Widget{ID: *id, Kind: *kind, Width: width}, decoded, nil
}

func invalid(field string, message string) error {
	return services.InvalidRequest(field + ": " + message)
}

// object is one JSON object of a page document and its indexed field path.
type object struct {
	path   string
	values map[string]any
}

func (o object) field(key string) string {
	if o.path == "" {
		return key
	}
	return o.path + "." + key
}

// only rejects the first unknown property in sorted order.
func (o object) only(keys ...string) error {
	unknown := []string{}
	for key := range o.values {
		if !slices.Contains(keys, key) {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	return invalid(o.field(unknown[0]), "is not a supported property")
}

// present returns a property's value, rejecting null and, when required, absence.
func (o object) present(key string, required bool) (any, bool, error) {
	value, ok := o.values[key]
	if !ok {
		if required {
			return nil, false, invalid(o.field(key), "is required")
		}
		return nil, false, nil
	}
	if value == nil {
		return nil, false, invalid(o.field(key), "must not be null")
	}
	return value, true, nil
}

func (o object) text(key string, required bool) (*string, error) {
	value, ok, err := o.present(key, required)
	if err != nil || !ok {
		return nil, err
	}
	text, isText := value.(string)
	if !isText {
		return nil, invalid(o.field(key), "must be a string")
	}
	return &text, nil
}

func (o object) integer(key string, required bool) (*int, error) {
	value, ok, err := o.present(key, required)
	if err != nil || !ok {
		return nil, err
	}
	number, isNumber := value.(json.Number)
	if !isNumber {
		return nil, invalid(o.field(key), "must be an integer")
	}
	parsed, err := number.Int64()
	if err != nil || parsed != int64(int(parsed)) {
		return nil, invalid(o.field(key), "must be an integer")
	}
	result := int(parsed)
	return &result, nil
}

func (o object) array(key string) ([]any, error) {
	value, _, err := o.present(key, true)
	if err != nil {
		return nil, err
	}
	items, ok := value.([]any)
	if !ok {
		return nil, invalid(o.field(key), "must be an array")
	}
	return items, nil
}

// texts reads an optional array of strings; ok reports whether the property is present.
func (o object) texts(key string) ([]string, bool, error) {
	value, ok, err := o.present(key, false)
	if err != nil || !ok {
		return nil, false, err
	}
	items, isArray := value.([]any)
	if !isArray {
		return nil, false, invalid(o.field(key), "must be an array")
	}
	result := make([]string, 0, len(items))
	for index, item := range items {
		text, isText := item.(string)
		if !isText {
			return nil, false, invalid(fmt.Sprintf("%s[%d]", o.field(key), index), "must be a string")
		}
		result = append(result, text)
	}
	return result, true, nil
}

func (o object) object(key string) (object, error) {
	value, _, err := o.present(key, true)
	if err != nil {
		return object{}, err
	}
	values, ok := value.(map[string]any)
	if !ok {
		return object{}, invalid(o.field(key), "must be an object")
	}
	return object{path: o.field(key), values: values}, nil
}
