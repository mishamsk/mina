# frontend/src/features/page-definitions

## Purpose

- Reads page definitions from the REST catalog for route screens.

## Implicit Contracts

- Every mount repeats the definition read. The cached record stays mounted and callers supplying a defaults visit can distinguish it from the fresh read. Bare full browsers defer prefill and the list read until the fresh record arrives, including a new bare history entry on the same route. Only the latest read per page can publish. Its visit token must match before prefill, including when a notice refresh supersedes the initial read. Inline creation and recurring editor saves recheck the current page’s unresolved references, on Overview, custom pages and native pages whose saved configuration names entities.
- A 404 read is a missing page, distinct from a failed read with Retry.

## Boundaries

- Owns: page definition loading through the generated client.
- Does not own: rendering definitions (route screens through `widget-host`), navigation layout (app-shell), or page validation (backend).
