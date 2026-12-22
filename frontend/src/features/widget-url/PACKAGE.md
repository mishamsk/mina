# frontend/src/features/widget-url

## Purpose

- Scopes a widget's URL parameters per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets): unprefixed for the page's primary widget, `<widget id>.<name>` otherwise, including when the page names no primary.

## Implicit Contracts

- The widget host supplies the primary widget id through `PrimaryWidgetContext`; outside a host every widget is prefixed. Kinds may read the same context to decide where their header controls render.
- Kinds pass canonical values and defaults, element order included, and own normalization and clear encodings, such as one empty value for a cleared selection or search; there is no universal empty-value rule.
- During a native list definition refresh, `WidgetDefaultsPendingContext` keeps control edits explicit, even clears matching the cached default. Once fresh, writes omit defaults as usual.
- Neither operation navigates: callers choose push or replace and keep overlay history policy. Callers that manage a key themselves, such as a detail overlay, take its scoped name from `key`.

## Boundaries

- Owns: parameter naming per widget and default-aware reading and writing.
- Does not own: parsing or encoding a kind's values (kind features), built-in definitions ([pages service](../../../../internal/services/pages/defaults.go)), definition types ([models](../../models/page-definition.ts)), or rendering widgets (widget-host).
