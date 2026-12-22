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
	if err := root.only("id", "title", "scope", "primary_widget", "widgets"); err != nil {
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
	scope, err := decodePageScope(root, *id)
	if err != nil {
		return decodedPage{}, err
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
	page := decodedPage{Definition: Definition{ID: *id, Title: *title, Scope: scope, PrimaryWidget: primary, Widgets: make([]Widget, 0, len(items))}}
	for index, item := range items {
		widget, config, err := decodeWidget(fmt.Sprintf("widgets[%d]", index), item, *id, scope, now)
		if err != nil {
			return decodedPage{}, err
		}
		if slices.ContainsFunc(page.Widgets, func(existing Widget) bool { return existing.ID == widget.ID }) {
			return decodedPage{}, invalid(fmt.Sprintf("widgets[%d].id", index), "must be unique within the page")
		}
		page.Widgets = append(page.Widgets, widget)
		page.configs = append(page.configs, config)
	}
	if err := checkURLInputs(page.Definition); err != nil {
		return decodedPage{}, err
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

func decodeWidget(path string, item any, pageID string, pageScope *Scope, now time.Time) (Widget, widgetConfig, error) {
	values, ok := item.(map[string]any)
	if item == nil {
		return Widget{}, nil, invalid(path, "must not be null")
	}
	if !ok {
		return Widget{}, nil, invalid(path, "must be an object")
	}
	widget := object{path: path, values: values}
	if err := widget.only("id", "kind", "width", "scope", "config"); err != nil {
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
	binding, scope, err := decodeWidgetScope(widget, *kind, spec, pageID, pageScope)
	if err != nil {
		return Widget{}, nil, err
	}
	config, err := widget.object("config")
	if err != nil {
		return Widget{}, nil, err
	}
	decoded, err := spec.decode(config, scope, now)
	if err != nil {
		return Widget{}, nil, err
	}
	return Widget{ID: *id, Kind: *kind, Width: width, Scope: binding}, decoded, nil
}

// decodePageScope reads the optional shell scope. A detail template declares exactly the URL scope its route supplies,
// compared with the catalog default for route eligibility only; Overview and custom pages may fix one entity or read
// it from the URL; other pages declare none.
func decodePageScope(root object, id string) (*Scope, error) {
	value, ok, err := root.present("scope", false)
	if err != nil {
		return nil, err
	}
	want := builtinDefinitions[id].Scope
	switch {
	case !ok && want != nil:
		return nil, invalid("scope", fmt.Sprintf("is required on page %q; use %s", id, scopeText(want)))
	case !ok:
		return nil, nil
	case want == nil && !dashboard(id):
		return nil, invalid("scope", fmt.Sprintf("is not supported on page %q", id))
	}
	sources := []string{scopeSourceFixed, scopeSourceURL}
	if want != nil {
		sources = []string{scopeSourceURL}
	}
	scope, err := decodeScope("scope", value, sources)
	if err != nil {
		return nil, err
	}
	if want != nil && (scope.EntityKind != want.EntityKind || scope.ScopeKind != want.ScopeKind) {
		return nil, invalid("scope", fmt.Sprintf("must be %s on page %q", scopeText(want), id))
	}
	return scope, nil
}

func scopeText(scope any) string {
	text, _ := json.Marshal(scope)
	return string(text)
}

// decodeScope reads one closed scope object whose source is one of sources. shell names nothing; url names an entity
// kind and leaf or group; fixed also names a leaf by positive ID or a group by path. Members are always leaves.
func decodeScope(path string, value any, sources []string) (*Scope, error) {
	values, isObject := value.(map[string]any)
	if !isObject {
		return nil, invalid(path, "must be an object")
	}
	scope := object{path: path, values: values}
	source, err := scope.text("source", true)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(sources, *source) {
		return nil, invalid(scope.field("source"), "must be "+strings.Join(sources, " or "))
	}
	allowed := map[string][]string{
		scopeSourceShell: {"source"},
		scopeSourceURL:   {"source", "entity_kind", "scope_kind"},
		scopeSourceFixed: {"source", "entity_kind", "scope_kind", "id", "path"},
	}[*source]
	if err := scope.only(allowed...); err != nil {
		return nil, err
	}
	decoded := &Scope{Source: *source}
	if *source == scopeSourceShell {
		return decoded, nil
	}
	entityKind, err := scope.text("entity_kind", true)
	if err != nil {
		return nil, err
	}
	if !slices.Contains([]string{entityAccount, entityCategory, entityTag, entityMember}, *entityKind) {
		return nil, invalid(scope.field("entity_kind"), "must be account, category, tag or member")
	}
	scopeKind, err := scope.text("scope_kind", true)
	if err != nil {
		return nil, err
	}
	if *scopeKind != scopeLeaf && *scopeKind != scopeGroup {
		return nil, invalid(scope.field("scope_kind"), "must be leaf or group")
	}
	if *entityKind == entityMember && *scopeKind != scopeLeaf {
		return nil, invalid(scope.field("scope_kind"), "must be leaf for a member")
	}
	decoded.EntityKind, decoded.ScopeKind = *entityKind, *scopeKind
	if *source == scopeSourceURL {
		return decoded, nil
	}
	if *scopeKind == scopeLeaf {
		if _, ok := values["path"]; ok {
			return nil, invalid(scope.field("path"), "is not supported on a leaf scope; use id")
		}
		id, err := scope.integer("id", true)
		if err != nil {
			return nil, err
		}
		if *id < 1 {
			return nil, invalid(scope.field("id"), "must be a positive ID")
		}
		decoded.ID = new(int64(*id))
		return decoded, nil
	}
	if _, ok := values["id"]; ok {
		return nil, invalid(scope.field("id"), "is not supported on a group scope; use path")
	}
	if decoded.Path, err = scope.text("path", true); err != nil {
		return nil, err
	}
	if services.ValidateFQN(*decoded.Path) != nil {
		return nil, invalid(scope.field("path"), "must be a colon-separated path with non-empty segments")
	}
	return decoded, nil
}

// decodeWidgetScope reads a widget's binding and returns the scope it resolves to. On a detail template every widget
// whose kind accepts the page's entity must inherit it from the shell. On Overview and custom pages a widget may
// inherit the shell, fix its own scope or read its own URL input, when its kind takes that entity; omitted means its
// domain default.
func decodeWidgetScope(widget object, kind string, spec widgetKind, pageID string, page *Scope) (*Scope, *Scope, error) {
	value, ok, err := widget.present("scope", false)
	if err != nil {
		return nil, nil, err
	}
	field := widget.field("scope")
	if detailTemplate(pageID) {
		accepts := slices.Contains(spec.inherits, page.EntityKind)
		switch {
		case !ok && accepts:
			return nil, nil, invalid(field, fmt.Sprintf("is required on a %s page; use %s", page.EntityKind, scopeText(shellScope)))
		case !ok:
			return nil, nil, nil
		}
		binding, err := decodeScope(field, value, []string{scopeSourceShell})
		if err != nil {
			return nil, nil, err
		}
		if !accepts {
			return nil, nil, invalid(field, fmt.Sprintf("%s cannot inherit %s scope", kind, page.EntityKind))
		}
		return binding, page, nil
	}
	switch {
	case !ok:
		return nil, nil, nil
	case !dashboard(pageID):
		return nil, nil, invalid(field, fmt.Sprintf("is not supported on page %q", pageID))
	}
	binding, err := decodeScope(field, value, []string{scopeSourceShell, scopeSourceFixed, scopeSourceURL})
	if err != nil {
		return nil, nil, err
	}
	resolved := binding
	if binding.Source == scopeSourceShell {
		if page == nil {
			return nil, nil, invalid(field, fmt.Sprintf("inherits nothing; page %q declares no scope", pageID))
		}
		resolved = page
	}
	if !slices.Contains(spec.binds, resolved.EntityKind) {
		message := fmt.Sprintf("%s cannot take a %s %s scope", kind, resolved.Source, resolved.EntityKind)
		if resolved.Source == scopeSourceFixed && spec.fixedHint != "" {
			message += "; " + spec.fixedHint
		}
		return nil, nil, invalid(field, message)
	}
	return binding, resolved, nil
}

// checkURLInputs rejects group URL inputs of different entity kinds on one page, because every group input reads the
// standard prefix key. Leaf inputs read a key named by their entity kind and never collide.
func checkURLInputs(page Definition) error {
	first := ""
	check := func(field string, scope *Scope) error {
		if scope == nil || scope.Source != scopeSourceURL || scope.ScopeKind != scopeGroup || detailTemplate(page.ID) {
			return nil
		}
		if first == "" {
			first = scope.EntityKind
		} else if scope.EntityKind != first {
			return invalid(field, fmt.Sprintf("must be %s; every group URL input on the page reads prefix", first))
		}
		return nil
	}
	if err := check("scope.entity_kind", page.Scope); err != nil {
		return err
	}
	for index, widget := range page.Widgets {
		if err := check(fmt.Sprintf("widgets[%d].scope.entity_kind", index), widget.Scope); err != nil {
			return err
		}
	}
	return nil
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
