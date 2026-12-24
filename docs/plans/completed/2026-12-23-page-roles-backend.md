# Plan: Map system links to household pages and guard every write that could strand one (mina#2z7m, backend)

## Goal

First pull request of M14. An agent can map each of Mina's fifteen system links, called roles, to a household page through REST, CLI and MCP, in a revisioned `page-roles` household config section. The shell service resolves every role and rejects a page, role or navigation write that would leave a role without a usable page. The browser does not read roles yet; later pull requests make its links follow them.

- `GET /api/shell` returns `page_roles` with its revision, authored value, effective page per role and notices.
- `PUT` and `DELETE /api/shell/page-roles` replace and reset the map, as `mina client shell set-page-roles` and `delete-page-roles` and as MCP `shell_set_page_roles` and `shell_delete_page_roles`.
- Page `PUT` and `DELETE` are refused while they would strand a role; navigation writes are refused while they would unlist or hide the page that serves Transactions jumps.

## Constraints

- Decided, do not reopen (owner decision r:w058.r1: C1, D1, F1): the section is separate from page definitions and maps each role to at most one page; pages never declare a role; a write that would strand a role is rejected until the role is remapped; a role that is already broken warns and uses its shipped definition; ordinary missing menu and landing links keep their notices; per-device mappings are deferred; Status and Settings are never roles.
- No users until the pages roadmap ends: no migration, no compatibility shim for older documents, requests or links, and no tests for them. Runtime inserts the section's default.
- One eligibility rule and one guard, both in `internal/services/shell`. The role list is one table there: adding a role is one row plus its property in the two role schemas, with no change to the section, the operations or the guard. `internal/services/pages` names no role. Add no second lock and no hook from pages back into the shell.
- A role reads only the page's declared `scope` and its editor. Whether a scoped page holds a widget that uses the scope is page composition, which the pages service owns: today it requires one on the seven detail templates and not on Overview or custom pages. Add no such check to the shell.
- Out of this pull request: which pages a menu or the landing page may name, the `pages` list of the shell read, and every sentence of `docs/webui-design.md` and `docs/frontend-architecture.md`. The frontend pull request that moves menus to exact page addresses owns them. This pull request has no UI impact.
- M12 is still changing pages. Do not edit `internal/services/pages/{decode.go,placement.go,widgets.go,defaults.go}`, the page schemas of `api/openapi.yaml`, or anything under `frontend/src` except generated client output. What the shell needs from pages comes from one new file in that package. A narrow extraction in `pages.go` is allowed only where it removes a second decode of a candidate document or a second copy of the catalog merge, for example splitting `Put` into prepare and store.
- This pull request is developed now and rebased over each M12 merge. An overlapping edit in `api/client-surfaces.yaml` or `api/openapi.yaml` is resolved at the rebase by reapplying this plan's sentence to the merged text. Generated Go, TypeScript, CLI and MCP outputs come only from `just openapi` and `just frontend-openapi`, rerun after every rebase, and are never hand-merged.
- Files this pull request changes:
  - `internal/services/shell/{shell.go,PACKAGE.md}`, and new files there if the package reads better split.
  - One new file in `internal/services/pages`, the narrow `pages.go` extraction above, and one bullet in its `PACKAGE.md`.
  - `internal/httpapi/{strict_shell.go,strict_pages.go,middleware.go,api_audit.go,PACKAGE.md}`.
  - `internal/runtime/{app.go,PACKAGE.md}` and `internal/services/dbvalidation/{dbvalidation.go,PACKAGE.md}`, for the startup warning text, the finding field's comment and the docs only.
  - `api/openapi.yaml`: the shell paths and schemas, the household-config replace summary, and on `putPage` and `deletePage` only a `409` response and one sentence of description. `api/client-surfaces.yaml`: the shell entries, the household-config replace description, and one sentence on `putPage` and `deletePage`.
  - `internal/apptest/runtime/{shell_test.go,household_config_test.go,migration_test.go}` and one new roles test file; `cmd/mina/testdata/script/{mina_shell.txt,mina_mcp.txt}`.
  - `docs/settings-architecture.md` and `PROJECT_STATE.md`, as named under Success Criteria.
