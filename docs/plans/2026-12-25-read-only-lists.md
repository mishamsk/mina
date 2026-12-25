# Plan: Read-only forms of the six management lists (mina#c57y, part 3 of 5)

## Goal

Part 3 of M13 in the pages program, after [part 1](2026-12-25-keyed-list-read.md), which gives every list its own request, and [part 2](2026-12-25-local-controls.md), which gives widgets that are not primary session controls. Accounts, Categories, Tags, Members, Templates and Recurring lists gain a read-only form: a page can show any number of them, each with its own filters and its own controls widget or none, beside the page's one editor or on a page without one. A read-only list edits nothing. Built-in pages look and behave as on main.

[Part 4](2026-12-25-previews-one-read.md) gives transaction previews one read, and [part 5](2026-12-24-browse-transactions-table.md) adds the `browse` transactions table.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: every connection is an explicit reference in the definition. Nothing depends on position, siblings or page id, and `primary_widget` means only the bare URL keys, the page's one editor and entry focus.
  - r:w058.r1 (H1): read-only forms of all six management lists beside one editable primary; editors are counted by capability; a read-only list offers no write action.
  - r:xhxq.r1: each table names its own `controls` widget or none. One control driving several widgets is mina#01py; build none of it.
  - r:epmr.r1: a page needs only one widget and the editor rule. No page requires a read-only widget, and none forbids one.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- An editable list off its home page is mina#t3wh. `editorHomes` stays as it is here.
- Start after parts 1 and 2 merge, on a branch from origin/main. First confirm these shapes as merged; if one is missing or materially different, stop and report to the PR owner before writing code.
  - Each kind has one row in `widgetKinds` (`internal/services/pages/widgets.go`) with `takes`, `editor`, `create`, `needsScope`, `readOnly`, `label` and, for `transactions`, `forms`. The decoder resolves a widget's row once and every placement rule asks the row. `readOnly` is set only on the two account widgets and means the kind takes `config.read_only`, which must be true unless the widget follows its page.
  - `editorHomes` in `placement.go` is the one table keyed by page id, and the six list decoders return an empty configuration.
  - `internal/services/pages/PACKAGE.md` owns the binding and placement rule as a table by kind, and the contract states it once, in the `PageWidgetScope` and `PageDefinition` descriptions.
  - The page types the frontend uses come from the generated client; `frontend/src/models/page-definition.ts` holds only UI-owned shapes.
  - Every list reads through the keyed resource in `frontend/src/store/widgets.ts`, with one refresh shared by the six kinds, and takes its control parameters from `widget-url`.
  - The Recurring list's search input has a fixed DOM id, its rows carry `definition-<id>` ids and it resolves the `#definition-<id>` address.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- One component per list kind renders both forms. Add no second read-only component and no per-kind condition outside `widgetKinds`.
