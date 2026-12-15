# frontend/src/features/widget-host

## Purpose

- Renders a page definition as widgets; the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets) owns the rules.

## Implicit Contracts

- A `full` widget renders directly in the page flow; each run of adjacent non-`full` widgets shares one grid row whose columns follow the width shares, stacking below the `xl` breakpoint.
- The host supplies the definition's `primary_widget` to its widgets through `widget-url`, keeping `WidgetProps` to page id, widget id, and configuration.
- Reference notices render above the widget they name, outside the widget, so the widget keeps its own loading, result, and error.
- Only route screens import this package, so kind features never depend on it.

## Boundaries

- Owns: definition rendering order, row layout from width hints, and the kind registry.
- Does not own: widget data loading, refresh, error display, or presentation (kind features), page definitions (backend catalog through `page-definitions`, remaining defaults in models), or page headers (pages).
