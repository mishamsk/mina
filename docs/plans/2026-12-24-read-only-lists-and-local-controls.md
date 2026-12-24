# Plan: Read-only Accounts, Categories, Tags and Members lists with local secondary controls (mina#c57y, part 1 of 2)

## Goal

Part 1 of M13 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md). A page can show Accounts, Categories, Tags and Members lists that edit nothing, each with its own filters, its own request and its own controls widget or none, beside the page's one editor or on a page without one. Every widget that is not its page's primary keeps paging, filters and search for the session and writes nothing to the address (owner decision r:w058.r1, H1). Every heading can be named by a per-widget `title`. Built-in pages look and behave as today. [Part 2](2026-12-24-browse-transactions-table.md) adds read-only Templates and Recurring lists and the `browse` transactions table.

## Constraints

- Decisions already made; do not reopen them.
  - Every connection is an explicit reference in the definition. Nothing depends on position or on sibling widgets, and `primary_widget` keeps meaning only bare URL keys, the editor and entry focus.
  - A page holds at most one editor and it is the primary. An editable list stays on its home page as that page's required primary.
  - Only the primary owns URL keys. The detail key `<widget id>.transaction` is not a control and stays in the address, and URL scope inputs stay readable.
  - No new primary rule: a read-only list may be `primary_widget` on a page without an editor, and then keeps its list's bare URL keys like any primary.
  - Each repeated table names its own `controls` widget or none. One control driving several tables is mina#01py; build none of it.
  - Status and Settings are fixed system pages outside page composition and out of scope.
- Start after PR #77 (mina#vzpg) merges and the PR owner confirms mina#x4vd no longer blocks, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `internal/services/pages/placement.go` holds one `hosts` table with `checkHost`, `admit` and `reject`, and every built-in page but Overview is a host. `checkPlacement` rejects a second editor before it checks composition.
  - `editorKind(kind, config)` is the test behind the editor rule, `show_add`, `fill` and `controls`, and `decodeWidgetTarget` tests `editorListKinds` for the `create` target.
  - The six list decoders in `widgets.go` return `emptyConfig{}`, and the account widgets take `read_only` through `decodeAccountWidgetConfig`.
  - `useWidgetUrl` in `frontend/src/features/widget-url` reads and writes the `URLSearchParams` its caller passes. The six list widgets, `ReferenceToolbar`, the account list filters and `account-register-widget.tsx` are its only callers for control state, and the register is the only widget that can write a prefixed control key today.
  - The Tags, Categories and Members stores hold one list slot each, and each resource hook keeps one module-level generation and current-parameters value. The Accounts store holds the `list` and `unfiltered` charts, with one generation per chart and one current-parameters value for `list`.
  - Every kind but `divider` draws its heading through `WidgetFrame`, the host supplies `WidgetSwitchesContext`, and only the Markdown and SQL widgets call `widgetTitle`.
  - Only a `fill` wrapper sets `--list-min-height` in `widget-host.tsx`, so a filling list keeps its minimum height wherever it sits.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them. A prefixed control key in an old link is simply ignored.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Simplify, keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Add no generic list store, no shared resource hook across the four kinds and no second read-only component per list.
