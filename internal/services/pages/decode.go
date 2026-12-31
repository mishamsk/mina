package pages

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
)

var (
	customPageIDPattern = regexp.MustCompile(`^custom_[a-z][a-z0-9_]*$`)
	widgetIDPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	widgetWidths        = []string{"full", "narrow", "wide"}
)

// decodedPage is a definition plus its typed variables and each widget's resolved kind and typed configuration, in
// written order. Only a stored page has a version.
type decodedPage struct {
	Definition
	version   Version
	variables []variable
	kinds     []resolvedKind
	configs   []widgetConfig
}

// resolvedKind keeps the registry row and the capabilities of this particular widget.
type resolvedKind struct {
	row         *widgetKind
	label       string
	editor      bool
	create      bool
	needsFollow bool
}

func (spec resolvedKind) takes(field string) bool {
	if field == "show_add" {
		return spec.editor
	}
	return slices.Contains(spec.row.takes, field)
}

// resolve consumes the common read_only option before the kind checks its remaining configuration.
// The stored configuration comes from the original JSON.
func (row *widgetKind) resolve(kind string, config object) (resolvedKind, error) {
	spec := resolvedKind{row: row, label: cmp.Or(row.label, kind), editor: row.editor, create: row.create}
	if !row.readOnly {
		return spec, nil
	}
	readOnly, err := config.boolean("read_only")
	if err != nil {
		return resolvedKind{}, err
	}
	delete(config.values, "read_only")
	if readOnly != nil && *readOnly {
		spec.editor, spec.create = false, false
		if row.editor {
			spec.label = "a read-only " + spec.label
		}
	} else {
		spec.needsFollow = !row.editor
	}
	return spec, nil
}

// Decode checks one complete page definition document — JSON shape, nulls, unknown properties, IDs, title, header,
// variables, widget kinds, switches, configurations and composition — without consulting stored entities. Relative filter dates resolve against now.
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
	page.version = versionOf(row.Definition)
	return page, err
}

func decode(data []byte, now time.Time) (decodedPage, error) {
	document, err := parseJSON(data)
	fields, ok := document.(map[string]any)
	if err != nil || !ok {
		return decodedPage{}, services.InvalidRequest("page definition must be one JSON object")
	}
	root := object{values: fields}
	if err := root.only("id", "title", "header", "scope", "primary_widget", "variables", "widgets"); err != nil {
		return decodedPage{}, err
	}
	id, err := root.text("id", true)
	if err != nil {
		return decodedPage{}, err
	}
	if !catalogued(*id) && !customPageIDPattern.MatchString(*id) {
		return decodedPage{}, invalid("id", "must be a built-in page ID or match ^custom_[a-z][a-z0-9_]*$")
	}
	title, err := root.plainText("title")
	if err != nil {
		return decodedPage{}, err
	}
	scope, err := decodePageScope(root)
	if err != nil {
		return decodedPage{}, err
	}
	primary, err := root.text("primary_widget", false)
	if err != nil {
		return decodedPage{}, err
	}
	variables, err := decodeVariables(root, now)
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
		Variables json.RawMessage `json:"variables"`
		Widgets   []struct {
			Config json.RawMessage `json:"config"`
		} `json:"widgets"`
	}
	page := decodedPage{Definition: Definition{ID: *id, Title: title, Scope: scope, PrimaryWidget: primary, Widgets: make([]Widget, 0, len(items))}, variables: variables}
	at := surroundings{names: sqlNames(variables, values.LocalCivilDateFromTime(now)), now: now}
	for index, item := range items {
		if err := page.decodeWidget(fmt.Sprintf("widgets[%d]", index), item, at); err != nil {
			return decodedPage{}, err
		}
	}
	if err := checkURLInputs(page.Definition); err != nil {
		return decodedPage{}, err
	}
	if err := checkControls(page.Definition); err != nil {
		return decodedPage{}, err
	}
	if err := checkPeriods(page); err != nil {
		return decodedPage{}, err
	}
	if err := checkGroups(page.Definition); err != nil {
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
	if variables != nil {
		if page.Variables, err = compact(raw.Variables); err != nil {
			return decodedPage{}, err
		}
	}
	for index := range page.Widgets {
		if page.Widgets[index].Config, err = compact(raw.Widgets[index].Config); err != nil {
			return decodedPage{}, err
		}
	}
	return page, nil
}

// parseJSON reads exactly one JSON value, keeping numbers as written.
func parseJSON(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, errors.New("more than one JSON value")
	}
	return value, nil
}

