# frontend/src/features/page-scope

## Purpose

- Resolves a widget's scope binding to one entity per the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The widget host supplies the definition's shell scope through `ShellScopeContext`; outside a host there is none.
- A `fixed` binding names its own entity and a `shell` binding inherits a fixed shell scope. A detail route's URL shell resolves to nothing here, because the route supplies that entity through its own context.
- An unresolved binding means the widget must render no data, never its unscoped default.

## Boundaries

- Owns: shell scope context and binding resolution.
- Does not own: save validation ([pages service](../../../../internal/services/pages/PACKAGE.md)), detail route contexts (route screens and kind features), or how a kind applies its entity (kind features).
