# frontend/src/features/members

## Purpose

- Owns member-reference list and editor behavior, its resource lifecycle, and mutation refresh coordination.

## Implicit Contracts

- The member panel registers its widget and compares its form with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus).
- Member rows opt into the shared guarded [reference-list focus contract](../reference/PACKAGE.md) and follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md).

- The `member_list` widget owns search and hidden visibility and both row and toolbar search help, including in the page header. It keeps the opened member available when filtering removes its row.

- The list flexes within its `fill` wrapper beneath refresh banners; every state follows the [fill scroller](../../components/PACKAGE.md).
- Member snapshots are keyed by normalized search and hidden visibility; each load follows every server-filtered page in canonical name order without browser substring matching.
- Every successful member mutation refreshes [management lists](../../store/PACKAGE.md), ledger lookups and loaded transaction previews; a rename also invalidates transaction snapshots so cached member labels cannot persist.
- Creating a hidden member is a create followed by a hidden-state update; if the second request fails, refresh the list before reporting the partial failure.
- Delete affordances trust only the API `deletable` signal; dependency rules remain backend-owned.
- The full-page member list uses a name column plus a narrow trailing actions column; compact shells scroll the document and fold the action cluster into overflow when it cannot fit.
- The editor moves focus into its panel, defers Escape to an open confirmation dialog, and cannot close while saving; its hover-only close hint scopes Escape outside confirmations, and it, inline toggles and list deletion return focus through [overlay-focus](../overlay-focus/PACKAGE.md).

## Boundaries

- Owns the members list, editor, and feature-level resource refreshes.
- Pages own route registration and headers. Reference owns the shared toolbar and drill-down state cards. Ledger owns the transaction browser and the lookup and transaction caches.
- Does not own REST endpoint setup, accounting validation, or transaction entry workflows.
