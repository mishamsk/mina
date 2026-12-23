# frontend/src/features/widget-host

## Purpose

- Renders a page definition as widgets; the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets) owns the rules.

## Implicit Contracts

- Adjacent narrow and wide widgets share each line 2:3, wrap when their 18rem and 27rem bases no longer fit and stack below `xl`.
- The host reads `fill` as it reads `width`: in roomy shells each `fill` wrapper shares the leftover height equally and sets the 12rem `--list-min-height` its table reserves, while other wrappers keep their natural height. `fillsScreen` tells a page whether to take the screen-height frame.
- The host supplies the definition's `primary_widget` through `widget-url` and the effective shell scope through `page-scope`, keeping `WidgetProps` to page id, widget id, declared scope binding and configuration. A route's entity scope replaces the declared one.
- Only the primary receives the header toolbar slot and live compact Controls, and its wrapper carries `data-widget-primary`; every other widget keeps its controls in place through `InPlaceTableControlsContext`. Only widgets bound to the shell receive the title slot.
- The host supplies each widget's `show_header` and `show_add`, omitted meaning on, through [widget-frame](../widget-frame/PACKAGE.md).
- The host provides each widget’s id through React context for shortcut registration, including in portaled controls.
- Reference notices render above the widget they name. A Category or Tag page without a report shows the same notices above its error or missing result. Every widget keeps one real wrapper carrying `data-widget-id` for [overlay focus](../overlay-focus/PACKAGE.md), so a notice appearing or clearing never remounts it, and the notice list scrolls within a capped height so the widget below stays reachable.
- Only route screens import this package, so kind features never depend on it.

## Boundaries

- Owns: definition rendering order, row layout from width hints, and the kind registry.
- Does not own: widget data loading, refresh, error display, or presentation (kind features), page definitions (backend catalog through `page-definitions`), or page headers (pages).
