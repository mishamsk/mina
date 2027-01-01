# frontend/src/features/widget-frame

## Purpose

- Draws every widget's heading and add button, except the divider's, and owns the `controls` kind, per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The host supplies `show_header`, `show_add` and the widget's `title` through `WidgetSwitchesContext`. Kinds pass their own heading text, trailing items and an add action. The period control also reads `title` from the context to label its group, defaulting to its period's label.
- The heading is the `title`, else the kind's own, and its text names the section, its compact Controls group and its saved-reference warnings, even while hidden or inside the content.
- A stored page's `title` and a `heading` node built from an entity keep their [own case](../../../../docs/webui-theme-arcade-cabinet.md#typography), in the frame and as the Controls group's label; the kind's own heading and a default page's `title` are uppercase.
- A widget that can sit in a group draws its result in `WidgetCard`, which is flat inside one: the group draws the only card. Its heading there is a smaller `h3` in the card's ink, so trailing content inherits its color.
- Trailing links and status show only beside a drawn heading: a hidden heading, or none, as on an untitled `group`, `markdown`, `sql`, `stat` or `controls` widget, drops them, and a widget with no heading text at all leaves its section unnamed.
- A kind whose heading sits inside its content, the account label in its card, passes a function as children and places the `h2` it receives. Every heading, inline ones included, wraps anywhere, so a long title stays inside its widget.
- A `controls` widget has no heading of its own and draws an empty element it registers by widget id in `ControlsTargetsContext`, which the table that names it draws its row into; it holds no state. `NamesControlsContext` tells a table that its definition names one even while that element is still mounting, so nothing meant for a table without a row shows for a moment.
- A mounted widget registers its heading and optional add action in `PageCommandsContext`, whatever `show_add` says; the header button runs it with itself as the opener. The widget's own button and that header button both carry its id in `data-widget-slot-for`.

## Boundaries

- Owns: the shared widget frame, the switches context, the `controls` kind and the page's create-command and controls registries.
- Does not own: which page owns the registry or draws the header button (pages, app-shell), each kind's add behavior and one-editor guard (kind features), or layout, `fill` and `area` (widget-host).
