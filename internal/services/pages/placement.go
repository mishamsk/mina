package pages

import (
	"fmt"
	"slices"
)

// accountKinds take an Account leaf by ID or a group by path and have no default entity.
var accountKinds = []string{"account_summary", "account_register"}

// editorHome is the one editor a page holds as its primary; holds describes it for messages.
type editorHome struct {
	test  widgetTest
	holds string
}

// editorHomes is the one rule keyed by page ID: each page here holds exactly its own editor as its primary, and an
// editor sits on no other page.
var editorHomes = map[string]editorHome{
	"transactions": {unboundBrowser, "one full transactions widget without a binding"},
	"recurring":    {kindIs("recurring_list"), "one recurring_list widget"},
	"accounts":     {kindIs("account_list"), "one account_list widget"},
	"categories":   {kindIs("category_list"), "one category_list widget"},
	"tags":         {kindIs("tag_list"), "one tag_list widget"},
	"members":      {kindIs("member_list"), "one member_list widget"},
	"templates":    {kindIs("template_list"), "one template_list widget"},
	"member":       {shellBrowser, "one full transactions widget bound to the shell"},
}

// checkPlacement applies the editor rule and checks each widget on its own. A page holds at most one editor, checked
// first; each widget is then admitted in order, so an editor off its home page reports where it is not allowed; then a
// home page must hold its editor, and the editor must be primary_widget.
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
	home, isHome := editorHomes[page.ID]
	for index := range page.Widgets {
		if err := admit(page, index, home, isHome); err != nil {
			return err
		}
	}
	switch {
	case editor < 0 && isHome:
		return invalid("widgets", fmt.Sprintf("must hold exactly %s on page %q", home.holds, page.ID))
	case editor < 0:
		return nil
	case page.PrimaryWidget == nil || *page.PrimaryWidget != page.Widgets[editor].ID:
		return invalid("primary_widget", fmt.Sprintf("must be %q on page %q", page.Widgets[editor].ID, page.ID))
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

// edits passes a page's editor.
func edits(page decodedPage, index int) bool {
	return editorKind(page.Widgets[index].Kind, page.configs[index])
}

// admit checks one widget: an editor only on a home page, as its own, and an account widget only with a binding of
// its own and, unless it follows the page, read_only true.
func admit(page decodedPage, index int, home editorHome, isHome bool) error {
	widget := page.Widgets[index]
	field := fmt.Sprintf("widgets[%d]", index)
	switch {
	case edits(page, index) && isHome && !home.test(page, index):
		return invalid(field, fmt.Sprintf("is not allowed; page %q holds exactly %s as its editor", page.ID, home.holds))
	case edits(page, index) && !isHome && fullTransactions(page, index):
		return invalid(field+".config.form", fmt.Sprintf("must be preview on page %q", page.ID))
	case edits(page, index) && !isHome:
		return invalid(field+".kind", fmt.Sprintf("%s is not allowed on page %q", widget.Kind, page.ID))
	case !slices.Contains(accountKinds, widget.Kind):
		return nil
	case widget.Scope == nil:
		return invalid(field+".scope", "is required; "+widget.Kind+" has no default entity")
	case !follows(widget.Scope, page.Scope) && !page.configs[index].(accountWidgetConfig).readOnly:
		return invalid(field+".config.read_only", "must be true; only an account widget bound to the shell of a page whose scope comes from the URL may write")
	}
	return nil
}

// follows reports whether a widget's binding follows its page: it binds the shell, and the page's scope comes from the
// URL.
func follows(binding, page *Scope) bool {
	return binding != nil && binding.Source == scopeSourceShell && page != nil && page.Source == scopeSourceURL
}

type widgetTest func(page decodedPage, index int) bool

func kindIs(kind string) widgetTest {
	return func(page decodedPage, index int) bool { return page.Widgets[index].Kind == kind }
}

func fullTransactions(page decodedPage, index int) bool {
	_, ok := page.configs[index].(transactionsFullConfig)
	return ok
}

// unboundBrowser is a full browser without a binding.
func unboundBrowser(page decodedPage, index int) bool {
	return fullTransactions(page, index) && page.Widgets[index].Scope == nil
}

// shellBrowser is a full browser bound to the shell.
func shellBrowser(page decodedPage, index int) bool {
	scope := page.Widgets[index].Scope
	return fullTransactions(page, index) && scope != nil && scope.Source == scopeSourceShell
}
