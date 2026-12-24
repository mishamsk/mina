package pages

import (
	"fmt"
	"slices"
)

// dashboardKinds may appear in any combination on Overview and custom pages.
var dashboardKinds = []string{"balances", "flow_report", "month_pulse", "transactions", "sql", "markdown", "divider"}

// checkPlacement applies the page's composition rule after the separate one-editor rule. Detail templates compose by
// their declared entity and native list pages by ID, both full width; Overview and custom pages take any combination
// of the dashboard kinds, with transactions only as compact previews, whatever their scope.
func checkPlacement(page decodedPage) error {
	if err := checkEditors(page); err != nil {
		return err
	}
	rule, ok := nativePlacement[page.ID]
	if detailTemplate(page.ID) {
		rule, ok = detailPlacement[page.Scope.EntityKind]
	}
	if ok {
		if err := checkFullWidth(page); err != nil {
			return err
		}
		return rule(page)
	}
	for index, widget := range page.Widgets {
		if !slices.Contains(dashboardKinds, widget.Kind) {
			return invalid(fmt.Sprintf("widgets[%d].kind", index), fmt.Sprintf("%s is not allowed on page %q", widget.Kind, page.ID))
		}
		if fullTransactions(page, index) {
			return invalid(fmt.Sprintf("widgets[%d].config.form", index), fmt.Sprintf("must be preview on page %q", page.ID))
		}
	}
	return nil
}

// editorListKinds are the management lists; with the full Transactions browser they are a page's editors. Only the
// lists offer the create command a page header action may press.
var editorListKinds = []string{"account_list", "category_list", "tag_list", "member_list", "template_list", "recurring_list"}

// editorKind reports whether a widget edits: a management list or the full browser. Each has its own add button.
func editorKind(kind string, config widgetConfig) bool {
	_, full := config.(transactionsFullConfig)
	return full || slices.Contains(editorListKinds, kind)
}

// checkEditors rejects a second editable widget on any page, independently of which pages admit an editor at all.
func checkEditors(page decodedPage) error {
	first := -1
	for index := range page.Widgets {
		if !editorKind(page.Widgets[index].Kind, page.configs[index]) {
			continue
		}
		if first >= 0 {
			return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is a second editable widget; widgets[%d] already edits this page", first))
		}
		first = index
	}
	return nil
}

// nativePlacement is the composition rule of each native list page.
var nativePlacement = map[string]func(decodedPage) error{
	"transactions": solePrimary(fullTransactions, "one full transactions widget"),
	"recurring":    solePrimary(kindIs("recurring_list"), "one recurring_list widget"),
	"accounts":     solePrimary(kindIs("account_list"), "one account_list widget"),
	"categories":   solePrimary(kindIs("category_list"), "one category_list widget"),
	"tags":         solePrimary(kindIs("tag_list"), "one tag_list widget"),
	"members":      solePrimary(kindIs("member_list"), "one member_list widget"),
	"templates":    solePrimary(kindIs("template_list"), "one template_list widget"),
}

// detailPlacement is the composition rule of a scoped detail page by its declared entity. Decoding already bound every
// widget whose kind accepts that entity to the shell scope.
var detailPlacement = map[string]func(decodedPage) error{
	entityAccount:  accountDetailPlacement,
	entityCategory: entityReportPlacement,
	entityTag:      entityReportPlacement,
	entityMember:   solePrimary(fullTransactions, "one full transactions widget"),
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

// solePrimary admits exactly one widget passing want, as the page's primary widget, beside the controls widgets its
// table names.
func solePrimary(want widgetTest, description string) func(decodedPage) error {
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
		return requirePrimary(page, table)
	}
}

// accountDetailPlacement admits one account_summary and one primary account_register in either order.
func accountDetailPlacement(page decodedPage) error {
	_, register, err := pair(page, kindIs("account_summary"), kindIs("account_register"), "one account_summary and one account_register widget")
	if err != nil {
		return err
	}
	return requirePrimary(page, register)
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
