# frontend/src/features/match-links

## Purpose

- Owns the browser's [match links](../../../../docs/import-semantics.md#match-links): the `match_links` widget, the links inside a transaction's detail, and the count of what waits on [Review](../../../../docs/webui-design.md#review).

## Implicit Contracts

- The backend proposes, judges and merges. The words of a row come from the link's kind, exact flag, basis and amounts, and its confirmation from what the link says approving would discard.
- Every applied action, and an approval that merged nothing, is followed by a fresh read of the mounted link lists and of the count, which navigation, the palette and the Plaid tab share. An approval or a split also runs the [ledger](../ledger/PACKAGE.md)'s refresh after a write, and Find links now the one after a confirmed bill, because the search first brings due bills into the books.
- The widget keeps the state it lists and the size of its list as [controls](../widget-url/PACKAGE.md), `state` and `limit`.
- Actions run one at a time. An error stands above the list, or in the confirmation it belongs to. Focus then returns through [overlay-focus](../overlay-focus/PACKAGE.md), and a link that left the list hands it to the next one. In a transaction's detail it falls back to the section's heading, or to the detail itself when a split took the section away.
- Approve all exact sends the exact bills and entries that the widget shows, up to the 500 that one request may name, and is offered from two on, because a request that names one link approves it without the checks of a batch. It names what was skipped and why until the next such action, each link only while it is listed.
- Link to another record creates a proposed link and approves it. A cancelled confirmation leaves it proposed.
- The detail of a transaction that an approval merged into another one closes.
- `ledger` shows these links in its detail and this package uses `ledger`'s summary lines, pickers and refreshes, so the two import each other and use that import only at call time.

## Boundaries

- Owns: link lists, their actions, confirmations and words, and the Review count.
- Does not own: matching and merging rules (`internal/services/matchlinks`), category suggestions, Accept and Confirm, or the Bank details block (`ledger`).
