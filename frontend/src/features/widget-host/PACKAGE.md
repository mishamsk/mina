# frontend/src/features/widget-host

## Purpose

- Renders a page definition as widgets; the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets) owns the rules.

## Implicit Contracts

- The registry is the host's only knowledge of kinds; a kind missing from it and a widget render failure both show the shared in-place error, and render failures are logged.
- A `full` widget renders directly in the page flow; each run of adjacent non-`full` widgets shares one grid row whose columns follow the width shares, stacking below the `xl` breakpoint.
- Nothing else imports this package except route screens, so kind features never depend on it.

## Boundaries

- Owns: definition rendering order, row layout from width hints, the kind registry, and per-widget failure containment.
- Does not own: widget data loading, refresh, or presentation (kind features), page definitions (models), or page headers (pages).
