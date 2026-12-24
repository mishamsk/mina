# Plan: A browse-only transactions table and read-only Templates and Recurring lists (mina#c57y, part 2 of 2)

## Goal

Part 2 of M13 in the pages program, after [part 1](2026-12-24-read-only-lists-and-local-controls.md), which owns the read-only list rules and local controls this plan extends. The `transactions` kind gains a `browse` form: a paged, searchable, filterable table that edits nothing and can sit on any page any number of times, beside full Transactions or without it. Templates and Recurring gain the read-only list form. Each source of a transaction opens the page's one detail panel and regains focus when it closes. With this PR every item of mina#c57y is done. Built-in pages look and behave as today.

## Constraints

- Decisions already made; do not reopen them.
  - Part 1's decisions stand: explicit references only, one editor per page and it is the primary, only the primary owns URL keys, the detail key stays in the address, no new primary rule, each table names its own `controls` widget or none, and Status and Settings are out of scope.
  - A full browser stays on Transactions and Member as their required primary. `browse` is never an editor.
  - A `browse` table keeps its controls for the session even when it is `primary_widget`; primary gives it only the bare `transaction` detail key and entry focus. Add no mechanism to give it URL list state.
  - One control driving several tables is mina#01py, and an editable browser or list off its home page is mina#t3wh; build neither.
