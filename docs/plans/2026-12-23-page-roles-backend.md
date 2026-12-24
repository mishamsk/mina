# Plan: Map system links to household pages and guard every write that could strand one (mina#2z7m, backend)

## Goal

First pull request of M14. An agent can map each of Mina's nine system links, called roles, to a household page through REST, CLI and MCP, in a revisioned `page-roles` household config section. The shell service resolves every role, checks page, role, navigation and landing writes together, and rejects a write that would leave a role without a usable page. The browser does not read roles yet; later pull requests make its links follow them.

- `GET /api/shell` returns `page_roles` with its revision, authored value, effective page per role and notices.
- `PUT` and `DELETE /api/shell/page-roles` replace and reset the map, as `mina client shell set-page-roles` and `delete-page-roles` and as MCP `shell_set_page_roles` and `shell_delete_page_roles`.
- Page `PUT` and `DELETE` are refused while they would strand a role; navigation writes are refused while they would unlist or hide the page that serves Transactions jumps.
- Navigation and the landing page name only pages that open without an entity from their address.

## Constraints

- Decided, do not reopen (owner decision r:w058.r1: C1, D1, F1): the section is separate from page definitions and maps each role to at most one page; pages never declare a role; a write that would strand a role is rejected until the role is remapped; a role that is already broken warns and uses its shipped definition; ordinary missing menu and landing links keep their notices; per-device mappings are deferred; Status and Settings are never roles.
- No users until the pages roadmap ends: no migration, no compatibility shim for older documents, requests or links, and no tests for them. Runtime inserts the section's default.
- Keep the section a plain map and every role rule in `internal/services/shell`. `internal/services/pages` names no role. Add no second lock, no hook from pages back into the shell, and no duplicate of a pages composition rule.
- M12 is still changing pages. Do not edit `internal/services/pages/{decode.go,placement.go,widgets.go,defaults.go,pages.go}`, the page schemas of `api/openapi.yaml`, or anything under `frontend/src` except generated client output. What the shell needs from pages comes from one new file in that package.
- Files this pull request changes:
  - `internal/services/shell/{shell.go,PACKAGE.md}`, and new files there if the package reads better split.
  - One new file in `internal/services/pages`, plus one bullet in its `PACKAGE.md`.
  - `internal/httpapi/{strict_shell.go,strict_pages.go,api_audit.go,PACKAGE.md}`.
  - `api/openapi.yaml`: the shell paths and schemas, and on `putPage` and `deletePage` only a `409` response and one sentence of description. `api/client-surfaces.yaml`: the shell entries, and one sentence on `putPage` and `deletePage`.
  - Generated Go, TypeScript, CLI and MCP outputs, only from `just openapi` and `just frontend-openapi`, rerun after every rebase. Never hand-merge generated files.
  - `internal/apptest/runtime/{shell_test.go,household_config_test.go}` and one new roles test file; `cmd/mina/testdata/script/{mina_shell.txt,mina_mcp.txt}`.
  - The docs named under Success Criteria.
- Tests follow `docs/TESTING.md` and `docs/BACKEND-TESTING.md`: contracts in Go app tests through the generated REST client, a small process smoke for CLI and MCP wiring, no unit tests, no browser test, and no test for an injected, delayed or concurrent failure.
- Docs and comments are evergreen and say what is true after this pull request. Do not describe role-following links in `docs/webui-design.md` or `docs/frontend-architecture.md`; the frontend pull requests own that.
- Size is about 800 non-generated lines. If the work heads past about 1,100, stop and propose a split to the PR owner. Stop and report as well if a rule below cannot be met without editing a file M12 owns.

## Rules this pull request lands

### Roles

A role's name is the ID of the built-in page that is its shipped definition. The list is closed.

| Role | The link it serves | A page is eligible when |
| --- | --- | --- |
| `transactions` | `/transactions`: search results, Space and apostrophe, account shortcuts, View all | it opens without an entity from its address, its editor is the full `transactions` browser with no `scope` binding, and navigation lists it and does not hide it |
| `recurring` | `/recurring#definition-<id>` | it opens without an entity from its address and its editor is a `recurring_list` |
| `account` | `/accounts/<id>` | its `scope` is `{"source":"url","entity_kind":"account","scope_kind":"leaf"}` |
| `account_group` | `/accounts/group?prefix=<path>` | the same with `account`, `group` |
| `category` | `/categories/<id>` | the same with `category`, `leaf` |
| `category_group` | `/categories/group?prefix=<path>` | the same with `category`, `group` |
| `tag` | `/tags/<id>` | the same with `tag`, `leaf` |
| `tag_group` | `/tags/group?prefix=<path>` | the same with `tag`, `group` |
| `member` | `/members/<id>` | the same with `member`, `leaf` |

