# Plan: A browse-only transactions table (mina#c57y, part 5 of 5)

## Goal

Part 5 of M13 in the pages program, after [part 2](2026-12-25-local-controls.md), which owns the switch between the address and session state, [part 3](2026-12-25-read-only-lists.md) and [part 4](2026-12-25-previews-one-read.md), which leaves one keyed transactions read. The `transactions` kind gains a `browse` form: a paged, searchable, filterable table that edits nothing and can sit on any page any number of times, beside the full browser or without it. Like every widget, its list state is in the address when it is the page's primary and session state otherwise. Each source of a transaction opens the page's one detail panel and regains focus when it closes. With this PR every item of mina#c57y is done. Built-in pages look and behave as on main.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: every connection is an explicit reference in the definition. Nothing depends on position, siblings or page id, and `primary_widget` means only the bare URL keys, the page's one editor and entry focus.
  - r:w058.r1 (G1, H1): only the primary owns URL keys; every other widget keeps its control state for the session. A browse form of Transactions sits beside one editable primary, and read-only instances and their detail surfaces offer no write action.
  - r:ewsc.r1 (D1): a primary browse table owns the bare URL keys like any primary.
  - r:xhxq.r1: each table names its own `controls` widget or none. One control driving several widgets is mina#01py; build none of it.
  - r:epmr.r1: a page needs only one widget and the editor rule.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- A full browser off its home page is mina#t3wh. `editorHomes` stays as it is here.
- Start after parts 1 to 4 merge, on a branch from origin/main. First confirm these shapes as merged; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `widget-url` gives the primary the router's parameters and every other widget session parameters held in `store/widgets.ts`, and nothing but the detail key writes `<widget id>.<name>`.
  - `transactions` has one row in `widgetKinds` with `forms` for `preview` and `full`; the row gives each form its envelope fields, bindings and label.
  - Both preview styles read through `use-transaction-preview-resource.ts`, keyed by filter and limit, on the store's mount count and one refresh. Its snapshot holds transactions only, and names come from the shared ledger lookups. One function joins a bound entity's term outside a filter, and one function says whether the lookups know an entity.
  - Mounted transaction widgets publish the rows they display for Entry's Recent rows.
  - One component, `TransactionsBrowserWidget`, renders the full browser for an unbound or Member binding. Its list state comes from `use-transaction-list-url.ts`, which reads the router's parameters itself under the bare names, counts `anchor_date` among them and prefills through `prefillTransactionListUrl`.
  - `TransactionBrowser` takes a `preview` prop that bundles no paging with no actions, hides its actions column with a class while the row actions still render, and the table preview passes it write callbacks that do nothing.
  - The full browser's paging, page-size and sort writers live in `use-transaction-browser-page.ts`. Page size and sort remove `anchor_date`; paging removes it only while the list is browsing history, and the shared operations keep that difference. Search writes through `pushTransactionList`, filter and chip writes do not, and a sort rewrites the entry behind the browser's own detail only.
  - `pushTransactionList` removes one overlay key from the background entry, not every one. Opening a detail replaces the history entry only when the opening widget already had one open, in both detail hooks.
  - A full browser bound to a Member keeps Member chips inert, hides the Member filter dimension and rejects Member terms.
  - Overlays return focus through `captureOverlayOpener` and `restoreOverlayOpener` alone.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Reuse and add no second version of: the transaction table (`TransactionBrowser`), its toolbar, the detail panel and `useTransactionDetail`, the keyed transactions read and its refresh, the list-state module, the filter and page parsers in `transaction-page-position.ts`, `useBoundScope`, `MissingScopeNotice`, the scope-term function, the known-entity function and the entity lookup behind a chip.
