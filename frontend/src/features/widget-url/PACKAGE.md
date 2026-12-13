# frontend/src/features/widget-url

## Purpose

- Scopes a widget's URL parameters per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets): unprefixed for the page's primary widget, `<widget id>.<name>` otherwise, including when the page names no primary.

## Implicit Contracts

- The widget host supplies the primary widget id; outside a host every widget is prefixed.
- Values stay arrays of strings so repeated keys and empty strings survive; `read` returns the defaults only when the key is absent.
- `write` returns a copy changing only its key: removed when values equal the defaults element by element, otherwise every value is written.
- Kinds pass canonical values and defaults and own normalization and clear encodings, such as one empty value for a cleared selection or search; there is no universal empty-value rule.
- Neither operation navigates: callers choose push or replace and keep overlay history policy.

## Boundaries

- Owns: parameter naming per widget and default-aware reading and writing.
- Does not own: parsing or encoding a kind's values (kind features), the definition (models), or rendering widgets (widget-host).
