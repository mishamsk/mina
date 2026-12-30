# frontend/src/features/plaid

## Purpose

- Owns the Plaid tab of Settings.

## Implicit Contracts

- The tab only reads the provider's status, which never contacts Plaid.
- Provider status stays in component state and is never written to IndexedDB, `localStorage`, or `sessionStorage`.
- Without both keys the tab shows no host settings.

## Boundaries

- Owns: presentation of Plaid's provider state.
- Does not own: tab navigation (`settings`), setting rows, loading and retry (`setting-fields`), or provider semantics ([Plaid](../../../../docs/plaid.md)).
