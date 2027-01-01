# github.com/mishamsk/mina/internal/services/matchlinks

## Purpose

- Owns [match links](../../../docs/import-semantics.md#match-links): which journal records may be one event, and what a person's decision does to them.

## Implicit Contracts

- The matcher reads the whole ledger and every stored link and knows no provider. A run makes the stored proposals equal to its answer, so nothing else keeps them current and a stored one can be stale between runs; an approval therefore matches again.
- Each run and each decision is one batch inside the database transaction that runtime supplies. A batch judges pairs by the books as they were when it began.
- `Propose` expects recurring catch-up to have run, as a load does at its start. `Find` runs it itself.
- An approval that confirms an expected transaction makes the request's other links on it typed entries, so the request skips them and the next run proposes them anew.
- An approved transfer names the former `system:suspense` record as its incoming line; splitting it apart names that line's own record again.
- The journal changes only through the transaction and recurring services.

## Boundaries

- Owns: kinds, windows, exactness, and the rules for proposing, approving, rejecting, and splitting apart.
- Does not own: how records merge and separate (`transactions`), confirming an expected transaction (`recurring`), when a load runs (`bankfeeds`), or SQL (`store`).
