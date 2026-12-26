package pages

import "fmt"

// checkPlacement applies the editor rule and checks each widget on its own. A page holds at most one editor, checked
// first; each widget is then checked in order; then the editor must be primary_widget.
func checkPlacement(page decodedPage) error {
	editor := -1
	for index := range page.Widgets {
		if !page.kinds[index].editor {
			continue
		}
		if editor >= 0 {
			return invalid(fmt.Sprintf("widgets[%d]", index), fmt.Sprintf("is a second editable widget; widgets[%d] already edits this page", editor))
		}
		editor = index
	}
	for index := range page.Widgets {
		if err := admit(page, index); err != nil {
			return err
		}
	}
	if editor >= 0 && (page.PrimaryWidget == nil || *page.PrimaryWidget != page.Widgets[editor].ID) {
		return invalid("primary_widget", fmt.Sprintf("must be %q, the page's editable widget", page.Widgets[editor].ID))
	}
	return nil
}

// admit checks the widget's required scope and write permission.
func admit(page decodedPage, index int) error {
	widget := page.Widgets[index]
	spec := page.kinds[index]
	field := fmt.Sprintf("widgets[%d]", index)
	switch {
	case spec.row.needsScope && widget.Scope == nil:
		return invalid(field+".scope", "is required; "+widget.Kind+" has no default entity")
	case spec.needsFollow && !follows(widget.Scope, page.Scope):
		return invalid(field+".config.read_only", "must be true; only an account widget bound to the shell of a page whose scope comes from the URL may write")
	}
	return nil
}

// follows reports whether a widget's binding follows its page: it binds the shell, and the page's scope comes from the
// URL.
func follows(binding, page *Scope) bool {
	return binding != nil && binding.Source == scopeSourceShell && page != nil && page.Source == scopeSourceURL
}
