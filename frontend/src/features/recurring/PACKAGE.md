# frontend/src/features/recurring

## Purpose

- Owns the `/recurring` definition-management UI, editor, and definition snapshot.

## Implicit Contracts

- Definition rows opt into the shared guarded [table-entry focus contract](../app-shell/PACKAGE.md) and follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); editor activation retains the row opener.

- Definition lists scope row help to the widget. The open editor registers draft-discard help as a panel.
- The editor's hover-only close hint advertises draft-discard Escape only while idle.

- The editor registers its draft, saved baseline and saving state with the [editor guard](../overlay-focus/PACKAGE.md), so the shell's one discard prompt protects it, while explicit close and Escape discard immediately. Its one document listener acts on [Escape pressed inside it or with nothing focused](../../../../docs/webui-design.md#layout--structure). Successful writes move the saved baseline; a failed pause/resume remains an unsaved change. A save closes through its latest props, so the shell sees a navigation held during it.
- The definitions list flexes beneath route and action banners within its `fill` wrapper; every state follows the [fill scroller](../../components/PACKAGE.md), and empty content centers only when it fits.
- Existing-definition editors link to the shared Transactions browser with direct definition-ID scope; navigation closes the editor after confirming discard when its draft is dirty.

- Each `recurring_list` widget owns search and, when editable, New definition under the [widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets). The first scoped `q` overrides configuration, including an explicit empty value. Search pushes preserve the fragment and Clear search restores focus to search or compact Controls.
- Only the editable list resolves [definition backlinks](../../../../docs/webui-design.md#recurring-transactions-and-definitions), reading the definition by ID apart from its own list read, once per mount and target, after the palette closes. The row, when the list shows it by then, becomes the editor's opener. A launch the editor guard refuses clears the fragment with a history replace, as does a missing target. Transient lookup failures retain the fragment and offer an in-place Retry.
- New definition and row edits ask the editor guard through their launch and clear a fragment only once it opened.
- Confirm next, Pause or Resume, Defer and Cancel definition from outside the editor, list rows and Transactions projections alike, go through `recurring-definition-actions`, which refuses the [definition the editor holds](../../../../docs/webui-design.md#layout--structure) at dispatch by answering like a failed request. The editor's own save does not. The editable list, the only view with these actions that shares a page with an existing definition's editor, clears the refusal as the editor closes.
- Load every definition page using backend next-due-date ordering and the widget's normalized search query. Restart inconsistent page sets and distinguish filtered zero matches from the first-use empty state.
- Every definition mutation refreshes management lists and mounted transaction requests and invalidates register views. A write to an existing definition, the editor's save included, is sent through the store's [definition write](../../store/PACKAGE.md). The shared confirm-next operation publishes the definitions it is confirming until each request is answered, and its refresh path also updates account headers, the [provider status](../provider-status/PACKAGE.md), [match links](../match-links/PACKAGE.md), featured balances, and Overview because it posts a transaction.
- The five definition row actions use one direct compact outline-button cluster; Confirm and Defer stay unavailable while a definition is paused, and Defer accepts an interval cadence offset or a date-rule period count. After a failed read, retained rows and their confirmations stay inert until a read succeeds.
- The shared defer dialog owns schedule-class-specific offset input, keeps its form and focus stable while a projected-row definition loads, renders the canonical definition path, and is reused by `/recurring` and the next-projection action in ledger views.
- The editor stacks Schedule and Anchor date on phones and lets paired record inputs shrink within their columns.
- The editor writes a complete balanced record set with the loaded definition ETag, sends a null anchor unless the user changed that field, blocks changed past anchors against the server accounting date when available, and maps server anchor errors to that field. A stale replacement retains the draft, adopts the winner's ETag and untouched anchor, and requires an explicit retry. Categories appear only for `flow` records; a template-seeded category on a non-flow record remains visible with its full path available as a tooltip only as a clearable invalid default. If a follow-up pause/resume request fails after the write, keep the editor open, retain the successful replacement as the retry baseline, and report the partial result.
- New-definition drafts may be seeded from complete transaction records or partial template defaults; missing template values remain blank and ordinary inline completeness and balance validation blocks save.
- Per-entity detail reads resolve seeded selected references into caller-retained options even before broader lookups load; ranked-search contexts exclude hidden current values as fresh choices, and returned Account detail immediately reconciles row type and currency without moving eligibility or ordering into the editor.
- A retained category outside its picker uses the same resolved FQN for its label and tooltip, or `Missing category`.
- Definition records normalize fiat codes and the `C::` prefix to uppercase while preserving the case-sensitive crypto token suffix.
- Definition actions and confirmations return focus through [overlay-focus](../overlay-focus/PACKAGE.md). The editor is an outside-close safe overlay for its source detail panel that lets an open confirmation dialog or compact toolbar sheet handle Escape first and clears the compact app toolbar.
- Definition rows use the definition ID as their `data-focus-row` key. Only the editable list sets `id="definition-<id>"` for backlinks.
- The table and its skeleton share one set of row and cell classes, whose container query on the table's own width turns each row into [two tiers](../../../../docs/webui-design.md#recurring-transactions-and-definitions) of the same cells.
- The definitions table relinquishes its sticky internal viewport in the compact shell and grows with the document; its widget toolbar moves through the shared Controls surface.

## Boundaries

- Owns definition table/editor behavior, source-record draft mapping, action state, and refresh coordination.
- Does not own expected-transaction review or actions, which belong to Transactions; REST endpoint generation, schedule semantics, accounting validation, and lookup persistence belong elsewhere.
