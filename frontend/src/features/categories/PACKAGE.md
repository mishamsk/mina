# frontend/src/features/categories

## Purpose

- Owns Categories resource lifecycle, category-specific views and editor, and category-mutation refresh coordination.

## Implicit Contracts

- The category panel registers its widget and compares its form with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus).
- The management content flexes within its `fill` wrapper, reserving room for refresh banners; tree layout follows the [reference package contract](../reference/PACKAGE.md).
- The `category_list` widget owns scoped search, hidden visibility and economic intent. Only the first intent value counts, and an empty or unknown value selects All.
- An empty intent-filtered response uses the filtered-empty explanation even when the ledger contains categories under another intent.
- Category resource snapshots are keyed by normalized search, hidden visibility, and economic intent; loads follow every filtered page and derive ancestors only from returned leaves.
- Every category mutation refreshes [management lists](../../store/PACKAGE.md), ledger lookups and Overview; picker candidates are request-scoped and need no client cache invalidation. Hierarchy-wide hide or restructure mutations must also invalidate transaction-page snapshots.
- Editing changes hidden state and the optional display-label override: blank clears to the backend-derived fallback; FQN moves or renames use the hierarchy workflow, and economic intent is fixed when the category is created.
- New category starts with the effective intent, unselected for All. Filtering preserves an open editor and reconciles only delete eligibility, using the hidden-inclusive, unsearched request for the category's intent when the leaf leaves the tree.
- Use only the API `deletable` signal to enable deletion; the backend owns dependency rules.
- The side panel, move dialog and list deletion return focus through [overlay-focus](../overlay-focus/PACKAGE.md); nested dismissible controls consume Escape before the panel, its hover-only close hint preserves that order, and delete confirmation returns focus to the panel delete control.

## Boundaries

- Owns: category resource loading, category-specific UI, and mutation refresh fan-out.
- Does not own: route registration, generic reference or hierarchy UI, generated REST setup, accounting validation, or transaction entry workflows.