- A page opens without an entity from its address when its own `scope` is absent or `fixed`. A widget's own URL input does not count.
- A page's editor is its one editable widget: a management list or the full browser. A configured filter does not disqualify the browser; a `scope` binding does, so Member is not eligible for `transactions`.
- Until M15 lets an editor sit on other pages, only the built-in Transactions and Recurring pages are eligible for those two roles. The rules above need no change then.

### The section

- Name `page-roles`. Value: a JSON object from role to page ID holding only remapped roles, such as `{"account":"custom_bank"}`. An omitted role follows Mina's built-in page of the same name, so the default is `{}` and no default marker is needed.
- The section's own validator accepts keys from the closed list with nonblank string values and nothing else. It is registered beside `navigation` and `default-page` with a feature-owned write, so generic household-config replacement refuses it and names the shell operations.

### Reading

- `GET /api/shell` gains required `page_roles`: `revision`, `value` only when at least one role is remapped, `effective` and `notices`.
- `effective` names all nine roles. Each is `{"page_id":"<id>"}`, with `"view":"default"` added only for a broken role. The pair is the page read to perform: `GET /api/pages/{page_id}` with that `view`.
- `notices` use the existing `{field, message}` with fields such as `value.account`.
- `pages` in the shell read becomes every page a menu or landing may name: each page that opens without an entity from its address, hidden ones included, built-ins in catalog order then custom pages. The hard-coded list of eight names goes away.

### Writing roles

- `PUT /api/shell/page-roles` takes a closed `{expected_revision, value}` with the complete map; a role left out returns to its shipped page. `DELETE /api/shell/page-roles?expected_revision=N` stores `{}`. Both return `{revision}`, answer 412 on a stale revision, and advance the revision only when the stored bytes change, as the other two shell settings do.
- Every submitted role must name an existing page that is eligible for it. Rejections are 400 with the field, such as `value.account`, and say what the page lacks.
- Both writes join `apiAuditAcceptedOnlyPayloads`.

### The guard

One rule covers every write: it is rejected when it would leave broken a role that is sound now. "Serves a role" below means the role's effective page, so an unmapped role guards its built-in page too.

| Write | Rejected when | Status |
| --- | --- | --- |
| page `PUT` | the page serves a role and the new definition is not eligible for it | 409 |
| page `DELETE` of a custom page | the page serves a role | 409 |
| page `DELETE` of an override | the page serves a role and Mina's default for it is not eligible; in practice Overview mapped to an entity role | 409 |
| `page-roles` `PUT` or `DELETE` | a role left out falls back to a built-in page that is not eligible, which is Transactions unlisted or hidden | 400 |
| navigation `PUT` or `DELETE` | the page serving `transactions` would be unlisted or hidden | 400 |

- A 409 names the page, the role, what the role needs, and `shell set-page-roles` as the way to remap first. A 400 names the field and how to fix the order.
- The check and the page write share the shell service's one lock. REST page writes therefore call the shell service, which calls the pages service; `Dependencies.Pages` keeps serving reads.
- The literal `transactions` test leaves the navigation validator; the navigation row above replaces it. With the default map it accepts and rejects exactly what M7 did.
- Default-page writes are never rejected because of a role.

### Menus and the landing page

- A navigation or default-page write may name only pages that open without an entity from their address; the rejection names the field as today.
- A stored reference to a page that was deleted, or that now needs an entity from its address, stays a notice with a message that says which, and page writes are never rejected for it.
- A landing page that cannot be used resolves to Overview, or to the page serving `transactions` when Overview is hidden or itself needs an entity from its address.
- M7's rules on hidden landing pages stay.

### A role that is already broken

- A role is broken when its page is missing or not eligible. It then resolves to `{"page_id":"<role>","view":"default"}`: Mina's default definition of the role's built-in page, ignoring a stored override. The stored map is not rewritten.
- A notice names the role, the page and the reason. Full and startup validation report it as a warning through the path that reports dangling menu references.
- No REST sequence reaches this state once the guard exists. Do not add a test that injects it.

## Success Criteria

