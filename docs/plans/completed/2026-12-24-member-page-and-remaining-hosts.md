# Plan: Member on the shared shell and read-only widgets on every remaining host (mina#vzpg)

## Goal

Step 8 of the [lego pages design](2026-12-23-lego-pages.md), which owns the contract. Member renders through `StoredPage` like every other detail page, and its full browser stops depending on its route: it resolves its Member from its scope binding and reads that Member by ID itself. The pages contract enables the last seven hosts, so every built-in page keeps the widgets it requires and accepts read-only widgets around them. Built-in pages look and behave as today.

## Constraints
- PR-owner decisions: (1) on the Member page the member chip in its own rows is inert (it could only link to the same page); (2) an unknown but valid Member ID shows the browser's own not-found notice, as on Category and Tag pages, with no route-level check, while a non-numeric ID keeps the invalid-address card; (3) the title follows the design's entity-title rule, so a rename made outside this browser shows in the title after a reload; (4) this PR also rewords the report-host rejection messages that say "holds exactly" (mina#cngy item 4), since it rewrites those `placement.go` messages anyway.

- Start after PR #76 (mina#55ma) merges, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `placement.go` holds one `hosts` table with `checkHost`, `admit`, `shellBound` and the editor rule in `checkPlacement`, and `nativePlacement` still lists exactly the seven pages this plan enables.
  - `StoredPage` takes `entity` and titles the page with `ScopeTitle`; the account, Category and Tag routes pass it, and `MemberScopeContext` is the last route-supplied entity context.
  - The built-in Member definition already holds its in-page controls widget, named by its browser.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents or links, and no tests for them.
- Status and Settings are fixed system pages outside page composition and out of scope.
- No default changes: `defaults.go` stays as it is.
- Editors stay on their home page as primary, one per page. A full `transactions` browser lives only on Transactions and Member.
- Simplify, keep one path per behavior, delete route-owned machinery rather than wrap it, and write no temporal comments.
- Reuse and add no second version of: `useBoundScope`, `WidgetDefaultsPendingContext`, `ScopeTitle`, `StoredPage`, `PageShell` and `useBrowserPageDefinition`. Add no context, no store slice and no second tracker of bare visits.
- Do not merge `MemberTransactions` into `TransactionsBrowserWidget`, and change no toolbar, filter, paging, Edit mode or detail behavior of either beyond the [rules](#rules-this-pr-lands).
- mina#xkw4 and mina#cngy are separate issues; do not fix them here.
- Files this PR changes:
  - `internal/services/pages/{placement.go,decode.go,PACKAGE.md}`, and in `widgets.go` only the `widgetKind` field comments that become false.
  - `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/member_pages_test.go`, and the existing assertions named under [Task 1](#task-1-every-built-in-page-takes-read-only-widgets).
  - `frontend/src/pages/{member-page,stored-page-widgets,transactions-page}.tsx`.
  - `frontend/src/features/ledger/{transactions-widget.tsx,member-transactions.tsx,use-transaction-list-url.ts,index.ts}`.
  - `frontend/src/features/widget-frame/controls.tsx` and, in `frontend/src/features/widget-host/widget-host.tsx`, only the `ControlsTargetContext` value.
  - `frontend/src/features/page-scope/page-scope.ts`, only the `UrlInputsContext` comment.
  - `frontend/src/features/reference/{reference-drilldown-page.tsx,index.ts}`, only to delete what nothing uses any more.
  - One journey added to `frontend/tests/e2e/reference-drilldowns.spec.ts`.
  - The docs listed below.
- Do not change `frontend/src/pages/page-shell.tsx`, `frontend/src/features/app-shell/*`, `frontend/src/features/page-definitions/*`, `frontend/src/features/ledger/use-transaction-browser-page.ts`, `frontend/src/store/*`, or any list, account or report widget. If a newly accepted definition cannot render correctly without such a change, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc.
  - `docs/frontend-architecture.md`, Pages and Widgets: the Member browser sentence, the fixed-binding clauses of the scope bullet, the list of pages on the shared shell, and "a detail route may pass" its entity.
  - `docs/webui-design.md`: the Member bullet and the list hosts under Stored list and detail pages, one clause under Entity chips for the Member browser's member chip, and one clause under Reference data for an unknown Member.
  - `internal/services/pages/PACKAGE.md`, and only the sentences that become false in `frontend/src/pages/PACKAGE.md`, `frontend/src/features/ledger/PACKAGE.md`, `frontend/src/features/page-scope/PACKAGE.md`, `frontend/src/features/reference/PACKAGE.md` and `frontend/src/features/widget-frame/PACKAGE.md`.
  - `PROJECT_STATE.md` belongs to a later PR.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`, and total about 150 lines (coordinator decision): Go app tests for the new contract rules only and at most one browser journey. No per-case UI tests, and nothing for injected, delayed or unrealistic failures. A custom page with a fixed Member preview is already covered by `page_scopes_test.go`; do not repeat it.
- Contract PRs merge one at a time in design order; this one merges before mina#x4vd.
- Size is about 450 non-generated lines added or rewritten, against the design's 750. If the work heads past about 750, stop and propose a split to the PR owner.

## Rules this PR lands

### Composition

| Host | Required widgets | Added widgets | Width |
| --- | --- | --- | --- |
| `transactions` | one full `transactions` browser | the read-only set | full |
| `recurring`, `categories`, `tags`, `members`, `templates` | its own management list | the read-only set | full |
| `member` | one full `transactions` browser bound to the shell | the read-only set; a compact preview among them may also bind the shell | full |

- The seven hosts are seven entries in the `hosts` table. With them every built-in page is a host, so `nativePlacement`, `soleTable`, `inheritShell` and every "not yet enabled" branch in `compose`, `decodeWidgetScope` and `bindingSources` go away.
- The read-only set, the editor rule and the controls rule stay as they are: no editor and no `controls` widget is an added widget, a page holds at most one editor, and it is the primary.
- Errors keep their forms and indexed field paths: a kind a host does not admit reads `widgets[i]: is not allowed; page "<id>" holds exactly <required>, plus read-only widgets`, a missing required widget is reported at `widgets`, and a second editor at its own index.

### Bindings

| Host | Page `scope` | Widget `shell` | Widget `fixed` | Widget `url` | Binding omitted |
| --- | --- | --- | --- | --- | --- |
| `transactions` and the five lists | none | rejected: inherits nothing | when the kind takes the entity | rejected | the kind's default |
| `member` | the declared `url` Member scope | when the kind takes a Member: the browser and compact previews | when the kind takes the entity | rejected | the kind's default |

- A full browser binds only `shell`, which only the Member template resolves. Any other binding on it is rejected at `widgets[i].scope`, by one check where the widget's form is known. This keeps today's rule now that its two home pages accept fixed bindings for other kinds.
- The Member browser still rejects member terms in its configured filter.
- Keep today's messages where the rule is unchanged, such as `inherits nothing; page "tags" declares no scope` and `account_register cannot inherit member scope`. The binding message `is not supported on page "<id>"` has no page left and goes.

### Member lookup

- `TransactionsWidget` resolves a bound full browser with `useBoundScope`. Unbound, it renders `TransactionsBrowserWidget`. Bound, it renders `MemberTransactions` with the Member ID its binding resolves to, and nothing when the binding resolves to no Member.
- `useTransactionListUrl(config, memberId?)` owns the one lookup: `getMember` by ID, kept in local state as the Member, not found (404), or an error message.
- It reads on mount and again each time `WidgetDefaultsPendingContext` turns true, which is a bare entry starting its fresh definition read. Explicit list edits, paging and overlay changes reuse the result. A superseded or unmounted read is aborted.
- The hook is pending while the context says so or the lookup has not answered the current entry. Prefill, `ready`, and with them the page read, date jump and Edit wait for both together. The widget's frame and toolbar, ledger lookups, the page title and every other widget do not wait.
- Every request keeps `member:#<id>` from the ID alone. `memberScope` stays the ID and `memberName` the looked-up name, so the page hook, the snapshot key and the store are unchanged.
- Not found: the browser shows `Member not found. It may have been deleted, or the URL may point to an unknown id.` as a status notice in place of its toolbar and table, without Retry. No route-level existence check, as step 7 decided for Category and Tag.
- A failed lookup shows `Member could not be loaded.` with the API error and Retry, which repeats the lookup. Both states sit inside the widget's frame.
- A member chip on a Member browser is not a filter: it can only name the browser's own Member, whose dimension is fixed and hidden. `onFilterMember` and the `/members/<id>` navigation go; Category and Tag chips keep working.

### Route and shell

- `member-page.tsx` validates the ID and keeps `useBrowserPageDefinition("member", …)` in a component keyed by the Member ID, so another Member starts a new visit. It renders `StoredPage` with `entity`, `fallbackTitle="Member"`, `reserveEyebrow`, the `ReferenceDrilldownSkeleton` and `titleId="member-title"`.
- An invalid ID renders today's `ReferenceDrilldownNotFound` with its Back to members link inside `PageShell`, as the account routes do.
- The route reads no Member, provides no context and gates no widget. `useBrowserPageDefinition` returns only the page resource.
- `StoredPage` then gives Member what the other pages have, with no further code: the title from `header.entity_title` through `ScopeTitle`, the frame from `fill` so a saved `fill: false` scrolls as a document, and the header-area host so a saved controls widget with `area: "header"` draws its row in the header band.
- `ControlsTargetContext` holds the element or `undefined`. A table that names no controls widget and one whose controls widget has not mounted both draw no row.

### Removed

- `MemberScopeContext`, the route's `getMember` read with its skeleton, error and not-found gate and its `pendingFreshRead` override, the `visit` it took from `useBrowserPageDefinition`, and `ReferenceDrilldownError` once nothing uses it.
- The `/members/<id>` navigation in `member-transactions.tsx`.
- `nativePlacement`, `soleTable`, `inheritShell` and the not-enabled branches named under [Composition](#composition).

### Contract text

- The placement sentences get shorter: every page other than Overview and custom pages holds its required widgets, full width, and takes read-only widgets in any order around them. Drop the list of hosts that "also take" them.
- `PageDefinition`, `PageWidgetScope` and the `pages put` MCP description state the Member row of [Bindings](#bindings) and that a full browser binds only the shell on Member. The five list widget descriptions say "primary widget, beside the `controls` widget it names and any read-only widgets", as `AccountListPageWidget` does.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the [composition](#composition) and [bindings](#bindings) above, and every built-in default still round-trips.
- [ ] The built-in Member page looks as on main at 1440x900 once loaded, and its toolbar, filters, paging, Edit mode and detail behave as before.
- [ ] A Member browser renders from a `shell` binding alone: no route context, and other widgets on the page load while its lookup runs.
- [ ] Existing browser specs pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): put Member on the shared shell and open the remaining hosts to read-only widgets`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed, and the Task 3 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 3 screenshots, served by `just ui-evidence 18098` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Every built-in page takes read-only widgets

Land the [composition](#composition), [bindings](#bindings) and [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`: composition is one rule for every built-in page, and the scope bullet states the two binding rows and the full browser's rule.

Add `internal/apptest/runtime/member_pages_test.go`, reusing the page helpers in `pages_test.go` and `requireRejections` in `report_pages_test.go`, with only:

- Round trips, each read back identical with no notices:
  - Table-driven over `transactions`, `recurring`, `categories`, `tags`, `members` and `templates`: the page's default primary and controls widget with a `balances` widget before them and a `markdown` widget after.
  - `member`: a `markdown` widget, its browser naming a controls widget whose `area` is `header`, and a compact preview bound to the shell.
- Rejections, each naming its indexed field:
  - A full browser in place of the list on `members`.
  - A `tag_list` beside the browser on `transactions`, as a second editor.
  - The Member browser without a binding.
  - The Member browser fixed to a Member.

Existing assertions whose rule changes, edited only where needed and named in the PR:

- `account_pages_test.go`, `TestPagePutRejectsAccountWidgetsOutsideTheirRules`: remove "read-only widget beside a list not yet enabled".
- `layout_widgets_test.go`, `TestMarkdownAndDividerWidgetsRejectWhatTheyDoNotTake`: remove "markdown on a list page" and "divider on a list page".
- `page_scopes_test.go`, `TestPageScopesRejectIncompatibleAndUnresolvedBindings`: "binding on a list page" expects the full browser's binding message at `widgets[0].scope`.

- [ ] Tests added here stay near 100 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): admit read-only widgets on Transactions, Member and the five list pages`.

### Task 2: Member renders through the shared shell and its browser reads its own Member

Land the [Member lookup](#member-lookup), [route and shell](#route-and-shell) rules and the frontend [removals](#removed). Update the docs and package docs named in [Constraints](#constraints).

Add one journey to `frontend/tests/e2e/reference-drilldowns.spec.ts`:

- Set up through the API as the existing Member journey does: two members, one spend each. Save the `member` page with a controls widget whose `area` is `header`, the primary browser bound to the shell with the default configuration and `fill`, and a compact preview bound to the shell. Other specs open Member pages on the same server, so the stored browser sets no filter, search or sort.
- On the first member's page the heading is its name, the list search sits inside the page header, the browser lists that member's spend and not the other's, and the preview names the member and lists the same spend.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] Built-in Member, Transactions and list pages look and behave as before; existing browser specs pass unchanged.
- [ ] Tests stay within about 150 lines in total for this pull request.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): render Member through the shared shell with a browser that reads its own member`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence 18098`. Save scratch definitions through its REST API; they are evidence, never committed.

Manual checks, recorded with their results in the PR and not automated:

- Prefill: save the `member` page with a browser filter and sort, then open a Member's bare address. The address gains the configured list state by history replace and the rows match it.
- Explicit Clear: clear the filter. The address keeps the list explicit with `page=1`, and a reload keeps it cleared.
- Back and Forward: Back returns to the bare entry, which rereads and prefills again; Forward returns to the cleared list.
- Renamed Member: rename the Member in the Members list and open it again. The title shows the new name and a search for the new name finds its rows.
- Unknown and invalid: an unknown ID shows the not-found notice in the browser under the page's fallback title, and a non-numeric ID shows the not-found card with its Back to members link.

Screenshots, each at 1440x900:

- The built-in Member page, compared by eye with the same address on main.
- A Member page whose stored definition puts its controls widget in the header band, sets `fill: false` and adds a `markdown` widget before the browser and a compact preview bound to the shell after it. Capture this one also at 390x844.
- Transactions with a `balances` widget before its browser and a `markdown` widget after it.
- Tags with a `flow_report` before its list and a read-only `account_register` after it.
- The unknown Member address.

- [ ] Screenshots are captured and show no overlap, no missing heading and no page-level error block.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