- Tests follow `docs/TESTING.md` and `docs/BACKEND-TESTING.md`: contracts in Go app tests through the generated REST client, a small process smoke for CLI and MCP wiring, no unit tests, no browser test, and no test for an injected, delayed, concurrent or otherwise unreachable state.
- Docs and comments are evergreen and say what is true after this pull request.
- Size is about 800 non-generated lines. If the work heads past about 1,000, stop and propose a split to the PR owner. Stop and report as well if a rule below cannot be met without editing a file M12 owns.

## Rules this pull request lands

### Roles

Every built-in page ID is a role whose shipped definition is that built-in page. The list is closed.

| Role | The link it serves | A page is eligible when |
| --- | --- | --- |
| `overview` | `/overview` and the landing fallback | it opens without an entity from its address |
| `transactions` | `/transactions`: search results, Space and apostrophe, account shortcuts, View all | it opens without an entity from its address, its editor is the full `transactions` browser with no `scope` binding, and navigation lists it and does not hide it |
| `recurring` | `/recurring#definition-<id>` | it opens without an entity from its address and its editor is a `recurring_list` |
| `accounts` | `/accounts`: Manage accounts and Spotlight management jumps | the same with an `account_list` |
| `categories` | `/categories`, the same for categories | the same with a `category_list` |
| `tags` | `/tags`, the same for tags | the same with a `tag_list` |
| `members` | `/members`, the same for members | the same with a `member_list` |
| `templates` | `/templates`, the same for templates | the same with a `template_list` |
| `account` | `/accounts/<id>` | its `scope` is `{"source":"url","entity_kind":"account","scope_kind":"leaf"}` |
| `account_group` | `/accounts/group?prefix=<path>` | the same with `account`, `group` |
| `category` | `/categories/<id>` | the same with `category`, `leaf` |
| `category_group` | `/categories/group?prefix=<path>` | the same with `category`, `group` |
| `tag` | `/tags/<id>` | the same with `tag`, `leaf` |
| `tag_group` | `/tags/group?prefix=<path>` | the same with `tag`, `group` |
| `member` | `/members/<id>` | the same with `member`, `leaf` |

- A page opens without an entity from its address when its own `scope` is absent or `fixed`. A widget's own URL input does not count.
- A page's editor is its one editable widget: a management list or the full browser. A configured filter does not disqualify the browser; a `scope` binding does, so Member is not eligible for `transactions`.
- Until M15 lets an editor sit on other pages, only the built-in Transactions, Recurring and management list pages are eligible for their roles. The rules above need no change then.
- A page may serve several roles; each role maps to at most one page. The six list and Overview addresses stay canonical and follow reassignment once the browser reads roles; the five list roles name the page that manages their entity, the target of Manage <entity> and of Spotlight management jumps, and `tags` is separate from the `tag` detail role.
- While the built-in Overview serves `overview`, saving it with an address scope is rejected; a test whose point is a URL scope uses a custom page, and any other remaps the role first.

### The section

- Name `page-roles`. Value: a JSON object from role to page ID holding only remapped roles, such as `{"account":"custom_bank"}`. An omitted role follows Mina's built-in page of the same name, so the default is `{}` and no default marker is needed.
- The section's own validator accepts keys from the closed list with nonblank string values and nothing else, and drops an entry that names the role's own built-in page, because it says what omission says. It is registered beside `navigation` and `default-page` with a feature-owned write, so generic household-config replacement refuses it and names the shell operations.

### Reading

