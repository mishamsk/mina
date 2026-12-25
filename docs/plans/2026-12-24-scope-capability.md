# Plan: Widget capability follows the page's declared scope and the widget's binding (mina#g6fy)

## Goal

Land design audit finding M3 as approved (owner decision C1): what a widget may do follows the page's declared `scope` and the widget's binding, never the page id. A custom page that declares the scope of the Account, Category or Tag page takes what that page takes, backend and browser. "Page X keeps scope X" lives only in the shell's role guard. Editors stay on their home pages until mina#t3wh (M15).

## Constraints

- Build starts only after Fix PR A (mina#1vkd: M1, M2, S1, S4, S9) merges and the PR owner confirms the [open design choices](#open-design-choices). Their recommendations are not approved; a choice that goes the other way changes the tables below, so update this plan first.
- Implement exactly this fix. Editors, the six management lists and the full `transactions` browser, gain no new page. Status and Settings are fixed system pages outside page composition.
- No rule reads position, primary status, siblings or page id, except the one editor table named below. No id or internal key becomes user-visible text.
- Delete code paths rather than add guards. No new per-kind condition outside `widgetKinds`; the account conditions in `admit` stay where they are (S2 is M13 part 1's). `internal/services/shell` Go code does not change.
- No users until the pages roadmap ends: no compatibility code, transition formats or upgrade tests. No temporal comments or docs.
- Docs and the REST contract state the new rule once where they state per-page rules now, and every statement this change makes wrong is corrected. The wider consolidation of restated rules (audit S8) stays with M12 step 9.
- Tests are Go app tests through REST: rewrite the rejection rows this changes and add the acceptance rows of Task 3. No per-fix browser test, nothing for injected or unrealistic failures.
- Generated files come only from `just openapi` and `just frontend-openapi`, rerun after every rebase; never hand-merge them.

## Design

Line numbers are `main` at `8ec4b0c2`; Fix PR A moves some.

### The rule

- A page declares no scope, one fixed entity or one read from the URL. `pages` ties no scope to a page id.
- A widget binds nothing, `shell`, a fixed entity or a URL input, on every page. `shell` is the page's declared scope and needs one.
- What a kind takes is its `widgetKinds` row checked against the scope its binding resolves to, its own or the page's:
  - A `transactions` preview takes an Account, Category, Tag or Member from any source; `style: "table"` a Category or Tag.
  - `account_summary` and `account_register` take an Account from any source and always bind one.
  - `flow_report` takes a Category or Tag read from the URL; a fixed selection stays its selectors.
  - A full browser takes no scope or a Member. Every other kind takes none.
- An account widget bound to `shell` shows the page's own account and may write; any other sets `read_only` true.
- Every widget takes any `width`; `fill` still needs full width.
- A page requires no widget and no particular primary. It holds at most one editor, the editor is its primary, and an editor sits only on its home page.

### Every id-keyed rule

| Rule today | Where | After |
| --- | --- | --- |
| `hosts` keys `account`, `account_group`: exactly one own summary and one own register, the register primary | `placement.go:39-40,53-56` | Deleted. Nothing is required; "own" survives only as the write rule below. |
| `hosts` keys `category`, `category_group`, `tag`, `tag_group`: at least one shell-bound report and unfiltered preview, the preview primary | `placement.go:41-44,58-61` | Deleted. Nothing is required. |
| `hosts` keys `transactions`, the six lists, `member` | `placement.go:32-38,45,49-51` | Becomes the editor table below, still keyed by id, owned by mina#t3wh. Its "must hold" half is deleted: the role guard already requires the editor for Transactions and each list role. |
| `ownAccountWidget` and the account write rule in `admit` | `placement.go:146,152-153,169-174` | "Bound to `shell`", read from the widget alone. |
| `compose`: `dashboard(page.ID)` picks the empty host | `placement.go:88-96` | Deleted with `host`, `requirement`, `checkHost` and the host branch of `reject`: one check per widget on every page. |
| `checkFullWidth` | `placement.go:92,210-217` | Deleted, no replacement. |
| `readOnlyKinds` | `placement.go:10` | Deleted: without hosts, every kind that is not an editor sits on every page. |
| Scope pinned to `builtinDefinitions[id].Scope`; "other pages declare none" through `dashboard(id)` | `decode.go:74,387-413` | Deleted. The role guard (`internal/services/shell/roles.go:95-111`, `shell.go:417-428`) answers 409 when a write leaves a role on a page without its scope. |
| `bindingSources(id)` | `decode.go:504,533-538` | Deleted: `shell`, `fixed` and `url` on every page. |
| `inherits` only on `detailTemplate(pageID)` | `decode.go:515-520`; `widgets.go:25-26,53,65` | Applies when the resolved scope's source is `url`, on any page. The `transactions` row's `inherits` repeats its `binds` and goes. |
| `detailTemplate(page.ID)` in `checkURLInputs` | `decode.go:545` | Deleted: group URL inputs share `prefix` on every page, a group page's own scope included. |
| Full-browser binding rule | `decode.go:180-182` | Deleted. The kind's decoder takes no scope or a Member (`widgets.go:427`); where a bound or unbound browser sits is the editor table. |
| `detailTemplate`, `dashboard` | `defaults.go:142-149` | Deleted; no call site remains. |
| `pageID` threaded through widget decoding | `decode.go:96,134,168,498,511` | Removed; "inherits nothing" no longer names the page. |
| `page.ID` in rejection text | `placement.go:161-165,204` | Stays: diagnostic text for the document's author, decides nothing. |
| Id validity, catalog and source: `builtinPageIDs`, `customPageIDPattern`, `catalogued`, `catalog`, `source`, `Get`, `Profiles`, `DefaultProfile`, the path check in `Prepare` | `decode.go:64-69`; `defaults.go:10-13,152-160`; `pages.go:169-196,212,293-298`; `profile.go:42-56,69-82` | Stays: which ids exist and which have a default. No widget capability. |

### What stays keyed by page id

- One table in `placement.go`, the editor's home: `transactions` holds a full browser without a binding; `recurring`, `accounts`, `categories`, `tags`, `members` and `templates` their management list; `member` a full browser bound to `shell`.
- An editor anywhere else is rejected with today's two messages: `widgets[i].kind: <kind> is not allowed on page "<id>"` and `widgets[i].config.form: must be preview on page "<id>"`.
- mina#t3wh owns deleting the table. Nothing else in `internal/services/pages` reads a page id to decide what a widget may do.

### Custom pages by role

Each row is Mina's default, read with `view=default` and saved under a `custom_` id with nothing else changed.

| Role | The default holds | Saved under a custom id |
| --- | --- | --- |
| Account, Account group | URL Account scope, leaf or group. `summary` and `register` bound to `shell`, neither `read_only`. `register` primary with `fill`. `entity_title`; on Account a `{id}` link. | Today rejected at `widgets[0].config.read_only`. After: accepted, and both write because they bind `shell`. |
| Category, Category group, Tag, Tag group | URL scope. `flow_report` bound to `shell`. `table` preview bound to `shell`, primary. `entity_title`. | Today rejected at `widgets[0].scope`: `flow_report cannot take a url … scope`. After: accepted; report and preview follow the page's entity. |
| Member | URL Member scope. A controls widget and a full browser bound to `shell`, primary with `fill`. | Rejected before and after at `widgets[1].config.form`: an editor off its home page (mina#t3wh). |

- Backend: each accepted page maps to its role with `replacePageRoles`, which already asks only for the scope.
- Browser, from code reading: at `/pages/<id>?account=<ID>`, `?category=<ID>`, `?tag=<ID>` or `?prefix=<path>` the page draws what the built-in page draws: entity title, `{id}` link, screen-height frame from `fill`, bare URL keys for the primary, writes from `read_only` alone, the report and preview of the address's entity. Every widget already resolves its entity from its binding and none reads the route (`account-register-widget.tsx:66,87`, `account-summary-widget.tsx:86,95`, `household-flow-widget.tsx:61`, `transactions-widget.tsx:333`). The backend rejection is the only block; Task 4's screenshots prove it.
- What still differs by route belongs to the route, each with an owner: loading skeleton, fallback title, invalid-address card and visit memory (S18, mina#qwr4); the entry rail's Recent rows on an account page (S17, mina#5m5t). Once mina#qwr4 serves a role's route from the mapped page, the route passes its entity to the shell as it does for the built-in page.
- A custom page serving the Member role can hold its URL Member scope, `entity_title`, `{id}` links, compact previews bound to `shell` (the member's newest 1–8 lines, with filters) and every other non-editor widget. It cannot hold the Member's full browser: search, filters, paging, Edit mode and detail writes.

### Frontend sweep

- One rule decides a widget's capability from the route: `UrlInputsContext` (`frontend/src/features/page-scope/page-scope.ts:30,95`, set in `pages/overview-page.tsx:7` and `pages/custom-page.tsx:30`, read in `pages/page-shell.tsx:105`) resolves URL bindings only on Overview and custom routes. It is deleted: a URL binding reads the address on every route, and a detail route still passes its entity as the shell scope.
- One state becomes reachable: a `flow_report` whose URL input is missing renders nothing (`features/entity-overviews/household-flow-widget.tsx:62-63`). It shows `MissingScopeNotice`, as account widgets do.
- No widget decides a capability from the page id: `pageId` keys session state, notices and the SQL data path only.
- Route- or id-keyed rules that are not widget capability, each already owned:
  - S17, mina#5m5t: `features/ledger/entry-launch-context.ts:20-38,72`, `features/app-shell/app-shell.tsx:1079,1199,1302`, `features/command-palette/command-palette.tsx:1047`, and `features/app-shell/shell-context.ts:43`, the same Transactions search memory, which the audit does not list.
  - S18, mina#qwr4: `pages/router.tsx:46-64`, `pages/landing.tsx:16-37`, `features/page-definitions/use-page-definition.ts:105-124`, `pages/reference-list-page.tsx:21`, per-route skeletons and reserve flags.
  - S12, Fix PR E: `features/app-shell/app-shell.tsx:348`.
  - S5 and editor placement, mina#t3wh: `pages/stored-page-widgets.tsx:29` (`useBrowserPageDefinition` for the `transactions` and `member` routes), `features/ledger/transactions-widget.tsx:336-347`, `features/ledger/member-transactions.tsx`.

### Overlap with Fix PR A

- `placement.go`: A rewrites the `hosts` comment (`:28-30`) and the slot and primary logic of `checkHost` (`:110-137`). This PR deletes `requirement`, `host`, the account and report entries and `checkHost` whole, so A's slot logic goes with them. `requirePrimary` stays for the editor rule, in A's wording.
- `decode.go`: A adds `title` in `decodeWidget` (`:143` on) and moves the divider test of `decodeSwitches` (`:240`) into `widgetKinds`. This PR changes `decodeWidget`'s signature (`:134`) and its `decodeWidgetScope` call (`:168`) and deletes `:180-182`: neighbouring lines, not the same statements. `validLink` (`:380`) is A's alone.
- `widgets.go`: A adds a field to the `divider` row; this PR edits `inherits` on the `flow_report` and `transactions` rows and its comment (`:25-28`).
- Tests: A rewords `primary_widget: must be "recent" on page "tag"` (`report_pages_test.go:81`, `native_pages_test.go:215`) and adds an accepted Tag page whose primary is its second preview. This PR deletes both rejection rows and keeps the accepted one.
- Docs and contract: A edits lines 13–14 of `internal/services/pages/PACKAGE.md` and `docs/webui-design.md:297`, which this PR replaces. Both rewrite OpenAPI descriptions, so regenerate after the rebase.

### Size

Handwritten lines, generated code excluded.

| Group | Deleted | Added | What |
| --- | --- | --- | --- |
| `internal/services/pages` Go | about 200 | about 55 | `placement.go` −135/+35, `decode.go` −50/+12, `defaults.go` −10, `widgets.go` −4/+8 |
| `internal/services/shell` Go | 0 | 0 | The guard is unchanged. |
| Frontend | about 22 | about 6 | `UrlInputsContext` removed; the flow report notice |
| Go app tests | about 55 | about 75 | 13 rejection rows deleted, 13 reworded, acceptance rows added |
| Contract | 10 descriptions rewritten, about 1,500 characters shorter | | `api/openapi.yaml`, `api/client-surfaces.yaml`; no schema shape changes |
| Docs | about 16 lines | about 10 shorter lines | Listed in Tasks 2 and 3 |

- Code is about −220/+60. Tests grow slightly because the acceptance rows for the role swap are new while most changed rejections were one line each.

### Open design choices

The audit does not settle these. Each has a recommendation; none is approved.

1. **Required widgets.** Must a page declaring a URL Account, Category, Tag or Member scope hold anything? Recommend nothing: the role guard asks only for the scope, custom pages with a URL scope and free content exist today, and a requirement keyed by scope is a special page under another name. Effect: a built-in detail page can be saved without its summary, register, report, preview or browser.
2. **Required primary.** Recommend it goes with the required widgets: `primary_widget` is the author's choice and only the editor rule constrains it. Effect: a Category or Tag page whose primary is not a `table` preview opens no detail from a bare `transaction` parameter, and most of Fix PR A's M2 slot code is deleted again.
3. **One own summary and register.** Recommend no count limit: registers are not editors, already page independently and share the one detail panel.
4. **Required editor on its home page.** Recommend `pages` stops requiring it: the role guard already does for Transactions and the six lists (409), and the Member role asks only for its scope, so Member can be saved without its browser. Alternative: keep "must hold" in the editor table until mina#t3wh.
5. **Account writes on a fixed page scope.** Recommend "bound to `shell`" whether the page's Account scope is fixed or from the URL: no decision separates the two, and the test reads the widget alone. It widens Overview and custom pages that fix an Account. Alternative: URL scope only, one more condition.
6. **Flow report on a fixed page scope.** Recommend no: a report follows a Category or Tag from the URL only, and a fixed scope keeps today's rejection and selector hint, because mina#kd47 made selectors the one way to fix a selection.
7. **Flow report with its own URL binding.** Recommend accepted: the check reads the resolved scope, so `shell` on a URL-scoped page and the same scope written on the widget are one case. Alternative: `shell` only, which keeps today's rejection for one more condition.
8. **URL bindings on every page.** Recommend yes, with the browser reading URL inputs on every route; no page property can replace `bindingSources(id)`. Effects: a widget's group input on a group page shares `prefix` with the page and must name its entity kind; on a role's route the page's own entity comes from the route, so a widget that wants it binds `shell`.
9. **Page scope on any page.** Recommend any page may declare none, a fixed or a URL scope. Effects: Transactions or a list page may fix a scope for previews beside its editor; a built-in page saved without its role's scope answers 409 from the role guard, not 400 at `scope`; a built-in page whose role is remapped may declare anything.
10. **Width.** Recommend deleting the rule with no replacement. Effect: a narrow or wide management list or register is expressible.
11. **Full browser's scope.** Recommend "no scope or a Member" in the kind's decoder, the one addition in `pages`: without it a `member` page whose role is remapped could bind its browser to an entity the browser cannot show. mina#t3wh widens it with S5.
12. **Flow report missing its URL input.** Recommend the notice account widgets show, without a heading.
13. **Visit memory.** The remembered last location keeps URL input keys only on Overview and custom routes (`frontend/src/pages/landing.tsx:31-33`). Recommend leaving it to mina#qwr4's one route table (S18) instead of patching the per-route list here.

### For mina#t3wh

Text for ledger row P-t3wh:

```text
Left by audit fix C (mina#g6fy, design audit M3):
- The editor table in internal/services/pages/placement.go is the last rule keyed by page id: a management list or the unbound full browser sits only on its list page, and a full browser bound to the shell only on `member`. M15 deletes the table. "At most one editor per page, and it is the primary" stays.
- A full browser takes no scope or a Member (its config decoder). With S5's single component it takes any scope a preview takes, from `shell`, a fixed entity or the URL.
- Acceptance: Mina's default Member page saved under a custom id is accepted and serves the `member` role with its full browser. Until then such a page holds previews only.
- Browser: useBrowserPageDefinition (frontend/src/pages/stored-page-widgets.tsx:29) keys the bare-address prefill to the `transactions` and `member` routes, and TransactionsWidget (frontend/src/features/ledger/transactions-widget.tsx:336-347) draws a bound full browser only for a Member. Both become properties of the widget.
- Rejection rows to flip: the editor-off-its-home rows in account_pages_test.go, member_pages_test.go, native_pages_test.go and report_pages_test.go.
```

## Success Criteria

- [ ] `grep -nE "page\.ID|pageID|detailTemplate|dashboard\(" internal/services/pages/*.go` finds only the editor table's lookup, rejection text, and the id, catalog and source code listed as staying.
- [ ] Mina's default Account, Account group, Category, Category group, Tag and Tag group pages, saved under custom ids, are accepted, read back identical without notices and map to their roles. The Member default is rejected at its browser, and with a `shell`-bound preview in its place is accepted and maps to `member`.
- [ ] A built-in page takes what a custom page takes: a narrow and wide pair, a URL-bound preview, and a fixed page scope inherited by a preview beside its editor.
- [ ] A built-in detail page saved without its role's scope answers 409 naming the role.
- [ ] Editors stay home: every editor-off-its-home rejection still rejects, with the two messages above.
- [ ] In the browser a URL-bound widget resolves on a built-in route, and a flow report without its URL input shows the missing-input notice.
- [ ] `internal/services/pages/PACKAGE.md`, the REST contract and the docs named in the tasks state the rule once and name no page where the rule no longer does.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass; the browser suite runs because URL inputs now resolve on every route.
- [ ] One ready pull request, `UI impact: yes`, with the Task 4 screenshots; it is recorded on mina#g6fy as `work.pr_url` and the issue stays open.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Start from main with Fix PR A merged

Rebase on `origin/main` once Fix PR A has merged and the PR owner has confirmed the open design choices.

- [ ] The [overlap](#overlap-with-fix-pr-a) holds as described, and the success-criteria `grep` finds no id-keyed rule missing from the [table](#every-id-keyed-rule). Otherwise stop and report to the PR owner before writing code.
- [ ] No commit.

### Task 2: The browser reads URL inputs on every route

Delete `UrlInputsContext` and its two providers, so `useBoundScope` and `StoredPage` always read the address. The flow report shows `MissingScopeNotice` for a missing URL input. Safe alone: the backend still rejects the documents that would reach the new states.

- Docs in the same commit: `frontend/src/features/page-scope/PACKAGE.md` (lines 10 and 15), `frontend/src/pages/PACKAGE.md` (the Overview and custom pages bullet), `frontend/src/features/entity-overviews/PACKAGE.md` (line 11, the unresolved report).

- [ ] `just pre-commit` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(page-scope): read URL inputs on every page`.

### Task 3: Pages check capability by scope and binding

Land [the rule](#the-rule) and every row of [the table](#every-id-keyed-rule) in `internal/services/pages`, then the contract and docs.

- Contract: rewrite the descriptions of `PageDefinition`, `PageScope`, `PageWidgetScope`, `PageUrlScope`, `FlowReportPageWidget`, `AccountSummaryPageWidget`, `AccountRegisterPageWidget` and both `read_only` properties (`api/openapi.yaml:7851,7897,7903,7912,8123,8663,8693,8695,8727`) and the `putPage` MCP description (`api/client-surfaces.yaml:169`). Regenerate.
- Docs: `internal/services/pages/PACKAGE.md` (the placement, composition, detail-template, editability and scope bullets become the rule, once); `docs/frontend-architecture.md:113`; `docs/webui-design.md:287,296-298,342`; `docs/household-flow-reporting.md:24`; `PROJECT_STATE.md:33` ("in their fixed compositions").
- Rejection rows that become accepted, deleted: "template register fixes its account", "URL binding on Accounts" (`account_pages_test.go`); "missing scoped preview", "fixed filter on a scoped preview", "second account chart", "shared row on a list page", "report primary", "missing widget binding" (`native_pages_test.go`); "URL flow report", "fixed shell on a list page", "URL preview on a detail page" (`page_scopes_test.go`); "only report unbound", "primary report" (`report_pages_test.go`).
- Rejection rows reworded: every editor-off-its-home row; "wrong widget binding", "unsupported widget binding" (`native_pages_test.go`); "inherit without a page scope", "binding on a list page", "fixed shell on a detail page" (`page_scopes_test.go`); "browser fixed to a member", "unbound browser" (`member_pages_test.go`). "missing page scope" and "wrong page scope" become one 409 row in `page_roles_test.go`.
- Acceptance rows added: the role swap, as one loop over the defaults read with `view=default`; a built-in page taking what a custom page takes; the 409 row.

- [ ] `just pre-commit`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): let widget capability follow the declared scope and binding`.

### Task 4: Evidence and pull request

Serve demo data with `just ui-evidence` on a port no other worktree uses. Save scratch pages through REST; they are evidence, never committed.

- Capture at 1440x900: the Account default under a custom id at `?account=<ID>` with detail open and its write actions showing; the Tag default under a custom id at `?tag=<ID>`; the same page without the key, showing the notices; the Tags page holding a narrow and wide pair above its list.

- [ ] `just test-frontend-e2e` passes on the final tree.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria), attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`, and return its URL to the PR owner.
