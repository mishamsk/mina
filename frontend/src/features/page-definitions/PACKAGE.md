# frontend/src/features/page-definitions

## Purpose

- Reads page definitions from the REST catalog for route screens.

## Implicit Contracts

- Every mount repeats the definition read. The cached record stays mounted and callers supplying a defaults visit can distinguish it from the fresh read. Under the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets), a primary paged transaction table, full or browse, defers prefill and the list read on each bare visit until the fresh record arrives, including a new bare history entry on the same route, and a primary management list keeps control edits explicit until its mount's record does. Only the latest read for each page id and view can publish. Its visit token must match before prefill, including when a notice refresh supersedes the initial read. Inline creation and recurring editor saves recheck the showing page’s unresolved references. `readPageAgain` serves the visit under way as they do, and callers that come while it runs share its read.
- A 404 means a missing page. Other failures expose Retry alongside any cached definition and leave fresh defaults pending.

## Boundaries

- Owns: page definition loading through the generated client.
- Does not own: rendering definitions (route screens through `widget-host`), navigation layout (app-shell), or page validation (backend).
