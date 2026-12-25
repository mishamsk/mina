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

// Decode checks one complete page definition document — JSON shape, nulls, unknown properties, IDs, title, header,
// widget kinds, switches, configurations and composition — without consulting stored entities. Relative filter dates resolve against now.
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
	if err := root.only("id", "title", "header", "scope", "primary_widget", "widgets"); err != nil {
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
	title, err := root.plainText("title")
	if err != nil {
		return decodedPage{}, err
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
	page := decodedPage{Definition: Definition{ID: *id, Title: title, Scope: scope, PrimaryWidget: primary, Widgets: make([]Widget, 0, len(items))}}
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
	if err := checkControls(page.Definition); err != nil {
		return decodedPage{}, err
	}
	if primary != nil && !slices.ContainsFunc(page.Widgets, func(widget Widget) bool { return widget.ID == *primary }) {
		return decodedPage{}, invalid("primary_widget", "must name a widget on the page")
	}
	if err := checkPlacement(page); err != nil {
		return decodedPage{}, err
	}
	if page.Header, err = decodeHeader(root, page); err != nil {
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
	if err := widget.only("id", "kind", "width", "area", "title", "show_header", "show_add", "fill", "controls", "scope", "config"); err != nil {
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
	if _, full := decoded.(transactionsFullConfig); full && binding != nil && binding.Source != scopeSourceShell {
		return Widget{}, nil, invalid(widget.field("scope"), "must be omitted or "+scopeText(shellScope)+" on a full transactions widget")
	}
	switches, err := decodeSwitches(widget, *kind, spec, decoded, width)
	if err != nil {
		return Widget{}, nil, err
	}
	if switches.Area, err = widget.text("area", false); err != nil {
		return Widget{}, nil, err
	}
	if switches.Area != nil && *kind != controlsKind {
		return Widget{}, nil, invalid(widget.field("area"), "is not supported by "+*kind)
	}
	if switches.Area != nil && *switches.Area != "header" {
		return Widget{}, nil, invalid(widget.field("area"), "must be header")
	}
	if switches.Controls, err = widget.text("controls", false); err != nil {
		return Widget{}, nil, err
	}
	if switches.Controls != nil && !editorKind(*kind, decoded) {
		return Widget{}, nil, invalid(widget.field("controls"), describeKind(*kind, decoded)+" has no search and filter row")
	}
	switches.ID, switches.Kind, switches.Width, switches.Scope = *id, *kind, width, binding
	return switches, decoded, nil
}

// checkControls ties every controls widget to exactly one table on the page that names it.
func checkControls(page Definition) error {
	named := map[string]int{}
	for index, widget := range page.Widgets {
		if widget.Controls == nil {
			continue
		}
		field := fmt.Sprintf("widgets[%d].controls", index)
		if !slices.ContainsFunc(page.Widgets, func(target Widget) bool { return target.ID == *widget.Controls && target.Kind == controlsKind }) {
			return invalid(field, "must name a controls widget on the page")
		}
		if first, ok := named[*widget.Controls]; ok {
			return invalid(field, fmt.Sprintf("names the controls widget widgets[%d] already names", first))
		}
		named[*widget.Controls] = index
	}
	for index, widget := range page.Widgets {
		if _, ok := named[widget.ID]; widget.Kind == controlsKind && !ok {
			return invalid(fmt.Sprintf("widgets[%d]", index), "is a controls widget no table names")
		}
	}
	return nil
}

// decodeSwitches reads title and show_header, which every kind with a heading takes, and show_add and fill, which only
// editors take; fill also fits account_register and needs full width.
func decodeSwitches(widget object, kind string, spec widgetKind, config widgetConfig, width *string) (Widget, error) {
	var decoded Widget
	if _, ok := widget.values["title"]; ok {
		if spec.headless {
			return Widget{}, invalid(widget.field("title"), "is not supported by "+kind)
		}
		title, err := widget.plainText("title")
		if err != nil {
			return Widget{}, err
		}
		decoded.Title = &title
	}
	var err error
	for _, flag := range []struct {
		key   string
		value **bool
		takes bool
	}{
		{"show_header", &decoded.ShowHeader, !spec.headless},
		{"show_add", &decoded.ShowAdd, editorKind(kind, config)},
		{"fill", &decoded.Fill, editorKind(kind, config) || kind == "account_register"},
	} {
		if *flag.value, err = widget.boolean(flag.key); err != nil {
			return Widget{}, err
		}
		if *flag.value != nil && !flag.takes {
			return Widget{}, invalid(widget.field(flag.key), "is not supported by "+describeKind(kind, config))
		}
	}
	if decoded.Fill != nil && *decoded.Fill && width != nil && *width != "full" {
		return Widget{}, invalid(widget.field("fill"), "needs full width")
	}
	return decoded, nil
}

// describeKind names a widget's kind, and the form of a transactions widget, for messages.
func describeKind(kind string, config widgetConfig) string {
	if _, preview := config.(transactionsPreviewConfig); preview {
		return "a transactions preview"
	}
	return kind
}

var headerEditors = []string{"transaction", "template", "recurring"}

// decodeHeader reads the optional page header: eyebrow, help, an entity title, which needs a page scope, and an action.
func decodeHeader(root object, page decodedPage) (*Header, error) {
	header, ok, err := root.optionalObject("header")
	if err != nil || !ok {
		return nil, err
	}
	if err := header.only("eyebrow", "help", "entity_title", "action"); err != nil {
		return nil, err
	}
	decoded := &Header{}
	for _, field := range []struct {
		key   string
		value **string
	}{{"eyebrow", &decoded.Eyebrow}, {"help", &decoded.Help}} {
		if _, ok := header.values[field.key]; ok {
			text, err := header.plainText(field.key)
			if err != nil {
				return nil, err
			}
			*field.value = &text
		}
	}
	if decoded.EntityTitle, err = header.boolean("entity_title"); err != nil {
		return nil, err
	}
	if decoded.EntityTitle != nil && *decoded.EntityTitle && page.Scope == nil {
		return nil, invalid("header.entity_title", "needs a page scope")
	}
	action, ok, err := header.optionalObject("action")
	if err != nil || !ok {
		return decoded, err
	}
	if err := action.only("label", "target"); err != nil {
		return nil, err
	}
	label, err := action.plainText("label")
	if err != nil {
		return nil, err
	}
	target, err := action.object("target")
	if err != nil {
		return nil, err
	}
	actionTarget, err := decodeActionTarget(target, page)
	if err != nil {
		return nil, err
	}
	decoded.Action = &HeaderAction{Label: label, Target: actionTarget}
	return decoded, nil
}

// decodeActionTarget reads exactly one of an app editor, the create command of a management list on the page, or an
// in-app path or https link; each takes only its own keys.
func decodeActionTarget(target object, page decodedPage) (ActionTarget, error) {
	named := slices.DeleteFunc([]string{"editor", "widget", "link"}, func(key string) bool { return target.values[key] == nil })
	if len(named) != 1 {
		return ActionTarget{}, invalid(target.path, "must name exactly one of editor, widget or link")
	}
	// text reads the target's only key and checks its value.
	text := func(key string, valid func(string) bool, message string) (*string, error) {
		if err := target.only(key); err != nil {
			return nil, err
		}
		value, err := target.text(key, true)
		if err == nil && !valid(*value) {
			err = invalid(target.field(key), message)
		}
		return value, err
	}
	var decoded ActionTarget
	var err error
	switch named[0] {
	case "editor":
		decoded.Editor, err = text("editor", func(editor string) bool { return slices.Contains(headerEditors, editor) }, "must be transaction, template or recurring")
	case "link":
		decoded.Link, err = text("link", validLink, "must be an https URL or an in-app path, a / followed by neither / nor \\ and without control characters")
		if err == nil && strings.Contains(*decoded.Link, "{id}") && (page.Scope == nil || page.Scope.ScopeKind != scopeLeaf) {
			err = invalid(target.field("link"), "uses {id}, which needs a page scope naming one entity")
		}
	default:
		err = decoded.decodeWidgetTarget(target, page)
	}
	if err != nil {
		return ActionTarget{}, err
	}
	return decoded, nil
}

func (decoded *ActionTarget) decodeWidgetTarget(target object, page decodedPage) error {
	if err := target.only("widget", "command"); err != nil {
		return err
	}
	var err error
	if decoded.Widget, err = target.text("widget", true); err != nil {
		return err
	}
	if decoded.Command, err = target.text("command", true); err != nil {
		return err
	}
	if *decoded.Command != "create" {
		return invalid(target.field("command"), "must be create")
	}
	index := slices.IndexFunc(page.Widgets, func(widget Widget) bool { return widget.ID == *decoded.Widget })
	if index < 0 {
		return invalid(target.field("widget"), "must name a widget on the page")
	}
	if kind := page.Widgets[index].Kind; !slices.Contains(editorListKinds, kind) {
		return invalid(target.field("widget"), describeKind(kind, page.configs[index])+" has no create command; only management lists do")
	}
	return nil
}

// validLink accepts an https URL, which excludes script URLs, or an in-app path: a / followed by neither / nor \,
// without control characters, which browsers drop, so the path cannot reach another host the way //host does.
func validLink(link string) bool {
	if strings.HasPrefix(link, "https://") {
		return true
	}
	path, ok := strings.CutPrefix(link, "/")
	return ok && !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, `\`) && !strings.ContainsFunc(path, unicode.IsControl)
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

// decodeWidgetScope reads a widget's binding and returns the scope it resolves to; omitted means the kind's default,
// and placement checks what a page requires bound. It checks only what the kind may bind on its page: the sources
// bindingSources lists, a shell binding on a detail template only when the kind takes that entity there, and any
// other binding only when the kind binds the entity it names.
func decodeWidgetScope(widget object, kind string, spec widgetKind, pageID string, page *Scope) (*Scope, *Scope, error) {
	value, ok, err := widget.present("scope", false)
	if err != nil || !ok {
		return nil, nil, err
	}
	field := widget.field("scope")
	binding, err := decodeScope(field, value, bindingSources(pageID))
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
	if binding.Source == scopeSourceShell && detailTemplate(pageID) {
		if !slices.Contains(slices.Concat(spec.inherits, spec.binds), page.EntityKind) {
			return nil, nil, invalid(field, fmt.Sprintf("%s cannot inherit %s scope", kind, page.EntityKind))
		}
		return binding, resolved, nil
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

// bindingSources lists where widgets on page id may take an entity: Overview and custom pages from the shell, a fixed
// entity or the URL; every other page from the shell or a fixed entity.
func bindingSources(id string) []string {
	if dashboard(id) {
		return []string{scopeSourceShell, scopeSourceFixed, scopeSourceURL}
	}
	return []string{scopeSourceShell, scopeSourceFixed}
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

// plainText reads a required nonblank string without control characters.
func (o object) plainText(key string) (string, error) {
	text, err := o.text(key, true)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(*text) == "" || strings.ContainsFunc(*text, unicode.IsControl) {
		return "", invalid(o.field(key), "must be nonblank plain text")
	}
	return *text, nil
}

// optionalObject reads an optional object property; ok reports whether it is present.
func (o object) optionalObject(key string) (object, bool, error) {
	if _, ok, err := o.present(key, false); err != nil || !ok {
		return object{}, false, err
	}
	nested, err := o.object(key)
	return nested, err == nil, err
}

// boolean reads an optional boolean property; nil means omitted.
func (o object) boolean(key string) (*bool, error) {
	value, ok, err := o.present(key, false)
	if err != nil || !ok {
		return nil, err
	}
	flag, isBool := value.(bool)
	if !isBool {
		return nil, invalid(o.field(key), "must be a boolean")
	}
	return &flag, nil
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
