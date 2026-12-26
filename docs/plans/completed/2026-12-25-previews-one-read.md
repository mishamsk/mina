# Plan: One read for transaction previews, and Recent rows from the screen (mina#c57y, part 4 of 5)

## Goal

Part 4 of M13 in the pages program, after [part 1](2026-12-25-keyed-list-read.md) and after mina#sz1q, which counts a relative initiated date in a filter on the server's calendar. It removes three accidents around the transactions a page shows.

- A `transactions` preview has two styles, and today they are two widgets. `compact` reads the transaction list with a binding and an optional filter. `table` reads rows the Category or Tag overview happens to return, so the contract lets it bind only a Category or Tag and forbids it a filter (design audit S6). After this PR both styles take the same bindings and filter, send one request and share one frame. They differ in how a row is drawn and what it does: a compact row links into Transactions, a table row opens the detail panel in place.
- A widget bound to an entity it cannot name prints `#<id>`, shows a not-found notice or shows nothing, depending on the widget. After this PR there is one answer, and it never prints an id (r:phq2.r1).
- Entry's Recent rows are picked by pathname, page id and DOM markers. After this PR they are the transactions the showing page's widgets display.

Part 5 builds the `browse` table on the read this part leaves.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: a block is configured by its own fields. Nothing depends on position, siblings or page id.
  - r:phq2.r1: an id is never user text.
  - r:epmr.r1: no page requires a preview, and none forbids one.
  - r:bb4z.r1 (1.1): Mina's default Category and Tag pages keep listing active transactions dated through the server's today, by a `filter` their templates set (see [Default pages](#default-pages)).
- Start after part 1 and mina#sz1q merge, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - A relative date compared with `initiated` in a filter resolves on the server's local calendar (`internal/services/transactions/filter_parser.go`, `docs/transaction-filter-dsl.md`).
  - `transactions` has one row in `widgetKinds` with `forms` for `preview` and `full`, and the preview decoder in `internal/services/pages/widgets.go` rejects `style: "table"` without a Category or Tag binding and rejects `filter` on it.
  - A compact preview reads through `use-transaction-preview-resource.ts`, keyed by filter and limit. The hook keeps its own count of mounted keys, its refresh also rebuilds requests from loaded page definitions and the current address, a preview with a filter starts a read on every mount, and one without reuses a result loaded this month. Each read also fetches an account list and any account it misses, to name accounts.
  - A table preview (`features/ledger/report-preview.tsx`) reads the overview snapshot's `transactions` and names accounts from the shared ledger lookups. Its link into Transactions is a "Transactions" button; the compact preview's is a "View all" link.
  - `store/widgets.ts` counts the consumers that ask for each kind and key, and takes generations from one counter.
  - Mina's default Category and Tag definitions hold a shell-bound preview with `style: "table"` and `limit` 8 as `primary_widget`.
  - `features/ledger/entry-launch-context.ts` picks Recent rows by branch: a stored page's previews, else register rows found by DOM marker and pathname, else the last loaded transactions page. It computes the launch date first, on `/transactions` only, and the first two branches return without it.
  - `ScopeTitle` and the compact preview's label each decide for themselves whether an entity exists. The Member browser reads its Member afresh on each entry, with its own loading, error and not-found states.
- The Category and Tag overview reads keep returning their rows: they are a documented read that CLI and MCP expose. Do not change `internal/services/dataaggregates` or those REST schemas.
- The rule for Entry's launch date stays as it is; mina#5m5t owns it. Only its loss on the first two branches goes, with the branches.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents and no tests for them.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Files this PR changes:
  - `internal/services/pages/{widgets.go,defaults.go,PACKAGE.md}`.
  - `api/openapi.yaml` for the preview configuration's description, `api/client-surfaces.yaml` for the preview syntax in the `pages put` text, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`. Never hand-merge generated files.
  - `internal/apptest/runtime/report_pages_test.go` and `page_header_test.go`: the rows named under [Task 2](#task-2-one-preview).
  - `frontend/src/features/ledger/`: `transactions-widget.tsx`, `report-preview.tsx`, `use-transaction-preview-resource.ts`, `scope-title.tsx`, `entry-launch-context.ts`, and the full browser and its page hook only to publish the rows they display.
  - `frontend/src/features/ledger/transaction-browser.tsx` and `frontend/src/styles.css`, only for the table's layout at narrow width.
  - `frontend/src/features/accounts/account-register-widget.tsx`, only to publish the rows it displays.
  - `frontend/src/models/transaction-filters.ts`, only for the link's composition.
  - `frontend/src/store/widgets.ts` and `frontend/src/features/entity-overviews/`, the latter only to stop keeping and exporting the overview's rows for the browser.
  - Existing browser assertions on the Category and Tag preview's caption, link or rows, edited only in their fragment.
  - The docs listed below.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the scope bullet's "while a `table` preview takes no filter", the bullet that says a `table` preview reads its entity's overview, and the forms bullet's description of the two styles.
  - `docs/webui-design.md`: the Category and Tag page bullets that describe the transactions table and its caption, the Custom pages bullets on previews, which say a `table` preview takes no filter and what each style's caption and link show, and the entry bullet's RECENT clause if it becomes false.
  - `docs/household-flow-reporting.md`: the sentence on the default pages' preview and what its links carry.
  - `internal/services/pages/PACKAGE.md`, and only the sentences that become false in the `PACKAGE.md` of `ledger`, `accounts`, `entity-overviews` and `store`.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`: Go app tests for the contract, no new browser journey, and nothing for injected, delayed or unrealistic failures.
- Size is about 550 non-generated lines added or rewritten, with more deleted. If the work heads past about 700, stop and tell the PR owner.

## Rules this PR lands

### One preview

- A preview's configuration is `form`, `limit`, an optional `filter` and an optional `style`, for both styles. `style: "table"` takes every binding a compact preview takes, or none, and takes `filter`.
- Both styles send one request, built by one function.
  - The bound entity's term is joined outside the configured filter: `<term> and (<filter>)`. The filter is never rewritten and no term is taken out of it.
  - Without a configured filter the list's own default holds: expected transactions are left out.
  - A binding narrows the rows and changes nothing else.
- Both read through `use-transaction-preview-resource.ts`: one snapshot per request, shared by previews that send the same one.
  - The key is the server request and nothing else: no widget id, style or page.
  - The snapshot holds transactions only. Both styles name accounts from the shared ledger lookups, which hold every account, and the hook's own account fetches are deleted.
  - It follows part 1's rules: the store's count of who asks, a read on mount and on a request change that joins one in flight, and one refresh for the kind that starts a newer read for every key asked for and removes the rest. Its own count, the month test and the rebuilding of requests from definitions and the address are deleted.
- One frame for both styles: the heading, the caption that says how many and for which entity, the link into Transactions, the missing-input notice, loading, the error with Retry and the empty state. The caption shows a configured filter as written, as the compact preview's does today.
  - The caption says what the rows are, so it stays when `show_header: false` hides the heading and the link, as the compact preview's does on main.
  - A configured filter that names an entity by id prints as written. mina#0b1d owns that, with the chips that print ids.
- The frame draws one link, the compact preview's "View all". The table preview's "Transactions" button goes.
- The link into Transactions opens page one with the bound entity and the configured filter, and keeps each restriction.
  - It is composed in the filter model, not by joining text: the entity is added as a required membership, by its name or its group path, to every alternative of the configured filter, and every restriction of that filter is kept. The model cannot do that on main: `withTransactionFilterEntityScope` replaces the expression, and `addRequiredTransactionFilterMembership` takes no group path.
  - A filter the ordinary filter bar can show therefore opens as editable chips, and any other opens as the advanced filter. The request names a leaf by id; the link never does.
  - The query is encoded through `URLSearchParams`, so the plus sign of `+0d` survives.
  - The preview's own exclusion of expected transactions is never carried. Without a configured filter the link is the entity's full list, so it can show expected transactions the preview leaves out. This closes the "View all" item of mina#mb6w as designed behavior.
- `style` decides this and nothing else:
  - `compact`: short rows, each a link that opens that transaction in Transactions.
  - `table`: the shared transaction table. A row opens the page's one read-only detail panel under the widget's `transaction` key, bare when the widget is primary. A chip opens what the link opens and also requires that entity.
- At narrow width a table preview's amounts stay inside the widget. The table's own layout rules change for that if the shared frame alone does not do it. This closes mina#y8my.
- Deleted: the table preview's read of the overview snapshot, the overview rows in the browser's flow snapshot, the two table-only rejections, and the table preview's own heading, caption and link.

### An entity the widget cannot name

- One function in `features/ledger` answers whether the shared ledger lookups know an entity. The page title and both preview styles ask it; none decides for itself.
  - A leaf or Member is known when the lookups hold it and it is not deleted. A hidden entity is known.
  - A path is known while a leaf that is not deleted lies at or under it. That is how a saved path reference is checked (`docs/hierarchy-semantics.md`), and it is what the widget's request matches.
  - A flow report keeps the server's own answer for a group, which wants a leaf below the path.
- The full browser bound to a Member keeps its own fresh read of that Member here. mina#t3wh moves it onto this function.
- A bound preview names its entity in its caption and prints no id. It keeps four cases apart:
  - A URL input it lacks: the missing-input notice, as today.
  - The lookups are loading: its loading state.
  - The lookups have loaded and do not know the entity: a not-found notice in place of its rows, without Retry.
  - The lookups read failed: that read's error with Retry.
- An entity that is known and has no transactions shows the empty state.
- The page title falls back to the definition's title in the same cases, whichever widgets the page holds.
- This closes the lookup item of mina#mb6w and the title and naming items of mina#cngy.

### Entry's Recent rows

- Every mounted widget that shows transactions publishes the rows it displays, by page instance and widget id: the full browser its current page, a register its rows, a preview its rows. One function in `features/ledger` does it for all of them.
  - Published rows are those of the result on screen. They are replaced when that result changes and withdrawn when the widget unmounts or shows none.
  - Rows only an editor holds are not published: a projected row from go to day, and a row kept for a conflict.
- Entry reads them once, when it opens: the showing page's widgets in definition order and then row order, each transaction once, up to 12.
  - A register row stays the summary it is today when its whole transaction is not loaded. Where one transaction is published both ways, the whole one is used.
- The launch date is computed apart from the rows and returned with them, whichever widgets supplied them.
- Nothing in the launch context reads a pathname, a page id, a DOM marker or the page's primary for Recent rows, and nothing rebuilds a widget's request to find its rows.
- This closes mina#2ehw and mina#e3zs.

### Default pages

- The kind has one default heading. Mina's four default Category and Tag templates, built by one helper in `defaults.go`, keep "Recent transactions" by setting it as the preview's `title`.
- Their preview keeps `style: "table"`, `limit` 8 and its shell binding, and stays `primary_widget`.
- It gains `filter: "lifecycle:active and initiated<=+0d"` (r:bb4z.r1, 1.1). The rows are then the ones these pages list on main: active transactions dated through the server's local today, newest first (`internal/services/dataaggregates/household_flow.go`). mina#sz1q is what makes `+0d` mean that day.
- Three things change on those pages.
  - The caption is the shared one and shows the filter as written, where it reads "Newest matching active transactions through today" on main.
  - The link reads "View all" and opens Transactions with the entity, the lifecycle and the date cutoff as editable chips, where the "Transactions" button opens the entity alone on main.
  - Entry's Recent rows follow the table's rows.

### Contract text

- The preview configuration's description says `style` picks how rows are drawn and what a row opens, and no longer says a table preview takes no filter or needs a Category or Tag.
- The `pages put` text shows one preview syntax without the table-only clause.
- `internal/services/pages/PACKAGE.md` states the preview's bindings once, for both styles.

## Success Criteria

- [ ] The pages contract accepts `style: "table"` with any preview binding or none and with a filter, and every built-in default still round-trips.
- [ ] A table preview and a compact preview with the same binding, filter and limit show the same transactions and link to the same list.
- [ ] No preview's label for its bound entity and no page title prints an id, and every item under "Deleted" is gone from the tree.
- [ ] Entry's Recent rows are the rows on screen on every page, and `entry-launch-context.ts` holds no branch by pathname, page id or DOM marker for them.
- [ ] Default Category and Tag pages look as on main at 1440x900 except for the changes named under [Default pages](#default-pages).
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `refactor(pages): give transaction previews one read and one frame`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed with the rule that changed it, and the Task 3 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 3 screenshots, served by `just ui-evidence <free port>` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths and repoint the links to it in the plans still under `docs/plans/`.

## Tasks

### Task 1: Recent rows come from the screen

Land [Entry's Recent rows](#entrys-recent-rows) while every widget still reads as on main, so the rows a table preview takes from the overview are published like any others. Update the `ledger` and `accounts` package docs.

- [ ] Recent on each of Transactions, an Account page, Overview and a Category page holds the transactions that page displays at launch, in definition and then row order, each once, up to 12. A Category page no longer falls back to the last loaded Transactions page.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): take Entry's Recent rows from the transactions on screen`.

### Task 2: One preview

Land [one preview](#one-preview) whole, the contract and the browser in one commit, so the contract never accepts a preview the browser cannot draw: the contract and its [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`, the `title` and `filter` on the four default templates, the shared read, frame and link in the browser, and [an entity the widget cannot name](#an-entity-the-widget-cannot-name). Regenerate with `just openapi` and `just frontend-openapi`. Update the docs and package docs named in [Constraints](#constraints).

In `internal/apptest/runtime/report_pages_test.go`, `TestTablePreviewNeedsACategoryOrTagScopeAndNoFilter` becomes one round trip: a custom page with a table preview fixed to an Account and a filter, read back identical with no notices. Its `style` value rejection stays. Name the change in the PR.

The default preview's expected JSON gains the `title` and the `filter`: in `TestReportTemplatesServeAPrimaryTablePreviewBoundToTheShell` for the four Category and Tag templates, and in `page_header_test.go` where it pins the same widget.

Edit existing browser specs only where they assert the Category or Tag preview's caption, link or a row the rule changes, and name each in the PR.

- [ ] Go tests added or rewritten here stay near 20 lines.
- [ ] The Overview page's Recent activity and the default Category and Tag pages behave as on main apart from [default pages](#default-pages).
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): give transaction previews one contract, one read and one frame`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions through its REST API; they are evidence, never committed.

Manual checks, recorded with their results in the PR and not automated:

- On a Tag page, a row of the table opens the read-only detail panel and closing it returns focus to the row. "View all" opens Transactions with the tag, the lifecycle and the date cutoff as editable chips; a chip in the table opens the same and also requires that entity.
- On a Tag page, a cancelled transaction with the page's tag and one dated tomorrow are not in the table, and "View all" does not list them either.
- Saving a transaction with the page's tag from the entry modal updates the table without a reload.
- A custom page with a table preview and a compact preview fixed to one Account with one filter: both list the same transactions, and both links open the same list.
- Save a preview fixed to a tag, then delete the tag: the preview shows the not-found notice and no id. The saved-configuration warning above it still prints one until mina#0b1d. A Tag group address whose tags are all deleted shows the definition's title.
- A preview fixed to a path that holds one account at the path itself lists that account's transactions.
- On Transactions with a read-only account register after its browser, after Go to day on a past day, a new entry starts on that day and Recent lists the browser's rows and then the register's, each transaction once.
- On a custom page with two previews that share transactions, Recent lists each once.
- A table preview at `narrow` width shows its amounts whole.

Screenshots, each at 1440x900:

- A default Category page and a default Tag group page, each beside the same page on main.
- The custom page with a table preview and a compact preview fixed to one Account with one filter.
- A page with a `narrow` table preview.

- [ ] Screenshots are captured and show no overlap, no missing heading and no page-level error block.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