func compact(written json.RawMessage) (json.RawMessage, error) {
	compacted := &bytes.Buffer{}
	err := json.Compact(compacted, written)
	return compacted.Bytes(), err
}

// asObject reads one element of a document array as an object at path.
func asObject(path string, item any) (object, error) {
	if item == nil {
		return object{}, invalid(path, "must not be null")
	}
	values, ok := item.(map[string]any)
	if !ok {
		return object{}, invalid(path, "must be an object")
	}
	return object{path: path, values: values}, nil
}

func (page *decodedPage) decodeWidget(path string, item any, at surroundings) error {
	widget, err := asObject(path, item)
	if err != nil {
		return err
	}
	if err := widget.only("id", "kind", "width", "area", "title", "show_header", "show_add", "fill", "controls", "group", "reads", "scope", "config"); err != nil {
		return err
	}
	id, err := widget.text("id", true)
	if err != nil {
		return err
	}
	if !widgetIDPattern.MatchString(*id) {
		return invalid(widget.field("id"), "must match ^[a-z][a-z0-9_]*$")
	}
	kind, err := widget.text("kind", true)
	if err != nil {
		return err
	}
	spec, ok := widgetKinds[*kind]
	if !ok {
		return invalid(widget.field("kind"), fmt.Sprintf("unsupported widget kind %q", *kind))
	}
	width, err := widget.text("width", false)
	if err != nil {
		return err
	}
	if width != nil && !slices.Contains(widgetWidths, *width) {
		return invalid(widget.field("width"), "must be full, narrow or wide")
	}
	config, err := widget.object("config")
	if err != nil {
		return err
	}
	if spec.forms != nil {
		form, err := config.text("form", true)
		if err != nil {
			return err
		}
		spec, ok = spec.forms[*form]
		if !ok {
			return invalid(config.field("form"), "must be preview, browse or full")
		}
	}
	binding, scope, err := decodeWidgetScope(widget, *kind, spec, page.Scope)
	if err != nil {
		return err
	}
	resolved, err := spec.resolve(*kind, config)
	if err != nil {
		return err
	}
	result, err := decodeSwitches(widget, *kind, resolved, width)
	if err != nil {
		return err
	}
	if result.Reads != nil {
		for _, key := range periodFields {
			if _, present := config.values[key]; present {
				return invalid(config.field(key), "is supplied by reads.period")
			}
		}
	}
	at.scope = scope
	decoded, err := spec.decode(config, at)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(page.Widgets, func(existing Widget) bool { return existing.ID == *id }) {
		return invalid(widget.field("id"), "must be unique within the page")
	}
	result.ID, result.Kind, result.Width, result.Scope = *id, *kind, width, binding
	page.Widgets = append(page.Widgets, result)
	page.kinds = append(page.kinds, resolved)
	page.configs = append(page.configs, decoded)
	return nil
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

// checkPeriods allows any number of followers, including ones placed before the control.
func checkPeriods(page decodedPage) error {
	controls := map[string]bool{}
	for i, kind := range page.kinds {
		if kind.row.providesPeriod {
			controls[page.Widgets[i].ID] = false
		}
	}
	for i, widget := range page.Widgets {
		if widget.Reads == nil {
			continue
		}
		if _, ok := controls[widget.Reads.Period]; !ok {
			return invalid(fmt.Sprintf("widgets[%d].reads.period", i), "must name a period control on the page")
		}
		controls[widget.Reads.Period] = true
	}
	titles := map[string]bool{}
	for i, widget := range page.Widgets {
		followed, ok := controls[widget.ID]
		if !ok {
			continue
		}
		field := fmt.Sprintf("widgets[%d]", i)
		if !followed {
			return invalid(field, "is a period control no widget follows")
		}
		if len(controls) > 1 {
			if widget.Title == nil || titles[*widget.Title] {
				return invalid(field+".title", "each period control needs a distinct title")
			}
			titles[*widget.Title] = true
		}
	}
	return nil
}

// checkGroups places every grouped widget in a group of the page and leaves no group empty.
func checkGroups(page Definition) error {
	filled := map[string]bool{}
	for index, widget := range page.Widgets {
		if widget.Group == nil {
			continue
		}
		if !slices.ContainsFunc(page.Widgets, func(target Widget) bool { return target.ID == *widget.Group && target.Kind == groupKind }) {
			return invalid(fmt.Sprintf("widgets[%d].group", index), "must name a group on the page")
		}
		filled[*widget.Group] = true
	}
	for index, widget := range page.Widgets {
		if widget.Kind == groupKind && !filled[widget.ID] {
			return invalid(fmt.Sprintf("widgets[%d]", index), "is a group no widget names")
		}
	}
	return nil
}

// decodeSwitches checks the optional envelope fields against the resolved kind.
func decodeSwitches(widget object, kind string, spec resolvedKind, width *string) (Widget, error) {
	var decoded Widget
	if _, ok := widget.values["title"]; ok {
		if !spec.takes("title") {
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
	}{
		{"show_header", &decoded.ShowHeader},
		{"show_add", &decoded.ShowAdd},
		{"fill", &decoded.Fill},
	} {
		if *flag.value, err = widget.boolean(flag.key); err != nil {
			return Widget{}, err
		}
		if *flag.value != nil && !spec.takes(flag.key) {
			return Widget{}, invalid(widget.field(flag.key), "is not supported by "+spec.label)
		}
	}
	if decoded.Fill != nil && *decoded.Fill && width != nil && *width != "full" {
		return Widget{}, invalid(widget.field("fill"), "needs full width")
	}
	if decoded.Area, err = widget.text("area", false); err != nil {
		return Widget{}, err
	}
	if decoded.Area != nil && !spec.takes("area") {
		return Widget{}, invalid(widget.field("area"), "is not supported by "+kind)
	}
	if decoded.Area != nil && *decoded.Area != "header" {
		return Widget{}, invalid(widget.field("area"), "must be header")
	}
	if decoded.Controls, err = widget.text("controls", false); err != nil {
		return Widget{}, err
	}
	if decoded.Controls != nil && !spec.takes("controls") {
		return Widget{}, invalid(widget.field("controls"), spec.label+" has no search and filter row")
	}
	if decoded.Group, err = widget.text("group", false); err != nil {
		return Widget{}, err
	}
	if decoded.Group != nil && !spec.takes("group") {
		return Widget{}, invalid(widget.field("group"), "is not supported by "+spec.label)
	}
	reads, present, err := widget.optionalObject("reads")
	if err != nil {
		return Widget{}, err
	}
	if present {
		if !spec.takes("reads") {
			return Widget{}, invalid(reads.path, "is not supported by "+spec.label)
		}
		if len(reads.values) != 1 || reads.only("period") != nil {
			return Widget{}, invalid(reads.path, "must contain only period")
		}
		period, err := reads.text("period", true)
		if err != nil {
			return Widget{}, err
		}
		decoded.Reads = &Reads{Period: *period}
	}
	return decoded, nil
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
	if spec := page.kinds[index]; !spec.create {
		return invalid(target.field("widget"), spec.label+" has no create command; only editable management lists do")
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

// decodePageScope reads the optional shell scope, which any page may declare: one fixed entity or one read from the URL.
func decodePageScope(root object) (*Scope, error) {
	value, ok, err := root.present("scope", false)
	if err != nil || !ok {
		return nil, err
	}
	return decodeScope("scope", value, []string{scopeSourceFixed, scopeSourceURL})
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

// decodeWidgetScope reads a widget's binding and returns the scope it resolves to; omitted means the kind's default.
// Every page takes shell, fixed and url bindings, and shell resolves to the page scope, so it needs one. The kind takes
// the resolved scope when its binds list names the entity kind, or its inherits list does and the widget follows the
// page.
func decodeWidgetScope(widget object, kind string, spec *widgetKind, page *Scope) (*Scope, *Scope, error) {
	value, ok, err := widget.present("scope", false)
	if err != nil || !ok {
		return nil, nil, err
	}
	field := widget.field("scope")
	binding, err := decodeScope(field, value, []string{scopeSourceShell, scopeSourceFixed, scopeSourceURL})
	if err != nil {
		return nil, nil, err
	}
	resolved := binding
	if binding.Source == scopeSourceShell {
		if page == nil {
			return nil, nil, invalid(field, "inherits nothing; the page declares no scope")
		}
		resolved = page
	}
	takes := spec.binds
	if follows(binding, page) {
		takes = slices.Concat(spec.inherits, spec.binds)
	}
	if !slices.Contains(takes, resolved.EntityKind) {
		message := fmt.Sprintf("%s cannot take a %s %s scope", cmp.Or(spec.label, kind), resolved.Source, resolved.EntityKind)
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
		if scope == nil || scope.Source != scopeSourceURL || scope.ScopeKind != scopeGroup {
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
	if !isPlainText(*text) {
		return "", invalid(o.field(key), notPlainText)
	}
	return *text, nil
}

const notPlainText = "must be nonblank plain text"

func isPlainText(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsFunc(text, unicode.IsControl)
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