- `GET /api/shell` gains required `page_roles`: `revision`, `value` only when at least one role is remapped, `effective` and `notices`. Its other fields, `pages` included, do not change.
- `value` is the stored map, role to page ID string. `effective` names all fifteen roles, each as `{"page_id":"<id>"}` with `"view":"default"` added only for a broken role; the pair is the page read to perform, `GET /api/pages/{page_id}` with that `view`. The two shapes differ, so `effective` is never copied into a write.
- `notices` use the existing `{field, message}` with fields such as `value.account`.
- The landing fallback reads the roles instead of literal IDs: a missing landing page opens the page serving `overview`, or the page serving `transactions` when navigation hides the first.

### Writing roles

- `PUT /api/shell/page-roles` takes a closed `{expected_revision, value}` with the complete map; a role left out returns to its built-in page. `DELETE /api/shell/page-roles?expected_revision=N` stores `{}` and takes no body. Both return `{revision}`, answer 412 on a stale revision, and advance the revision only when the stored bytes change, as the other two shell settings do.
- Both operations get the same transport treatment as the other shell writes in `internal/httpapi/middleware.go`: one complete JSON document on `PUT`, no body on `DELETE`, and schema errors that name the field. Both join `apiAuditAcceptedOnlyPayloads`.

### The guard

One rule covers every page, role and navigation write. Take the state the write would leave: the stored page definitions with this write applied, the resulting role map and the resulting navigation. Each role's page there is the one the map names or, when omitted, the built-in page of the role's name, read as it is then stored: its override if it has one, Mina's default otherwise. The write is rejected when a role that is sound now would not be eligible on that page.

| Write | What it changes in that state | Status when rejected |
| --- | --- | --- |
| page `PUT` | that page's definition | 409 |
| page `DELETE` | a custom page is gone; a built-in page returns to Mina's default | 409 |
| `page-roles` `PUT` or `DELETE` | the map | 400 with the role's field |
| navigation `PUT` or `DELETE` | what is listed and hidden | 400 with the field |

- A 409 names the page, the role, what the role needs, and `shell set-page-roles` as the way to remap first. A 400 names the field, such as `value.account`, and what the page lacks or what to list first.
- The check and the page write share the shell service's one lock. REST page writes therefore call the shell service, which calls the pages service; `Dependencies.Pages` keeps serving reads. A page write that passes is validated and stored by the pages service as today, and its errors pass through unchanged.
- The literal `transactions` test leaves the navigation validator; the guard replaces it. With the default map it accepts and rejects exactly what M7 did.
- Default-page writes are never rejected because of a role.

### A role that is already broken

- A role whose page is missing or not eligible resolves to `{"page_id":"<role>","view":"default"}`, Mina's default definition of its built-in page, whatever navigation says; the stored map is not rewritten and a notice names the role, the page and the reason.
- Full validation, at startup and offline, reports it as a warning through the path that reports dangling menu references. That path's startup text is field-only and must also fit a page that exists but is not eligible, so it stops saying "missing"; authored page IDs stay out of the startup log.
- No REST sequence reaches this state once the guard exists. Do not add a test that injects it, and add no handling for combinations of it with other settings.

## Success Criteria

- [ ] App tests in `internal/apptest/runtime` prove through the generated REST client:
  - Stock state: fifteen effective roles on their built-in pages, no value, no notices, revision 1; `page-roles` in household-config discovery; generic replacement refused.
  - A custom page with an Account URL scope becomes the `account` page and reads back in `value` and `effective`. An unknown role, a missing page, a page with the wrong scope and a page without the required editor answer 400 with the field.
  - The sparse map: a `PUT` that leaves a role out restores it; a `PUT` that changes nothing, including one that only adds a role's own built-in page, keeps the revision; a stale `PUT` and a stale `DELETE` answer 412; `DELETE` restores the stock effective map.
  - Transport: trailing JSON, an empty object, a null value and a body on `DELETE` answer 400, and a schema error names its field, in the existing invalid-request scenarios of `shell_test.go`.
  - While mapped, that page cannot be saved without its scope or deleted (409), and both succeed after the role is remapped or reset.
  - The built-in Overview cannot be saved with an address scope (409) until `overview` is remapped; then, overridden with a Tag URL scope and mapped to `tag`, it cannot be reset to Mina's default until `tag` is remapped.
  - Mapping a management list role to a page without its list answers 400; `overview` maps to an unscoped custom page and rejects an address-scoped one.
  - Navigation without Transactions, or hiding it, is still rejected; `transactions` cannot be mapped to Member or Overview.
  - Accepted role writes are audited with payloads and rejected ones with metadata only.
  - `shell_test.go`, `household_config_test.go` and `migration_test.go` keep their scenarios, changing only assertions whose rule, message or section count this pull request changes.
