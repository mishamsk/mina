# Plan: Read-only Accounts, Templates and Recurring lists (mina#c57y, part 2 of 3)

## Goal

Part 2 of M13 in the pages program, after [part 1](2026-12-24-read-only-lists-and-local-controls.md), which owns the read-only list rules and local controls this plan applies. Accounts, Templates and Recurring gain the read-only list form, so all six management lists can repeat on any page with their own filters and requests. Built-in pages look and behave as today. [Part 3](2026-12-24-browse-transactions-table.md) adds the `browse` transactions table.

## Constraints

- Decisions already made; do not reopen them.
  - Part 1's decisions stand: explicit references only, one editor per page and it is the primary, an editable list stays on its home page, only the primary owns URL keys, no new primary rule, each table names its own `controls` widget or none, and Status and Settings are out of scope.
  - This PR adds kinds to part 1's rules and no rule of its own.
- Start after part 1's pull request merges, on a branch from origin/main. First confirm these shapes as merged; if one is missing or materially different, stop and report to the PR owner before writing code.
  - The pages contract decides editors by capability for `category_list`, `tag_list` and `member_list`: `editorKind` is false for a list whose configuration sets `read_only`, their home pages require an editable list, an editable one elsewhere is reported at `widgets[i].config.read_only`, and `describeKind` names `a read-only <kind>`. The rule is written once over the kinds that take `read_only`.
  - `account_list`, `template_list` and `recurring_list` do not take `read_only` yet and keep the older messages off their home pages.
  - A read-only Tags, Categories or Members list is its editable component without the edit callbacks, and each of those stores keeps one slot per widget keyed by `widgetStateKey(pageId, widgetId)`, refreshed with its own parameters.
  - Every list widget and the register take their control parameters from `widget-url`, which gives a widget that is not primary session state.
  - The Accounts store holds the `list` and `unfiltered` charts, with one generation per chart and one current-parameters value for `list`.
  - The Recurring resource keeps one module-level load generation and one mounted refresh callback, its search input has a fixed DOM id, its rows carry `definition-<id>` ids, and its row actions refresh through the widget's own resource. A Templates list reads its filtered rows per widget.
  - A widget's heading comes through `WidgetFrame` from its `title` or its kind's default. If part 1 landed another heading design, use it as it stands.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Simplify, keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Add no generic list store, no shared resource hook across kinds and no second read-only component per list.
