Review the diff against the backend and frontend architecture. First read `docs/architecture.md`, and `docs/frontend-architecture.md` when `frontend/` changes.

Flag problems when the diff:

- Puts behavior in the wrong layer: domain decisions in transport, handlers, client surfaces or stores; SQL or process I/O in services; product behavior in `internal/tools` or `internal/x`.
- Lets knowledge flow outward, such as a service learning HTTP, OpenAPI, Cobra or SQL types, or a client surface bypassing the generated REST client.
- Adds an interface, wrapper or layer with no real boundary, or repeats validation that the owning boundary already performs.
- Adds hidden global state, or side effects (filesystem, database, subprocess, network, clock, terminal) outside an explicit boundary.
- Puts a shared contract above the lowest layer that can own it, or recreates a capability an existing dependency already provides.
- Adds a dependency without a concrete need that existing dependencies cannot meet.
- Changes an implicit contract, side effect, ownership boundary or invariant without updating the owning package doc.

Do not report import-boundary violations that depguard, `internal/tools/archlint` or the frontend ESLint rules already enforce, and do not propose changing the architecture docs.

Report problems only - no positive observations.
