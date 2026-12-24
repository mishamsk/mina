# frontend/src/features/widget-frame

## Purpose

- Draws every widget kind's own heading and add button, except the divider's, and owns the `controls` kind, per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The host supplies `show_header` and `show_add` through `WidgetSwitchesContext`; widgets pass a title, trailing items and an add action and never read the switches. Hiding the heading hides its trailing items too, and a hidden or in-content heading leaves the section named by its title.
- Kinds without a domain title take their heading from `widgetTitle`, so a widget id reads the same in every such kind.
- A kind whose heading sits inside its content, the account label in its card, passes a function as children and places the `h2` it receives.
- The frame names its widget's group in compact Controls with its title.
- A `controls` widget draws its "Controls" heading unless `show_header` turns it off, plus an empty element it registers by widget id in `ControlsTargetsContext`, which the table that names it draws its row into; it holds no state.
- A mounted widget's add action is its page's create command in `PageCommandsContext`, whatever `show_add` says; the header button runs it with itself as the opener.
- `widgetFocusFallback` finds where focus goes when a widget's opener is gone from DOM markers: its add control, its own button or the header button pressing its create command, then a surviving row, its list search or the compact Controls trigger.

## Boundaries

- Owns: the shared widget frame, the switches context, the `controls` kind and the page's create-command and controls registries.
- Does not own: which page owns the registry or draws the header button (pages, app-shell), each kind's add behavior and one-editor guard (kind features), or layout, `fill` and `area` (widget-host).
