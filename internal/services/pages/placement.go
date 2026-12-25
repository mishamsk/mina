package pages

import (
	"fmt"
	"slices"
	"strconv"
)

// readOnlyKinds may sit on every page around the widgets it requires: transactions only as previews, and the account
// kinds only read-only with an entity of their own.
var readOnlyKinds = []string{"balances", "flow_report", "month_pulse", "transactions", "sql", "markdown", "divider", "account_summary", "account_register"}

// accountKinds take an Account leaf by ID or a group by path and have no default entity.
var accountKinds = []string{"account_summary", "account_register"}

// requirement is one test some widget on a host must pass. primary, when set, describes for messages the widget
// primary_widget must name: one passing test, on pages whose primary is not an editor.
type requirement struct {
	test    widgetTest
	primary string
}

// host is a page that takes read-only widgets in any order around the widgets it requires. holds describes those for
// messages; Overview and custom pages require none.
type host struct {
	required []requirement
	holds    string
}

// hosts names the widgets each built-in page but Overview requires. On an Account template the account widgets bound
// to the shell are its own; every other account widget there fixes its entity. A Category or Tag template requires a
// report and an unfiltered preview bound to the shell, takes more of either, and its primary is one such preview.
var hosts = map[string]host{
	"transactions":   soleWidget(fullTransactions, "one full transactions widget"),
	"recurring":      soleWidget(kindIs("recurring_list"), "one recurring_list widget"),
	"accounts":       soleWidget(kindIs("account_list"), "one account_list widget"),
	"categories":     soleWidget(kindIs("category_list"), "one category_list widget"),
	"tags":           soleWidget(kindIs("tag_list"), "one tag_list widget"),
	"members":        soleWidget(kindIs("member_list"), "one member_list widget"),
	"templates":      soleWidget(kindIs("template_list"), "one template_list widget"),
	"account":        accountTemplate,
	"account_group":  accountTemplate,
	"category":       reportTemplate,
	"category_group": reportTemplate,
	"tag":            reportTemplate,
	"tag_group":      reportTemplate,
	"member":         soleWidget(shellBound(fullTransactions), "one full transactions widget bound to the shell"),
}

// soleWidget is a host requiring one widget passing test, an editor the editor rule makes primary.
func soleWidget(test widgetTest, holds string) host {
	return host{required: []requirement{{test: test}}, holds: "exactly " + holds}
}

var accountTemplate = host{
	required: []requirement{{test: ownAccountWidget("account_summary")}, {test: ownAccountWidget("account_register"), primary: "the account_register bound to the shell"}},
	holds:    "exactly one account_summary and one account_register bound to the shell",
}

var reportTemplate = host{
	required: []requirement{{test: shellBound(kindIs("flow_report"))}, {test: shellBound(scopedPreview), primary: "a transactions preview without a filter bound to the shell"}},
	holds:    "at least one flow_report and one transactions preview without a filter, each bound to the shell",
}

// checkPlacement applies the editor rule and the page's composition. An editor is its page's primary: a page holds at
// most one, checked first, and it must be primary_widget, checked after composition so an editor off its home page
// reports where it is not allowed.
func checkPlacement(page decodedPage) error {
	editor := -1
	for index := range page.Widgets {
		if !edits(page, index) {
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
	return requirePrimary(page, edits, strconv.Quote(page.Widgets[editor].ID))
}

// compose checks the page's widgets against its host. Every page but Overview and custom pages keeps its widgets full
// width. Controls widgets sit beside the table that names them, which decoding already checked.
func compose(page decodedPage) error {
	if dashboard(page.ID) {
		return checkHost(page, host{})
	}
	if err := checkFullWidth(page); err != nil {
		return err
	}
	return checkHost(page, hosts[page.ID])
}

// editorListKinds are the management lists; with the full Transactions browser they are a page's editors. Only the
// lists offer the create command a page header action may press.
var editorListKinds = []string{"account_list", "category_list", "tag_list", "member_list", "template_list", "recurring_list"}

// editorKind reports whether a widget edits: a management list or the full browser. Each has its own add button.
func editorKind(kind string, config widgetConfig) bool {
	_, full := config.(transactionsFullConfig)
	return full || slices.Contains(editorListKinds, kind)
}

// edits passes a page's editor.
func edits(page decodedPage, index int) bool {
	return editorKind(page.Widgets[index].Kind, page.configs[index])
}

// checkHost admits the widgets h requires and read-only widgets around them. A requirement is met by any widget passing
// its test, and the rest passing it must be admitted on their own, so a requirement whose widgets admit rejects, such as
// an editor or an Account template's own widget, holds exactly one. It checks each widget before the required set, then
// the required primary.
func checkHost(page decodedPage, h host) error {
	met := make([]bool, len(h.required))
	for index, widget := range page.Widgets {
		if widget.Kind == controlsKind {
			continue
		}
		slot := slices.IndexFunc(h.required, func(want requirement) bool { return want.test(page, index) })
		if slot >= 0 && !met[slot] {
			met[slot] = true
			continue
		}
		if err := h.admit(page, index); err != nil {
			return err
		}
	}
	if slices.Contains(met, false) {
		return invalid("widgets", fmt.Sprintf("must hold %s on page %q", h.holds, page.ID))
	}
	for _, want := range h.required {
		if want.primary != "" {
			return requirePrimary(page, want.test, want.primary)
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
		return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is not allowed; page %q holds %s, plus read-only widgets", page.ID, h.holds))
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

type widgetTest func(page decodedPage, index int) bool

func kindIs(kind string) widgetTest {
	return func(page decodedPage, index int) bool { return page.Widgets[index].Kind == kind }
}

func fullTransactions(page decodedPage, index int) bool {
	_, ok := page.configs[index].(transactionsFullConfig)
	return ok
}

// scopedPreview is a preview of either style without a filter.
func scopedPreview(page decodedPage, index int) bool {
	preview, ok := page.configs[index].(transactionsPreviewConfig)
	return ok && preview.expression == nil
}

// shellBound passes a widget passing test that inherits its page's entity.
func shellBound(test widgetTest) widgetTest {
	return func(page decodedPage, index int) bool {
		scope := page.Widgets[index].Scope
		return scope != nil && scope.Source == scopeSourceShell && test(page, index)
	}
}

// requirePrimary checks that primary_widget names a widget passing test, which wants describes.
func requirePrimary(page decodedPage, test widgetTest, wants string) error {
	index := slices.IndexFunc(page.Widgets, func(widget Widget) bool {
		return page.PrimaryWidget != nil && widget.ID == *page.PrimaryWidget
	})
	if index < 0 || !test(page, index) {
		return invalid("primary_widget", fmt.Sprintf("must be %s on page %q", wants, page.ID))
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
