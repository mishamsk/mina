# frontend/src/features/provider-status

## Purpose

- Keeps the one read of the bank provider's status that the provider's Settings tab, account pages, and navigation share, and the words they share for it.

## Implicit Contracts

- The [app shell](../app-shell/PACKAGE.md) reads the status once when it mounts. Later reads follow the tab's own actions, a bank load started in this browser, and every write that can change a balance, so a comparison never contradicts the balance beside it. Nothing polls.
- Every read publishes unless a later one has answered first. A failed read keeps the last status.
- The status lives in memory only. It is never written to IndexedDB, `localStorage`, or `sessionStorage`, nor sent to Redux DevTools as other stores are, and its handles are never shown.
- A reader shows nothing until the first read has answered. Only the Settings tab shows a failed read.
- Words for a status enum are maps keyed by its generated type, so that a changed value fails the type check.

## Boundaries

- Owns: the status read, when a connection needs attention, and words that more than one feature shows.
- Does not own: the provider's actions and its tab ([plaid](../plaid/PACKAGE.md)), or the meaning of a state ([import semantics](../../../../docs/import-semantics.md)).
