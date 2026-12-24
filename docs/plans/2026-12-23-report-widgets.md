# Plan: Category and Tag reports and previews work alone (mina#55ma)

## Goal

Step 7 of the [lego pages design](2026-12-23-lego-pages.md), which owns the contract. Category, Category group, Tag and Tag group render through `StoredPage`, and their report and preview stop depending on a route-owned read: each reads its entity's overview as a shared snapshot and shows its own loading, error and Retry. The `transactions` preview chooses its presentation with its own `style` flag. The four report pages keep the widgets they require and accept read-only widgets around them, further reports and previews of the page's entity included.

## Constraints

- Start now on a branch from origin/main. Tasks 1 and 2 do not depend on step 6 (mina#b580, PR #74). Task 3 starts only after #74 merges and the branch is rebased onto it; every rule marked **[b580]** belongs to Task 3 and depends on #74's final mechanism. Stay off #74's files in Tasks 1 and 2 except `widgets.go` (a different function), `api/openapi.yaml`, `api/client-surfaces.yaml`, `models/page-definition.ts` and docs, each in its own section.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents or links, and no tests for them.
- Status and Settings are fixed system pages outside page composition and out of scope.
- An address that parses but names no Category or Tag: each widget shows its read's not-found state as a short notice in today's not-found wording, without Retry, and the title falls back to the definition's title. No route-level existence check (PR-owner decision).
- Tests total about 150 lines (coordinator decision): Go app tests for the new contract rules only (the style flag, the binding requirements, host enablement), and at most one browser journey for a stored report page, added to an existing spec rather than a new spec file. No per-case UI tests. This overrides any larger test list below.
- Hosts not yet enabled keep b580's exact rule, messages included: Transactions, Recurring, Categories, Tags, Members, Templates and Member. Step 8 (mina#vzpg) enables them.
- Do not redesign b580's placement and binding mechanism. This PR adds four hosts to it and one configuration field.
- Simplify, keep one path per behavior, delete route-owned machinery rather than wrap it, and write no temporal comments.
- Reuse the shared hooks and add no second version of any: `useBoundScope`, `useWidgetUrl`, `WidgetFrame`, `ScopeTitle`, `useTransactionDetail`, `features/overlay-focus`, the `widgets.ts` resource helpers and the one mutation refresh fan-out.
- Files this PR changes:
  - `internal/services/pages/{placement.go,widgets.go,defaults.go,PACKAGE.md}`. `decode.go` only if b580's binding table names hosts there.
  - `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/report_pages_test.go`, and the existing assertions named under [Task 2](#task-2-pages-take-the-preview-style-and-read-only-widgets-on-the-report-hosts).
  - `frontend/src/store/widgets.ts`.
  - `frontend/src/features/entity-overviews/*`.
  - `frontend/src/features/ledger/{report-preview.tsx,transactions-widget.tsx,index.ts}`. In `transactions-widget.tsx` change only the preview dispatch and `ReportPreviewContext`; the Member path belongs to step 8.
  - `frontend/src/models/page-definition.ts`, only the preview configuration comment.
  - `frontend/src/pages/{entity-overview,category,category-group,tag,tag-group}-page.tsx`.
  - At most one browser journey, added to an existing spec (for example `reference-drilldowns.spec.ts`); no new spec file.
  - The docs listed below.
- Do not change `frontend/src/pages/{page-shell,stored-page-widgets}.tsx`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/features/app-shell/*`, `frontend/src/features/accounts/*`, `frontend/src/features/ledger/use-transaction-preview-resource.ts` or `frontend/src/api/*`. If a newly accepted definition cannot render correctly without such a change, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc.
  - `docs/frontend-architecture.md`, Pages and Widgets: the overview read sentence, the two `transactions` preview sentences, the list of pages on the shared shell, and where session state ends for a report bound to its page's entity.
  - `docs/webui-design.md`: the selection lifetime sentence and the "successful switch after a failed page refresh" sentence under Overview, the table style under Custom pages, the Category and Tag bullet under Stored list and detail pages, and one clause under Reference data that the report and preview each show their own loading, error and Retry.
  - `internal/services/pages/PACKAGE.md`, `frontend/src/features/entity-overviews/PACKAGE.md`, and only the sentences that become false in `frontend/src/features/ledger/PACKAGE.md`, `frontend/src/features/widget-host/PACKAGE.md`, `frontend/src/pages/PACKAGE.md`, `frontend/src/store/PACKAGE.md` and `frontend/src/models/PACKAGE.md`.
  - `PROJECT_STATE.md` belongs to a later PR.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Contracts go in Go app tests. Add one browser journey and no test for injected, delayed or concurrent failures. Do not add to `frontend/tests/e2e/custom-pages.spec.ts`.
- Contract PRs merge one at a time in design order; this one merges before mina#vzpg.
- Size is about 800 non-generated lines added or rewritten. If the work heads past about 1,000, stop and propose a split to the PR owner.

## Rules this PR lands

### Composition

| Host | Required widgets | Added widgets | Width |
| --- | --- | --- | --- |
| `category`, `category_group`, `tag`, `tag_group` | at least one `flow_report` bound to the shell, and the primary: a `transactions` preview bound to the shell without a filter, in either style | b580's read-only set; a `flow_report` or a preview among them may also bind the shell | full |

- **[b580]** The four hosts are four entries in b580's table of enabled hosts in `placement.go`. `entityReportPlacement` and `scopedPreview` fold into it or go away.
- **[b580]** The read-only set stays b580's and holds no editor and no `controls` widget. It admits `transactions` previews by form, so both styles pass.
- **[b580]** Bindings follow b580's row for a detail host: `shell` when the kind takes a Category or Tag, `fixed` when the kind takes the entity, `url` rejected, omitted means the kind's default. `flow_report` still takes no fixed scope and accepts selectors only unbound.
- A report bound to the shell keeps today's scope-driven checks: a Category leaf needs the Accounts breakdown, a Category group names child paths, and selectors are rejected.
- Errors keep indexed field paths. A missing required widget is reported at `widgets`, a wrong primary at `primary_widget`.

### Preview style

- `TransactionsPreviewWidgetConfig` gains optional `style`: `compact`, the default when omitted on every page, or `table`.
- `compact` is today's link preview: its own narrowed list read, any scope, optional filter.
- `table` draws the shared transaction table with read-only detail in place, from its entity's overview read. It needs a binding that resolves to a Category or Tag, by `shell`, `fixed` or `url`, and takes no `filter`.
- `decodeTransactionsConfig` in `widgets.go` decodes it against the scope it already receives **[b580]**. Rejections: any other value and `table` without a Category or Tag scope at `widgets[i].config.style`; `table` with a filter at `widgets[i].config.filter`.
- The frontend picks the presentation from `config.style` alone, never from the page or a context. A `table` preview whose scope does not resolve renders nothing, and one missing its URL input shows the existing notice.
- Detail keys are unchanged: the page's primary uses the bare `transaction` key and every other preview `<widget id>.transaction`.
- Defaults: `entityReport` in `defaults.go` sets `{"form":"preview","limit":8,"style":"table"}` on the four templates. Nothing else in the defaults changes.

### Shared overview read

- Request: `{ entity?, query }`. `entity` is the Category or Tag a widget's binding resolves to through `useBoundScope`, a leaf by ID or a group by path; without one it is the household or selection report. `query` is a `HouseholdFlowReportQuery`.
- Key: one function beside `householdFlowRequestKey` in `features/entity-overviews`. It serializes `[entity_kind, scope_kind, id or path]`, or `null` for the household, followed by the query's defined fields sorted by name.
- Snapshot: `HouseholdFlowSnapshot` in `store/widgets.ts` gains optional `scope` and `transactions`, so an overview response is stored as returned under the existing `householdFlow` kind with its own loading flag, error and generation.
- Session: `HouseholdFlowWidgetSession` records the entity. A session belongs to one page, widget, configuration and entity.
- Consumers, each with a standalone default request:
  - A `flow_report` bound to the shell asks for its configuration overlaid by its own controls. It is the same widget component and the same `useHouseholdFlowWidget` hook as the household report, given the entity. The route-fed branch of `FlowReportWidget` goes away.
  - A `table` preview asks for its entity with an empty query and reads `transactions` and `scope` from the snapshot. `report-preview.tsx` reads it through the one hook `features/entity-overviews` exports for a request.
- Matching requests share one snapshot: the first mounted consumer loads it and the others wait on it. Each consumer draws its own skeleton and its own error with Retry, and a failed refresh keeps the shown content beside the error.
- A control response commits under the key of the query it answered and moves only that widget's session, as household reports do. Two reports that start equal therefore diverge without replacing each other's result, and a preview keeps its rows.
- A report bound to its page's entity keeps its selection for the visit. Leaving the page or changing the entity drops that selection and the overview snapshots no mounted widget shows, so the next visit reads fresh and starts from the configuration. Household and selection reports keep their session rules.
- `refreshHouseholdFlowWidgets`, which already runs after every mutation and inflation-index load, also reloads in place every overview snapshot a mounted report or preview shows. It never bootstraps one. Keep the bookkeeping inside `features/entity-overviews`.
- An address whose entity the server does not know shows each widget's error with Retry, and the title falls back to the page title.

### Routes

- The four route files validate the address as today and pass a `ResolvedScope` to one thin shared component in `entity-overview-page.tsx`. It renders `StoredPage` with `entity`, keyed by the entity, reserving the eyebrow line and showing a skeleton shaped like the default report and preview while the definition loads, or the invalid-address message with its back link inside `PageShell`, as the account routes do after step 5.
- The route reads no overview, provides no context and gates no widget.

### Removed

- `EntityFlowContext`, the `useEntityOverview` route hook with its failed-refresh rerun and window listeners, `entityReportQuery` if nothing uses it, and `ReportPreviewContext`.
- The route's overview skeleton gate, error, not-found and notice blocks in `entity-overview-page.tsx`.
- The preview choosing its presentation from whether a route report exists.

### Contract text

- **[b580]** Append to the placement sentences b580 rewrote; do not reshape them: the four pages join the hosts that also take read-only widgets, their required widgets read as in [Composition](#composition), and the read-only kinds name previews in either style.
- `TransactionsPreviewWidgetConfig` documents `style`, what `table` needs and that a filter is `compact` only. The `FlowReportPageWidget`, `PageWidgetScope` and `pages put` MCP descriptions each gain one clause.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the [composition](#composition) and [preview style](#preview-style) above. Hosts not yet enabled behave as before.
- [ ] The four built-in pages look as on main at 1440x900 once loaded, and their report and preview each load, fail and retry on their own.
- [ ] On a Tag page with two reports and two previews, each preview opens the one detail panel under its own key, focus returns to the row that opened it, and changing one report's controls leaves the other report and both previews as they were.
- [ ] `frontend/tests/e2e/reference-drilldowns.spec.ts` passes unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): let Category and Tag reports and previews work alone`.
  - It states the intent, the validation run, the manual checks and the decisions in [rules](#rules-this-pr-lands), and names every existing assertion it changed.
  - It states `UI impact: yes` and attaches the Task 4 screenshots, served by `just ui-evidence 18097` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Previews take a style

Land the [preview style](#preview-style) in `decodeTransactionsConfig` (`widgets.go`), the preview configuration schema in `api/openapi.yaml`, its `pages put` sentence in `api/client-surfaces.yaml`, and the four templates' `"style":"table"` in `defaults.go`. Regenerate with `just openapi` and `just frontend-openapi`. Do not touch `placement.go` or `decode.go`: the four templates keep today's composition rule until Task 3.

Add `internal/apptest/runtime/report_pages_test.go`, reusing the page helpers in `pages_test.go`, with only:
- The four templates serve a primary `table` preview bound to the shell.
- A custom page with a primary `table` preview fixed to a Category by ID and a selector report including that Category round-trips with no notices.
- Rejections, each naming its indexed field: an unknown `style`, `table` on a preview without a Category or Tag scope, `table` with a `filter`.

Edit `page_header_test.go` only where the Category default gains `"style":"table"`, and name it in the PR.

- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): let a transactions preview choose its style`.

### Task 2: Reports and previews read shared overview snapshots

Land the [shared overview read](#shared-overview-read), [routes](#routes) and [removals](#removed), and the frontend half of [preview style](#preview-style).

- The `table` preview keeps its heading, its Transactions link once its scope is known, its chip filters and its detail panel. It adds its own skeleton and its own error with Retry.
- The entity report uses the household report's headings and alerts: "Flow report" until its first result, "Loading flow report", and "Flow report could not be refreshed." with Retry and, before any result, Show Nominal.
- `report-preview.tsx` importing the overview hook from `features/entity-overviews` is the one new import between the two features; add no context or registry to avoid it.
- Update the docs and package docs named in [Constraints](#constraints).

- [ ] Built-in Category, Category group, Tag and Tag group pages look and behave as before; existing browser specs pass unchanged.
- [ ] Manual check on `just ui-evidence 18097`: on a Category page, record a spend in that Category with `n`. The report and the preview show it without a reload.
- [ ] Manual check: on a Tag page, change the report's controls, open another Tag and come back. The report starts from its configuration again.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): let Category and Tag reports and previews read on their own`. Then stop and report to the PR owner; Task 3 waits for #74.

### Task 3: Enable the four report hosts (after #74 merges)

Rebase onto origin/main with #74 merged. Confirm #74's mechanism first: one table of enabled hosts with required widgets, one shared read-only set admitting previews by form, `decode.go` binding rules for an enabled detail host, the editor rule as one check, and the OpenAPI placement sentences' shape. If a shape is missing or materially different, stop and report before writing code.

Then land the [composition](#composition) and [contract text](#contract-text): the four hosts join #74's enabled-hosts table with "at least one `flow_report` bound to the shell, and a primary shell-bound preview without a filter, in either style"; `entityReportPlacement` and `scopedPreview` fold into it or go away. Update `internal/services/pages/PACKAGE.md`.

Extend `report_pages_test.go` with only:
- Tag with a second report bound to the shell, a second `table` preview bound to the shell and a `balances` widget round-trips with no notices.
- Rejections: a Tag whose only report is unbound, a Tag whose `primary_widget` names its report, and an editor on a report host.

Existing assertions whose rule changes, edited only where needed and named in the PR: `native_pages_test.go` (`TestNativePageCompositionRejectsMisplacedWidgetsAndSecondEditors`: "duplicate scoped preview" is now accepted) and `page_scopes_test.go` ("fixed preview on a detail page").

Add one journey to the existing `frontend/tests/e2e/reference-drilldowns.spec.ts` (keep it within the ~150-line test budget).

- Set up through the API: take a Tag with at least two transactions, from the demo data or created as `reference-drilldowns.spec.ts` does, and save the `tag` page with two reports bound to the shell under the same configuration and two `table` previews bound to the shell, the first primary.
- On that Tag's page a row in the first preview opens transaction detail under `transaction`. A row in the second preview then shows its transaction in the one panel under `<widget id>.transaction`, and the bare key is gone.
- Escape closes the panel and focus returns to that row in the second preview.
- Switching one report from Month to Year changes that report only: the other still shows its monthly window, and both previews keep their rows.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] Tests stay within about 150 lines in total for this pull request.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit read-only widgets on Category and Tag pages`.

### Task 4: Prove the pages and open the pull request

Serve demo data with `just ui-evidence 18097`. Save scratch definitions through its REST API; they are evidence, never committed.

- The built-in Category page and the built-in Tag group page, each compared by eye with the same address on main.
- A Tag page with two reports and two previews, detail open from the second preview.
- A custom page with a `table` preview fixed to a Category beside a selector report.
- A Category page whose stored definition adds `balances` before its report and a compact preview bound to the shell after its preview.

Capture each at 1440x900. Capture the Tag page with two reports and two previews also at 390x844.

- [ ] Screenshots are captured and show no overlap, no missing heading and no page-level error block.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
