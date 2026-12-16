# frontend/src/features/page-definitions

## Purpose

- Reads page definitions and page summaries from the REST catalog for route screens and navigation.

## Implicit Contracts

- Every mount repeats the definition read; a loaded record renders at once while the read runs. Only the latest read for each page may publish a result. Inline creation rechecks the current page’s unresolved references.
- Navigation discovery is local to the shell. Only the latest attempt publishes links or an error, and a retry keeps the previous result while it loads.
- A 404 read is a missing page, distinct from a failed read with Retry.

## Boundaries

- Owns: page definition and summary loading through the generated client.
- Does not own: rendering definitions (route screens through `widget-host`), navigation layout (app-shell), or page validation (backend).