- [ ] App tests in `internal/apptest/runtime` prove through the generated REST client:
  - Stock state: nine effective roles on their built-in pages, no value, no notices, revision 1; `page-roles` in household-config discovery; generic replacement refused.
  - A custom page with an Account URL scope becomes the `account` page and reads back in `value` and `effective`; a stale revision answers 412; an unknown role, a missing page, a page with the wrong scope and a page without the required editor answer 400 with the field.
  - While mapped, that page cannot be saved without its scope or deleted (409), and both succeed after the role is remapped or reset.
  - Overview overridden with a Tag URL scope and mapped to `tag` cannot be reset until remapped.
  - Navigation without Transactions, or hiding it, is still rejected; `transactions` cannot be mapped to Member or Overview.
  - A page with a URL scope cannot be listed, hidden in navigation or chosen as landing; a listed page that later gains one shows a notice, and a landing in that state resolves to Overview.
  - Accepted role writes are audited with payloads and rejected ones with metadata only.
  - `shell_test.go` keeps its scenarios, changing only assertions whose rule or message this pull request changes.
- [ ] `mina_shell.txt` or `mina_mcp.txt` shows one typed `set-page-roles` and one `delete-page-roles` with read-back over the CLI and over one MCP transport. Nothing else is added to the process smoke.
- [ ] Durable docs are current:
  - `api/openapi.yaml` and `api/client-surfaces.yaml`: the two operations, the schemas, and descriptions that give an agent the role list, eligibility and the remap-first order.
  - `internal/services/shell/PACKAGE.md`, the new-read bullet in `internal/services/pages/PACKAGE.md` and the page-write sentence in `internal/httpapi/PACKAGE.md`, through the `write-package-docs` skill.
  - `docs/settings-architecture.md`: page roles join the household-config example beside pages, navigation and the default page.
  - `docs/webui-design.md`, three sentences only: in Layout & Structure, "A deleted page leaves an inline error in place of its link." becomes "A deleted page, or one that now takes its entity from the page address, leaves an inline error in place of its link.", and "A missing chosen page opens Overview, or Transactions if Overview is hidden." gains the same "or one that now takes its entity from the page address"; in Custom pages, add "A page whose own scope reads the page address has no palette command and cannot be listed or chosen as the landing page."
  - `PROJECT_STATE.md`: only the household-config sentence, which names `page-roles` among the sections that shell operations alone write. The frontend pull request that makes links follow roles records the user-visible progress.
- [ ] `just openapi` and `just frontend-openapi` regenerate cleanly, and `just prose-fmt` leaves no diff.
- [ ] `just pre-commit`, `just test` and `just test-integration` pass before each application commit. `just test-frontend-e2e` passes as well, because the shell read the browser starts from changes and browser fixtures save pages through the guarded path; the existing suite must pass without a new browser test.
- [ ] Open one ready pull request titled `feat(shell): map system links to household pages`. State `UI impact: yes`: a custom page whose scope reads the page address leaves the palette. Attach one 1440x900 screenshot from `just ui-evidence` of the palette with such a page absent beside an unscoped custom page.
- [ ] Record the pull request on this pull request's Kata issue under mina#2z7m and leave the issue open; whoever started the implementer closes it after the merge.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Roles are stored, resolved and authored

Add the pages read, the section, resolution in the shell read, the two role writes with their checks, and the navigation rule that reads the `transactions` role. Page writes still go straight to the pages service after this task.

- The new file in `internal/services/pages` exports what the shell needs to know about a page and nothing role-shaped: its ID, title and source, its page `scope`, and its editor's kind and whether that widget binds a scope. It answers for every current page, for a built-in page's default alone and for a candidate document, using the package's existing decoder and editor test.
- The shell service keeps one place that says whether a page is eligible for a role and one that resolves the whole state; the role writes, the navigation writes and validation findings all use them.
- Confirm on the current `main` that the pages service still keeps each built-in page eligible for its own role, so the default map never starts broken.

- [ ] The stock, authoring and navigation app-test scenarios above pass, with the CLI and MCP smoke.
- [ ] OpenAPI, client surfaces, generated outputs, the `shell` and `pages` package docs, `docs/settings-architecture.md` and the `PROJECT_STATE.md` sentence are updated.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(shell): map system links to household pages`.

### Task 2: No write strands a role, and menus take only pages that open on their own

Route REST page `PUT` and `DELETE` through the shell service with the guard, and derive menu and landing eligibility from the page's own scope.

- The guard asks one question of the state before and after the write; do not add a rule per write path.
- A page write that passes the guard is still validated and stored by the pages service unchanged, and its errors pass through unchanged.

- [ ] The guard, reset, menu and landing app-test scenarios above pass.
- [ ] The `409` responses and sentences on `putPage` and `deletePage`, `internal/httpapi/PACKAGE.md`, the `shell` package doc and the three `docs/webui-design.md` sentences are updated.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(shell): refuse page and menu writes that would strand a system link`.
