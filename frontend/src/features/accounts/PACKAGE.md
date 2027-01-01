# frontend/src/features/accounts

## Purpose

- Owns chart-of-accounts resources and management UI as the `account_list` widget kind, plus the `account_summary` and `account_register` kinds for accounts and groups.

## Implicit Contracts

- The account panel registers its widget and compares the account form and credit-limit draft with opening values for [navigation](../../../../docs/frontend-architecture.md#overlays-and-focus).
- The account list and register expose their primary control keys for browser return navigation.

- Account trees and account/group registers opt into the shared guarded [table-entry focus contract](../app-shell/PACKAGE.md); a group prefix extends the route identity. The account tree includes saved list defaults in its focus identity and waits for the matching result. Register roving focus keeps an open detail panel following the walked record, including Home/End; Enter and Space share pointer activation.

- Chart rows follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); their name links retain native navigation gestures. Editable trees use the [narrow list layout](../../../../docs/webui-design.md#stored-list-and-detail-pages) by table width. Read-only trees keep the viewport's columns. Long paths truncate with a full-name tooltip and balances and currency badges wrap within their cells.

- Account trees and registers scope row help to their widget. Ledger owns register detail help and dismissal.

- Register dates use the ledger formatter's browser-local posted day, then pending day, then initiated civil date without a marker; ordering, pagination, and running balances retain server-owned initiated-date semantics.

- The account tree and the account/group registers follow the [fill scroller](../../components/PACKAGE.md) in every state; a register's pagination sits below it, outside the reserved height.
- Registers carry no Transactions link; the Account page header's definition link opens the account's transactions.
- Roomy single-account summaries cap at a share of the viewport, so they never depend on their wrapper's height, and use a keyboard-accessible scroller with compensated shadow padding to align cards with the register and an inward focus outline to avoid page-frame clipping; arbitrary currency balances and expanded header errors remain reachable while reserving space for register rows and pagination. Compact summaries stay in document flow.
- Summaries and registers resolve their Account or Account group only through `useBoundScope`, start fresh for another account or prefix, and show `MissingScopeNotice` for a missing URL input. The summary owns its Feature toggle toast; each register owns its filter-warning and detail toasts and its control ids. With `read_only` the summary omits the Feature toggle and the register passes `readOnly` to ledger's detail panel, which then offers no footer action while rows still open, walk and page.
- Routes reuse the summary and register skeletons without starting widget reads. Summary and register reads are independent: the group register requests and shows its records without waiting for the group summary. The leaf summary reads the shared account header by ID and retries only failed reads. A mounting register repeats failed record and lookup reads, keeping completed and in-flight reads. The leaf summary's heading is the account's label inside its card; the group summary's heading is its path in frame colors and normal case above the subtotals. A register's heading, and its compact Controls label, is its account's label from the shared ledger lookups or its full group path. The heading can shrink within its frame and keeps the label in the tab order for the full-FQN tooltip.
- Roomy group subtotals share a scrolling region capped at a share of the viewport, with space for card shadows, reserving the remaining height for register rows and pagination.
- A failed register entity-filter lookup warns without navigating. History traversal and unmount cancel pending lookups. Same-route query pushes keep them alive.
- Accounts, balances and groups share a [management list snapshot](../../store/PACKAGE.md) keyed by normalized search, types and hidden visibility. Group summaries request all types with hidden accounts and no search, sharing that request with matching lists. Each load follows all server-filtered pages in canonical FQN order, and only `nonzero` remains a local balance-presentation filter. Repeated types use any-of matching. The modal type picker absorbs its dismissing pointer event so it cannot activate an underlying tree row; its trigger names the current selection and exposes the full summary in a tooltip.
- The account list reads `type`, `nonzero`, `hidden`, and `q` through `widget-url`: an absent parameter means the configuration, and `type=`, `nonzero=false`, `hidden=false`, and `q=` are explicit clears. Types read as a set in picker order, unknowns drop out, and no valid type means all types; scalars keep their first value and only literal `true` enables a toggle. Controls write from the effective selection: the page's primary list writes the address with a history entry, and any other list writes its session.
- The list places its toolbar with `WidgetToolbar`. Overlays, notices, and focus targets belong to the widget instance, and its toolbar control ids are per instance.
- The account list widget retains an opened account independently of the filtered chart snapshot, so a mutation or toolbar change that removes it from current membership cannot invalidate the editor or its focus lifecycle.
- Account Search starts a draft on input and retains its raw text, including trailing whitespace; its `q` parameter normalizes on each change without a write for normalized no-ops, and blur or browser history navigation releases the draft.
- The account search field marks its native input for app-shell list-search shortcut resolution, registers List search help for exactly its mounted lifetime, and opts out of browser value-history suggestions so Mina's server-filtered search remains the only search experience.
- A failed chart load replaces any mismatched cached chart with its error and Retry affordance until the requested snapshot loads successfully.
- Account trees derive ancestor rows only from returned leaves and use group reads solely for canonical hidden metadata; they do not repeat server-owned search or type membership in the browser.
- The `nonzero` chart filter follows the [Accounts toolbar rules](../../../../docs/webui-design.md#accounts).
- Register snapshots are keyed by their account or group request, and registers showing the same key share one read, which finishes even if its register unmounts. While its exact page loads, each register keeps the page it last displayed for the same target if that page is still cached. Request-backed header and register writes must reject results from an invalidated generation.
- Account and group registers load records directly; transaction listing is non-mutating, while register queries exclude expected transactions from accounting views.
- Register paging uses `widget-url` with the resolved account or group. Next and Previous write `page` and preserve `pageSize`, including its absence. Changing size writes `pageSize` and resets `page` to 1. Ledger keeps the scoped `transaction` detail parameter in the URL. Pointer interaction with register pagination closes detail before changing page state.
- Account/group register pagination joins the shared compact Controls surface; in the compact shell, register rows grow with the document without a vertical table scroller, keyboard row walks keep their target above the fixed app toolbar, and loading skeletons stay horizontally clipped, while roomy layouts retain the bounded sticky-header register.
- Account mutations use `refreshAccountsAfterMutation`: refresh management lists, featured balances, Overview and ledger lookups before success feedback. Bulk mutations also discard account/group registers and cached transactions; type or currency changes additionally discard template compatibility.
- A leaf summary shows the [bank feed](../../../../docs/webui-design.md#account-and-group-pages) of an account from the shared [provider status](../provider-status/PACKAGE.md), and nothing while a mapping waits for confirmation.
- The account panel also serves callers outside the list: they pass what they know of a new account and receive the created one.
- Register-detail lifecycle mutations seed the returned transaction before invalidating register caches so the open panel remains complete during refresh; expected-transaction confirmation forwards the dialog's actual date and reloads the resulting transaction, and successful fallback detail fetches seed the transaction cache.
- Register rows render and publish for Entry the record-search response's server-derived transaction display title and account-ID context; omitted enrichment renders as unavailable, and full transaction loading begins only when detail opens.
- Register category chips re-read the category by stable ID before constructing a Transactions DSL filter, so external renames cannot submit stale FQNs.
- Use API `deletable` and `has_credit_limit_history` signals as supplied; this package does not infer either rule. System accounts expose no mutation controls.
- The account panel, move dialog and list deletion return focus through [overlay-focus](../overlay-focus/PACKAGE.md). The tree keys an account row by account id and a group row by its path, so a renamed account keeps its row. Register detail delegates panel rendering, loading, URL state, and focus restoration to ledger; accounts owns register-specific mutation calls, refresh sequencing, notices, and close or reload outcomes. URL-first detail focuses the panel; walking between records keeps row focus, and moving within one transaction updates the restore row without closing detail.
- The management-panel close hint scopes Escape after pickers and dialogs close and opens only on hover; the pending-save explanation retains focus disclosure.

## Boundaries

- Owns account-management and register resource coordination, including their refresh fan-out.
- Pages own route registration and scope; `store` owns snapshot storage and invalidation primitives.
- `api` owns generated operations and backend validation; this package does not own accounting rules or transaction-entry workflows. Account presentation follows the [Accounts specification](../../../../docs/webui-design.md#accounts).
