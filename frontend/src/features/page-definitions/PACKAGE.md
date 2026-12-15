# frontend/src/features/page-definitions

## Purpose

- Reads page definitions and page summaries from the REST catalog for route screens and navigation.

## Implicit Contracts

- Every mount repeats the definition read; a loaded record renders at once and is replaced when the read returns, and nothing substitutes a browser default while loading.
- A 404 read is a missing page, distinct from a failed read with Retry.

## Boundaries

- Owns: page definition and summary loading through the generated client.
- Does not own: rendering definitions (route screens through `widget-host`), navigation layout (app-shell), or page validation (backend).