- Start after part 1's pull request merges, on a branch from origin/main. First confirm these shapes as merged; if one is missing or materially different, stop and report to the PR owner before writing code.
  - The pages contract decides editors by capability: `editorKind` is false for a list whose configuration sets `read_only`, each list home page requires its editable list, and an editable list elsewhere is reported at `widgets[i].config.read_only`.
  - `widget-url` gives a widget that is not primary session control parameters held in `store/widgets.ts`, the six list widgets and the register use it, and nothing but the detail key writes `<widget id>.<name>`.
  - A widget's heading comes through `WidgetFrame` from its `title` or its kind's default. If part 1 landed another heading design, use it as it stands and add no heading code per kind here.
  - `transactions` has exactly the `preview` and `full` forms, and one `widgetKinds` entry gives both their bindings. `TransactionBrowser` takes a `preview` prop that bundles no paging with no actions. `use-transaction-preview-resource.ts` keys snapshots by filter and limit and tracks mounted keys. `store/transactions.ts` tracks one loading page and one current page, which is why `browse` does not use it.
  - Read-only Accounts landed in part 1. If part 1's pull request says it moved here, this plan is over its size: tell the PR owner before starting. The proposed split is the read-only lists as their own pull request, part 1's Task 4 as written there and then [Task 1](#task-1-templates-and-recurring-lists-render-read-only) here, followed by the browse tasks.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Simplify, keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Reuse and add no second version of: the transaction table (`TransactionBrowser`), its toolbar, the detail panel and `useTransactionDetail`, the preview read with its missing-account fetch and refresh fan-out, the filter and page parsers in `transaction-page-position.ts`, `useBoundScope` and `MissingScopeNotice`.
- Do not route `browse` through `use-transaction-browser-page.ts`, `use-transaction-list-url.ts` or `store/transactions.ts`. Change none of them, except the one Edit-mode rule under [the browse table](#the-browse-table).
- Files this PR changes:
  - `internal/services/pages/{widgets.go,placement.go,decode.go,PACKAGE.md}`.
  - `api/openapi.yaml`, `api/client-surfaces.yaml` where it restates these rules, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - `internal/apptest/runtime/read_only_lists_test.go`, new `internal/apptest/runtime/browse_transactions_test.go`, and any existing assertion named under [Task 1](#task-1-templates-and-recurring-lists-render-read-only).
  - `frontend/src/features/ledger/`: one new browse widget file, `transactions-widget.tsx`, `transaction-browser.tsx`, `transaction-browser-toolbar.tsx`, `use-transaction-preview-resource.ts`, one shared entity-filter lookup with its three existing callers, `index.ts`, and `use-transaction-browser-page.ts` only for the Edit-mode rule.
  - `frontend/src/store/{widgets,index}.ts` and `frontend/src/models/page-definition.ts`.
  - `frontend/src/features/templates/{template-list-widget.tsx,templates-page-content.tsx}` and `frontend/src/features/recurring/{recurring-list-widget.tsx,recurring-page-content.tsx,use-recurring-definitions-resource.ts}`.
  - New `frontend/tests/e2e/browse-transactions.spec.ts`.
  - The docs listed below.
- Do not change `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/overlay-focus/*`, `frontend/src/features/widget-url/*`, `frontend/src/features/page-definitions/*` or any account, Category, Tag or Member widget; the files of part 1's Task 4 are exempt when Accounts moved here. If a rule here cannot land without one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the two bullets on the `transactions` forms, which gain `browse` and state the primary asymmetry once, and the switches bullet's list of kinds.
  - `docs/webui-design.md`: under Stored list and detail pages the browse table and what read-only Templates and Recurring lists show and omit, the bullets that say which transaction tables offer Edit mode, go to day and row actions, and the entity-chip bullet's embeddings.
  - `internal/services/pages/PACKAGE.md`, and only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `ledger`, `templates`, `recurring`, `store` and `models`.
  - `PROJECT_STATE.md`: one clause in each of the two page bullets, for read-only lists and browse tables on any page.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md` and total about 160 lines: Go app tests for the new contract rules and one browser journey. No per-case UI tests, and nothing for injected, delayed or unrealistic failures. The journey runs on a custom page, because browser specs share one server.
- Size is about 950 non-generated lines added or rewritten: about 180 for Task 1 and 770 for Tasks 2 and 3. If the work heads past about 1,000, stop and propose to the PR owner that Task 1 ships as its own pull request.

## Rules this PR lands

### Read-only Templates and Recurring

- `template_list` and `recurring_list` take `read_only` under part 1's contract rules with no new case: editor by capability, the home page requires its editable list, `show_add` and the `create` target are rejected, `controls` and `fill` are taken, and the same messages apply.
- A read-only Templates list shows the list's rows and search. It offers no Use, Create recurring, edit, move or delete and no add button, and its rows are inert: a template has no page to open.
- A read-only Recurring list shows the list's rows and search. It offers no row actions and no add button, its rows are inert, and it registers no shortcut for opening a definition.
- Fragment links stay with the editor: a read-only Recurring list ignores `#definition-<id>` and its rows carry no `definition-<id>` DOM id, so the id stays unique on a page that also holds the editor.
- Each Recurring list has its own search input id and its own load generation. Every Recurring mutation, the editor's row actions included, refreshes every mounted Recurring list with that list's own search, and Retry repeats only its own read.
- When a refresh removes the focused row, focus moves to that list's own search, not the first one on the page.
- Templates lists already read per widget.

### The browse form in the contract

| Form | Editor | Pages | Its own controls | List state | Detail |
| --- | --- | --- | --- | --- | --- |
| `preview` | no | any, any number | none | none | compact: a link into Transactions; `table`: the read-only panel |
| `browse` | no | any, any number | search, classes, filter rows, sort, paging, amount display | session | the read-only panel |
| `full` | yes | Transactions and Member, as the primary | the same, plus go to day, Edit mode and add | the address | the full panel |

- `{"form":"browse"}` takes the full form's `filter`, `transaction_class`, `search`, `sort` and `sort_dir`, each validated by the full form's code, and none of `limit` and `style`.
- It takes exactly the previews' bindings, through the same `widgetKinds` entry and resolver with no code of its own: wherever a preview may bind `shell`, a fixed entity or a URL input, Account scopes included, so may a browse table. None of the full browser's binding rules apply, and its configured filter may name any term, since the bound entity only narrows it.
- It is in the read-only set on every page, beside previews. A Category or Tag page still requires its `preview`; a `browse` there is an added widget.
- It takes `controls`, `fill`, `show_header` and `title`, and rejects `show_add` as `a transactions browse table` through `describeKind`.
- Messages that name the allowed forms name three: `form` must be `preview`, `browse` or `full`, and a full browser on a page that does not require one must be `preview` or `browse`.

### The browse table

- One component in `features/ledger` renders it: the frame, the toolbar through `WidgetToolbar` in the controls widget it names and no row when it names none, the shared table, and the read-only detail panel.
- Its list state is session state for the widget, through part 1's session parameters, whether or not it is primary. The session starts as the configured filter, classes, search and sort on page one, and after that a cleared control stays cleared until reload. It is parsed and written with the full browser's parameter names and parsers.
- It reads through the preview read, keyed by its whole request: the filter with the bound entity's term, classes, search, sort, direction, offset and page size. The snapshot keeps the total its paging needs. A preview is that request with defaults. There is no second fetch path and no second refresh fan-out: a mounted browse table reloads after a mutation as a mounted preview does.
- While another page, search or sort loads, the table keeps the rows it shows, as the full browser does. A failed read shows in place with Retry, and ledger lookups come from the shared lookups resource with their own Retry, as in the `table` preview.
- A browse snapshot is dropped once no mounted widget shows it, so searching does not pile up pages. Previews keep theirs as today.
- It lists what the full browser lists for the same controls without a date anchor, expected rows included. The compact preview's default of leaving expected rows out does not apply.
- A bound table adds its entity's term to every request and names the entity in its frame, as a compact preview does. That term is never an editable filter row. Missing its URL input it shows the notice naming the key, and a bound table without its entity never lists unscoped rows.
- `TransactionBrowser` gains a paged read-only mode by splitting what `preview` bundles: no selection, no row actions and no Edit mode, with paging. The toolbar draws go to day, Edit mode and add only when given them.
- Ids inside the table and its toolbar derive from the widget id, as the register table's do, so two tables on a page share none. The page-size control's id and the toolbar's id prefix are fixed today.
- A row opens the page's one detail panel under `<widget id>.transaction`, or the bare key when the table is primary, with `readOnly`: no footer action. Closing it returns focus to the row that opened it, by the existing opener rules. It takes page-entry row focus only when primary, by the existing rule.
- Entity chips in its rows and in the detail it opened follow the design's chip rule. With an Advanced filter they are inert until Clear. Otherwise a table that names a controls widget adds the entity to its own filter, and a table that names none opens Transactions with its entity's term, its filter and that entity, as a `table` preview does.
- The stable-ID lookup behind a chip becomes one shared function that the full browser, the Member browser and the `table` preview also use, in place of their three copies.
- Opening, switching or closing another widget's detail leaves the full browser's Edit mode and selection alone. `use-transaction-browser-page.ts` changes only for this: its Edit-mode exit ignores a location change that differs only in other widgets' detail keys. If the manual check already passes, change nothing.
- On Overview and custom pages the entry modal's RECENT rows take a browse table's current page as they take a preview's rows, in widget order under the existing dedup and limit. `loadedPagePreviewTransactions` builds the table's request with the function the widget uses.

### Contract text

- `TransactionsWidgetConfig` gains a third branch told apart by its one-value `form`, with the full form's field descriptions but not its sentence that the Member page rejects member terms.
- `TransactionsPageWidget`, `PageDefinition` and the `pages put` MCP description state the table above: which form edits, where each may sit, and that only the primary's list state is in the address.
- `PageWidgetFill` and `PageWidgetControls` name the browse table among the kinds that take them, and `PageWidgetShowAdd` stays with editors.
- The Templates and Recurring configuration schemas document `read_only` as part 1's do, and the `TemplateListPageWidget` and `RecurringListPageWidget` descriptions stop tying the kind to its home page.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the rules above, and every built-in default still round-trips.
- [ ] A browse table and a read-only register on one page each open the single detail panel, without write actions, and each regains focus on close.
- [ ] A browse table's search, filters, sort and paging change only that table, leave the address unchanged and return to configuration on reload.
- [ ] Full Transactions and Member behave as on main with a browse table beside them, and existing browser specs pass unchanged.
- [ ] Read-only Templates and Recurring lists offer no write action, and the editable lists behave as before.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): add a browse-only transactions table and read-only Templates and Recurring lists`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed with the rule that changed it, and the Task 4 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 4 screenshots, served by `just ui-evidence 18099` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Templates and Recurring lists render read-only

Land [read-only Templates and Recurring](#read-only-templates-and-recurring) in the contract and the two features, with the OpenAPI fields and descriptions regenerated by `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`, `docs/webui-design.md` and the `templates` and `recurring` package docs.

Extend `internal/apptest/runtime/read_only_lists_test.go` with only: read-only `template_list` and `recurring_list` widgets added to its custom-page round trip, and one rejection of an editable `template_list` on a custom page. If an existing assertion expects the old message for a Templates or Recurring list off its home page, edit only its fragment and name it in the PR.

- [ ] The editable Templates and Recurring lists behave as before, including Recurring fragment links; existing browser specs pass unchanged.
- [ ] Tests added here stay near 15 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit and render read-only Templates and Recurring lists`.

### Task 2: The contract takes the browse form

Land [the browse form in the contract](#the-browse-form-in-the-contract) and its [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate. Update `internal/services/pages/PACKAGE.md` and the configuration types in `frontend/src/models/page-definition.ts`. `transactions-widget.tsx` names the new form and renders nothing for it, so the type check passes; the pull request merges as a whole and Task 3 supplies the table.

Add `internal/apptest/runtime/browse_transactions_test.go`, reusing the page helpers in `pages_test.go` and `requireRejections` in `report_pages_test.go`, with only:

- Round trips, each read back identical with no notices:
  - `transactions` with its default browser and controls widget, then a read-only `tag_list` searching `Trip` and a browse table with a filter, classes, search and sort that names its own `controls` widget.
  - A custom page that declares a URL Account scope, whose `primary_widget` is a filling browse table bound to the shell, beside a second browse table fixed to a tag.
  - `tag` with its required report and preview and a browse table bound to the shell.
- Rejections, each naming its field:
  - `limit` on a browse table.
  - `show_add` on a browse table.
  - A sort the full form rejects.
  - A browse table bound to the shell on a page that declares no scope.

- [ ] Tests added here stay near 75 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit a browse-only transactions table on every page`.

### Task 3: The browse table renders with its own controls and the shared detail panel

Land [the browse table](#the-browse-table). Update the docs and package docs named in [Constraints](#constraints), including `PROJECT_STATE.md`.

Add `frontend/tests/e2e/browse-transactions.spec.ts` with one journey:

- Set up through the API: one account with a few spends, two of them sharing a word in their description. Save a custom page with a browse table naming its own `controls` widget and a read-only `account_register` fixed to that account.
- Searching the shared word in the browse table's controls narrows it to those two rows, the register keeps its rows, and the address gains no query.
- Opening a browse row with the keyboard shows the detail panel for that transaction with no edit, duplicate or delete action. Closing it returns focus to that row.
- Opening a register row shows the same panel for its transaction, still read-only. Closing it returns focus to the register row.
- After a reload the browse table lists every spend again.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] Full Transactions, Member and the previews behave as before; existing browser specs pass unchanged.
- [ ] Tests stay within about 160 lines in total for this pull request.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): render the browse-only transactions table`.

### Task 4: Prove the pages and open the pull request

Serve demo data with `just ui-evidence 18099`. Save scratch definitions, and any tag the scenarios need, through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- Saving a transaction in the entry modal updates a browse table on the page behind it without a reload, and on a custom page the modal's RECENT rows include that table's rows.
- A browse table set as `primary_widget` on a custom page keeps its search out of the address, opens detail under the bare `transaction` key and takes row focus on entry.
- On Transactions in Edit mode with rows selected, opening and closing a browse row's detail keeps Edit mode and the selection.
- With a browse row's detail open, opening a register row switches the one panel to it, and closing returns focus to the register row.
- Chips: in a browse table with a controls widget a chip adds its entity to that table's filter and leaves full Transactions beside it unchanged; in one without a controls widget it opens Transactions with the table's scope and filter and that entity; with an Advanced filter it is inert.
- Two browse tables on one page: each one's search, page size and Controls sheet group work on their own, on desktop and at 390x844.
- On a Tag page a browse table bound to the shell lists only that tag's transactions, and returns to its configuration when the page shows another tag.
- A read-only Recurring list beside the editor: `#definition-<id>` still opens the editor's row, and deleting a definition in the editor removes it from the read-only list.

Screenshots, each at 1440x900:

- The built-in Transactions page, compared by eye with main.
- Transactions with its browser, a read-only Tags list of non-hidden trip tags and a browse table after them.
- A custom page with two browse tables with different filters, each under its own controls widget, and a read-only account register. Capture it again with the detail panel open from a browse row, and at 390x844 with the Controls sheet open.
- A custom page with read-only Templates and Recurring lists.
- A Tag page with a browse table bound to the shell.

- [ ] Screenshots are captured and show no overlap, no missing heading, no page-level error block and no write action on a read-only source.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