- Files this PR changes:
  - `internal/services/pages/{widgets.go,placement.go,PACKAGE.md}`, and `decode.go` only where part 1 names the kinds that take `read_only`.
  - `api/openapi.yaml`, `api/client-surfaces.yaml` where it restates these rules, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - `internal/apptest/runtime/read_only_lists_test.go` and the existing assertions named under [Task 1](#task-1-read-only-accounts) and [Task 2](#task-2-read-only-templates-and-recurring).
  - `frontend/src/store/{accounts,index}.ts` and `frontend/src/models/page-definition.ts`.
  - `frontend/src/features/accounts/`: the list widget, its tree, its toolbar and filters, its resource hook, and the callers of that hook's refresh in its side panel.
  - `frontend/src/features/templates/{template-list-widget.tsx,templates-page-content.tsx}` and `frontend/src/features/recurring/{recurring-list-widget.tsx,recurring-page-content.tsx,use-recurring-definitions-resource.ts}`.
  - The docs listed below.
- Do not change `frontend/src/features/ledger/*`, `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/page-definitions/*`, `frontend/src/features/overlay-focus/*`, `frontend/src/features/widget-url/*`, `frontend/src/features/widget-frame/*`, the account summary and register widgets, or any Category, Tag or Member file. Callers outside the three features keep the refresh calls they make today. If a rule here cannot land without one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/webui-design.md`, under Stored list and detail pages: the read-only list sentences name all six lists, and say what Accounts, Templates and Recurring rows do.
  - `docs/frontend-architecture.md`, Pages and Widgets: only where part 1's sentences name three lists.
  - `internal/services/pages/PACKAGE.md`, and only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `accounts`, `templates`, `recurring`, `store` and `models`.
  - `PROJECT_STATE.md` belongs to part 3.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md` and total about 30 lines of Go app tests for the new contract rules. Add no browser journey: part 1's covers the read-only list form, and what differs per kind is in the Task 3 manual checks. Nothing for injected, delayed or unrealistic failures.
- Size is about 400 non-generated lines added or rewritten: about 220 for Task 1 and 180 for Task 2. If the work heads past about 1,000, stop and tell the PR owner.

## Rules this PR lands

### The contract

- `account_list`, `template_list` and `recurring_list` take `read_only` under part 1's rules with no new case: editor by capability, `show_add` and the `create` target rejected, `controls` and `fill` taken, any number on any page in the read-only set.
- `accounts`, `templates` and `recurring` each require one editable list of their kind, with `holds` reading `exactly one editable <kind> widget`.
- An editable list of any of the six kinds where its page does not require it is reported at `widgets[i].config.read_only`, so the older `is not allowed` and `kind` messages no longer apply to a list.

### Read-only Accounts

- The Accounts `list` chart keeps one slot per widget, keyed by `widgetStateKey(pageId, widgetId)`, each with its own generation and current parameters. `unfiltered` stays shared.
- A mutation refresh or invalidation reloads every loaded `list` slot with that slot's own parameters and bootstraps none. No caller passes a filter into a refresh.
- A read-only Accounts list shows the tree's rows, balances, indicators, search and its type, hidden and zero-balance filters, following its own configuration. A row opens its register.
- It offers no create, edit, hide, restructure or delete, no side panel, and an empty state without a create action. It registers no shortcut for an action it lacks.
- One component: the widget omits the edit callbacks the tree already takes as optional.

### Read-only Templates and Recurring

- A read-only Templates list shows the list's rows and search. It offers no Use, Create recurring, edit, move or delete and no add button, and its rows are inert: a template has no page to open.
- A read-only Recurring list shows the list's rows and search. It offers no row actions and no add button, its rows are inert, and it registers no shortcut for opening a definition.
- Fragment links stay with the editor: a read-only Recurring list ignores `#definition-<id>` and its rows carry no `definition-<id>` DOM id, so the id stays unique on a page that also holds the editor.
- Each Recurring list has its own search input id and its own load generation. Every Recurring mutation, the editor's row actions included, refreshes every mounted Recurring list with that list's own search, and Retry repeats only its own read.
- When a refresh removes the focused row, focus moves to that list's own search, not the first one on the page.
- Templates lists already read per widget.

### Contract text

- The three list configuration schemas document `read_only` as part 1's do.
- The `AccountListPageWidget`, `TemplateListPageWidget` and `RecurringListPageWidget` descriptions say an editable list is its home page's primary while a read-only one sits on any page.
- `PageDefinition` and the `pages put` MCP description name all six lists where part 1 named three.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the rules above, and every built-in default still round-trips.
- [ ] Two read-only Accounts lists with different filters on one page each load their own rows and balances.
- [ ] Read-only Accounts, Templates and Recurring lists offer no write action, and the editable lists behave as before, including Recurring fragment links.
- [ ] Built-in pages look as on main at 1440x900, and existing browser specs pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): admit and render read-only Accounts, Templates and Recurring lists`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), every existing assertion it changed with the rule that changed it, and the Task 3 manual checks with their results.
  - It states `UI impact: yes` and attaches the Task 3 screenshots, served by `just ui-evidence 18099` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Read-only Accounts

Land [the contract](#the-contract) for `account_list` and [read-only Accounts](#read-only-accounts) as one unit: `read_only` in its configuration and schema with outputs regenerated by `just openapi` and `just frontend-openapi`, the model type, the `list` chart keyed per widget, and the read-only tree, toolbar and empty state. Update `internal/services/pages/PACKAGE.md`, `docs/webui-design.md` and the `accounts`, `store` and `models` package docs.

Add a filling read-only `account_list` with a type filter to the custom-page round trip in `read_only_lists_test.go`. Edit only the fragment of `native_pages_test.go` "misplaced editor" and `account_pages_test.go` "editor off its home page" to `config.read_only`, and name them in the PR.

- [ ] The Accounts page behaves as before, and the account pickers and summaries that read the `unfiltered` chart are unchanged.
- [ ] Tests added here stay near 10 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit and render read-only Accounts lists`.

### Task 2: Read-only Templates and Recurring

Land [the contract](#the-contract) for `template_list` and `recurring_list` and [read-only Templates and Recurring](#read-only-templates-and-recurring) in the two features, with regenerated outputs and model types. Update `internal/services/pages/PACKAGE.md`, `docs/webui-design.md`, `docs/frontend-architecture.md` where it names three lists, and the `templates` and `recurring` package docs.

Extend `read_only_lists_test.go` with only: read-only `template_list` and `recurring_list` widgets added to its custom-page round trip, a `recurring` round trip of its default editable list with a read-only `recurring_list` after it, and one rejection of an editable `template_list` on a custom page. If an existing assertion expects the older message for a Templates or Recurring list off its home page, edit only its fragment and name it in the PR.

- [ ] The editable Templates and Recurring lists behave as before, including Recurring fragment links.
- [ ] Tests added here stay near 20 lines.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): admit and render read-only Templates and Recurring lists`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence 18099`. Save scratch definitions through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- Two read-only Accounts lists with different type filters on one page: changing one list's filter leaves the other's rows and balances alone, and neither change reaches the address.
- After a transaction is saved from the entry modal on that page, both lists show the new balances under their own filters.
- An Accounts row in a read-only list opens that account's register.
- A read-only Recurring list beside the editor on Recurring: `#definition-<id>` still opens the editor's row, and deleting a definition in the editor removes it from the read-only list.
- A read-only Templates list offers no Use, edit, move or delete, and `/` focuses the search of the list that holds focus.

Screenshots, each at 1440x900:

- The built-in Accounts and Recurring pages, compared by eye with main.
- A custom page with two read-only Accounts lists with different type filters, each under its own controls widget, one of them filling. Capture it again at 390x844 with the Controls sheet open.
- Recurring with its editor and a read-only Recurring list after it.
- A custom page with read-only Templates and Recurring lists.

- [ ] Screenshots are captured and show no overlap, no missing heading, no page-level error block, no write action on a read-only list, and a filling list that keeps its minimum height.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
