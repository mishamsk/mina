# frontend/src/features/tags

## Purpose

- Owns tag-management presentation, its shared tag-tree snapshot, and mutation refresh coordination.

## Implicit Contracts

- The tag panel registers its widget and compares its form with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus). History can suspend the panel for transaction entry without losing the draft.
- The list draws its heading and New action through [widget-frame](../widget-frame/PACKAGE.md), and its add action is the page's `create` command. Its content flexes within its `fill` wrapper, reserving room for refresh banners; tree layout follows the [reference package contract](../reference/PACKAGE.md).
- The `tag_list` widget owns scoped search, hidden visibility and the opened tag, retaining the editor when filtering removes its row. One current request serves the list, so mount at most one tag list per page.
- Tag snapshots are keyed by normalized search and hidden visibility; each load follows every server-filtered page in canonical FQN order and derives ancestors only from returned leaves, while group reads supply canonical hidden metadata without creating orphan rows.
- Keep the last loaded tree visible while another key loads or when refresh fails; only the latest load may replace it.
- Every successful tag mutation refreshes the tag tree, ledger lookups, and Overview; path restructuring also invalidates transaction-page snapshots.
- FQN is editable only at creation; move or rename uses the shared hierarchy workflow so a whole subtree moves together.
- The editor initializes from the stored display-label override and sends blank as null so the backend restores the FQN-derived fallback.
- Use the API `deletable` signal for delete affordances; dependency rules remain backend-owned.
- List-delete dismissal returns focus to its opener, while successful list deletion moves focus to the visible search field or compact Controls trigger, and side-panel confirmation restores its delete control.
- The panel's hover-only close hint scopes Escape after nested controls; confirmations and pending saves retain ownership.

## Boundaries

- Owns tag management and resource lifecycle. Tag routes in `pages` supply the leaf or group scope to [entity-overviews](../entity-overviews/PACKAGE.md), which renders the report and transaction preview.
- Does not own generated REST setup, accounting validation, hierarchy operations, or transaction-entry workflows.
