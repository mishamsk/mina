# github.com/mishamsk/mina/internal/services/inflation

## Purpose

- Owns the household's CPI area choice, the built-in area catalog, the observation write boundary, and index reads, as described in [inflation semantics](../../../docs/inflation-semantics.md).

## Implicit Contracts

- The `inflation-index` section validator needs only the catalog, so a replacement through the generic household config operations validates and commits by itself.
- Catalog entries are never removed: a stored area must stay valid for every later validator.
- `StoreObservations` is the only observation write path; it validates the whole batch against the requested series and window before the repository upserts it in one transaction.
- `Resolve` is the report-facing read: choice, readiness, and coverage without dense months; flow reports never trigger a load.
- Readiness compares calendar months against the server-local current month, the same date reports use.

## Boundaries

- Owns: section definition, catalog, series identity, batch validation, readiness, and coverage semantics.
- Does not own: section persistence or revisions (household config), the dense-index SQL (store), load planning or providers (`inflationloading`), registration (runtime), or HTTP mapping.
