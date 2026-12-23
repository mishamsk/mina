# frontend/src/features/members

## Purpose

- Owns member-reference list and editor behavior, its resource lifecycle, and mutation refresh coordination.

## Implicit Contracts

- The member panel registers its widget and compares its form with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus). History can suspend the panel for transaction entry without losing the draft.
- Member rows follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); only a primary list's rows opt into the guarded [reference-list entry focus](../reference/PACKAGE.md).

- The `member_list` widget owns search and hidden visibility, panel focus recovery and both row and toolbar search help, including in the page header. It keeps the opened member available when filtering removes its row.

- As its page's primary the list fills the fixed page beneath refresh banners, and otherwise keeps its natural height; framing follows the [reference package contract](../reference/PACKAGE.md). Loaded rows use the shared reference table frame, and loading/error/empty surfaces use the shared state bound in roomy shells. Loading/error wrappers reserve shadow padding without shifting their cards.
- The resource tracks one current request. Member snapshots are keyed by normalized search and hidden visibility; each load follows every server-filtered page in canonical name order without browser substring matching.
- Keep the last loaded member list visible while a different key loads, and retain the matching snapshot with a refresh error instead of replacing it with an error screen; late responses cannot replace a newer request.
- Every successful member mutation refreshes the member list, ledger lookups and loaded transaction previews; a rename also invalidates transaction snapshots so cached member labels cannot persist.
- Creating a hidden member is a create followed by a hidden-state update; if the second request fails, refresh the list before reporting the partial failure.
- Delete affordances trust only the API `deletable` signal; dependency rules remain backend-owned.
- The member list uses a name column plus a narrow trailing actions column; compact shells scroll the document and fold the action cluster into overflow when it cannot fit, and removing a focused row by hiding or deletion restores focus to the visible search field or compact Controls trigger.
- The editor moves focus into its panel, defers Escape to an open confirmation dialog, and cannot close while saving; its hover-only close hint scopes Escape outside confirmations, and callers restore focus to the panel opener after close.

## Boundaries

- Owns the members list, editor, and feature-level resource refreshes.
- Pages own route registration, and the page shell owns the header slots a primary list fills. Reference owns the shared list frame, toolbar and drill-down state cards. Ledger owns the Member transaction browser and the lookup and transaction caches.
- Does not own REST endpoint setup, accounting validation, or transaction entry workflows.
