# Plan: Read-only account widgets beside the account pages' own (mina#b580)

## Goal

Step 6 of the [lego pages design](2026-12-23-lego-pages.md), which owns the contract. The pages contract gains the host-by-host placement and binding mechanism and enables three hosts: `accounts`, `account` and `account_group`. Each keeps the widgets it requires and accepts read-only widgets around them. An editor on a page is that page's primary, stated once and enforced on save. `account_summary` and `account_register` gain `read_only` and can sit, read-only, on Overview, custom pages and the three enabled hosts, bound to an Account by ID or a group by path. Two read-only registers on one page page independently and share the one write-free detail panel. Mutation refresh reloads transaction previews mounted on any loaded page.

## Constraints

- Start only after step 3 (mina#2tm1), step 4 (mina#1c6r) and step 5 (mina#gyz0) have merged to main. Task 1 confirms the shapes this plan relies on.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- Status and Settings are fixed system pages outside page composition and out of scope.
- Hosts not yet enabled keep today's exact rule, messages included: Transactions, Recurring, Categories, Tags, Members, Templates, the four Category and Tag templates and Member. Steps 7 and 8 (mina#55ma, mina#vzpg) enable them.
- Editors stay on their home page as primary until M15, one editor per page.
- Simplify, keep one path per rule, restructure rather than patch, and write no temporal comments.
- Reuse the shared hooks and add no second version of any: `data-widget-id`, `data-widget-primary`, `data-focus-row`, opener capture and restore in `features/overlay-focus`, help-group owners, the one editor guard, the one detail panel with detail keys from `widget-url`, `WidgetFrame` and `useTableEntryFocus`.
- Do not change `frontend/src/pages/page-shell.tsx`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/features/app-shell/*` or `frontend/src/components/mobile-table-controls.tsx`. If a newly accepted definition cannot render correctly without such a change, stop and report what and why to the PR owner.
- Files this PR changes:
  - `internal/services/pages/{decode.go,placement.go,widgets.go,PACKAGE.md}`. In `widgets.go` change only the two account entries, their one decoder and, where their meaning changes, the `widgetKind` field comments.
  - `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated Go, TypeScript, CLI and MCP outputs, which come only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - New `internal/apptest/runtime/account_pages_test.go`.
  - `frontend/src/models/page-definition.ts`, only the two account lines of the widget union.
  - The read-only paths of the account summary and register widget files in `frontend/src/features/accounts/`.
  - `frontend/src/features/ledger/use-transaction-preview-resource.ts`.
  - New `frontend/tests/e2e/account-widgets.spec.ts`.
  - The docs listed below.
- Docs: edit only these, through the `write-package-docs` skill for package docs.
  - The Account bullets of `docs/frontend-architecture.md` and `docs/webui-design.md`, and the "Account and group pages" section of `docs/webui-design.md`.
  - In the shared scope sentence of `docs/frontend-architecture.md`, replace "every widget on it binds" with "each widget it requires binds", if that sentence still says so after the rebase. Change nothing else in shared sentences.
  - The Account bullet of `frontend/src/pages/PACKAGE.md`, only where it becomes false.
  - `internal/services/pages/PACKAGE.md`, the summary and register bullets of `features/accounts/PACKAGE.md`, the preview refresh sentence of `features/ledger/PACKAGE.md`, and the account sentence of `models/PACKAGE.md`.
  - `PROJECT_STATE.md` belongs to a later PR.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Contracts go in Go app tests. Add one browser journey and no test for injected, delayed or concurrent failures.
  - Existing cases in `native_pages_test.go`, `pages_test.go`, `page_scopes_test.go` and `page_header_test.go` are expected to pass unchanged. Edit only an assertion whose rule this PR changes, and name it in the PR. Put new contract tests in the new file.
  - Do not add to `frontend/tests/e2e/custom-pages.spec.ts`.
- Contract PRs merge one at a time in design order; this one merges before mina#55ma.
- Size is about 700 non-generated lines. If the work heads past about 1,000, stop and propose a split to the PR owner.

## Rules this PR lands

### Composition

| Host | Required widgets | Added widgets | Width |
| --- | --- | --- | --- |
| Overview, custom pages | none | the read-only set | full, narrow or wide |
| `accounts` | one `account_list`, the primary, with the controls widget it names as step 4 admits it | the read-only set | full |
| `account`, `account_group` | one `account_summary` and one primary `account_register`, both bound to the shell | the read-only set | full |
| Hosts not yet enabled | today's exact rule | none | today's rule |

- The read-only set is today's Overview and custom kinds plus the account kinds: `balances`, `flow_report`, `month_pulse`, `sql`, compact `transactions` previews, and `account_summary` and `account_register` with `read_only` true. It holds no editor and no `controls` widget; a `controls` widget keeps step 4's rule on every host.
- One table of enabled hosts in `placement.go` names each host's required widgets. Steps 7 and 8 add their hosts to it. Added widgets sit in any order around the required ones.
- An editor, a management list or the full `transactions` browser, is its page's `primary_widget`, and a page holds at most one. One check states this for every page. Because no host admits an editor as an added widget, an editor stays on its home page.
- On an Account or Account group template, an account widget bound to the shell is one of the template's own. The template holds exactly one own summary and one own register, the register primary. Every other account widget on it fixes its entity.
- `read_only` is an optional boolean in both account kinds' `config`. It must be true on every account widget except a template's own summary and register, on every page including Overview and custom pages. Omitted and false are rejected at `widgets[i].config.read_only`. The template's own two may omit it or set it either way, and the frontend honors it.
- Errors keep indexed field paths. A kind a host does not admit keeps the `widgets[i]: is not allowed; …` form. Check each widget before checking the required set, as `pair` does today.

### Bindings

`decode.go` checks only what a kind may bind on its host. Placement checks that a template's required widgets inherit its entity. That one path serves every detail template: the enabled account templates and, unchanged in what they accept and in their messages, the Category, Tag and Member templates.

| Host | Page `scope` | Widget `shell` | Widget `fixed` | Widget `url` | Binding omitted |
| --- | --- | --- | --- | --- | --- |
| Overview, custom | optional, `fixed` or `url`, as today | inherits the page scope when the kind takes its entity | when the kind takes the entity | when the kind takes the entity | the kind's default |
| `accounts` | none | rejected: inherits nothing | when the kind takes the entity | rejected | the kind's default |
| `account`, `account_group` | the declared `url` account scope, as today | when the kind takes an Account; on an account kind it marks the template's own | when the kind takes the entity | rejected | the kind's default |
| Hosts not yet enabled | today's rule | today's rule | today's rule | today's rule | today's rule |

- Kinds take entities as follows.
  - The `transactions` preview takes an Account, Category, Tag or Member. It may now also inherit an Account template's shell.
  - `account_summary` and `account_register` take an Account leaf by ID or a group by path. They have no default, so they always need a binding, and omission is rejected at `widgets[i].scope`.
  - `flow_report` fixes its selection with its selectors and inherits only on a Category or Tag template. `balances`, `month_pulse` and `sql` take no binding.
- Keep today's messages where the rule is unchanged, such as `flow_report cannot inherit account scope` for a shell binding a kind cannot take on a detail template.
- Widget `url` bindings stay on Overview and custom pages, so `checkURLInputs` is unchanged.

### Read-only presentation

- A read-only `account_summary` omits the Feature toggle and keeps everything else it shows.
- A read-only `account_register` passes `readOnly` to `TransactionDetailPanel`, the panel M11's detail key rules share and Category and Tag previews already open read-only. Its detail shows no footer action: no Edit, Duplicate, Split, Delete, lifecycle, expected-review, projection, Create template or Create recurring. Opening rows, walking them, paging, closing detail and the category filter chip keep working.
- Neither widget offers a credit-limit edit or a New transaction action after step 5. If either has one when this PR starts, read-only hides it. Read-only adds no replacement control.
- The register keeps its `WidgetFrame` heading under `show_header`; add no heading of its own.

### Contract text

- Rewrite the placement sentences once, so steps 7 and 8 each append to an item rather than rewrite:
  - The `PageDefinition` description.
  - `PageWidgetScope`.
  - The `FlowReportPageWidget`, `AccountListPageWidget`, `AccountSummaryPageWidget` and `AccountRegisterPageWidget` descriptions.
  - The `pages put` MCP description in `api/client-surfaces.yaml`.
- Use this shape, keeping step 4's `controls` clause:
  1. The Overview and custom kinds.
  2. Each other page's required widgets, full width.
  3. The hosts that also take read-only widgets: Accounts, Account and Account group.
  4. The read-only kinds and the `read_only` rule.
  5. The editor rule: at most one editor per page, and it is the primary.
  6. Where `shell`, `fixed` and `url` apply.
- Two configuration schemas, `AccountSummaryWidgetConfig` and `AccountRegisterWidgetConfig`, each hold an optional `read_only` boolean and say what it hides and when it is required. They replace `EmptyWidgetConfig` on the two kinds. `balances` and `month_pulse` keep `EmptyWidgetConfig`.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the [composition](#composition) and [bindings](#bindings) above. Hosts not yet enabled behave as before.
- [ ] On a custom page, two read-only registers page independently with prefixed keys. Either opens the one detail panel, and neither the panel nor the summary offers a write.
- [ ] A transaction preview mounted on any page reloads in place after a mutation.
- [ ] On Accounts and on an Account page, a tall widget before and after the `fill` list or register leaves it its minimum height, scrolls the page and keeps pagination reachable, in roomy and compact shells. Screenshots prove it.
- [ ] `frontend/tests/e2e/accounts-page.spec.ts` and `frontend/tests/e2e/reference-drilldowns.spec.ts` pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): place read-only account widgets on account and custom pages`.
  - It states the intent, the validation run, the manual checks and the decisions in [rules](#rules-this-pr-lands), and names any existing assertion it changed.
  - It states `UI impact: yes` and attaches the Task 4 screenshots, served by `just ui-evidence 18095` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Start from main with steps 3 to 5 merged

Rebase `b580-readonly-account-widgets` on `origin/main` once mina#2tm1, mina#1c6r and mina#gyz0 have merged. Confirm these shapes, which the later tasks rely on:

- Step 3: `header.eyebrow`, `header.help` and `header.entity_title` are definition fields. The Account default carries a `Transactions` link with `{id}`, and the register draws no header action.
- Step 4: the `controls` kind, a table's `controls` field and `area` exist. The Accounts default holds its list and a controls widget the list names, and `placement.go` admits that controls widget beside the list; note how, so the Accounts host admits it the same way. Header slots, `PageTitleSlotContext`, `WidgetActions`, `useControlsInHeader`, `InPlaceTableControlsContext` and `HostSlots` are gone. In compact shells every table's pagination opens in the one Controls sheet, under its widget's label when the sheet holds more than one. The OpenAPI placement sentences carry step 4's controls clause.
- Step 5: Account and Account group render through `StoredPage` with their validated entity. `AccountSummaryWidget` and `AccountRegisterWidget` take `WidgetProps`, resolve their entity only with `useBoundScope`, and render with a fixed binding on any page. `AccountDetailContext` is gone. The summary owns its account header read and Feature toggle. The register passes `url.key("transaction")` to its detail and renders `TransactionDetailPanel`, which still takes `readOnly`.
- M11: each hosted widget's wrapper carries `data-widget-id` and the primary's carries `data-widget-primary`. Opening detail from one widget removes every other widget's detail key.
- Note whether the `fill` wrapper in `widget-host.tsx` still sets `roomy-shell:min-h-0`, and whether step 5 left mina#3rpe's first item, a `fill` register overlapping a widget after it, open for this PR.

- [ ] Every shape holds. If one is missing or materially different, stop and report to the PR owner before writing code.
- [ ] No commit.

### Task 2: Pages admit read-only widgets on the account hosts

Land the [composition](#composition), [bindings](#bindings) and [contract text](#contract-text) in `internal/services/pages/`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`: its bullets on detail templates, editability and scope state the enabled hosts, the read-only set, the editor rule, the template's own widgets and the bindings by host. Make the shared scope phrase edit named in [Constraints](#constraints).

Add `internal/apptest/runtime/account_pages_test.go`, reusing the page helpers in `pages_test.go`.

- Round trips, each read back identical with no notices:
  - A custom page with a fixed read-only `account_summary`, an `account_register` by ID and one by group path.
  - Accounts with a `flow_report` before its list, then a fixed read-only summary and register after it.
  - An Account template with a `sql` widget before its own summary, a compact preview bound to the shell, and a read-only register of another account after its own register.
- Rejections, each naming its indexed field and leaving the page's source unchanged:
  - `read_only` omitted on an account widget on a custom page.
  - `read_only` false on an added register on an Account template.
  - An account widget without a binding.
  - An Account template whose primary register fixes its account instead of binding the shell.
  - An editor off its home page, such as `account_list` on the Account template.
  - An editor that is not primary: Accounts whose `primary_widget` names an added widget.
  - A `url` binding on Accounts.
  - A read-only widget on a host not yet enabled, such as `balances` beside the Tags list.

- [ ] Existing page app tests pass unchanged, or the PR names each assertion whose rule changed.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): admit read-only widgets beside the account pages' own`.

### Task 3: Account widgets honor read-only and previews refresh on every page

Land the [read-only presentation](#read-only-presentation).

- In `models/page-definition.ts`, the two account kinds take the generated configuration types.
- The summary and register read `config.read_only`.
- In `features/ledger/use-transaction-preview-resource.ts`, mutation refresh reloads every loaded preview snapshot that a loaded page definition previews, on any page, and every snapshot a mounted preview shows. Mounted previews cover a shell binding on an Account template, whose entity the stored definition does not name.
  - A mounted preview keeps its snapshot visible while it reloads and never goes blank.
  - A refresh still never bootstraps a snapshot that never loaded, and any other snapshot retires as today.
  - Keep any bookkeeping inside this file. `pagePreviewParams` keeps its signature for `entry-launch-context.ts`.
- Update the Account bullets of the two docs, the "Account and group pages" section and the package docs named in [Constraints](#constraints). The section says where read-only account widgets may sit and what read-only hides.

Add one journey in `frontend/tests/e2e/account-widgets.spec.ts`.

- Set up through the API: look up a demo account and a demo account group that each have more than one register page, and save a custom page holding a read-only summary and register for the account and a read-only register for the group. Delete the page afterwards.
- On the page, the summary shows its account and no Feature toggle.
- Next page in one register moves only that register, under its prefixed URL key. The other stays on page 1.
- A row in the other register opens transaction detail with no Edit, Duplicate or Delete action. A row in the first register then shows its transaction in the one panel, still without writes.
- Focus return and editor rules are M11's journeys; this one does not repeat them.

- [ ] Manual check on `just ui-evidence 18095`: on an Account page whose stored definition adds a compact preview bound to the shell, record a transaction for that account with `n`. The preview shows it without a reload.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(accounts): show account widgets read-only on any page`.

### Task 4: Prove the layouts and open the pull request

Serve demo data with `just ui-evidence 18095`. Save scratch definitions through its REST API; they are evidence, never committed.

- Accounts: a `flow_report` before the list, and a fixed read-only register of one account after it.
- An Account page: a `sql` table of at least 30 rows before its summary, and a fixed read-only register of another account after its register.
- The Task 3 custom page with detail open from a read-only register.

Capture each at 1440x900, the roomy shell, at the top and scrolled to the `fill` widget's pagination. Capture Accounts and the Account page also at 390x844, the compact shell. In each roomy capture the `fill` list or register keeps its minimum height, the page scrolls, and pagination and the other widgets stay reachable without overlap.

A widget that sizes wrongly is fixed in its own root, within this PR's files. If the fix needs the `fill` wrapper in `widget-host.tsx` (mina#3rpe's first item), stop and report to the PR owner with the screenshots, and change it only with the PR owner's approval.

- [ ] Screenshots are captured and checked as above.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit unless a sizing fix was needed, committed as `fix(accounts): keep read-only account widgets at their natural height`.
