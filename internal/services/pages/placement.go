package pages

import (
	"fmt"
	"slices"
)

// readOnlyKinds may sit on Overview, custom pages and every host around the widgets it requires: transactions only as
// compact previews, and the account kinds only read-only with an entity of their own.
var readOnlyKinds = []string{"balances", "flow_report", "month_pulse", "transactions", "sql", "markdown", "divider", "account_summary", "account_register"}

// accountKinds take an Account leaf by ID or a group by path and have no default entity.
var accountKinds = []string{"account_summary", "account_register"}

// requirement is one widget a host holds exactly once; primary marks the page's primary when it is not an editor.
type requirement struct {
	test    widgetTest
	primary bool
}

// host is a page that takes read-only widgets in any order around the widgets it requires. holds describes those for
// messages; Overview and custom pages require none.
type host struct {
	required []requirement
	holds    string
}

// hosts names the widgets each built-in page that takes read-only widgets requires. On an Account template the
// account widgets bound to the shell are its own; every other account widget there fixes its entity.
var hosts = map[string]host{
	"accounts":      {required: []requirement{{test: kindIs("account_list")}}, holds: "one account_list widget"},
	"account":       accountTemplate,
	"account_group": accountTemplate,
}

var accountTemplate = host{
	required: []requirement{{test: ownAccountWidget("account_summary")}, {test: ownAccountWidget("account_register"), primary: true}},
	holds:    "one account_summary and one account_register bound to the shell",
}

// checkPlacement applies the editor rule and the page's composition. An editor is its page's primary: a page holds at
// most one, checked first, and it must be primary_widget, checked after composition so an editor off its home page
// reports where it is not allowed.
func checkPlacement(page decodedPage) error {
	editor := -1
	for index := range page.Widgets {
		if !editorKind(page.Widgets[index].Kind, page.configs[index]) {
			continue
		}
		if editor >= 0 {
			return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is a second editable widget; widgets[%d] already edits this page", editor))
		}
		editor = index
	}
	if err := compose(page); err != nil {
		return err
	}
	if editor < 0 {
		return nil
	}
	return requirePrimary(page, editor)
}

// compose checks the page's widgets against its host, or against the rule of a page that takes no read-only widgets.
// Every page but Overview and custom pages keeps its widgets full width. Controls widgets sit beside the table that
// names them, which decoding already checked.
func compose(page decodedPage) error {
	if dashboard(page.ID) {
		return checkHost(page, host{})
	}
	rule, enabled := hosts[page.ID]
	if detailTemplate(page.ID) && !enabled {
		if err := inheritShell(page); err != nil {
			return err
		}
	}
	if err := checkFullWidth(page); err != nil {
		return err
	}
	switch {
	case enabled:
		return checkHost(page, rule)
	case detailTemplate(page.ID):
		return detailPlacement[page.Scope.EntityKind](page)
	}
	return nativePlacement[page.ID](page)
}

// editorListKinds are the management lists; with the full Transactions browser they are a page's editors. Only the
// lists offer the create command a page header action may press.
var editorListKinds = []string{"account_list", "category_list", "tag_list", "member_list", "template_list", "recurring_list"}

// editorKind reports whether a widget edits: a management list or the full browser. Each has its own add button.
func editorKind(kind string, config widgetConfig) bool {
	_, full := config.(transactionsFullConfig)
	return full || slices.Contains(editorListKinds, kind)
}

// checkHost admits the widgets h requires, each once, and read-only widgets around them. It checks each widget before
// the required set, then the required primary.
func checkHost(page decodedPage, h host) error {
	found := make([]int, len(h.required))
	for slot := range found {
		found[slot] = -1
	}
	for index, widget := range page.Widgets {
		if widget.Kind == controlsKind {
			continue
		}
		slot := slices.IndexFunc(h.required, func(want requirement) bool { return want.test(page, index) })
		if slot >= 0 && found[slot] < 0 {
			found[slot] = index
			continue
		}
		if err := h.admit(page, index); err != nil {
			return err
		}
	}
	if slices.Contains(found, -1) {
		return invalid("widgets", fmt.Sprintf("must hold exactly %s on page %q", h.holds, page.ID))
	}
	for slot, want := range h.required {
		if want.primary {
			return requirePrimary(page, found[slot])
		}
	}
	return nil
}

// admit checks one widget beside the required ones: a read-only kind, transactions only as a compact preview, and an
// account widget only with its own binding and read_only true.
func (h host) admit(page decodedPage, index int) error {
	widget := page.Widgets[index]
	field := fmt.Sprintf("widgets[%d]", index)
	account := slices.Contains(accountKinds, widget.Kind)
	switch {
	case !slices.Contains(readOnlyKinds, widget.Kind) || fullTransactions(page, index) || account && ownAccountWidget(widget.Kind)(page, index):
		return h.reject(page, index)
	case !account:
		return nil
	case widget.Scope == nil:
		return invalid(field+".scope", "is required; "+widget.Kind+" has no default entity")
	case !page.configs[index].(accountWidgetConfig).readOnly:
		return invalid(field+".config.read_only", "must be true; only the Account and Account group pages' own summary and register, bound to the shell, may write")
	}
	return nil
}

