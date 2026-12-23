# frontend/src/features/recurring

## Purpose

- Owns the `/recurring` definition-management UI, editor, and definition snapshot.

## Implicit Contracts

- Definition rows follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); only a primary list's rows opt into the guarded [table-entry focus contract](../app-shell/PACKAGE.md). Editor activation retains the row opener.

- Definition lists scope row help to the widget. The open editor registers draft-discard help as a panel.
- The editor's hover-only close hint advertises draft-discard Escape only while idle and yields to modal and compact-toolbar surfaces.

- The editor owns its draft signature baseline and exposes navigation dirtiness, saving state, and discard confirmation through a shell-held ref; Keep editing restores panel focus, while Escape and explicit close discard immediately. Navigation requested during saving waits without a discard dialog, continues after successful save and refresh, and offers the discard choice after failure; the shell clears the deferred callback and confirmation when the router stops blocking. Successful writes reset the saved baseline; a failed pause/resume remains an unsaved change.
- As its page's primary the definitions list fills the fixed page beneath backlink and action banners, and otherwise keeps its natural height in the [shared list frame](../reference/PACKAGE.md); loaded rows use `referenceTableFrameClassName` and `recurring-definitions-table-scroll`, while skeleton/error/empty surfaces remain bounded and oversized state content stays reachable; empty content centers only when it fits.
- Existing-definition editors link to the shared Transactions browser with direct definition-ID scope; navigation closes the editor after confirming discard when its draft is dirty.

- The sole `recurring_list` widget owns search and New definition under the [widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets). The first scoped `q` overrides configuration, including an explicit empty value. Search pushes preserve the fragment and Clear search restores focus to search or compact Controls.
- The widget resolves [definition backlinks](../../../../docs/webui-design.md#recurring-transactions-and-definitions) from the current query’s list or by ID when filtered, waiting for the palette or any shell editor to close. The fragment bypasses user launch refusal. For missing targets, replace the current history entry to clear the fragment. Transient lookup failures retain the fragment and offer an in-place Retry. The widget also retries resolution when the list snapshot changes.
- Load every definition page using backend next-due-date ordering and the widget's normalized search query; retry page sets affected by concurrent reordering, retain a nonempty prior snapshot while another query loads, replace a cross-query empty snapshot with loading, never let stale or unmounted loads replace the current snapshot, and distinguish filtered zero matches from the first-use empty state.
- Every definition mutation refreshes the mounted recurring list's definition snapshot using its latest query when present. Definition writes refresh loaded transaction previews except when deferring a projected occurrence, which changes only the schedule. It invalidates transaction/register views; transaction-list refresh is read-only. The shared posted confirm-next operation coalesces route-overlapping consumers and publishes its pending state through refresh, while its refresh path also updates account headers, featured balances, and Overview because it posts a transaction. It only marks the account chart stale, so the chart reloads when next shown; awaiting confirmation does not refresh chart balances.
- The five definition row actions use one direct compact outline-button cluster; Confirm and Defer stay unavailable while a definition is paused, and Defer accepts an interval cadence offset or a date-rule period count.
- The shared defer dialog owns schedule-class-specific offset input, keeps its form and focus stable while a projected-row definition loads, renders the canonical definition path, and is reused by `/recurring` and the next-projection action in ledger views.
- The editor writes a complete balanced record set with the loaded definition ETag, sends a null anchor unless the user changed that field, blocks changed past anchors against the server accounting date when available, and maps server anchor errors to that field. A stale replacement retains the draft, adopts the winner's ETag and untouched anchor, and requires an explicit retry. Categories appear only for `flow` records; a template-seeded category on a non-flow record remains visible with its full path available as a tooltip only as a clearable invalid default. If a follow-up pause/resume request fails after the write, keep the editor open, retain the successful replacement as the retry baseline, and report the partial result.
- New-definition drafts may be seeded from complete transaction records or partial template defaults; missing template values remain blank and ordinary inline completeness and balance validation blocks save.
- Per-entity detail reads resolve seeded selected references into caller-retained options even before broader lookups load; ranked-search contexts exclude hidden current values as fresh choices, and returned Account detail immediately reconciles row type and currency without moving eligibility or ordering into the editor.
- Definition records normalize fiat codes and the `C::` prefix to uppercase while preserving the case-sensitive crypto token suffix.
- Definition actions resolve and restore their live focus target after closing without overriding newer user focus; reordered action rows are revealed below the sticky table header, the feature restore target remains the fallback, and the editor is an outside-close safe overlay for its source detail panel that lets an open confirmation dialog or compact toolbar sheet handle Escape first and clears the compact app toolbar.
- When a replacement search snapshot removes the focused definition row, focus returns to the visible recurring search field or the compact Controls trigger.
- Definition rows expose `id="definition-<id>"` for definition backlinks, `data-recurring-definition-id="<id>"` for search-refresh focus recovery, and the same ID as their `data-focus-row` key for editor focus return.
- The definitions table relinquishes its sticky internal viewport in the compact shell and grows with the document; only a primary list's toolbar moves through the shared Controls surface.

## Boundaries

- Owns definition table/editor behavior, source-record draft mapping, action state, and refresh coordination.
- Does not own expected-transaction review or actions, which belong to Transactions; REST endpoint generation, schedule semantics, accounting validation, and lookup persistence belong elsewhere.