- Files this PR changes:
  - `internal/services/pages/{widgets.go,placement.go,decode.go,PACKAGE.md}`.
  - `api/openapi.yaml`, `api/client-surfaces.yaml` only for the `read_only` syntax in the `pages put` text, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/read_only_lists_test.go`, and the existing assertions named under [Task 1](#task-1-the-contract-takes-read-only-lists).
  - In `frontend/src/features/{accounts,categories,tags,members,templates,recurring}/`: the list widget, its page content or tree, its toolbar and its empty state.
  - `frontend/src/features/reference/reference-tree.tsx`, only so a tree without row actions draws no actions column.
  - New `frontend/tests/e2e/read-only-lists.spec.ts`.
  - The docs listed below.
- Do not change `frontend/src/features/ledger/*`, `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/page-definitions/*`, `frontend/src/features/overlay-focus/*`, `frontend/src/features/widget-url/*`, `frontend/src/store/*`, or the account summary and register widgets. If a rule here cannot land without one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `internal/services/pages/PACKAGE.md`: the rule's table gains the read-only list.
  - `docs/webui-design.md`, under Stored list and detail pages: what a read-only list shows and omits.
  - `docs/frontend-architecture.md`, Pages and Widgets: the switches bullet, for which widgets take `show_add`, and the editor sentences.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `accounts`, `categories`, `tags`, `members`, `templates` and `recurring`.
  - `PROJECT_STATE.md` belongs to part 5.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md` and total about 190 lines: Go app tests for the new contract rules and one browser journey. No per-case UI tests, and nothing for injected, delayed or unrealistic failures.
- Size is about 800 non-generated lines added or rewritten. If the work heads past about 1,000, stop and tell the PR owner.

## Rules this PR lands

### The contract

- `read_only` is an optional boolean in the configuration of each of the six list kinds, and their rows in `widgetKinds` say so. Omitted or `false` is the editable list. It is stored as written.
- The `readOnly` column changes meaning, since an editor kind now takes it: it says only that the kind takes `config.read_only`. What an editable widget of such a kind needs follows from its row's `editor`: the editor rule when it is one, and following its page when it is not, as the account widgets do today.
- One rule for every kind that takes `read_only`: a widget whose configuration sets it is not an editor, offers no create command and takes no `show_add`. The decoder applies it where it resolves the widget's row, so every later check reads the resolved facts and none tests `read_only` itself. For the account widgets the rule changes nothing.
- The row keeps the kind's own facts and the resolved widget carries its own. The rule that a writable widget must follow its page reads the row, where a list is an editor, so it never reaches a list. `profile()` and the role guard read the resolved widget, so a read-only list never meets a role's need for an editor.

| Widget | Editor | Where | `show_add` and the `create` target | `controls`, `fill`, `title`, `show_header`, `width` |
| --- | --- | --- | --- | --- |
| Editable list | yes | its home page, once, as the primary | yes | yes |
| Read-only list | no | any page, any number | rejected | yes |

- The editor rule is unchanged and now reads the resolved row: one editor per page, as its primary, on its home page.
  - A home page left without its editor is reported at `widgets`, and its `holds` text reads `one editable <label> widget`.
  - An editable list on a page that is not its home is reported at `widgets[i].config.read_only`: `must be true on page "<id>"`. The older `kind is not allowed` message no longer applies to a list.
  - The order is: a second editor, then an editable list off its home page, then a home page left without its editor. The second-editor check keeps its message.
- `show_add` on a read-only list is rejected at `widgets[i].show_add`, and a header `create` action naming one at `header.action.target.widget`. Both name the widget as `a read-only <label>`.
- A read-only list takes no scope binding, as lists take none today.
- A page without an editor may name a read-only list as `primary_widget`, under the existing rule that it names a widget on the page. It then owns its list's bare URL keys like any primary.

### What a read-only list shows

- The same rows, columns, indicators, search and filters as the editable list, following its own configuration. A hidden entity it includes keeps its hidden indicator. An Accounts list shows its balances.
- A row that opens a page still does: a Category, Tag or Member row opens its page and an Account row its register. Templates and Recurring rows open only an editor, so in a read-only list they are inert.
- Row focus, arrow keys, search shortcut routing, the skeleton and the error with Retry are the editable list's.
- It offers no write: no add button, no create command, no row action, no actions column, no side panel, no restructure dialog, and an empty state without a create action. It registers no shortcut for an action it lacks.
- An inert Templates or Recurring row keeps arrow-key traversal and shows nothing that promises an action: no pointer cursor and no activation on Enter or click.
- One component per kind: the widget omits the edit callbacks and its content draws an action only when given one.
- A read-only Recurring list never resolves a definition address, and its rows carry no `definition-<id>` DOM id, so that id stays unique on a page that also holds the editor.
- No fixed DOM id repeats when a list does: ids come from `useId` or the widget id, the Recurring search input included.
- On phones each table's row is its own group in the Controls sheet under the widget's heading, as today.

### Contract text

- The six list configuration schemas document `read_only` as `AccountSummaryWidgetConfig` does.
- The `PageDefinition` description states the editor rule by capability: an editable list or a full browser. `PageWidgetShowAdd` says only an editor takes it.
- The rule's table in `internal/services/pages/PACKAGE.md` gains the read-only list. Per-kind widget descriptions and the `pages put` text restate no rule; the `pages put` text shows the `{"read_only":true}` syntax beside the lists.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly [the contract](#the-contract), and every built-in default still round-trips.
- [ ] Two lists of one kind with different filters sit on one page, each loading its own rows, and a read-only one offers no write action.
- [ ] The editable lists on their home pages behave as on main, Recurring definition addresses included, and existing browser specs pass unchanged.
- [ ] Built-in pages look as on main at 1440x900.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): repeat read-only management lists on any page`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed with the rule that changed it, and the Task 3 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 3 screenshots, served by `just ui-evidence <free port>` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths.

## Tasks

### Task 1: The contract takes read-only lists

Land [the contract](#the-contract) and its [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`. The pull request merges as a whole; until Task 2 a stored read-only list still renders as editable.

Add `internal/apptest/runtime/read_only_lists_test.go`, reusing the page helpers in `pages_test.go` and `requireRejections` in `report_pages_test.go`, with only:

- Round trips, each read back identical with no notices:
  - A custom page whose `primary_widget` is a read-only `tag_list` naming its own `controls` widget, followed by a second read-only `tag_list` with other filters and no controls, and one read-only list of each other kind, the `account_list` filling and filtered by type.
  - `transactions` with its default browser and controls widget, then a read-only `tag_list` searching `Trip`.
  - `recurring` with its default editable list, then a read-only `recurring_list`.
- Rejections, each naming its field:
  - An editable `tag_list` on a custom page, at `widgets[0].config.read_only`.
  - `tags` whose only `tag_list` is read-only, at `widgets`.
  - `show_add` on a read-only list.
  - A header `create` action naming a read-only list.

Existing assertions whose message changes, edited only in their fragment and named in the PR:

- Every row that expects `<list kind> is not allowed on page` for a list off its home page, and every row that quotes a home page's `holds` text.
- In `native_pages_test.go` `TestNativePageCompositionRejectsMisplacedWidgetsAndSecondEditors`: "misplaced editor", an `account_list` on Overview, which expects `widgets[0].kind`, and "wrong primary list", a `category_list` on Accounts, which expects `widgets[0]: is not allowed`. Both now fail at `widgets[0].config.read_only`.

- [ ] Tests added here stay near 90 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit read-only management lists on every page`.

### Task 2: The six lists render read-only

Land [what a read-only list shows](#what-a-read-only-list-shows) in the six features. Update the docs and package docs named in [Constraints](#constraints).

Add `frontend/tests/e2e/read-only-lists.spec.ts` with one journey, the page the roadmap names: trip tags beside the transactions a household is browsing.

- Set up through the API: tags under a `Trip` group, one of them hidden, one tag outside it, and a few spends. Save `transactions` with its default browser and controls widget, then two read-only `tag_list` widgets, each naming its own `controls` widget: the first configured with search `Trip` and hidden tags left out, the second with hidden tags included.
- The first list shows the visible trip tags and neither the hidden one nor the outside one. The second shows the hidden tag with its indicator. Neither offers an add button or row actions.
- Typing in the first list's search narrows only that list: the second list and the browser's rows stay, and the address gains no query.
- After a reload the first list's search is its configured `Trip` again.
- A row's link opens that tag's page.
- Scope locators by `data-widget-id`; the journey waits only on visible results.

- [ ] Tests added in Tasks 1 and 2 stay near 190 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): render read-only management lists`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions, and any tag the scenarios need, through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- Renaming a tag in the Tags editor updates a read-only Tags list on the same page without a reload, and hiding a member updates a read-only Members list under that list's own hidden filter.
- Two read-only Accounts lists with different type filters on one page: changing one list's filter leaves the other's rows and balances alone, and after a transaction is saved from the entry modal both show the new balances.
- A read-only Recurring list beside the editor on Recurring: a `#definition-<id>` address still opens the editor's row, and Cancel on a definition's row in the editable list removes it from the read-only list.
- A read-only Templates list offers no Use, edit, move or delete.
- A read-only list set as `primary_widget` on a custom page writes its bare `q` to the address and keeps it across a reload.
- `/` focuses the search of the list that holds focus, and arrow keys work on a read-only list's rows. Enter opens a row that has a page to open and does nothing on an inert Templates or Recurring row.

Screenshots, each at 1440x900:

- The built-in Tags, Accounts and Recurring pages, compared by eye with main.
- Transactions with its browser and a read-only Tags list of non-hidden trip tags named by `title`.
- A custom page with two read-only Tags lists with different filters, each under its own controls widget, a read-only Categories list, two read-only Accounts lists with different type filters and a filling read-only Members list. Capture it again after searching in one list, and at 390x844 with the Controls sheet open.
- Recurring with its editor and a read-only Recurring list after it, and a custom page with read-only Templates and Recurring lists.

- [ ] Screenshots are captured and show no overlap, no missing heading, no page-level error block and no write action on a read-only list.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