- Files this PR changes:
  - `internal/services/pages/{widgets.go,placement.go,decode.go,pages.go,PACKAGE.md}`.
  - `api/openapi.yaml`, `api/client-surfaces.yaml` where it restates these rules, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/read_only_lists_test.go`, the title cases in `page_header_test.go`, and the existing assertions named under [Task 1](#task-1-the-contract-takes-read-only-categories-tags-and-members-lists) and [Task 4](#task-4-read-only-accounts).
  - `frontend/src/features/widget-url/*`, `frontend/src/store/{widgets,tags,categories,members,accounts,index}.ts` and `frontend/src/models/page-definition.ts`.
  - `frontend/src/features/{accounts,categories,tags,members}/`: the list widget, its page content or tree, its toolbar and filters, its resource hook, and the callers of that hook's refresh in its side panel. In `accounts` also `account-register-widget.tsx`, only its paging state.
  - `frontend/src/features/reference/reference-toolbar.tsx`, and in `frontend/src/features/{templates,recurring}/` only the list widget's switch to the shared control parameters.
  - `frontend/src/features/widget-frame/*`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/features/layout-widgets/markdown-widget.tsx` and `frontend/src/features/sql-widget/sql-widget.tsx`, for titles.
  - New `frontend/tests/e2e/read-only-lists.spec.ts`, the paging assertions in `account-widgets.spec.ts`, and the fixtures in `layout-widgets.spec.ts` and `custom-pages.spec.ts` that name an id-derived heading.
  - The docs listed below.
- Do not change `frontend/src/features/ledger/*`, `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/page-definitions/*` or `frontend/src/features/overlay-focus/*`. If a rule here cannot land without one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the switches bullet (`title`, and which widgets take `show_add`), the editor sentences, the account bullet's "each register pages under its own widget URL keys", the controls bullet's "and URL keys", the session-state bullet, the two URL bullets that give other widgets `<widget id>.<name>`, and one sentence that a management list keeps one request slot per widget.
  - `docs/webui-design.md`: under Stored list and detail pages what a read-only list shows and omits; the Shareable state and management-list default bullets, so URL state is the primary's and other widgets keep theirs for the session; the Markdown and SQL heading sentences; one sentence for widget titles.
  - `internal/services/pages/PACKAGE.md`, and only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `widget-url`, `widget-frame`, `widget-host`, `store`, `models`, `accounts`, `categories`, `tags`, `members`, `reference`, `layout-widgets` and `sql-widget`.
  - `PROJECT_STATE.md` belongs to part 2.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md` and total about 190 lines: Go app tests for the new contract rules and one browser journey. No per-case UI tests, and nothing for injected, delayed or unrealistic failures. The journey runs on a custom page, because browser specs share one server and a built-in override would disturb them.
- Size is about 1,140 non-generated lines added or rewritten: about 800 for Tasks 1 to 3, 220 for Task 4 and 120 for Task 5.
- Stop rule (PR-owner decision): the pull request stays within about 1,050 lines, not counting Task 5. Before Task 4, total the insertions in non-generated files. If they plus about 220 would pass 1,050, skip Task 4, tell the PR owner and say so in the pull request; part 2 then runs Task 4 as written here. Tasks 1 to 3 accept nothing that cannot render without Task 4.

## Rules this PR lands

### Read-only lists in the contract

- `read_only` is an optional boolean beside the filters in the `category_list`, `tag_list` and `member_list` configurations, and in `account_list` with [Task 4](#task-4-read-only-accounts). Omitted or `false` is the editable list. It is stored as written. A kind that does not take it yet keeps today's rules and messages.

| Widget | Editor | Where | `show_add` and `create` target | `controls` and `fill` | `show_header`, `title`, `width` |
| --- | --- | --- | --- | --- | --- |
| Editable list | yes | only its home page, once, as the primary | yes | yes | as today |
| Read-only list | no | every page, any number, in the read-only set | rejected | yes | as any read-only widget on that page |

- Capability decides, not kind: `editorKind` is false for a list whose configuration sets `read_only`. The editor rule and `show_add` follow it, and the `create` target needs a management list that is an editor. `controls` and `fill` follow the kind, so both list forms take them.
- Each home page requires one editable list of its kind, so a read-only list never fills that slot whatever its position. Its `holds` text reads `exactly one editable <kind> widget`, and a page left without it is reported at `widgets` as today.
- The second-editor check still runs first and keeps its message. An editable list that passes it but sits where its page does not require it is reported at `widgets[i].config.read_only`: `must be true; an editable <kind> belongs only to page "<home>"`, on every page.
- `show_add` on a read-only list is rejected at `widgets[i].show_add`, and a header `create` action naming one at `header.action.target.widget`; both messages name the widget as `a read-only <kind>` through `describeKind`.
- A read-only list takes no scope binding, as lists take none today.
- A page without an editor may name a read-only list as `primary_widget` under the existing rule that it names a widget on the page.

### Local controls

- `widget-url` owns the one switch between the address and session state. No widget kind tests whether it is primary.
- It gives a widget its control parameters, a setter that takes a value or an updater, and a reader of the current value for event handlers. For the page's primary these are the router's search parameters. For every other widget they are a `URLSearchParams` value held in `store/widgets.ts` under `widgetStateKey(pageId, widgetId)`.
- `read` and `write` stay the one code path for both: an absent parameter means the configured default, a present one wins, and a value equal to its default is removed.
- Session parameters start empty, so the widget starts from its configuration, and they are gone on reload. A widget bound to its page's entity also drops them when the page is left or shows another entity, as an entity-bound flow report does.
- A widget that is not primary neither reads nor writes `<widget id>.<name>` control keys in the address, and its control changes add no history entry. `key("transaction")` is unchanged and still names the detail key in the address.
- Every caller switches to it for control state and drops `useSearchParams`, `window.location.search` and `readLiveSearchParams()` for that purpose: the six list widgets, `ReferenceToolbar`, the account list toolbar and filters, the category intent control and the register's `page` and `pageSize`. Templates and Recurring are always primary in this PR, so they behave as before.

### One request slot per list widget

- The Tags, Categories and Members stores keep one list slot per widget, keyed by `widgetStateKey(pageId, widgetId)`, with the fields the single slot has today. With Task 4 the Accounts `list` chart is keyed the same way and `unfiltered` stays shared.
- Each slot has its own generation and current parameters. Two lists of one kind with different filters never cancel, overwrite or reload each other, and Retry repeats only its widget's read.
- A mutation refresh or invalidation reloads every loaded slot of its kind with that slot's own parameters and bootstraps none. No caller passes a filter into a refresh: the Members refresh loses its `includeHidden` override, and the Members editor keeps its own decision to close after hiding a member.
- Callers outside the four list features keep the calls they make today.

### What a read-only list shows

- The same rows, columns, balances, indicators, search and filters as the editable list, following its own configuration. A hidden entity it includes keeps its hidden indicator.
- Row links stay: an Account row opens its register and a Category, Tag or Member row opens its page. Row focus, arrow keys, search shortcut routing, the skeleton and the error with Retry are the editable list's.
- It offers no write: no add button, no create command, no row actions (edit, hide or unhide, delete, move or restructure, add child), no side panel, no restructure dialog, and an empty state without a create action. It registers no shortcut for an action it lacks.
- One component per kind: the widget omits the edit callbacks and its content draws an action only when given one.
- No fixed DOM id repeats when a list does: ids come from `useId` or the widget id.
- On phones each table's row is its own group in the Controls sheet under the widget's title, as today.

### Titles

- `title` is an optional widget field beside `show_header`, outside `config`, on every kind but `divider`: nonblank plain text through the existing `plainText` check. It is stored as written.
- A widget's heading is its `title` when set and otherwise its kind's default, which is the heading the kind draws today. Markdown's default becomes `Notes` and SQL's `Report`; both stop deriving it from the widget id.
- One path: the host passes `title` in `WidgetSwitchesContext`, and `WidgetFrame` draws it in place of the kind's `title` and rich `heading`. The same text names the section when the heading is hidden and labels the widget's group in the phone Controls sheet.
- A kind that names something else after its heading, the SQL widget's table and trend, reads the effective title from one hook in `widget-frame`. `widgetTitle` is deleted.
- This task is isolated so the owner can swap its design: nothing in Tasks 1 to 4 depends on it.

### Contract text

- Each list configuration schema that takes `read_only` documents it as `AccountSummaryWidgetConfig` does, and its widget description says an editable list is its home page's primary while a read-only one sits on any page.
- `PageDefinition` and the `pages put` MCP description state editors by capability and the read-only set with read-only lists in it. `PageWidgetShowAdd` says only an editable list or the full browser takes it.
- `PageWidgetControls` and `AccountRegisterPageWidget` stop promising URL keys to every table: only the primary's control state is in the address.
- With Task 5, one shared `PageWidgetTitle` schema is referenced by every widget schema but the divider's, and the `MarkdownPageWidget` and SQL widget descriptions stop naming the widget id as their heading.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the [read-only list rules](#read-only-lists-in-the-contract) and [titles](#titles), and every built-in default still round-trips.
- [ ] Two lists of one kind with different filters sit on one page, each loading its own rows, and neither offers a write action when read-only.
- [ ] A control change in a widget that is not primary changes only that widget, leaves the address unchanged and is gone after a reload, while a primary's URL state behaves as on main.
- [ ] Built-in pages look as on main at 1440x900.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): repeat read-only lists and keep secondary controls out of the address`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion and fixture it changed with the rule that changed it, and the Task 6 manual checks with their results.
  - It names the `account-widgets.spec.ts` change: a read-only register no longer puts paging in the address.
  - It says whether read-only Accounts landed or moved to part 2.
  - It states `UI impact: yes` and attaches the Task 6 screenshots, served by `just ui-evidence 18099` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: The contract takes read-only Categories, Tags and Members lists

Land the [read-only list rules](#read-only-lists-in-the-contract) and their [contract text](#contract-text) for the three kinds in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md` and the list configuration types in `frontend/src/models/page-definition.ts`. The pull request merges as a whole; until Task 3 a stored read-only list still renders as editable.

Add `internal/apptest/runtime/read_only_lists_test.go`, reusing the page helpers in `pages_test.go` and `requireRejections` in `report_pages_test.go`, with only:

- Round trips, each read back identical with no notices:
  - A custom page whose `primary_widget` is a read-only `tag_list` naming its own `controls` widget, followed by a second read-only `tag_list` with other filters and no controls, a read-only `category_list` and a filling read-only `member_list`.
  - `tags` with its default editable list and controls widget, a read-only `tag_list` with a filter and a read-only `category_list` after them.
- Rejections, each naming its field:
  - An editable `tag_list` on a custom page, at `widgets[0].config.read_only`.
  - `tags` whose only `tag_list` is read-only, at `widgets`.
  - `show_add` on a read-only list.
  - A header `create` action naming a read-only list.

Existing assertions whose message changes, edited only in their fragment and named in the PR:

- `native_pages_test.go` "wrong primary list" and `report_pages_test.go` "editor": `config.read_only: must be true`.
- `member_pages_test.go` "full browser for the list": `holds exactly one editable member_list widget`.

- [ ] Tests added here stay near 80 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit read-only Categories, Tags and Members lists on every page`.

### Task 2: Widgets that are not primary keep their controls for the session

Land [local controls](#local-controls): the switch in `widget-url`, the session parameters in `store/widgets.ts`, and every caller named there. Update the docs and package docs that state URL and session rules.

Edit `frontend/tests/e2e/account-widgets.spec.ts` only where it asserts a read-only register's prefixed paging keys: set the page size through its control, page forward, and expect the next rows with no `page` or `pageSize` key of that widget in the address. Its detail-key assertions stay.

- [ ] Every primary's URL state behaves as on main; existing browser specs pass with only that edit.
- [ ] No widget kind tests whether it is primary, and nothing writes `<widget id>.<name>` except the detail key.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): keep controls of widgets that are not primary out of the address`.

### Task 3: Three lists render read-only, each with its own request

Land [one request slot per list widget](#one-request-slot-per-list-widget) and [what a read-only list shows](#what-a-read-only-list-shows) for Tags, Members and Categories. Update the docs and package docs named in [Constraints](#constraints).

Add `frontend/tests/e2e/read-only-lists.spec.ts` with one journey:

- Set up through the API: tags under a `Trip` group, one of them hidden, and one tag outside it. Save a custom page with two read-only `tag_list` widgets, each naming its own `controls` widget: the first configured with search `Trip`, the second with hidden tags included.
- The first list shows the visible trip tags and neither the hidden one nor the outside one. The second shows the hidden tag with its indicator. Neither offers an add button or row actions.
- Typing in the first list's search narrows only that list, and the address gains no query.
- After a reload the first list's search is its configured `Trip` again.
- A row's link opens that tag's page.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] The editable lists on their home pages behave as before; existing browser specs pass unchanged.
- [ ] Tests added in Tasks 1 to 3 stay near 160 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): render read-only lists with per-widget filters and requests`.

### Task 4: Read-only Accounts

Apply the [stop rule](#constraints) first. Then land the same four rule sections for `account_list` as one unit: `read_only` in its configuration and schema with regenerated outputs, the `accounts` home page requiring its editable list, the `list` chart keyed per widget, and the read-only tree, toolbar and empty state. Update `internal/services/pages/PACKAGE.md`, the `accounts` and `store` package docs and the sentences in `docs/webui-design.md` that list the read-only kinds.

Add a filling read-only `account_list` with a type filter to the custom-page round trip in `read_only_lists_test.go`. Edit only the fragment of `native_pages_test.go` "misplaced editor" and `account_pages_test.go` "editor off its home page" to `config.read_only`, and name them in the PR.

- [ ] The Accounts page behaves as before, and the account pickers and summaries that read the `unfiltered` chart are unchanged.
- [ ] Tests added here stay near 10 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit and render read-only Accounts lists`.

### Task 5: A widget can name its heading

Land [titles](#titles) and their contract text: `Widget.Title` and its check in `internal/services/pages/`, the shared OpenAPI schema with regenerated outputs, the model type, the host and `WidgetFrame`, and the Markdown and SQL widgets. Update `docs/webui-design.md`, the switches bullet in `docs/frontend-architecture.md`, `internal/services/pages/PACKAGE.md` and the `widget-frame`, `layout-widgets` and `sql-widget` package docs.

Add to `page_header_test.go` only: a round trip of a list and a Markdown note each with a `title`, and rejections of a blank `title` and of `title` on a divider. Give the fixtures in `layout-widgets.spec.ts` and `custom-pages.spec.ts` a `title` equal to the heading they assert, and name them in the PR.

- [ ] Every kind's default heading is what it draws on main, except Markdown and SQL.
- [ ] Tests added here stay near 20 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): name a widget's heading with a title field`, containing only this task.

### Task 6: Prove the pages and open the pull request

Serve demo data with `just ui-evidence 18099`. Save scratch definitions, and any tag the scenarios need, through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- Renaming a tag in the Tags editor updates a read-only Tags list on the same page without a reload.
- Two read-only Accounts lists with different type filters on one page: changing one list's filter leaves the other's rows and balances alone, and after a transaction is saved from the entry modal both show the new balances under their own filters. Skip it when Task 4 moved.
- A read-only list set as `primary_widget` on a custom page writes its bare `q` to the address and keeps it across a reload.
- Changing a secondary list's filter and pressing Back leaves the page rather than undoing the filter.
- `/` focuses the search of the list that holds focus, and arrow keys and Enter work on a read-only list's rows.

Screenshots, each at 1440x900:

- The built-in Tags page, compared by eye with main.
- Tags with its editor, a read-only Tags list of non-hidden trip tags named by `title`, and a read-only Categories list beside them.
- A custom page with two read-only Tags lists with different filters, each under its own controls widget, a filling read-only Accounts list and a read-only Members list. Capture it again after searching in one list, and at 390x844 with the Controls sheet open. Without Task 4, a filling Members list takes the Accounts list's place.
- Transactions with a read-only account register after its browser, paged forward.
- A Markdown note and a SQL widget with a `title`, beside the same two without one.

- [ ] Screenshots are captured and show no overlap, no missing heading, no page-level error block, and a filling list that keeps its minimum height.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