- The target is one transactions read for every form. This PR shapes the keyed read for it and moves previews and browse tables onto it. The full browser keeps reading its pages through `use-transaction-browser-page.ts` and `store/transactions.ts` until mina#7tmw moves it; build none of that here. `store/transactions.ts` does not change. `use-transaction-browser-page.ts` changes only to call the shared list operations under [list state](#list-state) and for the Edit-mode rule under [the browse table](#the-browse-table).
- Files this PR changes:
  - `internal/services/pages/{widgets.go,placement.go,decode.go,PACKAGE.md}`.
  - `api/openapi.yaml`, `api/client-surfaces.yaml` only for the form's syntax in the `pages put` text, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/browse_transactions_test.go`, and any existing assertion that quotes the allowed forms.
  - `frontend/src/features/ledger/`: one new browse widget file, `transactions-widget.tsx`, `report-preview.tsx`, `transaction-browser.tsx`, `transaction-browser-toolbar.tsx`, `use-transaction-preview-resource.ts`, `use-transaction-list-url.ts` and `transaction-page-position.ts` with their callers, `transaction-search-input.tsx`, `use-transaction-detail.ts`, the one entity lookup behind a chip with its callers, `index.ts`, and `use-transaction-browser-page.ts` as limited above.
  - `frontend/src/features/accounts/use-account-register-transaction-detail.ts`, only for the one-detail-entry rule.
  - `frontend/src/store/{widgets,index}.ts`.
  - New `frontend/tests/e2e/browse-transactions.spec.ts`.
  - The docs listed below.
