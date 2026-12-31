# frontend/src/features/widget-host

## Purpose

- Renders a page definition as widgets; the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets) owns the rules.

## Implicit Contracts

- Adjacent narrow and wide widgets share each line 2:3, wrap when their 18rem and 27rem bases no longer fit and stack below `xl`.
- A group receives its own widgets as children, in rows formed as the page forms them but laid out by the card's width. They keep the wrapper, notices and context of every hosted widget, plus `grouped` in `WidgetSwitchesContext`.
- Cards that share a row take one height.
- A row is known by its first widget, so a change of the others leaves it and what holds focus in it mounted.
- On paper a row shares and wraps its lines as on a wide screen and keeps to one sheet unless it is taller, controls take no room and a divider ends its row and its sheet. The margin sits below each row, so none opens a sheet.
- The host supplies the definition's `primary_widget` through `widget-url` and the effective shell scope through `page-scope`, keeping `WidgetProps` to page read (id and view), widget id, declared scope binding and configuration; each widget receives its `reads` through `WidgetReadsContext` and its `title`, with whether the household wrote it, travels with its switches through `WidgetSwitchesContext`. Its route screen resolves the effective shell scope; the host never reads the definition's `scope`.
- Only the primary’s registry entry supplies control parameters and the wait for fresh defaults, declared per kind and form. Its wrapper carries `data-widget-primary`. Each table receives whether its definition names a controls widget and that widget's element, from one registry that every host on the page shares, so a header-area host and the page's host meet. A controls widget reserves no space when its row moves to the compact sheet.
- The host provides each widget’s id through React context for shortcut registration, including in portaled controls.
- Reference notices use the registered heading and render above the widget. Inherited `scope` notices appear once above the body widgets. Every widget keeps one real wrapper carrying `data-widget-id` for [overlay focus](../overlay-focus/PACKAGE.md), so a notice appearing or clearing never remounts it, and the notice list scrolls within a capped height so the widget below stays reachable.
- Only route screens import this package, so kind features never depend on it.

## Boundaries

- Owns: definition rendering order, row layout from width hints, and the kind registry.
- Does not own: widget data loading, refresh, error display, or presentation (kind features), page definitions (backend catalog through `page-definitions`), or page headers (pages).
