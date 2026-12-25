# Plan: Widget capability follows the page's declared scope and the widget's binding (mina#g6fy)

## Goal

Land design audit finding M3 as approved (owner decision C1): what a widget may do follows the page's declared `scope` and the widget's binding, never the page id. A custom page that declares the scope of the Account, Category or Tag page takes what that page takes, backend and browser. "Page X keeps scope X" lives only in the shell's role guard. Editors are unchanged until mina#t3wh (M15).

## Constraints

- Build starts only after Fix PR A (mina#1vkd: M1, M2, S1, S4, S9) merges.
- Implement exactly this fix. Editors, the six management lists and the full `transactions` browser, keep today's rule. Status and Settings are fixed system pages outside page composition.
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
- A widget follows the page when it binds `shell` and the page's scope comes from the URL.
- What a kind takes is its `widgetKinds` row checked against the scope its binding resolves to:
  - A `transactions` preview takes an Account, Category, Tag or Member from any source; `style: "table"` a Category or Tag.
  - `account_summary` and `account_register` take an Account from any source and always bind one. One that follows the page may write; any other sets `read_only` true.
  - `flow_report` takes a Category or Tag only by following the page; a fixed selection stays its selectors.
  - A full browser takes no scope or a Member. Every other kind takes none.
- Every widget takes any `width`; `fill` still needs full width.
- `widgets` stays nonempty. Past that and the editor rule, a page requires no particular widget or primary.
- The browser decides the same way: every route reads URL inputs from the address, and a detail route supplies only the value of a URL scope of its own entity kind and leaf or group.

### Every id-keyed rule

| Rule today | Where | After |
| --- | --- | --- |
| `hosts` keys `account`, `account_group`: exactly one own summary and one own register, the register primary | `placement.go:39-40,53-56` | Deleted. Nothing is required; "own" survives only as the write rule below. |
| `hosts` keys `category`, `category_group`, `tag`, `tag_group`: at least one shell-bound report and unfiltered preview, the preview primary | `placement.go:41-44,58-61` | Deleted. Nothing is required. |
| `hosts` keys `transactions`, the six lists, `member` | `placement.go:32-38,45,49-51` | Becomes the editor table below with the same effect, still keyed by id, owned by mina#t3wh. |
| `ownAccountWidget` and the account write rule in `admit` | `placement.go:146,152-153,169-174` | "Follows the page", read from the widget's binding and the page's scope. |
| `compose`: `dashboard(page.ID)` picks the empty host | `placement.go:88-96` | Deleted with `host`, `requirement`, `checkHost` and slot matching: one check per widget on every page, then the editor table. |
| `checkFullWidth` | `placement.go:92,210-217` | Deleted, no replacement. |
| `readOnlyKinds` | `placement.go:10` | Deleted: every kind that is not an editor sits on every page. |
| Scope pinned to `builtinDefinitions[id].Scope`; "other pages declare none" through `dashboard(id)` | `decode.go:74,387-413` | Deleted. The role guard (`internal/services/shell/roles.go:95-111`, `shell.go:417-428`) answers 409 when a write valid on its own leaves a role on a page without its scope. |
| `bindingSources(id)` | `decode.go:504,533-538` | Deleted: `shell`, `fixed` and `url` on every page. |
| `inherits` only on `detailTemplate(pageID)` | `decode.go:515-520`; `widgets.go:25-26,53,65` | Applies when the widget follows the page, on any page. The `transactions` row's `inherits` repeats its `binds` and goes. |
| `detailTemplate(page.ID)` in `checkURLInputs` | `decode.go:545` | Deleted: group URL inputs share `prefix` on every page, a group page's own scope included. |
| Full-browser binding rule | `decode.go:180-182` | Deleted. The kind's decoder takes no scope or a Member (`widgets.go:427`); which binding sits where is the editor table. |
| `detailTemplate`, `dashboard` | `defaults.go:142-149` | Deleted; no call site remains. |
| `pageID` threaded through widget decoding | `decode.go:96,134,168,498,511` | Removed; "inherits nothing" no longer names the page. |
| `page.ID` in rejection text | `placement.go:161-165,204` | Stays: diagnostic text for the document's author, decides nothing. |
| Id validity, catalog and source: `builtinPageIDs`, `customPageIDPattern`, `catalogued`, `catalog`, `source`, `Get`, `Profiles`, `DefaultProfile`, the path check in `Prepare` | `decode.go:64-69`; `defaults.go:10-13,152-160`; `pages.go:169-196,212,293-298`; `profile.go:42-56,69-82` | Stays: which ids exist and which have a default. No widget capability. |

### What stays keyed by page id

- One table in `placement.go`, the editor's home, with today's effect: `transactions` holds exactly one full browser without a binding; `recurring`, `accounts`, `categories`, `tags`, `members` and `templates` their management list; `member` a full browser bound to `shell`. The editor is the page's primary and sits on no other page.
- mina#t3wh owns the table. Nothing else in `internal/services/pages` reads a page id to decide what a widget may do.

### Custom pages by role

Each row is Mina's default, read with `view=default` and saved under a `custom_` id with nothing else changed.

| Role | The default holds | Saved under a custom id |
| --- | --- | --- |
| Account, Account group | URL Account scope, leaf or group. `summary` and `register` bound to `shell`, neither `read_only`. `register` primary with `fill`. `entity_title`; on Account a `{id}` link. | Today rejected at `widgets[0].config.read_only`. After: accepted, and both write because they follow the page. |
| Category, Category group, Tag, Tag group | URL scope. `flow_report` bound to `shell`. `table` preview bound to `shell`, primary. `entity_title`. | Today rejected at `widgets[0].scope`: `flow_report cannot take a url … scope`. After: accepted; report and preview follow the page's entity. |
| Member | URL Member scope. A controls widget and a full browser bound to `shell`, primary with `fill`. | Rejected before and after at `widgets[1].config.form`: an editor off its home page (mina#t3wh). |

- Backend: each accepted page maps to its role with `replacePageRoles`, which asks only for the scope.
- Browser, from code reading: at its own address, `/pages/<id>?account=<ID>`, `?category=<ID>`, `?tag=<ID>` or `?prefix=<path>`, each accepted page draws its default's content: entity title, `{id}` link, screen-height frame from `fill`, bare URL keys for the primary, writes from `read_only` alone, the report and preview of the address's entity. The four scope-taking kinds resolve their entity through `useBoundScope` (`account-register-widget.tsx:66`, `account-summary-widget.tsx:86`, `household-flow-widget.tsx:61`, `transactions-widget.tsx:333`). Task 5's screenshots prove it.
- A role's route keeps loading the built-in page until mina#qwr4 (S18). What else differs between the two addresses is listed with its owner in the [frontend sweep](#frontend-sweep).
- A custom page serving the Member role can hold its URL Member scope, `entity_title`, `{id}` links, compact previews bound to `shell` (the member's newest 1–8 lines, with filters) and every other non-editor widget. It cannot hold the Member's full browser: search, filters, paging, Edit mode and detail writes.

### Frontend sweep

Four rules decide by route what a widget resolves or keeps. All change:

| Rule today | Where | After |
| --- | --- | --- |
| URL bindings resolve only on Overview and custom routes (`UrlInputsContext`) | `features/page-scope/page-scope.ts:30,95`; `pages/overview-page.tsx:7`; `pages/custom-page.tsx:30`; `pages/page-shell.tsx:105` | Deleted: every route reads URL inputs. |
| A detail route's entity replaces whatever the page declares | `pages/page-shell.tsx:101-113,145,153`; `features/widget-host/widget-host.tsx:236` | The declared scope decides. The route's entity is the value of a URL scope of its kind and leaf or group, resolved once for the title, `{id}` links and both hosts. Otherwise a built-in page whose role moved away could declare account A and write to the route's account B. |
| The full browsers' filter writes delete `account`, `category`, `tag`, `member` and 13 more keys that nothing reads | `features/ledger/transaction-page-position.ts:25-46,187-189` | The list shrinks to the keys the writer sets, `class`, `filter` and `q`, so a search keeps another widget's URL input (`docs/frontend-architecture.md:135`). |
| The remembered last visit keeps URL input keys only on Overview and custom routes | `pages/landing.tsx:31-33` | Kept on every route; a group route's `prefix` is stored once. The route list stays mina#qwr4's. |

- One state becomes reachable: a `flow_report` whose URL input is missing renders nothing (`features/entity-overviews/household-flow-widget.tsx:62-63`). It shows `MissingScopeNotice`, as account widgets do.
- No widget decides a capability from the page id: `pageId` keys session state, notices and the SQL data path only.
- Route- or id-keyed rules that are not a consequence of this fix, each with its owner:
  - S17, mina#5m5t: `features/ledger/entry-launch-context.ts:20-38,72`, `features/app-shell/app-shell.tsx:1079,1199,1302`, `features/command-palette/command-palette.tsx:1047`, `features/app-shell/shell-context.ts:43`. The entry rail's Recent rows come from loaded previews on Overview and custom routes only (`entry-launch-context.ts:78-81`), so they differ on Account, Category and Tag routes.
  - S18, mina#qwr4: `pages/router.tsx:46-64`, `pages/landing.tsx:16-37`, `features/page-definitions/use-page-definition.ts:105-124`, `pages/reference-list-page.tsx:21`, per-route skeletons, fallback titles, invalid-address cards and address parsing.
  - S12, Fix PR E: `features/app-shell/app-shell.tsx:348`. A custom route focuses its heading and keeps its page instance when the entity changes (`pages/custom-page.tsx:12-26`); a detail route is keyed by entity (`pages/account-page.tsx:46`, `pages/entity-overview-page.tsx:52`).
  - S5 and editor placement, mina#t3wh: `pages/stored-page-widgets.tsx:29` (`useBrowserPageDefinition` for the `transactions` and `member` routes), `features/ledger/transactions-widget.tsx:336-347`, `features/ledger/member-transactions.tsx`.

### Overlap with Fix PR A

- `placement.go`: on A's branch at `58ef83cc`, A rewrites the `hosts` comment, makes `requirement.primary` a description, has `checkHost` match slots by test, adds `edits` and turns `requirePrimary` into a lookup by predicate (`:16-32,68-86,110-143,207-216`). This PR deletes `requirement`, `host`, the account and report entries and `checkHost`, so A's slot matching goes. With only the editor rule left, `primary_widget` is compared with the found editor's id and the predicate form goes; A's message wording stays.
- `decode.go`: A adds `title` in `decodeWidget` (`:143` on) and moves the divider test of `decodeSwitches` (`:240`) into `widgetKinds`. This PR changes `decodeWidget`'s signature (`:134`) and its `decodeWidgetScope` call (`:168`) and deletes `:180-182`: neighbouring lines, not the same statements. `validLink` (`:380`) is A's alone.
- `widgets.go`: A adds a field to the `divider` row; this PR edits `inherits` on the `flow_report` and `transactions` rows and its comment (`:25-28`).
- Tests: A rewords `primary_widget: must be "recent" on page "tag"` (`report_pages_test.go:81`, `native_pages_test.go:215`) and adds an accepted Tag page whose primary is its second preview. This PR deletes both rejection rows and keeps the accepted one.
- Browser: A rewords `MissingScopeNotice` (`476decc6`); this PR reuses it unchanged.
- Docs and contract: A edits lines 13–14 of `internal/services/pages/PACKAGE.md` and `docs/webui-design.md:297`, which this PR replaces. Both rewrite OpenAPI descriptions, so regenerate after the rebase.

### Size

Estimates in handwritten lines, generated code excluded.

| Group | Deleted | Added | What |
| --- | --- | --- | --- |
| `internal/services/pages` Go | about 195 | about 60 | `placement.go` −130/+40, `decode.go` −50/+12, `defaults.go` −10, `widgets.go` −4/+8 |
| `internal/services/shell` Go | 0 | 0 | The guard is unchanged. |
| Frontend | about 50 | about 25 | `UrlInputsContext` −22/+2, filter key list −17, the shell scope in `StoredPage` −5/+10, visit keys −4/+6, flow report notice −1/+3 |
| Go app tests | about 55 | about 80 | 13 rejection rows deleted, about 9 reworded, 1 moved to a 409 row, acceptance rows added |
| Contract | 13 descriptions rewritten, shorter overall | | `api/openapi.yaml`, `api/client-surfaces.yaml`; no schema shape changes |
| Docs | about 20 lines | about 13 shorter lines | Listed in Tasks 2 and 3 |

### Design choices

Settled as recommended: owner decision r:epmr.r1 approved choices 1 and 2 as written, and the auditor confirmed choices 3 to 14. The audit did not settle these; where the design critic's position differed, it follows.

1. **Required widgets.** Recommend none past the nonempty array and the editor rule: no id may key them, keying them by scope restricts custom pages that are free today, and M12 composes pages freely. This is a product loss that needs explicit approval: M2 kept the slots, and a built-in Account, Category or Tag page could be saved with none of its entity's content. If slots must stay, they are what the role needs and belong in the role guard beside its scope.
   - Critic: require at least one shell-bound data widget on a page with a URL scope, so an entity page always shows its entity. It also restricts custom pages.
2. **Required primary.** Recommend it goes with choice 1: only the editor rule constrains `primary_widget`. Effect: a page whose primary is neither a `table` preview nor a register opens no detail from a bare `transaction` parameter, and Fix PR A's slot matching is deleted again.
3. **One own summary and register.** Recommend no count limit: each register owns its detail panel and opening one closes the other.
4. **Editor on its home page.** Recommend no change at all: every home page keeps exactly its editor as primary, Member's browser included, until mina#t3wh.
   - Critic: the same for Member, but drop the requirement for Transactions and the lists, where the role guard repeats it. That needs a Member-only flag in a table M15 deletes.
5. **Account writes.** Recommend only a widget that follows the page: what the Account pages have today, keyed by scope. On a fixed page scope it stays read-only, or a writable register could sit beside a management list.
6. **Flow report on a fixed page scope.** Recommend no: a fixed scope keeps today's rejection and selector hint, because mina#kd47 made selectors the one way to fix a selection.
7. **Flow report with its own URL binding.** Recommend no: following the page is today's capability keyed by scope, and the same test as choice 5.
   - Critic: accept it, and have the report name its entity when it is not the page's, which is new UI.
8. **URL bindings on every page.** Recommend yes; no page property can replace `bindingSources(id)`. Effects: the first, third and fourth browser rules above; a widget's group input on a group page shares `prefix` and must name the page's entity kind; on a role's route a widget that wants the route's entity binds `shell`.
9. **Page scope on any page.** Recommend any page may declare none, a fixed or a URL scope, subject to the roles it serves. Effects: Transactions or a list page may fix a scope for previews beside its editor; a write valid on its own that leaves a role without its scope answers 409 from the role guard, not 400 at `scope`; a built-in page whose role is remapped may declare anything.
10. **Width.** Recommend deleting the rule with no replacement; `fill` keeps needing full width. Effect: a narrow or wide management list or register is expressible.
11. **Full browser's scope.** Recommend "no scope or a Member" in the kind's decoder, the one addition in `pages`: without it a `member` page whose role is remapped could bind its browser to an entity the browser cannot show. mina#t3wh widens it with S5.
12. **Flow report missing its URL input.** Recommend `MissingScopeNotice` as Fix PR A words it, without a heading.
13. **Visit memory.** Recommend keeping URL input keys on every route in this PR: restoring the last visit would otherwise drop an input this PR makes possible. The route list stays mina#qwr4's (S18).
14. **Route entity against the declared scope.** Recommend the declared scope decides, the second browser rule above. Effect until mina#qwr4: a built-in page whose role moved away shows what it declares at the role's old address.

### For mina#t3wh

Text for ledger row P-t3wh:

```text
Left by audit fix C (mina#g6fy, design audit M3):
- The editor table in internal/services/pages/placement.go is the last rule keyed by page id: each home page holds exactly one editor, its own, as its primary, and an editor sits on no other page. The unbound full browser's home is `transactions`, the shell-bound one's is `member`. M15 deletes the table. "At most one editor per page, and it is the primary" stays.
- The role guard repeats the requirement for Transactions and the six lists (internal/services/shell/roles.go:105); the Member role asks only for its scope.
- A full browser takes no scope or a Member (its config decoder). With S5's single component it takes any scope a preview takes, from `shell`, a fixed entity or the URL.
- Acceptance: Mina's default Member page saved under a custom id is accepted and serves the `member` role with its full browser. Until then such a page holds previews only.
- Browser: useBrowserPageDefinition (frontend/src/pages/stored-page-widgets.tsx:29) keys the bare-address prefill to the `transactions` and `member` routes, and TransactionsWidget (frontend/src/features/ledger/transactions-widget.tsx:336-347) draws a bound full browser only for a Member. Both become properties of the widget.
- Contract: "the primary widget of the Transactions and Member pages" (TransactionsFullWidgetConfig, api/openapi.yaml:8729) goes with the table.
- Rejection rows to flip: the editor-off-its-home rows in account_pages_test.go, member_pages_test.go, native_pages_test.go and report_pages_test.go.
```

## Success Criteria

- [ ] `grep -nE "page\.ID|pageID|detailTemplate|dashboard\(" internal/services/pages/*.go` finds only the editor table's lookup, rejection text, and the id, catalog and source code listed as staying.
- [ ] Mina's default Account, Account group, Category, Category group, Tag and Tag group pages, saved under custom ids, are accepted, read back identical without notices and map to their roles. The Member default is rejected at its browser; a custom page with a URL Member scope and a `shell`-bound preview maps to `member`.
- [ ] A built-in page takes what a custom page takes: a narrow and wide pair, a URL-bound preview, and a fixed page scope inherited by a preview beside its editor.
- [ ] A write valid on its own that leaves a role without its scope answers 409 naming the role; a document invalid on its own still answers 400.
- [ ] Editors are unchanged: every editor row in the Go app tests keeps its outcome.
- [ ] In the browser a URL-bound widget resolves on a built-in route and keeps its input through a search in the full browser and a last-visit restore, and a flow report without its URL input shows the missing-input notice.
- [ ] `internal/services/pages/PACKAGE.md`, the REST contract and the docs named in the tasks state the rule once and name no page where the rule no longer does.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass; the browser suite runs because URL inputs now resolve on every route.
- [ ] One ready pull request, `UI impact: yes`, with the Task 5 screenshots; it is recorded on mina#g6fy as `work.pr_url` and the issue stays open.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Start from main with Fix PR A merged

Rebase on `origin/main` once Fix PR A has merged.

- [ ] The [overlap](#overlap-with-fix-pr-a) holds as described, and the success-criteria `grep` finds no id-keyed rule missing from the [table](#every-id-keyed-rule). Otherwise stop and report to the PR owner before writing code.
- [ ] No commit.

### Task 2: The browser lets the declared scope decide on every route

The four rows of the [frontend sweep](#frontend-sweep) and the flow report notice. Safe alone: the backend still rejects the documents that would reach the new states.

- Docs in the same commit: `frontend/src/features/page-scope/PACKAGE.md` (lines 10 and 15), `frontend/src/features/widget-host/PACKAGE.md` (line 10), `frontend/src/pages/PACKAGE.md` (lines 9, 13 and 18), `frontend/src/features/entity-overviews/PACKAGE.md` (line 11).

- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(page-scope): let the declared scope decide on every route`.

### Task 3: Pages check capability by scope and binding

Land [the rule](#the-rule) and every row of [the table](#every-id-keyed-rule) in `internal/services/pages`, then the contract and docs.

- Contract: rewrite the descriptions of `PageDefinition`, `PageScope`, `PageWidgetScope`, `PageUrlScope`, `FlowReportPageWidget`, its `config` and `excluded_contributor_id`, the `transactions` preview, `AccountSummaryPageWidget`, `AccountRegisterPageWidget` and both `read_only` properties (`api/openapi.yaml:7851,7897,7903,7912,8123,8342,8381,8399,8663,8693,8695,8727`) and the `putPage` MCP description (`api/client-surfaces.yaml:169`). Regenerate.
- Docs: `internal/services/pages/PACKAGE.md` (the placement, composition, detail-template, editability and scope bullets become the rule, once); `docs/frontend-architecture.md:113`; `docs/webui-design.md:287,295-298,342`, and `:361-366`, which describe Mina's default Category, Tag and Member pages and say so, since nothing there is required; `docs/household-flow-reporting.md:20,24`; `PROJECT_STATE.md:33` ("in their fixed compositions").
- Rejection rows that become accepted, deleted: "template register fixes its account", "URL binding on Accounts" (`account_pages_test.go`); "missing scoped preview", "fixed filter on a scoped preview", "second account chart", "shared row on a list page", "report primary", "missing widget binding" (`native_pages_test.go`); "fixed shell on a list page", "URL preview on a detail page" (`page_scopes_test.go`); "only report unbound", "primary report" (`report_pages_test.go`).
- "missing page scope" (`native_pages_test.go`) is deleted: its `shell`-bound widgets fail first, which "inherit without a page scope" covers. "wrong page scope" is valid on its own and becomes the 409 row in `page_roles_test.go`.
- Rejection rows reworded, only where the message changes: editor rows that named a page's required widgets; "wrong widget binding", "unsupported widget binding" (`native_pages_test.go`); "inherit without a page scope", "binding on a list page", "fixed shell on a detail page" (`page_scopes_test.go`); "browser fixed to a member" (`member_pages_test.go`).
- Acceptance rows added: the role swap, as one loop over the defaults read with `view=default`; a custom Member page holding only a `shell`-bound preview, mapped to `member`; a built-in page taking what a custom page takes.

- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): let widget capability follow the declared scope and binding`.

### Task 4: Long widget titles stay inside their widget

A long configured `title` overflows the `table` heading, which lacks `wrap-anywhere`, and the inline heading of the account summary's card, which has only `min-w-0` (`features/widget-frame/widget-frame.tsx`). Add `wrap-anywhere` to both, so a long title wraps inside its widget in every heading variant on narrow and wide screens. No new test; Task 5 shows it.

- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(widget-frame): keep long widget titles inside their widget`.

### Task 5: Evidence and pull request

Serve demo data with `just ui-evidence` on a port no other worktree uses. Save scratch pages through REST; they are evidence, never committed.

- Capture at 1440x900: the Account default under a custom id at `?account=<ID>` with detail open and its write actions showing; the Tag default under a custom id at `?tag=<ID>`; the same page without the key, showing the notices; Transactions holding a URL-bound preview at `?tag=<ID>` after a search in its browser; the Tags page with its list narrow beside a wide widget; a long configured title on a `table` preview and on an account summary heading.
- Check by hand that reopening Mina on the last visit keeps `?tag=<ID>` on Transactions.

- [ ] `just test-frontend-e2e` passes on the final tree.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria), attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`, and return its URL to the PR owner.