- Do not change `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/overlay-focus/*`, `frontend/src/features/widget-url/*`, `frontend/src/features/page-definitions/*`, any list widget or any other account file. If a rule here cannot land without one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `internal/services/pages/PACKAGE.md`: the rule's table gains the browse form.
  - `docs/frontend-architecture.md`, Pages and Widgets: the two bullets on the `transactions` forms, the prefill bullet, which now covers both paged forms and names each form's keys, and the switches bullet's kinds.
  - `docs/webui-design.md`: under Stored list and detail pages the browse table, the bullets that say which transaction tables offer Edit mode, go to day and row actions, and the entity-chip bullet, restated by whether the table has a filter bar.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `ledger` and `store`.
  - `PROJECT_STATE.md`: one clause in each of the two page bullets, for read-only lists and browse tables on any page.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md` and total about 160 lines: Go app tests for the new contract rules and one browser journey. No per-case UI tests, and nothing for injected, delayed or unrealistic failures.
- Size is about 1,150 non-generated lines added or rewritten. If the work heads past about 1,400, stop and tell the PR owner.
- Task 2 adds no browse table. If it alone passes about 600 lines, stop and tell the PR owner, who may ship Tasks 1 and 2 as their own pull request first.

## Rules this PR lands

### The browse form in the contract

| Form | Editor | Pages | Its own controls | List state | Detail |
| --- | --- | --- | --- | --- | --- |
| `preview` | no | any, any number | none | none | `compact`: a link into Transactions; `table`: the read-only panel |
| `browse` | no | any, any number | search, classes, filter rows, sort, paging, amount display | the address when primary, else the session | the read-only panel |
| `full` | yes | its home page, as the primary | the same, plus go to day, Edit mode and add | the address | the full panel |

- `forms` in the `transactions` row gains `browse`: it takes the heading fields, `fill` and `controls`, is not an editor, offers no create command, binds what a preview binds, and is named `a transactions browse table` in messages. No rule about it is written outside that row.
- `{"form":"browse"}` takes the full form's `filter`, `transaction_class`, `search`, `sort` and `sort_dir`, each validated by the full form's code, and none of `limit` and `style`.
- Its configured filter may name any term, the bound entity's own kind included, since the binding is joined outside it.
- A browse table lists what the full browser lists for the same parameters. With no filter of its own that is every lifecycle, expected transactions included; a preview's default leaves them out.
- Messages that name the allowed forms name three: `form` must be `preview`, `browse` or `full`, and a full browser on a page that is not its home must be `preview` or `browse`.

### List state

- `use-transaction-list-url.ts` takes its parameters from part 2's switch and no longer reads the router itself. One module then serves both paged forms, under the bare parameter names and the existing parsers.
- That module owns every list operation: search, classes, filter rows, Clear, a chip's add, page, page size, sort and direction. The full browser's writers for the last four move there from its page hook, which keeps what only the editor has: cancelling a pending change, clearing the selection and go to day.
- Each form owns its list of parameters. The browse form's is the full form's without `anchor_date`.
  - That one declaration decides what a form reads, what counts as list state, what holds back prefill, what a write may set or remove, and what the search input's draft looks at.
  - So a browse table never reads, counts or removes `anchor_date`, and no other widget's parameter touches its search draft.
- The prefill rule is the full browser's, all or nothing, applied to whichever parameters the switch gives: configured values are written only when none of the form's parameters is present, and otherwise the parameters alone drive the table.
  - A primary table's parameters are the address, written by history replace. Reload, Back and Forward keep its state, an explicit clear included.
  - Any other table's parameters are its session's, which start empty. It starts as its configured filter, classes, search and sort on page one, and a reload returns it to its configuration.
  - Clear leaves `page` behind in both, which is what keeps a cleared table from being prefilled again.
- No code asks whether a browse table is primary. The full browser is always primary, so it behaves as on main.
- A primary browse table prefills from its page's loaded definition, as every page but Transactions and Member applies one today. mina#5m5t makes the wait for a fresh definition one rule for every primary that prefills.

### History

- The address holds at most one detail. Opening a detail while another is open, from any widget, replaces that history entry. Both detail hooks decide it by whether any detail key is present, not by the opener's own.
- A primary transactions table's list write with a detail open, its own or another widget's, replaces the entry behind the panel with the new list and keeps the panel on top. One function in the list-state module does this for every one of its operations, and it removes every overlay key from the entry behind. Back then closes the panel onto the new list.
- Other primaries' writes under a detail, a register's paging and a management list's controls, are not changed here. mina#t3wh moves the rule into the address writer every primary uses.
- A session write never touches history, and an open detail stays as it is.
- This closes the two-detail-keys item of mina#ty9q.

### The browse table

- One component in `features/ledger` renders it: the frame, the toolbar through `WidgetToolbar` in the controls widget it names and no row when it names none, the shared table, and the read-only detail panel.
- A primary browse table that names no controls widget still follows the address, so a link can filter it with nothing on screen that shows or clears the filter. mina#t3wh settles that for both forms together; nothing is built for it here.
- It reads through the one keyed transactions read, now keyed by the whole server request and nothing else: filter, classes, search, sort, direction, offset and page size. No widget id, form or page is in the key. The snapshot keeps the total its paging needs. A preview is that request with its limit and the defaults. There is no second fetch path and no second refresh: a mounted browse table reloads after a mutation as a mounted preview does.
- One function builds the request's filter for every form, in this order.
  - The form's default stands in for a filter the table does not have: every lifecycle for a browse table, expected left out for a preview.
  - The bound entity's term is joined outside it, through part 4's function: `<term> and (<filter>)`. A binding narrows the rows and never changes which lifecycles show.
  - The table's filter is what its controls hold. It is never rewritten, and no term is taken out of it.
  - The entity's term is never a filter row. A filter row of the entity's own kind stays available and narrows further.
- A filter is joined only when it parses on its own as one expression, Advanced ones included. One that does not parse shows the filter error and sends no request, as the Member browser does today, so no text in the address can widen a binding.
- Names come from the shared ledger lookups, as in a preview. The read fetches transactions only.
- It reads its request when it mounts and whenever the request changes, joining a read already in flight. Rows already held for that request show while it loads, so a table a person returns to is never left on an earlier answer.
- While another page, search or sort loads, the table keeps the rows it shows. When the entity it is bound to changes it shows its loading state, never another entity's rows.
- A failed read shows in place with Retry, by the lists' rule from part 1: rows of the same request stay beside the error, and rows of another request give way to it. Ledger lookups come from the shared lookups resource with their own Retry, as in a table preview today. The full browser gains its Retry for that read in mina#7tmw (r:rkqe.r1), not in this PR.
- A bound table names its entity in its caption, part 4's line that stays when the heading is hidden, shows the missing-input notice for a URL input it lacks, and follows part 4's rule for an entity the lookups do not know. It never lists unscoped rows and never prints an id.
- It has no go to day. The day jump and its projected future rows stay with the full browser.
- It publishes the rows it displays for Entry's Recent rows, as every transactions widget does.
- `TransactionBrowser` splits what `preview` bundles into two facts: whether it pages and whether it writes.
  - A table that does not write renders no selection, no row action, no actions column, no Edit control, no create action in its empty state and no write dialog. None is hidden by a class.
  - It takes no write callback, so the table preview stops passing ones that do nothing.
  - A preview is read-only without paging and a browse table read-only with it. Links inside the read-only detail panel stay links.
- The toolbar draws go to day, Edit mode and add only when given them.
- Ids inside the table and its toolbar derive from the widget id, so two tables on a page share none.
- A row opens the page's one detail panel under `<widget id>.transaction`, or the bare key when the table is primary, with `readOnly`: no footer action. Closing it returns focus by the one opener rule. The table takes page-entry row focus only when primary, by the existing rule.
- One function decides what an entity chip does, for the full browser, both preview styles and the browse table, by what the table has and not by its form.
  - A table with a filter bar, which is one that names a controls widget and pages, adds the entity to its own filter. The chip is inert while that filter cannot take it: an Advanced filter, until Clear, and a term of the kind the table's own filter refuses.
  - The second case is the Member-bound full browser's Member chips, as on main. It goes with the Member rewrite in mina#t3wh, not here.
  - A table without a filter bar opens Transactions on page one with its own filter, its bound entity's term and that entity, and its classes and search. A preview's default exclusion of expected transactions is not carried.
  - The lookup behind a chip is one function too.
- The full browser's Edit mode and selection follow the browser's own operations, not the address.
  - Its own list write keeps Edit mode and clears the selection, as today.
  - Back or Forward to a different list of its own ends Edit mode, as today.
  - Closing its own detail and the cleanup after a historical go to day keep it, as today.
  - A change that leaves its own parameters and detail as they were changes nothing: another widget's detail opening, switching or closing, by its control or by Back. On main, closing another widget's detail ends Edit mode (`use-transaction-browser-page.ts`).

### Contract text

- `TransactionsWidgetConfig` gains a third branch told apart by its one-value `form`, with the full form's field descriptions.
- The rule's table in `internal/services/pages/PACKAGE.md` gains the browse form, and the `PageDefinition` description's editor rule is unchanged. Per-kind descriptions and the `pages put` text restate no rule; the `pages put` text shows the `{"form":"browse"}` syntax.
- Where `PageWidgetFill` and `PageWidgetControls` list what takes them, the browse table joins; `PageWidgetShowAdd` stays with editors.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the rules above, and every built-in default still round-trips.
- [ ] A primary browse table keeps its search, filters, sort and page in the address across reload, Back and Forward. Any other browse table changes only itself, leaves the address unchanged and returns to its configuration on reload.
- [ ] A bound browse table lists exactly its entity's transactions that match its filter, whatever the filter names.
- [ ] A browse table and a read-only register on one page each open the single detail panel, without write actions, and each regains focus on close.
- [ ] The full browser behaves as on main with a browse table beside it, and existing browser specs pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): add a browse-only transactions table`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed with the rule that changed it, and the Task 4 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 4 screenshots, served by `just ui-evidence <free port>` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths and repoint the links to it in the plans still under `docs/plans/`.

