# frontend/src/features/page-scope

## Purpose

- Resolves a widget's scope binding to one entity per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The widget host supplies the definition's shell scope through `ShellScopeContext`; outside a host there is none.
- A `fixed` binding names its own entity, a `url` binding reads the page address, and a `shell` binding inherits the shell scope. URL inputs resolve only under `UrlInputsContext`, which Overview and custom routes provide: a leaf ID from the key named by its entity kind and a group path from `prefix`. A detail route's URL shell resolves to nothing here, because the route passes its entity to the shell instead.
- An unresolved binding means the widget must render no data, never its unscoped default; a missing or invalid URL input resolves to `MissingScope`, which the widget shows with `MissingScopeNotice`, naming the entity kind in words from one label per kind and the query key.

## Boundaries

- Owns: shell scope and URL input contexts, binding resolution, standard URL input keys and the missing-input notice.
- Does not own: save validation ([pages service](../../../../internal/services/pages/PACKAGE.md)), a detail route's entity (route screens), or how a kind applies its entity (kind features).
