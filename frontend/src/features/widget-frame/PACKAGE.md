# frontend/src/features/widget-frame

## Purpose

- Draws every widget kind's own heading and add button, and connects a widget's add action to its page header's `create` command, per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The host supplies `show_header` and `show_add` through `WidgetSwitchesContext`; widgets pass their title, trailing items and add action and never read the switches. A hidden heading names the section with `aria-label`, and a hidden heading row hides its trailing links and status too.
- A kind whose heading sits inside its content passes a function as children and places the labelling element it receives instead of a second heading; `heading={null}` marks a form with no visible heading.
- Each mounted widget with an add action registers it under its widget id in the page's `PageCommandsContext`, whatever `show_add` says, so the header button is enabled only while that widget is mounted and runs exactly the widget's own handler with the header button as the opener.
- `findWidgetAddControl` resolves a widget's add control for focus fallbacks from DOM markers: its own add button, else the header button marked `data-widget-create-for` with its id.

## Boundaries

- Owns: the shared widget frame, the per-widget switches context and the page's create-command registry.
- Does not own: which page offers the registry or draws the header button (pages), each kind's add behavior and one-editor guard (kind features), or layout and `fill` (widget-host).