## Tasks

### Task 1: The contract takes the browse form

Land [the browse form in the contract](#the-browse-form-in-the-contract) and its [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`. `transactions-widget.tsx` names the new form and renders nothing for it, so the type check passes; the pull request merges as a whole and Task 3 supplies the table.

Add `internal/apptest/runtime/browse_transactions_test.go`, reusing the page helpers in `pages_test.go` and `requireRejections` in `report_pages_test.go`, with only:

- Round trips, each read back identical with no notices:
  - `transactions` with its default browser and controls widget, then a read-only `tag_list` searching `Trip` and a browse table with a filter, classes, search and sort that names its own `controls` widget.
  - A custom page that declares a URL Account scope, whose `primary_widget` is a filling browse table bound to the shell, beside a second browse table fixed to a tag whose filter names another tag.
  - `tag` with its default report and preview and a browse table bound to the shell.
- Rejections, each naming its field:
  - `limit` on a browse table.
  - `show_add` on a browse table.
  - A sort the full form rejects.
  - A browse table bound to the shell on a page that declares no scope.

If an existing assertion quotes the allowed forms, edit only its fragment and name it in the PR.

- [ ] Tests added here stay near 75 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit a browse-only transactions table on every page`.

### Task 2: One table and one list-state path for every form

Land [list state](#list-state), [history](#history), the split of `TransactionBrowser`'s `preview` into whether it pages and whether it writes, the toolbar's optional controls, the one chip function and the Edit-mode rule, all under [the browse table](#the-browse-table). No browse table renders yet.

- [ ] The full browser, the Member browser and both preview styles behave as on main apart from the history and Edit-mode rules, and existing browser specs pass unchanged.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): give every transactions form one table and one list-state path`.

### Task 3: The browse table renders, in the address when primary and in the session otherwise

Land the rest of [the browse table](#the-browse-table): its component, the keyed read by the whole request and the request's filter. Update the docs and package docs named in [Constraints](#constraints), including `PROJECT_STATE.md`.

Add `frontend/tests/e2e/browse-transactions.spec.ts` with one journey:

- Set up through the API: one account with a few spends, two of them sharing a word in their description. Save a custom page whose `primary_widget` is a browse table naming its own `controls` widget, with a second browse table fixed to that account under its own `controls` widget.
- Searching the shared word in the primary's controls narrows it to those two rows and puts `q` in the address. The second table keeps its rows.
- Searching in the second table's controls narrows only that table, and the address does not change.
- Opening a row of the second table with the keyboard shows the detail panel for that transaction with no edit, duplicate or delete action. Closing it returns focus to that row.
- After a reload the primary still shows its search and the second table lists every spend again.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] The full browser and the previews behave as before; existing browser specs pass unchanged.
- [ ] Tests stay within about 160 lines in total for this pull request.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): render the browse-only transactions table`.

### Task 4: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions, and any tag the scenarios need, through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- A primary browse table whose configuration sets a filter: a bare address gains the configured values by history replace, Back leaves the page, clearing the filter keeps the list explicit, and a reload keeps it cleared.
- An address with only `anchor_date` still prefills a primary browse table, and the table ignores the key.
- Saving a transaction in the entry modal updates a browse table on the page behind it without a reload, and the modal's Recent rows include the table's rows.
- On Transactions in Edit mode with rows selected, opening and closing a browse row's detail keeps Edit mode and the selection.
- With a browse row's detail open, opening a register row switches the one panel to it, and closing returns focus to the register row. Done again and left by Back instead, the panel closes and no earlier detail returns.
- In a primary browse table with a detail open, a search, a sort and a filter change each keep the panel open, and Back then closes it onto the changed list.
- Chips: in a browse table with a controls widget a chip adds its entity to that table's filter and leaves the full browser beside it unchanged, and is inert while that table's filter is an Advanced one. In a table without a controls widget it opens Transactions with the table's filter, its bound entity and that entity, an Advanced filter included.
- A browse table with no filter shows an expected transaction that Transactions shows, and binding it to an account keeps that account's expected ones.
- An address filter with an unbalanced bracket shows the filter error in a bound primary table and lists no rows.
- Two browse tables on one page: each one's search, page size and Controls sheet group work on their own, on desktop and at 390x844.
- On a Tag page a browse table bound to the shell lists only that tag's transactions. Adding a filter row for a second tag lists the transactions that carry both. Opening another tag's page shows that tag's rows from the table's configuration, never the first tag's.
- A browse table fixed to a deleted tag shows the not-found notice and no id.

Screenshots, each at 1440x900:

- The built-in Transactions page, compared by eye with main.
- Transactions with its browser, a read-only Tags list of non-hidden trip tags and a browse table after them.
- A custom page with two browse tables with different filters, each under its own controls widget, and a read-only account register. Capture it again with the detail panel open from a browse row, and at 390x844 with the Controls sheet open.
- A Tag page with a browse table bound to the shell.

- [ ] Screenshots are captured and show no overlap, no missing heading, no page-level error block and no write action on a read-only source.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
