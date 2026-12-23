# Plan: Read-only account widgets beside a built-in page's primary (mina#b580)

## Goal

This is group 2b of the M12 fan-out (mina#6bcz). The pages contract gains the host-by-host placement and binding mechanism and enables three hosts: `accounts`, `account` and `account_group`. Each enabled host keeps the widgets it requires and accepts read-only widgets around them. `account_summary` and `account_register` gain a `read_only` flag. They can sit, read-only, on Overview, custom pages and the three enabled hosts, bound to an Account by ID or to a group by prefix. Two fixed read-only registers can share a page, page independently and open M11's one detail panel without writes. Mutation refresh reloads every mounted transaction preview, whatever page it is on.

## Constraints

- Start only after mina#gyz0 and the whole M11 chain (mina#92j2, mina#bsn9, mina#zh1g) have merged to main. Plan against the "Shapes this PR lands" section of gyz0's plan, `2026-12-22-account-widgets.md`: route entity, `PageTitleSlotContext`, per-instance register resource, shared unfiltered chart. This PR adds `read_only` and placement and changes nothing else in those shapes.
- No users until the pages roadmap ends. Add no migration, no compatibility shim for older page documents, PUTs or links, and no tests for them.
- Status and Settings are fixed system pages outside page composition and out of scope.
- Hosts not yet enabled keep today's exact rule, messages included: Transactions, Recurring, Categories, Tags, Members, Templates, the four Category and Tag templates and Member. Their existing app tests pass unchanged.
- Editors stay on their home page as the required primary until M15. A page holds at most one editor, and the existing rule and its test stay as they are.
- Reuse M11's hooks and add no second version of any: `data-widget-id` wrappers, `data-widget-slot-for` slots, `data-widget-primary`, `data-focus-row` row keys, opener capture and restore in `features/overlay-focus`, help-group owners, the one editor guard, and the one detail panel with detail keys from `widget-url`.
- Do not change `frontend/src/pages/page-shell.tsx`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/features/app-shell/*` or `frontend/src/components/mobile-table-controls.tsx`. If a newly accepted definition cannot render correctly without such a change, stop and report what is needed and why to the PR owner.
- Leave other groups' files alone:
  - Group 5 (mina#zp2p) runs beside this PR and owns `features/accounts/{account-list-widget.tsx,account-list-filters.ts,accounts-tree.tsx,accounts-toolbar.tsx,accounts-side-panel.tsx}`, the list bullets of `features/accounts/PACKAGE.md`, and `features/{categories,tags,templates,recurring,reference,members}`.
  - Groups 3 and 4 own `store/widgets.ts`, `internal/services/pages/defaults.go`, `features/ledger/{index.ts,transactions-widget.tsx,entry-launch-context.ts}`.
- Contract files follow the fan-out's shared-file rules:
  - Generated Go, TypeScript, CLI and MCP outputs come only from `just openapi` and `just frontend-openapi`, rerun after every rebase.
  - `widgets.go` changes only the two account entries and their one decoder.
  - `models/page-definition.ts` changes only the two account lines of the widget union.
  - This contract PR merges before mina#55ma.
- Docs: edit only these.
  - The Account bullets of `docs/frontend-architecture.md` and `docs/webui-design.md`, and the "Account and group pages" section of `docs/webui-design.md`.
  - In the shared scope sentence of `docs/frontend-architecture.md`, replace "every widget on it binds" with "each widget it requires binds". Change nothing else in shared sentences.
  - The Account bullet of `frontend/src/pages/PACKAGE.md`, only where it becomes false.
  - `internal/services/pages/PACKAGE.md`, and the package docs of other touched packages: the summary and register bullets of `features/accounts/PACKAGE.md`, the preview refresh sentence of `features/ledger/PACKAGE.md`, the account sentence of `models/PACKAGE.md`.
  - Use the `write-package-docs` skill. `PROJECT_STATE.md` belongs to the x4vd PR.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Contracts go in Go app tests. Add one browser journey and no test for injected, delayed or concurrent failures.
  - In `native_pages_test.go` and `page_scopes_test.go`, edit only an assertion whose rule this PR changes. Put new contract tests in the new file.
  - Do not add to `frontend/tests/e2e/custom-pages.spec.ts`.
- Size is about 650 to 750 non-generated lines. If the work heads past about 1,000, stop and propose a split to the PR owner.

## Rules this PR lands

### Composition

| Host | Required widgets | Added widgets | Width |
| --- | --- | --- | --- |
| Overview, custom pages | none | `sql`, `flow_report`, `balances`, `month_pulse`, compact `transactions` previews, read-only `account_summary` and `account_register` | full, narrow or wide |
| `accounts` | one `account_list`, the primary | the read-only set | full |
| `account`, `account_group` | one `account_summary` bound to the shell, and one `account_register` bound to the shell as primary | the read-only set | full |
| Hosts not yet enabled | today's exact rule | none | today's rule |

- The read-only set is `balances`, `flow_report`, `month_pulse`, `sql`, compact `transactions` previews, and `account_summary` and `account_register` with `read_only` true. Groups 3 and 4 append `entity_header` and `member_header`.
- `read_only` is an optional boolean on both account kinds and replaces their empty configuration. It must be true on every account widget except a template's own shell-bound summary and primary register. Omitted and false are rejected at `widgets[i].config.read_only`. The template's own two may omit `read_only` or set it either way, and the frontend honors it.
- `account_summary` is the first header kind. At most one header kind per page binds the shell, on every page. Groups 3 and 4 add their header kinds to this rule.
- Added widgets sit in any order around the required ones. One table of enabled hosts in `placement.go` names each host's required widgets. Groups 3 and 4 add their hosts to it.
- An editor anywhere other than its home page is rejected. Errors keep indexed field paths. A kind that a host does not admit keeps the `widgets[i]: is not allowed; …` form. Check each widget before checking the required set, as `pair` does today.

### Bindings

`decode.go` keeps two rules apart. What a kind may bind depends on the kind and the host. Separately, a template's required widgets inherit its entity, and placement checks that.

| Host | Page `scope` | Widget `shell` | Widget `fixed` | Widget `url` | Binding omitted |
| --- | --- | --- | --- | --- | --- |
| Overview, custom | optional, `fixed` or `url`, as today | inherits the page scope when the kind takes its entity | when the kind takes the entity | when the kind takes the entity | the kind's default |
| `accounts` | none | rejected: inherits nothing | when the kind takes the entity | rejected | the kind's default |
| `account`, `account_group` | the declared `url` account scope, as today | when the kind takes an Account; required on the own summary and register | when the kind takes the entity | rejected | the kind's default |
| Hosts not yet enabled | today's rule | today's rule | today's rule | today's rule | today's rule |

- Kinds take entities as follows.
  - The `transactions` preview takes an Account, Category, Tag or Member. It now also inherits an Account template's shell.
  - `account_summary` and `account_register` take an Account leaf by ID or group by path. They have no default, so they always need a binding, and omission is rejected at `widgets[i].scope`.
  - `flow_report` fixes its selection with its selectors, never with a binding, except on a Category or Tag template. `balances`, `month_pulse` and `sql` take no binding.
- Keep today's messages where the rule is unchanged, such as `flow_report cannot inherit account scope` for a shell binding a kind cannot take on a detail template.
- Widget `url` bindings stay on Overview and custom pages, so the prefix check in `checkURLInputs` is unchanged.

### Read-only presentation

- A read-only `account_summary` omits the Feature toggle.
- A read-only `account_register` passes `readOnly` to `TransactionDetailPanel`, the panel M11's detail key rules already share and Category and Tag report previews already open read-only. Detail opened from it shows no footer action: no Edit, Duplicate, Split, Delete, lifecycle, expected-review, projection, Create template or Create recurring. Opening rows, walking them, closing detail, the Transactions link and the filter chips keep working.
- Today neither widget offers a credit-limit edit or a New transaction action. If gyz0 lands either on them, read-only hides it too. Read-only adds no replacement control.
- A register whose page header does not name its entity shows its own `h2`: "Register" with the account's display label (full FQN in its tooltip) or the group path, styled like the compact preview's heading. A register is named by the header only when it is offered the title slot, that is, bound to the shell on a page that asks for an entity title. A leaf register shows "Register" alone until the account header snapshot loads. Without the heading, two registers on a custom page cannot be told apart, and the page and widget contract in `docs/frontend-architecture.md` requires one.

### Contract text

- Rewrite the placement sentences once, so that groups 3 and 4 each append items rather than rewrite:
  - The `PageDefinition` description.
  - `PageWidgetScope`.
  - The `FlowReportPageWidget`, `AccountListPageWidget`, `AccountSummaryPageWidget` and `AccountRegisterPageWidget` descriptions.
  - The `pages put` MCP description in `api/client-surfaces.yaml`.
- Use this shape:
  1. The Overview and custom kinds.
  2. Each other page's required widgets, full width.
  3. The hosts that also take read-only widgets: Accounts, Account and Account group.
  4. The read-only kinds, and the `read_only` rule.
  5. The header kinds and the one-shell-header rule.
  6. The editor rule.
  7. Where `shell`, `fixed` and `url` apply.
- Two configuration schemas, `AccountSummaryWidgetConfig` and `AccountRegisterWidgetConfig`, each hold an optional `read_only` boolean and say when it is required. They replace `EmptyWidgetConfig` on the two kinds. `balances` and `month_pulse` keep `EmptyWidgetConfig`.

## Success Criteria

- [ ] The pages contract accepts and rejects exactly the [composition](#composition) and [bindings](#bindings) above. Hosts not yet enabled behave as before.
- [ ] On a custom page, two fixed read-only registers page independently with prefixed keys. Either opens the one detail panel, and neither panel nor summary offers a write.
- [ ] A transaction preview mounted on any page reloads in place after a mutation.
- [ ] On Accounts and on an Account page, a tall widget before and after the primary leaves the primary its minimum height, scrolls the page and keeps pagination reachable, in roomy and compact shells. Screenshots prove it.
- [ ] `frontend/tests/e2e/accounts-page.spec.ts` and `frontend/tests/e2e/reference-drilldowns.spec.ts` pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `feat(pages): place read-only account widgets beside a page's primary`.
  - It states the intent, the validation run and the decisions in [rules](#rules-this-pr-lands).
  - It states `UI impact: yes` and attaches the Task 4 screenshots, served by `just ui-evidence` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Start from main with gyz0 and the M11 chain merged

Rebase `b580-readonly-account-widgets` on `origin/main` once mina#gyz0 and mina#zh1g have merged. Confirm these, which the later tasks rely on:

- `StoredPage` takes `entity` and `entityTitle`, both account routes pass them, and `PageTitleSlotContext` reaches only shell-bound widgets on a page that asks for an entity title.
- `AccountSummaryWidget` and `AccountRegisterWidget` take `WidgetProps` and resolve their entity only with `useBoundScope`. A fixed binding renders them without an account route. `AccountDetailContext` is gone.
- The register reads the account header snapshot by ID, passes `url.key("transaction")` to its detail, and renders `TransactionDetailPanel`, which still has `readOnly`. Opening detail from one widget removes every other widget's detail key.
- Each hosted widget's wrapper carries `data-widget-id`, and the primary's carries `data-widget-primary`.

- [ ] Every point holds. If any is missing or materially different, stop and report to the PR owner before writing code.
- [ ] No commit.

### Task 2: Pages admit read-only widgets on the account hosts

Land the [composition](#composition), [bindings](#bindings) and [contract text](#contract-text) in `internal/services/pages/{decode.go,placement.go,widgets.go}`, `api/openapi.yaml` and `api/client-surfaces.yaml`. Regenerate with `just openapi` and `just frontend-openapi`. Update `internal/services/pages/PACKAGE.md`. Its bullets on detail templates, editability and scope state the enabled hosts, the read-only set, the header rule and the bindings by host.

Add `internal/apptest/runtime/account_pages_test.go`, reusing the page helpers in `pages_test.go`.

- Round trips, each read back identical with no notices:
  - A custom page with a fixed read-only `account_summary`, an `account_register` by ID and one by prefix.
  - Accounts with a `flow_report` before its list, then a fixed read-only summary and register after it.
  - An Account template with a `sql` widget before its own summary and a read-only register of another account after its register.
- Rejections, each naming its indexed field and leaving the page's source unchanged:
  - `read_only` omitted on an account widget on a custom page.
  - `read_only` false on an extra register on an Account template.
  - An account widget without a binding.
  - A second shell-bound `account_summary`.
  - An Account template whose primary register is not bound to the shell.
  - An editor off its home page, such as `account_list` on the Account template.
  - A `url` binding on Accounts.
  - A read-only widget on a host not yet enabled, such as `balances` beside the Tags list.

In `native_pages_test.go`, delete the "second account chart" case, because the second-header case above now owns that rule. Every other case there and in `page_scopes_test.go` passes unchanged. If another one fails, its rule changed by mistake.

- [ ] `just pre-commit`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): admit read-only widgets beside the account pages' own`.

### Task 3: Account widgets honor read-only and previews refresh on every page

Land the [read-only presentation](#read-only-presentation).

- In `models/page-definition.ts`, the two account kinds take the generated configuration types.
- The summary and register read `config.read_only`. Edit only the account widget files gyz0 owns.
- In `features/ledger/use-transaction-preview-resource.ts`, mutation refresh reloads every loaded preview snapshot that a loaded page previews, on any page, and every snapshot a mounted preview shows. Mounted previews cover a shell binding on an Account template, whose entity the stored definition does not name.
  - A mounted preview keeps its snapshot visible while it reloads and never goes blank.
  - A refresh still never bootstraps a snapshot that never loaded, and any other snapshot retires as today.
  - Keep any bookkeeping inside this file. `pagePreviewParams` keeps its signature for `entry-launch-context.ts`.
- Update the Account bullets of the two docs, the "Account and group pages" section, the one phrase of the shared scope sentence and the package docs named in [Constraints](#constraints).

Add one journey in `frontend/tests/e2e/account-widgets.spec.ts`.

- Set up through the API: look up a demo account and a demo account group, each with more than one register page, and save a custom page. It holds a read-only summary and register for the account, and a read-only register for the group. Delete the page afterwards.
- On the page, the summary shows its account and no Feature toggle. Each register shows its heading.
- Next page in one register moves only that register, under its prefixed URL key. The other stays on page 1.
- A row in the other register opens transaction detail with no Edit, Duplicate or Delete action. A row in the first register switches that same panel to its transaction, still without writes.
- Focus return and editor rules are M11's journeys; this one does not repeat them.

- [ ] `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass. `accounts-page.spec.ts` and `reference-drilldowns.spec.ts` pass unchanged.
- [ ] Commit as `feat(accounts): show account widgets read-only beside a page's primary`.

### Task 4: Prove the layouts and open the pull request

Serve demo data with `just ui-evidence`. Save scratch definitions through its REST API; they are evidence, never committed.

- Accounts: a `flow_report` before the list, and a fixed read-only register of one account after it.
- An Account page: a `sql` table of at least 30 rows before its summary, and a fixed read-only register of another account after its register.
- The Task 3 custom page with detail open from a read-only register.

Capture each at 1440x900, the roomy shell, at the top and scrolled to the primary's pagination. Capture Accounts and the Account page also at 390x844, the compact shell. In each roomy capture the primary keeps its minimum height, the page scrolls, and pagination and the other widgets stay reachable without overlap.

A widget that sizes wrongly is fixed in its own root, within this PR's files. If the fix needs a change in the four shell files, stop and report to the PR owner.

- [ ] Screenshots are captured and checked as above.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit unless a sizing fix was needed, committed as `fix(accounts): keep read-only account widgets at their natural height`.