func (h host) reject(page decodedPage, index int) error {
	switch {
	case h.holds != "":
		return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is not allowed; page %q holds exactly %s, plus read-only widgets", page.ID, h.holds))
	case fullTransactions(page, index):
		return invalid(fmt.Sprintf("widgets[%d].config.form", index), fmt.Sprintf("must be preview on page %q", page.ID))
	}
	return invalid(fmt.Sprintf("widgets[%d].kind", index), fmt.Sprintf("%s is not allowed on page %q", page.Widgets[index].Kind, page.ID))
}

// ownAccountWidget is an Account template's own widget of kind: one bound to the template's shell.
func ownAccountWidget(kind string) widgetTest {
	return func(page decodedPage, index int) bool {
		widget := page.Widgets[index]
		return detailTemplate(page.ID) && widget.Kind == kind && widget.Scope != nil && widget.Scope.Source == scopeSourceShell
	}
}

// inheritShell requires every widget on a detail template that takes no read-only widgets to inherit the page's
// entity from the shell when its kind takes it there.
func inheritShell(page decodedPage) error {
	for index, widget := range page.Widgets {
		if widget.Scope == nil && slices.Contains(widgetKinds[widget.Kind].inherits, page.Scope.EntityKind) {
			return invalid(fmt.Sprintf("widgets[%d].scope", index), fmt.Sprintf("is required on a %s page; use %s", page.Scope.EntityKind, scopeText(shellScope)))
		}
	}
	return nil
}

// nativePlacement is the composition rule of each native list page that takes no read-only widgets.
var nativePlacement = map[string]func(decodedPage) error{
	"transactions": soleTable(fullTransactions, "one full transactions widget"),
	"recurring":    soleTable(kindIs("recurring_list"), "one recurring_list widget"),
	"categories":   soleTable(kindIs("category_list"), "one category_list widget"),
	"tags":         soleTable(kindIs("tag_list"), "one tag_list widget"),
	"members":      soleTable(kindIs("member_list"), "one member_list widget"),
	"templates":    soleTable(kindIs("template_list"), "one template_list widget"),
}

// detailPlacement is the composition rule of each detail template that takes no read-only widgets, by its declared
// entity.
var detailPlacement = map[string]func(decodedPage) error{
	entityCategory: entityReportPlacement,
	entityTag:      entityReportPlacement,
	entityMember:   soleTable(fullTransactions, "one full transactions widget"),
}

type widgetTest func(page decodedPage, index int) bool

func kindIs(kind string) widgetTest {
	return func(page decodedPage, index int) bool { return page.Widgets[index].Kind == kind }
}

func fullTransactions(page decodedPage, index int) bool {
	_, ok := page.configs[index].(transactionsFullConfig)
	return ok
}

// scopedPreview is a preview without a fixed filter; it inherits the page scope.
func scopedPreview(page decodedPage, index int) bool {
	preview, ok := page.configs[index].(transactionsPreviewConfig)
	return ok && preview.expression == nil
}

// soleTable admits exactly one editor passing want, which the editor rule makes primary, beside the controls widgets
// its table names.
func soleTable(want widgetTest, description string) func(decodedPage) error {
	return func(page decodedPage) error {
		table := -1
		for index, widget := range page.Widgets {
			if widget.Kind == controlsKind {
				continue
			}
			if table >= 0 || !want(page, index) {
				return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is not allowed; page %q holds exactly %s", page.ID, description))
			}
			table = index
		}
		if table < 0 {
			return invalid("widgets", fmt.Sprintf("must hold exactly %s on page %q", description, page.ID))
		}
		return nil
	}
}

// entityReportPlacement admits one flow_report and one primary scoped transactions preview in either order.
func entityReportPlacement(page decodedPage) error {
	_, preview, err := pair(page, kindIs("flow_report"), scopedPreview, "one flow_report and one transactions preview without a filter")
	if err != nil {
		return err
	}
	return requirePrimary(page, preview)
}

// pair finds exactly one widget passing each test and nothing else.
func pair(page decodedPage, first, second widgetTest, description string) (int, int, error) {
	found := [2]int{-1, -1}
	for index := range page.Widgets {
		slot := -1
		switch {
		case first(page, index):
			slot = 0
		case second(page, index):
			slot = 1
		}
		if slot < 0 || found[slot] >= 0 {
			return 0, 0, invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is not allowed; page %q holds exactly %s", page.ID, description))
		}
		found[slot] = index
	}
	if found[0] < 0 || found[1] < 0 {
		return 0, 0, invalid("widgets", fmt.Sprintf("must hold exactly %s on page %q", description, page.ID))
	}
	return found[0], found[1], nil
}

func requirePrimary(page decodedPage, index int) error {
	want := page.Widgets[index].ID
	if page.PrimaryWidget == nil || *page.PrimaryWidget != want {
		return invalid("primary_widget", fmt.Sprintf("must be %q on page %q", want, page.ID))
	}
	return nil
}

// checkFullWidth keeps native list and detail widgets full width.
func checkFullWidth(page decodedPage) error {
	for index, widget := range page.Widgets {
		if widget.Width != nil && *widget.Width != "full" {
			return invalid(fmt.Sprintf("widgets[%d].width", index), fmt.Sprintf("must be full on page %q", page.ID))
		}
	}
	return nil
}
