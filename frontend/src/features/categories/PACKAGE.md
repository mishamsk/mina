# frontend/src/features/categories

## Purpose

- Owns Categories resource lifecycle, category-specific views and editor, and category-mutation refresh coordination.

## Implicit Contracts

- The category panel registers its widget and compares its form with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus). History can suspend the panel for transaction entry without losing the draft.
- The list draws its heading and New action through [widget-frame](../widget-frame/PACKAGE.md), and its add action is the page's `create` command. Its content flexes within its `fill` wrapper, reserving room for refresh banners; tree layout follows the [reference package contract](../reference/PACKAGE.md).
- The `category_list` widget owns scoped search, hidden visibility and economic intent. Only the first intent value counts, and an empty or unknown value selects All. One current request serves the list, so mount at most one category list per page.
- An empty intent-filtered response uses the filtered-empty explanation even when the ledger contains categories under another intent.
- Category resource snapshots are keyed by normalized search, hidden visibility, and economic intent; loads follow every filtered page, derive ancestors only from returned leaves, and keep the last loaded tree visible while a different key loads.
- Keep the last loaded tree visible when refresh fails; returning to its intent cancels another intent's pending retries, supersedes its request or error, and prevents older requests from overwriting the selected load.
- Every category mutation invalidates Categories before refreshing it and refreshes ledger lookups and Overview; picker candidates are request-scoped and need no client cache invalidation. Hierarchy-wide hide or restructure mutations must also invalidate transaction-page snapshots.
- Editing changes hidden state and the optional display-label override: blank clears to the backend-derived fallback; FQN moves or renames use the hierarchy workflow, and economic intent is fixed when the category is created.
- New category starts with the effective intent, unselected for All. Filtering preserves an open editor and reconciles only delete eligibility, even for a leaf outside the current tree.
- Use only the API `deletable` signal to enable deletion; the backend owns dependency rules.
- Successful list deletion restores focus to the visible search field or the compact Controls trigger.
- The side panel focuses on open and delegates close focus recovery to its widget, which restores the opener only if focus is still unclaimed; nested dismissible controls consume Escape before the panel, its hover-only close hint preserves that order, and delete confirmation returns focus to the panel delete control.

## Boundaries

- Owns: category resource loading, category-specific UI, and mutation refresh fan-out.
- Does not own: route registration, generic reference or hierarchy UI, generated REST setup, accounting validation, or transaction entry workflows.
