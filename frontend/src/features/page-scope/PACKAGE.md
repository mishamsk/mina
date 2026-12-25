# frontend/src/features/page-scope

## Purpose

- Resolves a widget's scope binding to one entity per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The widget host supplies the page's effective shell scope through `ShellScopeContext`; outside a host there is none.
- A `fixed` binding names its own entity, a `url` binding reads the page address on every route, a leaf ID from the key named by its entity kind and a group path from `prefix`, and a `shell` binding inherits the shell scope. Only explicit URL bindings and the page’s own URL scope contribute address inputs.
- An unresolved binding means the widget must render no data, never its unscoped default; a missing or invalid URL input resolves to `MissingScope`, which the widget shows with `MissingScopeNotice`, naming the entity kind in words from one label per kind and the query key.

## Boundaries

- Owns: the shell scope context, binding resolution, declared URL inputs and the missing-input notice.
- Does not own: save validation ([pages service](../../../../internal/services/pages/PACKAGE.md)), entity parsing (models) or the showing entity (store), or how a kind applies its entity (kind features).