- [ ] `mina_shell.txt` or `mina_mcp.txt` shows one typed `set-page-roles` and one `delete-page-roles` with read-back over the CLI and over one MCP transport. `mina_shell.txt` keeps its assertion that the startup warning does not print the authored page ID, with the new warning text. Nothing else is added to the process smoke.
- [ ] Durable docs are current:
  - `api/openapi.yaml` and `api/client-surfaces.yaml`: the two operations and their schemas, with descriptions that give an agent the role list, eligibility and the remap-first order; the shell read's summary says to write `page_roles` as role to page ID and not to copy `effective`; the household-config replace text names the shell operation for `page-roles`.
  - Package docs through the `write-package-docs` skill: `internal/services/shell`, the new-read bullet in `internal/services/pages`, the page-write and transport sentences in `internal/httpapi`, the registered section list and startup warning sentence in `internal/runtime`, and the shell findings sentence in `internal/services/dbvalidation`.
  - `docs/settings-architecture.md`: page roles join the household-config example beside pages, navigation and the default page.
  - `PROJECT_STATE.md`: only the household-config sentence, which names `page-roles` among the sections that shell operations alone write. The frontend pull request that makes links follow roles records the user-visible progress.
- [ ] `just openapi` and `just frontend-openapi` regenerate cleanly, and `just prose-fmt` leaves no diff.
- [ ] `just pre-commit`, `just test` and `just test-integration` pass before each application commit. `just test-frontend-e2e` passes as well, because the browser fixtures save pages through the path that now runs the guard; the existing suite must pass without a new browser test.
- [ ] Open one ready pull request titled `feat(shell): map system links to household pages`, stating `UI impact: no — the browser does not read page roles and the shell read's existing fields are unchanged`. No screenshots.
- [ ] Record the pull request on this pull request's Kata issue under mina#2z7m and leave the issue open; whoever started the implementer closes it after the merge.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Roles are stored and resolved, read-only

Add the pages read, register the section, and resolve it in the shell read and in validation. Nothing can write the section yet, so no write path exists that the guard does not cover.

- The new file in `internal/services/pages` exports what the shell needs to know about a page and nothing role-shaped: its ID, title and source, its page `scope`, and its editor's kind and whether that widget binds a scope. It answers for every current page, for a built-in page's default alone and for a candidate document, using the package's existing decoder and editor test.
- The shell service keeps one place that says whether a page is eligible for a role and one that resolves the whole state.
- Confirm on the current `main` that the pages service still keeps each built-in page eligible for its own role, so the default map never starts broken.

- [ ] The stock-state scenario passes, with the discovery and migration section counts and the startup warning text updated.
- [ ] The shell read's contract, generated outputs, the `shell`, `pages`, `runtime` and `dbvalidation` package docs, `docs/settings-architecture.md` and the `PROJECT_STATE.md` sentence are updated.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(shell): resolve system links to household pages`.

### Task 2: Roles are authored, and no write strands one

Add the two role writes and route REST page `PUT` and `DELETE` through the shell service, all behind the one guard, in one commit.

- The guard asks its one question of the state before and after the write; do not add a rule per write path or per role.

- [ ] The authoring, sparse-map, transport, guard, navigation and audit scenarios above pass, with the CLI and MCP smoke.
- [ ] The role write operations, the `409` responses and sentences on `putPage` and `deletePage`, client surfaces, generated outputs, and the `shell` and `httpapi` package docs are updated.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(shell): map system links to household pages`.
