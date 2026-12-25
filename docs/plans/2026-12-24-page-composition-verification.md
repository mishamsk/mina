# Plan: Verify pages composed from independent widgets (mina#x4vd)

## Goal

Step 9 of the [lego pages design](2026-12-23-lego-pages.md), which owns the contract. Steps 1 to 8 and the audit fixes built it; this PR proves the whole. Every mina#x4vd item and the mina#6bcz demo is mapped to a proof on the merged contract, the two proofs that do not exist yet are added, and `PROJECT_STATE.md` states the result. No product code changes.

- One Go app test that round-trips the 6bcz demo page and the Accounts mix.
- One browser journey for the Accounts mix, the only x4vd claim no spec reaches.
- Two recorded manual checks with captures on demo data.
- One clause of `PROJECT_STATE.md`.

## Constraints

- Owner decisions the proofs rest on: r:pj51.r1 (blocks configured by their own fields, connected by explicit references), r:xhxq.r1 (a table's row is its own controls widget), r:w058.r1 (only the primary owns bare URL keys) and r:epmr.r1 (a page needs only one widget and the editor rule).
- PR-owner decisions: prefill stays a recorded manual check and the one journey covers the Accounts mix. The lego design plan stays in `docs/plans/`, because merged completed plans link to it; say so in the PR. Never edit a merged completed plan, including its links.
- Start after the audit batch PR (mina#yt5m) merges, on a branch from origin/main. First confirm these; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `internal/services/pages/placement.go` holds `editorHomes` as its one table keyed by page id, and `accounts` takes read-only `account_summary` and `account_register` widgets fixed to an Account by ID or a group by path.
  - `internal/apptest/runtime` has `putPage`, `getPage` and `requireDefinition` in `pages_test.go`, and `accountWidget` and `accountList` in `account_pages_test.go`.
  - `frontend/tests/e2e/test.ts` gives each test its own backend on a copy of the template database, so a stored `accounts` override stays inside its test; `accounts-page.spec.ts` has `createAccount`, `createCategory` and `createSpend`.
  - Every proof the [verification map](#verification-map) names exists under that name. Where the batch PR renamed a test or a row, cite the new name.
- This PR verifies; it fixes nothing. If a new proof or an existing test fails, stop and report the failing step and what you saw to the PR owner. Do not change product code, weaken an assertion or work around the failure.
- Files this PR changes, and no others:
  - New `internal/apptest/runtime/page_composition_test.go`.
  - `frontend/tests/e2e/accounts-page.spec.ts`: one added journey; existing tests and helpers unchanged.
  - `PROJECT_STATE.md`: the clause named in [Task 3](#task-3-project_statemd-states-the-result).
  - This plan.
- No product code: nothing under `internal/` but the new test file, nothing under `api/` or `frontend/src/`, and no doc but `PROJECT_STATE.md`.
- Write the new proofs so M13 (mina#c57y) lands without editing them, and so they assert only rules the contract has:
  - Assert no address key of a widget that is not primary except its detail key `<widget id>.transaction`. M13 moves secondary paging and filters out of the address.
  - Assert no rejection message, no widget's position, no width rule and no heading text of a Markdown, SQL or controls widget.
  - Locate widgets by `data-widget-id`.
- The open follow-ups mina#cngy and mina#kgwj are separate issues; do not fix or test them here.
- Status and Settings are fixed system pages outside page composition. Add no migration and no compatibility code.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`: one app test function, one browser journey, no per-case UI tests, and nothing for injected, delayed or unrealistic failures.
- Size is about 120 lines of tests and docs beside this plan, under the design's 200. If the work heads past about 200, stop and tell the PR owner.

## Verification map

Copy this table into the PR description, with the result of each added proof. "Tag journey" is `reference-drilldowns.spec.ts`, "a stored tag page runs two reports and two previews on their own".

| mina#x4vd item | Existing proof | Added here |
| --- | --- | --- |
| At most one editor per page, always primary | `native_pages_test.go` `TestNativePageCompositionRejectsMisplacedWidgetsAndSecondEditors` ("misplaced editor", "full browser on a dashboard", "non-primary full browser"); `account_pages_test.go` `TestPagePutRejectsAccountWidgetsOutsideTheirRules` ("editor off its home page", "editor that is not primary"); `report_pages_test.go` `TestTagPageTakesMoreBoundReportsAndPreviewsBesideReadOnlyWidgets` ("editor") | none |
| A second editor is rejected, even of another kind | `native_pages_test.go` "second editor" (a list and a full browser); `member_pages_test.go` `TestBuiltInPagesKeepTheirEditorAndTheMemberBrowserItsShell` ("list beside the browser") | none |
| Only the primary uses bare list and detail keys | Detail: tag journey (bare `transaction` for the primary preview, `again.transaction` for the other); `account-widgets.spec.ts` (`chase.transaction`, `checking.transaction`). List: `accounts-page.spec.ts` "stored account defaults clear explicitly across reload and history" and the search journeys of Members, Tags, Templates and Recurring | Journey: the primary list writes bare `q` while a register beside it opens detail under its own key |
| A table's search row is its own controls widget, which the table names | `page_header_test.go`: defaults, round trips in the page and in the header band, and the controls rejections; `reference-drilldowns.spec.ts` "a stored member page reads its member beside a header search and a preview" | none |
| Prefill by history replace only when no list key is present, keeping explicit clears | `navigation.spec.ts` "last opens a cleared filter without the editor or unrelated parameters" | Manual checks on built-in Transactions and on Member, recorded in the PR |
| Any preview on a Category or Tag page may be its primary, on leaves and groups | `report_pages_test.go` `TestReportTemplatesServeAPrimaryTablePreviewBoundToTheShell` (Mina's defaults) and the Tag page accepted with its second preview as primary in `TestTagPageTakesMoreBoundReportsAndPreviewsBesideReadOnlyWidgets`; `reference-drilldowns.spec.ts` leaf and group journeys | none |
| Multiple previews open one detail panel | Tag journey (one panel, the key moves to the second preview); `account-widgets.spec.ts` (two registers, one write-free panel) | none |
| Focus returns to the actual source | Tag journey (Escape returns to the second preview's row); `accounts-page.spec.ts` "overlays opened from the register return focus to its rows" | Journey: Escape returns to the register row, not the primary list |
| Shortcuts and Escape respect the active overlay, widget and draft | `keyboard-shortcuts.spec.ts`; `transactions/transaction-actions.spec.ts` "row Edit returns focus to an open recurring editor"; `recurring-page.spec.ts` "recurring editor protects dirty navigation and keeps editing focus" | Journey: `/` from a register focuses the primary list's search in the header band |
| Mix account lists, fixed summaries, groups and registers | `account_pages_test.go` `TestReadOnlyAccountWidgetsSitBesideEachPagesOwn` (no group summary, and no group widget on Accounts); `account-widgets.spec.ts` (custom page, no list) | App test and journey: Accounts with its list, a leaf summary, a group summary, a leaf register and a group register |
| Independent chart requests cannot replace each other | Flow reports: tag journey (Year on one report leaves the other). Account charts: none, the list's chart and a group summary's never shared a page in a spec | Journey: searching the list leaves the group subtotals and both registers as they were |
| Matching reads may share results | Sharing is allowed, not required, so nothing asserts one request. Tag journey: two equal reports each render and then diverge on their own selection; two previews each render and each own their detail key, since a preview has no list state to change | none |
| Repeated read-only lists and local secondary controls | Out of scope: mina#c57y | none |
| mina#6bcz demo | Its parts only: `custom-pages.spec.ts` "a saved report shows exact cells and labeled series", `account-widgets.spec.ts` | App test round trip, and a capture of the page on demo data |

The 6bcz demo predates decision C1, which built no entity header kinds. Its "standalone fixed entity header" is a read-only `account_summary` fixed to an Account by ID: the Account page's own header card on a page that is not that Account's.

## Success Criteria

- [ ] Every row of the [verification map](#verification-map) names a passing proof, and the PR description carries the table.
- [ ] The existing app and browser suites pass unchanged.
- [ ] `PROJECT_STATE.md` is true of the merged contract in both page bullets.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`. `just test-integration` is not run: no CLI, REST or process behavior changes.
- [ ] One ready pull request, never a draft, titled `test(pages): prove independent widgets compose on custom and built-in pages`.
  - It states the intent, the validation run, the verification map and the Task 4 manual checks with their results.
  - It states `UI impact: no — tests and docs only` and attaches the Task 4 captures as evidence of existing behavior.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#x4vd. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths and repoint the links to it in the plans still under `docs/plans/`.

## Tasks

### Task 1: The contract round-trips the demo page and the Accounts mix

Add `internal/apptest/runtime/page_composition_test.go` with one test function, reusing the helpers named in [Constraints](#constraints). Create two owned accounts under one group through the scenario helpers. Two pages, each stored and read back identical with no notices:

- A custom page, the 6bcz demo: a `sql` table, an unbound `flow_report`, a read-only `account_summary` fixed to one account by ID, a read-only `account_register` of that account and a read-only `account_register` fixed to the group by path.
- `accounts`: its header-area controls widget and primary list as the default has them, then read-only an `account_summary` fixed to one account by ID, an `account_summary` fixed to the group by path, and an `account_register` for each.

- [ ] The test stays near 35 lines and adds no rejection case and no helper.
- [ ] `just pre-commit` and `just test` pass.
- [ ] Commit as `test(pages): round-trip independent widgets on a custom page and beside the Accounts list`.

### Task 2: The Accounts list filters alone beside fixed summaries and registers

Add one journey to `frontend/tests/e2e/accounts-page.spec.ts`, with the spec's existing helpers.

- Set up through the API: two owned accounts under one fresh group prefix, a flow merchant outside it, a category and one spend from the first account. Save the `accounts` page as Task 1's second definition, with these accounts.
- On `/accounts` the list shows both accounts, the leaf summary names its account, the group summary shows the subtotal of two accounts, and both registers list the spend.
- Searching the list for the merchant's name leaves the merchant's row and neither account's. The address query is the bare `q` alone. The group subtotal and both registers' rows are as before.
- Enter on the account register's row opens the detail panel, with `<register id>.transaction` in the address and no bare `transaction`. Escape closes it and focus is back on that row.
- `/` then focuses the list's search box in the page header.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] The journey stays near 80 lines, and every existing browser spec passes unchanged.
- [ ] `just frontend-fmt`, `just frontend-check`, `just pre-commit` and `just test-frontend-e2e` pass.
- [ ] Commit as `test(ui): prove the Accounts list filters alone beside fixed summaries and registers`.

### Task 3: `PROJECT_STATE.md` states the result

Replace one clause; add no bullet and no history.

- "Web UI", the bullet starting "The browser provides": keep "saved defaults for native lists" and replace "overrides for detail page layouts" with one clause: every page but Status and Settings renders through one shared shell, a configurable header above independent widgets.
- "REST and client surfaces", the bullet starting "Pages are stored and read": read it against the merged contract. It already says pages are composed freely around each page's own editor; change it only if a sentence is false at the head, and say in the PR what was false.

- [ ] Both bullets are true of the merged contract, name no milestone or issue, and stay about as long as today.
- [ ] `just prose-fmt` passes; no tests run for this commit.
- [ ] Commit as `docs(state): describe pages composed from independent widgets`.

### Task 4: Record the manual checks and open the pull request

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions through its REST API; they are evidence, never committed.

Manual checks, recorded with their results in the PR and not automated:

- The 6bcz demo: save Task 1's custom page for a demo account and its group. Every widget loads. Switching the report from Month to Year and paging one register leave the SQL table, the summary and the other register as they were.
- Prefill on Transactions: save `transactions` with a browser filter and sort. From Overview, enter `/transactions` in the address bar: the address gains the configured list state, and Back returns to Overview, so it was a history replace. `/transactions?q=` gains nothing. Enter `/transactions` again so the configured filter is back, then clear it: the list stays explicit with `page=1`, and a reload keeps it cleared.
- Prefill on Member: the same checks on a Member page saved with a browser filter.

Captures, each at 1440x900:

- The 6bcz demo page.
- Accounts as Task 2 stores it, for a demo account and its group.

- [ ] Captures show no overlap, no heading missing from a widget that has one and no page-level error block, and hold demo data only.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each capture with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
