# frontend/src/features/page-definitions

## Purpose

- Reads page definitions from the REST catalog for route screens.

## Implicit Contracts

- Every mount repeats the definition read; a loaded record renders at once while the read runs. Only the latest read for each page may publish a result. Inline creation rechecks the current page’s unresolved references.
- A 404 read is a missing page, distinct from a failed read with Retry.

## Boundaries

- Owns: page definition loading through the generated client.
- Does not own: rendering definitions (route screens through `widget-host`), navigation layout (app-shell), or page validation (backend).
