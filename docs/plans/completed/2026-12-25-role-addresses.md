# Plan: Canonical links open the page mapped to their role (mina#qwr4, M14.2)

## Goal

Second step of M14 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md). The backend already stores which page serves each of the fifteen roles and returns it as `page_roles.effective` in `GET /api/shell`; the browser ignores it and renders a fixed page at each canonical address.

After this step every canonical address renders the page read its role names, with the address's entity as the page's inherited scope. One table lists the canonical addresses, one resolver says which page an address shows, and one screen renders every page.

This plan settles three things the next two M14 plans build on, [exact addresses](2026-12-25-exact-page-addresses.md) (mina#5m5t) and [destinations](2026-12-25-navigation-destinations.md) (mina#1nce): the route table, the showing page, and what each widget kind declares as its page's address owner.

## What changes on screen

- A household page mapped to a role opens from that role's address and from every link that already targets it. Mapping a custom page to the Account role makes every account link open that page with the account as its entity.
- A role whose stored page cannot serve it shows Mina's default page for it, with no warning in the browser.
- While a page loads, the placeholder follows the page being read: a built-in page keeps its title, reserved rows and skeleton at any address, and any other page shows the neutral title and plain skeleton.
- A canonical address opened while the shell settings cannot load shows "This page could not be loaded." with Retry.
- An entity address without a valid entity shows one not-found state on all seven entity addresses, Member's today. See [Decisions](#decisions).
- The palette's Enter hint on an account result reads "opens account" or "opens account group".
- A page whose primary is one of the six lists, read-only or editable, waits for a fresh read of its definition each time it mounts, wherever it shows. Today only the six built-in list pages wait.
- Nothing else changes for a household that maps no role.

## Constraints

- Owner decisions; do not reopen them.
  - r:kvpr.r1: fifteen roles. The short addresses stay canonical and follow reassignment.
  - r:qezy.r1: role keys stay as they are. A canonical address whose first shell read fails shows "could not be loaded" with Retry. Entity search in the palette opens an entity's page through its role.
  - r:ewsc.r1 (C1, E1) and audit M7: no "Manage" commands and no management jumps are added.
  - r:w058.r1 (C1, D1, F1) and r:pj51.r1: `primary_widget` means only who owns the bare URL keys, the page's one editor and entry focus.
  - r:phq2.r1 and audit M8: the browser shows no backend notice text, role key, page id or raw JSON.
  - r:vr75.r1: Status and Settings are fixed system pages. Their routes stay as they are.
- No users until the pages roadmap ends: the saved last visit changes shape in place, with no reader for the old shape and no test for it.
- No rule keyed by a pathname, a page id or a widget kind where a property would do. The two tables this plan adds are the only places that name a canonical address or a built-in page.
- No backend change. `api/openapi.yaml` and the generated client already carry `page_roles.effective` and the `view` query of `GET /api/pages/{page_id}`.
- Package docs go through the `write-package-docs` skill. `docs/architecture.md`, `VISION.md` and `SCOPE.md` are not edited.
- No temporal comments, no compatibility code, no second path beside the one a rule replaces.

### Confirm these shapes

M13 (parts 1 to 5) is being built while this plan is written. Confirm each shape below before writing code; if one is missing or materially different, stop and report to the PR owner.

- **On the branch today:**
  - `GET /api/shell` returns `page_roles.effective`, one `{page_id, view?}` per role for all fifteen, and `view` is `default` exactly when the role falls back to Mina's default of its built-in page.
  - `frontend/src/store/page-instance.ts` publishes the showing page instance and exports `leavesPageInstance(current, next)`; its readers are the shell's blocker, the command palette and `useBrowserPageDefinition`.
  - `StoredPage` in `frontend/src/pages/page-shell.tsx` keys the whole page frame by the instance key and gives a route's entity to a declared URL scope of the same kind.
  - The app shows its splash until the first `getShell()` settles (`ReadyShell` in `frontend/src/app.tsx`), so routes never render before the shell read succeeds or fails.
- **M13 part 2 ([local controls](2026-12-25-local-controls.md)):** widget session state, session parameters included, is kept in `frontend/src/store/widgets.ts` under `widgetStateKey(pageId, widgetId)`, and `widget-url` gives only the primary the router's parameters. After it, the address holds no key of a widget that is not primary except a detail key.
- **M13 part 3 ([read-only lists](2026-12-25-read-only-lists.md)):** each of the six list kinds has a read-only form of the same kind, and a page without an editor may name one as `primary_widget`.
- **M13 part 4 ([previews, one read](2026-12-25-previews-one-read.md)):** mounted widgets publish Entry's Recent rows by page instance and widget id, and `entry-launch-context.ts` holds no branch by pathname, page id or DOM marker for them, so `currentStoredPageId` has no caller left. If a read of `getPagesSnapshot().records[pageId]` remains there, move it onto the page read key with the other readers.
- **M13 part 5 ([browse table](2026-12-24-browse-transactions-table.md)):** each `transactions` form owns one list of its parameters, the `browse` form's being the `full` form's without `anchor_date`.
- **M18 ([period control](2026-12-25-period-control.md)), whenever it is built:** it keys a control's window by page id, view and widget id through `widgetStateKey`, never by the entity. This plan must leave that possible: the view goes into the key, the entity does not.

### Files

- New: `frontend/src/models/page-routes.ts` (the route table, its address builder and the rule that reads an entity from a value), and one screen file under `frontend/src/pages/` that also holds the built-in placeholders.
- Deleted: the fifteen route components and their helpers under `frontend/src/pages/` (`overview-page.tsx`, `transactions-page.tsx`, `recurring-page.tsx`, `accounts-page.tsx`, `account-page.tsx`, `account-group-page.tsx`, `categories-page.tsx`, `category-page.tsx`, `category-group-page.tsx`, `tags-page.tsx`, `tag-page.tsx`, `tag-group-page.tsx`, `members-page.tsx`, `member-page.tsx`, `templates-page.tsx`, `entity-overview-page.tsx`, `reference-list-page.tsx`) and `custom-page.tsx`.
- Changed:
  - `frontend/src/pages/`: `router.tsx`, `landing.tsx`, `page-shell.tsx`, `stored-page-widgets.tsx`, `use-page-instance.ts`, `index.ts`.
  - `frontend/src/store/`: `page-instance.ts`, `page-definitions.ts`, `widgets.ts`, `recurring-definition-editor.ts` only if its reader changes, `index.ts`.
  - `frontend/src/features/page-definitions/` (`use-page-definition.ts`, `index.ts`), `frontend/src/features/page-scope/`, `frontend/src/features/widget-host/` (`widget-registry.ts`, `widget-host.tsx`, `index.ts`), `frontend/src/models/page-definition.ts`.
  - Readers of the session key: `frontend/src/features/sql-widget/` (`sql-widget.tsx`, `reports.ts`), `frontend/src/features/entity-overviews/` (`household-flow-widget.tsx`, `use-household-flow-widget.ts`), `frontend/src/features/widget-url/` and whatever M13 part 2 added.
  - `frontend/src/app.tsx`, `frontend/src/features/command-palette/command-palette.tsx`, `frontend/src/services/indexeddb/` for the visit's shape.
  - Browser specs under `frontend/tests/e2e/`, only where [Tests](#tests) says.
- Do not change: `pagePath`, `pageDestination` and the icon map in `frontend/src/features/app-shell/shell-context.ts`, the menu, the palette's page commands and `Landing`'s choice of target, which are mina#1nce's; the `/pages/<id>` redirect for an id that is not a custom page, the session Transactions search, the entry date, what starts a visit, a browse table's wait and the recurring editor, which are mina#5m5t's; any link's target; `internal/`; `api/`.

### Docs

- `docs/webui-design.md`:
  - Layout & Structure gains one bullet that defines roles: each canonical address and system link opens the household page chosen for it, Mina's built-in page unless another is mapped, so "the page serving Overview" has a meaning.
  - In the root-path bullet, the sentence "If shell settings cannot load, the root path opens Overview." becomes: the root path then opens the Overview address, and every canonical address shows "This page could not be loaded." with Retry, which reads the shell settings again.
  - Command palette: "Account and account-group results open their register with Enter" becomes "open their page with Enter".
  - Stored list and detail pages: "Headers render before the definition read and keep the built-in title until it loads." becomes the [loading](#loading) rule.
  - Any sentence that states an invalid-address message of an entity page takes the [one state](#addresses-that-show-no-page).
- `docs/frontend-architecture.md`:
  - Pages and Widgets: the page-instance bullet states the page read, the key and the address test of [the showing page](#the-showing-page); the session-state bullet says page id, view and widget id; the shared-shell bullet names the one screen and drops `PageShell`'s invalid-address use if it goes; one bullet says the address owner's kind declares its parameters and how it takes its page's defaults, in the widget registry.
  - Browser storage: the return-location sentence states [what the last visit keeps](#the-last-visit).
- Package docs: `frontend/src/pages`, `frontend/src/store`, `frontend/src/models`, `frontend/src/features/page-definitions`, `frontend/src/features/page-scope`, `frontend/src/features/widget-host`, `frontend/src/features/command-palette`, and `frontend/src/services/indexeddb` if it states the visit's shape.
- `PROJECT_STATE.md`: one clause, that canonical addresses and system links open the page mapped to their role.

### Tests

- Follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. No unit tests, nothing for injected or unrealistic failures, no browser test per rule.
- One new browser journey, in `frontend/tests/e2e/custom-pages.spec.ts`: save Mina's default Account definition under a custom id through the API (`GET /api/pages/account?view=default`, then `PUT`) with a different header eyebrow, map the `account` role to it, open an account from the Accounts list, and see that eyebrow with the account's name, summary and register at `/accounts/<id>`. The eyebrow is what tells the copy from Mina's page: the template titles itself after the account, so an unchanged copy looks the same. Reset the role map and delete the page at the end. API setup stays apart from the visible checks.
- Existing specs change only where a rule here changes what they assert: the palette hint text, an invalid entity address's words, and a heading id. Name each changed assertion and its rule in the final report.
- No Go test changes: the role contract is covered by `internal/apptest/runtime/page_roles_test.go`.

### Size

About 780 handwritten lines new or rewritten, and about 540 deleted with the route components. If new or rewritten lines head past about 950, stop and tell the PR owner.

## Decisions

Design calls made in this plan, for the PR owner to copy into the pull request.

- **The route table is plain data in `frontend/src/models/page-routes.ts`.** The store, the router and the features may all import `models`, and nothing else may be imported by the store. Reason: `leavesPageInstance` lives in the store and must read the table.
- **Every page address renders one screen that stays mounted from one page address to the next.** The frame inside it remounts when the instance key changes. Reason: the issue keys an instance on page id, view and entity, so two addresses can be one instance (`/overview` and `/tags` when one page serves both roles); the open editor must then survive, which only a screen that does not remount guarantees.
- **`/pages/<id>` joins that screen now**, for custom pages only until mina#5m5t: the resolver shows no page for any other id and the screen redirects it as today. Reason: one resolver and one screen from the start, so the next plan only widens one branch, and an address about to be redirected never counts as the page it names.
- **`page_roles.effective` is published to `store/page-instance.ts` when the shell read settles.** Reason: `leavesPageInstance` and the resolver run outside React context, and the shell read lives only in React state today.
- **One not-found state serves all seven entity addresses.** Account ("The account id in the URL is invalid."), Account group ("The group prefix is missing.") and Category or Tag ("Invalid category") take Member's card: "<Kind> not found", its one sentence, and a Back link to the entity's list role. Reason: one screen reading one table cannot keep four presentations without a list of role names. Invalid Account and Account group addresses gain a "Back to accounts" link, which the issue's link list does not name.
- **An invalid entity address reads no page.** Its header shows the placeholder title only, without the page's eyebrow, help or action. Reason: no entity means no page instance of that page; today's read exists only to draw a header around an error.
- **Every page's heading has one id, `page-title`.** Reason: fifteen ids existed only because fifteen components did.
- **A custom page still focuses its heading as each instance mounts, at any address, and a built-in page still does not.** The screen knows a built-in page as one with a placeholder row. Reason: the rule follows the page, not the address, and nothing changes on screen.
- **Each kind names its own address parameters once, in the widget registry, in this step.** Reason: the last visit keeps list keys by a list of route names today, and the issue leaves no list of canonical routes but the table; the page's primary is the only honest source of those keys.
- **How a page waits for its definition is declared beside those parameters, in this step, with today's values.** Fifteen route components chose the wait by being a route; one screen has to choose by something, and the address owner's kind is the property. Reason: a field per built-in page would be a list of page ids that the next step deletes. One thing changes on screen: a page whose primary is a list waits wherever it shows, a read-only list on a custom page included. mina#5m5t adds the browse table and what starts a visit at an exact address.
- **The rule that reads an entity from a value sits in `models/`, once.** It is `readUrlInput`'s test in `features/page-scope` today. Reason: the resolver lives in the store, which may not import a feature, and the route table, the resolver and a widget's own URL input must agree on what a valid id or path is.
- **The last visit keeps the URL inputs the showing page declares, not every scope key present.** Reason: the same rule mina#1nce states, and it needs nothing more than the definition already loaded.
- **A canonical visit is saved as its route-table row and entity, and restored through the table's address builder.** Reason: a restored address must equal a link's, character for character, so that choosing the same destination again pushes no second history entry.

## Rules this step lands

### The route table

- `frontend/src/models/page-routes.ts` holds fifteen rows, one per role, and is the only list of canonical addresses in the browser.

| Role | Address | Entity, and where it is read | List role |
| --- | --- | --- | --- |
| `overview` | `/overview` | none | |
| `transactions` | `/transactions` | none | |
| `recurring` | `/recurring` | none | |
| `accounts` | `/accounts` | none | |
| `categories` | `/categories` | none | |
| `tags` | `/tags` | none | |
| `members` | `/members` | none | |
| `templates` | `/templates` | none | |
| `account` | `/accounts/<id>` | account, leaf: the path segment | `accounts` |
| `account_group` | `/accounts/group` | account, group: `prefix` in the query | `accounts` |
| `category` | `/categories/<id>` | category, leaf: the path segment | `categories` |
| `category_group` | `/categories/group` | category, group: `prefix` in the query | `categories` |
| `tag` | `/tags/<id>` | tag, leaf: the path segment | `tags` |
| `tag_group` | `/tags/group` | tag, group: `prefix` in the query | `tags` |
| `member` | `/members/<id>` | member, leaf: the path segment | `members` |

- A leaf entity is a positive safe integer. A group entity is a path whose parts between colons are each nonblank and trimmed, for every kind but member. That is the test `readUrlInput` in `features/page-scope/page-scope.ts` applies today; it moves beside the table as one pure function, and the table's rows, the resolver and `features/page-scope` all call it.
- The list role column says which list an entity belongs to. This step reads it for the Back link of an invalid address; mina#1nce reads it for the active menu item. No second map relates an entity to its list.
- Readers: the router builds its page routes from the rows; the resolver below matches an address against them; the last visit saves a row's role and rebuilds its address from it. `staticRoutes`, `scopes`, `validScope` and `routeKeys` in `landing.tsx`, the fifteen `<Route>` lines in `router.tsx`, the pathname test in `leavesPageInstance`, and `currentStoredPageId` with its own matcher in `features/page-definitions/use-page-definition.ts` all go.
- One pure function beside the table builds a row's address from its role and entity, in the spelling every link to that address uses today: the id in decimal, and a group's `prefix` through `encodeURIComponent`. Its readers here are the Back link of an invalid address and the last visit; mina#1nce builds menu links with it.
- Matching outside the router uses the router library's own matcher on the table's patterns, so ranking, casing, trailing slashes and decoding agree with the router. No path matching is hand-written.
- The table holds no page id, no title and no parameter name.

### A page read is an id and a view

- A page read is `{page id, view}`: the stored definition, or Mina's default when the view is `default`. It is the shape of one entry of `page_roles.effective`.
- A role address and `/pages/<id>` can show two definitions of one id in a session, so everything that identifies a page read uses both parts:
  - `usePageDefinition` takes a page read, sends `view` to `GET /api/pages/{page_id}` when set, and keys its pending reads by it.
  - `store/page-definitions.ts` keys its records by it, and `getLoadedPageWidgets` returns the view beside the page id.
  - The published page instance carries page id and view, and `refreshPageNotices` rereads that page read.
  - `widgetStateKey` takes the page read and the widget id. One function builds the key and the one reader that takes a key apart, `loadReport` in `features/sql-widget/reports.ts`, uses a function beside it in `store/widgets.ts` instead of splitting the string.
- The widget host gives every widget its page's view beside its page id, by the path the page id travels today. A widget passes both to `widgetStateKey` and reads neither for anything else.
- Whether a widget's session follows the entity stays that widget's own rule. The view enters the key and the entity does not, so a control that binds no entity keeps its state from one entity to the next.
- Fetched snapshots keyed by request are untouched: two views that send one request share one snapshot.

### The showing page

- Every address shows at most one page read with at most one entity. One resolver in `frontend/src/store/page-instance.ts` answers it from the route table, the published roles and the definition cache:
  - A table row's address shows the page read `page_roles.effective` names for the row's role, with the row's entity read from the address.
  - `/pages/<id>` for a custom page id shows that id's stored definition. Its entity is the value of the query key its declared URL scope names, read by the rule beside the route table and known once its definition is read.
  - Any other address shows no page, a `/pages/<id>` whose id is not a custom page's included: the screen redirects it as today, and mina#5m5t widens the branch above to every id.
- The resolver also returns the matched row, so a reader can ask which role an address is the canonical address of. mina#5m5t and mina#1nce read that; nothing reads a pathname for it.
- The page instance key is the page id, the view and the entity. An address that shows no page has a key made from its path, which no page instance shares.
- The resolver builds the key, and nothing else does. The screen publishes what the resolver returned; `usePageInstance` in `pages/use-page-instance.ts` builds no key of its own, and `StoredPage` takes its key and entity from the screen.
- `leavesPageInstance(current, next)` becomes: the two addresses resolve to different keys. `PageInstance.entityParam` goes with the old body.
- The published instance and every reader of its key (`usePageInstanceKey`, the overlay openers in `features/overlay-focus`, the origin key of a recurring-definition launch) keep working on the key alone.
- `ReadyShell` publishes `page_roles.effective` to the store whenever a shell read settles, before routes render: the map after a success, nothing after a failure. The resolver's module is their only reader. The browser reads `effective` and never `value` or `notices` of `page_roles`, and builds no state for a role whose page cannot serve it.
- The entity an address path carries and a URL input of the same kind in its query stay two things. `/accounts/7?account=8` gives 7 to the page's scope and to widgets that follow it, and 8 to a widget that reads its own `account` input. A group address carries its entity in `prefix`, the same key a widget's own group input reads, so there the two are one value, as today.

### One screen for every page address

- One route screen in `frontend/src/pages/` renders every address that shows a page: the fifteen rows and `/pages/<id>`. It asks the resolver for the showing page, reads the definition and renders `StoredPage` with the entity as the value of the page's declared URL scope, as a detail route does today.
- The router mounts it once for all those addresses, so it stays mounted from one page address to the next and only the frame inside remounts, when the instance key changes. Going between two addresses of one instance keeps the frame, its widgets and an open editor.
- `/pages/<id>` keeps today's redirect to the Overview address for an id that is not a custom page.
- The screen keeps the one effect `transactions-page.tsx` owns beyond rendering: it records the session Transactions search (`setLastTransactionsPageSearch`) while the showing address is the row of the `transactions` role, whichever page serves it. What it records is unchanged until mina#5m5t.
- The `#definition-<id>` fragment of the Recurring address needs nothing here: no route component reads it. The Recurring list widget and the app shell handle it as today, on whichever page serves the role, and mina#5m5t takes their pathname tests.
- `/`, `/status`, `/settings` and the unknown-address redirect stay their own routes.
- Every page's heading has the id `page-title`.
- A custom page focuses its heading as each page instance mounts, when focus is on the body and no entry is pending, at whatever address shows it. A page with a placeholder row does not.

### Loading

- Loading follows the page being read, not the address.
- One table in `frontend/src/pages/` holds a placeholder per built-in page, fifteen rows keyed by built-in page id: its built-in title, whether it reserves the eyebrow line and the toolbar row, and its skeleton. The values are the ones the deleted route components pass today; the compact skeleton of Tags and Members is their rows' own skeleton, not a test on the page id.
- A page read whose id has a row shows that placeholder at any address, in either view. Any other page shows what `/pages/<id>` shows today: the title "Page", the plain two-block skeleton, no reserved rows, and "Page not found" for a missing page.
- A definition already read in this session shows at once while it refreshes, as today, now per page read.
- No address waits on roles: routes render only after the first shell read settles.
- Whether a loaded definition waits for a fresh read is asked of the page's address owner, by [what its kind declares](#what-an-address-owners-kind-declares). The placeholders hold nothing about it.
  - The screen stays mounted, so a mount is the page read's: the definition is read each time the page read on screen changes, as each route component read it on mounting.
  - The six built-in list pages keep waiting for this mount's read, and Transactions and Member for this visit's read on a bare address, as today.
  - `useBrowserPageDefinition` in `pages/stored-page-widgets.tsx` takes the page read and the owner's declaration in place of its two page ids, and a bare address is one with none of the owner's parameters, in place of its call to `hasTransactionListParams`. What starts a visit is unchanged.
  - The first read of a page in a session has no cached definition to ask, shows the placeholder, and is this visit's and this mount's read by itself.

### Addresses that show no page

- **The first shell read failed.** A canonical address shows the frame with the neutral title and "This page could not be loaded." with the failure's details and Retry, the state a failed definition read shows. Retry repeats the shell read; when it succeeds the roles are published and the address shows its page. `/pages/<id>` needs no role and reads its page as always.
- **An entity address without a valid entity.** It reads no page. The frame shows the title the role's page read would show while loading, and in place of widgets the shared not-found card, `ReferenceDrilldownNotFound`: "<Kind> not found" with the row's entity kind, "group" added for a group row, and a Back link to the address of the row's list role. The kind's label and the list's name ("accounts", "categories", "tags", "members") are held once per entity kind beside `entityLabel` in `features/page-scope`. `AccountPageError` stays for the account summary's own states.
- **A deleted page.** Unchanged: "This page no longer exists." with "Back to Overview", which targets the Overview address and so follows the role.

### What an address owner's kind declares

- The widget `primary_widget` names is the page's address owner: the one widget that reads and writes bare query keys. No other meaning is added.
- Each kind that reads bare keys as the address owner names them once, in its row of `features/widget-host/widget-registry.ts`, by pointing at the list its own feature already exports: `accountListParamNames`, `registerParamNames`, `categoryParamNames`, `referenceParamNames`, `searchParamNames`, and for `transactions` the list of the widget's form from M13 part 5. The registry copies no name.
- The same row says how the kind takes its page's defaults when it is the address owner:
  - `visit`, the `full` form of `transactions`: it prefills a bare address from its configuration, so a bare address waits for this visit's definition read.
  - `mount`, the six management lists in either form: the page waits for this mount's read.
  - Nothing declared: the page applies a loaded definition at once.
- One function in `features/widget-host` returns the address owner's parameters and that declaration for a definition: no parameters and no wait when the page names no primary or its kind declares none. A detail key is an overlay and is in no list.
- A widget that is not the address owner never delays a definition.
- One function in `features/page-scope` returns the URL inputs a definition declares: the key of a URL page scope and the key of each widget's own URL input.
- mina#5m5t and mina#1nce read both functions. Neither is keyed by a page id or a role. mina#5m5t gives the `browse` form its declaration and restates what starts a visit for an exact address.

### The last visit

- A visit is saved for a table row's address with a valid entity, for `/pages/<id>` of a custom page, and for `/status` and `/settings`, as today.
- A canonical visit is saved as its row's role and its entity, not as the path typed, so `/accounts/007` is remembered as account 7. An exact visit is saved as its page id. With either go these query keys only: the URL inputs the showing page declares and the address owner's parameters, each as it stands in the address, repeated and empty values included. Nothing else goes with it, so an entry, a detail and a fragment are left out.
- It is written when the showing page's definition is read, because both key lists come from it. Status and Settings keep their path alone.
- A mapped page keeps its widgets' own URL inputs on a canonical address, and the saved visit keeps them too.
- Restoring: a canonical visit opens the address the table's builder gives for its role and entity, with the saved keys after it; an exact visit opens `/pages/<id>` with the saved keys when the shell read still lists that custom page; Status and Settings open as saved. Anything else opens the Overview address.
- The `Visit` shape in `frontend/src/services/indexeddb` changes in place. A stored value of any other shape restores nothing.

### Links

- No link changes its target. Every link below already targets a canonical address, and the route table alone resolves a role. The list is what to verify, not a table to build.
  - Overview: "Back to Overview" on a deleted page, the redirect from an unknown address, the redirect from a `/pages/<id>` that names no custom page, and the landing fallbacks.
  - Transactions: Recent activity rows and "View all", the link and chips of a table preview, a register's category chip, the Account header's "Transactions" button, "View transactions" in the recurring editor, palette transaction results and Cmd/Ctrl+Enter on an account result.
  - Recurring: the definition name in transaction detail.
  - Accounts, Categories, Tags and Members lists: the Back link of an invalid entity address.
  - Account: account names in the Accounts list, the featured-balances strip, Balances, an account group's summary, transaction detail records and palette account results.
  - Account group: group names in the Accounts list, Balances group headings and palette account-group results.
  - Category and Category group: names in the Categories list, a flow report's category rows and palette results.
  - Tag and Tag group: names in the Tags list and palette results.
  - Member: names in the Members list and palette member results.
  - Menu links, palette page entries and a named landing use the short addresses of built-in pages, so they follow roles too.
- The palette's Enter hint on an account result reads "opens account", and on an account-group result "opens account group" (`defaultActionLabel` in `command-palette.tsx`).
- No "Manage" command and no management jump is added.

## Success Criteria

- [ ] With no role mapped, all fifteen canonical addresses show the pages they show on the branch today, in the same loading, ready, failed and missing states, apart from the changes under [Decisions](#decisions).
- [ ] With a custom page mapped to an entity role, that role's address and every link to it show the custom page with the address's entity, and the page's own `/pages/<id>` address still needs its query key.
- [ ] The screen reads exactly the `{page_id, view}` its role names, by one path whether or not `view` is set, and a stored and a default read of one id keep separate definitions, notices and widget session state. The guards refuse every write that would break a role, so no check builds a fallback through the API and none is faked.
- [ ] `frontend/src/models/page-routes.ts` is the only list of canonical addresses under `frontend/src`: no other file holds a list of the paths, their first segments or their roles, and `currentStoredPageId` is gone. A link that targets one address is not a list and does not change.
- [ ] `leavesPageInstance` holds no pathname comparison and the instance holds no `entityParam`.
- [ ] No browser code reads `page_roles.value` or `page_roles.notices`, and nothing this step adds prints a role key, a page id or backend notice text. The menu's missing-page entry and a widget's saved-configuration notice are mina#1nce's and mina#0b1d's.
- [ ] No file under `frontend/src/pages` chooses a definition's wait by a page id, and the six list pages, Transactions and Member wait as they do today.
- [ ] The last visit keeps exactly the keys [above](#the-last-visit), and `landing.tsx` holds no list of routes or of per-route keys.
- [ ] Docs and package docs state the new rules within the [doc boundaries](#docs).
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`.

## Tasks

### Task 1: A page read is an id and a view

Land [a page read is an id and a view](#a-page-read-is-an-id-and-a-view). Nothing passes a view yet, so nothing changes on screen. Update the `store`, `page-definitions` and `widget-host` package docs and the session-state bullet in `docs/frontend-architecture.md`.

- [ ] Every reader of a page record, a pending read, the page instance's page id and `widgetStateKey` takes the page read; `grep` finds no `split("/")` on a widget key.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): identify a page read by page id and view`.

### Task 2: Each kind names its address parameters

Land [what an address owner's kind declares](#what-an-address-owners-kind-declares): the registry rows, with parameters and the wait, and the two functions. Nothing reads them yet. Update the `widget-host` and `page-scope` package docs.

- [ ] The registry points at each feature's exported list and holds no parameter name of its own, and its wait values are the ones under the rule.
- [ ] `just frontend-check`, `just pre-commit` and `just test` pass.
- [ ] Commit as `refactor(ui): declare what each widget kind does as address owner`.

### Task 3: The route table, the showing page and one screen

Land [the route table](#the-route-table), [the showing page](#the-showing-page), [one screen](#one-screen-for-every-page-address), [loading](#loading) and [addresses that show no page](#addresses-that-show-no-page) together, so no address is ever served by two paths. Delete the route components. Add the browser journey under [Tests](#tests) and update the specs a rule here changes. Update the remaining docs and package docs under [Docs](#docs) except the last-visit sentence.

- [ ] The published roles are set before routes render and cleared after a failed shell read.
- [ ] Going between two addresses of one page instance keeps an open editor without a discard prompt, and going to another instance prompts as today.
- [ ] Transactions and Member wait for a fresh definition on a bare visit and the six list pages on each mount, as before this task.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): open the page mapped to each role at its canonical address`.

### Task 4: The last visit and the palette hint

Land [the last visit](#the-last-visit) and the hint text under [links](#links). Update the return-location sentence in `docs/frontend-architecture.md`, the palette sentence in `docs/webui-design.md`, the `command-palette` package doc and the clause in `PROJECT_STATE.md`.

- [ ] `frontend/tests/e2e/navigation.spec.ts` passes with its two last-visit journeys asserting what they assert today.
- [ ] `just frontend-check`, `just prose-fmt`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): save the last visit from the route table and the page's own address keys`.

### Task 5: Prove the pages

Serve demo data with `just ui-evidence <free port>`. Save scratch pages and role maps through its REST API; they are evidence, never committed.

Manual checks, recorded with their results for the PR owner and not automated:

- Save Mina's default Account definition under a custom id with a different header eyebrow, and map the `account` role to it. That page, told by its eyebrow and with the same summary and register, opens from: an account name in the Accounts list, the featured-balances strip, Balances on Overview, an account group's summary, a transaction detail record and a palette account result. A page mapped to the Member role cannot hold the full browser until mina#t3wh; say so in the report rather than testing it.
- Map the `overview` role to a custom page. `/overview`, the root path, "Back to Overview" on a deleted page and an unknown address all show it, and its heading takes focus from the palette as at `/pages/<id>`.
- On the custom Account page at `/accounts/7?account=8`, with one widget bound to the page and one reading its own `account` input: the first shows account 7 and the second account 8.
- With `/api/shell` blocked in the browser's network tools, load `/accounts`: the neutral title, "This page could not be loaded." and Retry. Unblock and press Retry: Accounts shows.
- `/accounts/abc`, `/accounts/group`, `/categories/0`, `/tags/group` and `/members/x` each show the one not-found card with a Back link that opens its list.
- Open a category's editor on Categories and make a change, then follow a link to a category page: the discard prompt appears. Typing in the list's search with the editor open does not prompt.
- Load Tags, then Members, then a tag page: each shows its own placeholder while loading on a throttled connection, and a second visit shows the page at once.
- With the landing set to `last`: visit an account page on its second register page with a detail open, then open the root path. The account page opens on that register page with no detail.

Screenshots, each at 1440x900:

- The custom page serving the Account role at `/accounts/<id>`, beside Mina's Account page for the same account, captured before the role is mapped.
- A canonical address after a failed shell read.
- The not-found card on an invalid Account address.
- The palette with an account result active, showing the new hint.

- [ ] Screenshots are captured and show no overlap, no missing heading and no id or role key.
- [ ] Report to the PR owner: the commits, the checks run, each manual check with its result, the screenshot files, and every existing assertion changed with the rule that changed it.
- [ ] No commit.
