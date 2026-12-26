# Plan: One editor on any page, with any binding (mina#t3wh, M15)

## Goal

Last step of the pages program, on the [lego pages design](2026-12-23-lego-pages.md). It builds after M13 parts 1 to 5, [the full browser's one read](2026-12-25-full-browser-one-read.md) (mina#7tmw), the three M14 steps ([role addresses](2026-12-25-role-addresses.md), [exact page addresses](2026-12-25-exact-page-addresses.md), [navigation destinations](2026-12-25-navigation-destinations.md)) and [the period control](2026-12-25-period-control.md) (M18).

Today an editor, the full Transactions browser or an editable management list, sits only on its own built-in page: `editorHomes` in `internal/services/pages/placement.go` is the last rule keyed by a page id. The full browser binds nothing or a Member, and its Member binding is a rewrite of its filter.

After this step a page's one editor sits on any page, Overview and custom pages included. The full browser takes every binding a preview takes, joined outside its filter. It works without a controls widget and at any width. Whether an entity exists has one fresh answer for every reader. A page that holds an unbound full browser can serve the Transactions role, and every transaction jump then lands on it.

The work is one plan in two task groups and a closing proof. [Group A](#group-a-the-editor-works-wherever-it-is-placed) changes only the browser and can be exercised on pages the contract already takes. [Group B](#group-b-any-page-any-binding) opens the contract. Each group ends with the tree green.

## What changes on screen

- A household can place full Transactions, or an editable Accounts, Categories, Tags, Members, Templates or Recurring list, on Overview, on any other built-in page or on a custom page, as that page's primary. A page still holds at most one editor.
- A full browser can be bound to the page's entity, to one fixed entity or to one read from the address: an Account, Category, Tag or Member, a group included. Its rows are that entity's. Its filter bar offers every dimension, the bound entity's own kind included, which narrows further.
- On the Member page:
  - The filter bar gains the Member dimension, and a member chip in a row adds that Member to the filter, as chips do on Transactions. Today the dimension is hidden and the chips are inert.
  - A Member term in the page's own filter narrows the rows further. Today it is removed from any filter the filter rows can show.
  - The browser gains the caption line that names its Member, the line every bound transactions table has.
  - Lifecycles do not change. With a filter that names no Member, or with none, the page lists the rows it lists today, expected and cancelled transactions included. See [Decisions](#decisions).
  - "Member not found" and "Member could not be loaded." become the notice and the failed-lookups state every bound transactions widget shows.
- An entity created, renamed or deleted outside this browser, by an agent through MCP or the CLI or in another tab, is no longer answered from memory.
  - With Mina open, an agent creates a tag and tags transactions. The person opens Tags and then the tag's page. Today the preview says "Tag not found. It may have been deleted." until a reload. After this step the page shows its own title and the preview its loading state for a moment, then both show the tag and its rows.
  - No title, transactions widget or menu entry says an entity is gone before a lookups read started for that question has answered.
  - After a rename outside the browser, the next entry to a page that shows the entity shows the new name in the title, the caption, "View all" and chips. After a delete, the next entry shows the not-found notice.
- A full browser that names no controls widget shows its Edit mode button on a line above its rows, and in Edit mode the `EDIT MODE` header there. On a phone both are in the browser's group of the Controls sheet, where they are for a browser with a controls widget.
- A paged transactions table that names no controls widget, full or browse, says in its caption what narrows its rows: the filter as written, the search and the classes. While that differs from its configuration, a "Reset list" button beside the caption returns the table to its configuration. A table showing its own list shows no button.
- With a transaction detail open, paging an account register or changing a management list's search or filters now leaves Back closing the panel onto the changed list. Today Back undoes the change and leaves the panel open. Transactions tables already behave this way.
- In Edit mode in a roomy shell, a browser that does not fill the page is bounded by the screen's height: its rows scroll inside it and the Edit dock stays in view, beside the rows when the widget has room and under them otherwise. Today the dock is placed by the viewport's width, so a narrow browser would be squeezed and a tall one would scroll its dock away.
- Mapping the Transactions role to another page that holds an unbound full browser sends every transaction jump there: palette transaction search, the filtered-account jump, Recent activity rows, "View all", chips of tables without a filter bar, and the menu's Transactions entry. No menu change is needed.
- Nothing else changes on a built-in page.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1, the lego rule: every block is configured by its own fields, every connection is an explicit reference, and nothing depends on position, siblings or page id. `primary_widget` means only the bare URL keys, the page's one editor and entry focus. A household may hide a table's controls.
  - r:w058.r1: only the primary owns URL keys; every other widget keeps its control state for the session, starting from its configuration.
  - r:ewsc.r1: a URL launch is a launch; a primary table owns the bare URL keys; no "Manage" commands.
  - r:kvpr.r1 and r:qezy.r1: fifteen roles, role keys and canonical addresses stay. The Transactions role is the setting that names where transaction jumps land; no second setting is added.
  - r:epmr.r1: a saved page needs only one widget and the editor rule.
  - r:phq2.r1: an id or internal key is never user text. Nothing this step adds prints one of its own. A filter shown as written prints what it holds, and mina#0b1d owns that for every caption and chip.
  - r:rkqe.r1, r:bb4z.r1 and r:ms7s.r1: every full browser gives a new entry its selected day or today's date; a failed lookups read and a failed page read each offer Retry.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- One rule per behaviour. No rule this step adds reads a page id, a pathname, a role key, a widget's position or what else is on the page. A rule may read the widget's own fields, such as whether it names a controls widget or binds an entity.
- Never a second editor on a page, and never a second open editor: the second-editor rejection and the editor guard stay as they are.
- No users until the pages roadmap ends: shapes change in place, with no migration, no compatibility code and no test for an older shape.
- Match the target: local, household scale, one process. Keep one path per behaviour, delete rather than wrap, and write no temporal comments.
- Not here:
  - Ids printed where a filter is shown as written, and a saved-configuration warning held from an earlier page read: mina#0b1d.
  - One control driving several widgets: mina#01py.
  - Search, sort, classes, filter rows, amount display and go to day for a browser without a controls widget. A household that hides the row hides them.
  - The side-panel layout of the detail panel and the entry modal.
- Generated code comes only from `just openapi` and `just frontend-openapi`, rerun after every rebase.
- Package docs go through the `write-package-docs` skill. `docs/architecture.md`, `VISION.md` and `SCOPE.md` are not edited.

### Confirm these shapes

Earlier steps are being built while this plan is written. Confirm each shape below before writing code; if one is missing or materially different, stop and report to the PR owner.

- **M13 part 2 ([local controls](2026-12-25-local-controls.md)):** `useWidgetControls` in `features/widget-url` gives the page's primary the router's parameters, a setter that takes the caller's `replace` and `flushSync`, and a reader of the current value, and gives every other widget one session value in `store/widgets.ts`. Its address writer keeps the fragment. A detail key is still named through `key("transaction")`.
- **M13 part 3 ([read-only lists](2026-12-25-read-only-lists.md)):** each of the six lists has a read-only form that is not an editor. `checkPlacement` reports an editable list off its home page at `widgets[i].config.read_only`, after the second-editor check and before the check that a home page holds its editor. `read_only_lists_test.go` holds a row for each.
- **M13 part 4 ([previews, one read](2026-12-25-previews-one-read.md)):**
  - One function in `features/ledger` says whether the shared ledger lookups know an entity: a leaf or Member when they hold it and it is not deleted, a path while a leaf that is not deleted lies at or under it. `ScopeTitle` and both preview styles ask it and keep four cases apart: a missing URL input, lookups loading, not found without Retry, and a failed lookups read with Retry.
  - `useReadOnlyTransactions` in `report-preview.tsx` serves both read-only forms. It asks that function, keeps the four cases apart, draws the caption that names a bound entity and prints a preview's configured filter as written, composes the destination that "View all" and a jumping chip use, and also reads the rows. The caption stays when `show_header` is false. The full browser uses none of it.
  - The entity's term is joined outside a filter in two places and no third: by id for a request, in the one request function, and by name for a destination, in the filter model.
- **M13 part 5 ([browse table](2026-12-24-browse-transactions-table.md)):**
  - `transactions` has three forms. Each paged form owns one list of its parameters, the `browse` form's being the `full` form's without `anchor_date`.
  - One list-state module (`use-transaction-list-url.ts`) owns the filter, search, class, sort and paging operations of both paged forms and their prefill, which is one in-place replace.
  - `pushTransactionList` in `transaction-page-position.ts` rewrites the entry behind an open detail. Its callers are the list-state module's write and the day jump. The day jump's cancel and the Edit-mode cleanup of a historical page each drop `anchor_date` by a plain replace of their own.
  - One function, `transactionListRequest` in `use-transaction-list-resource.ts`, builds a request's filter from the form's default, a binding, a followed window and the table's own filter, and refuses an unparsable filter only where a term must be joined. A binding alone lists every lifecycle.
  - One function, `useTransactionChips`, decides what an entity chip does by whether the table has a filter bar, which it tells by the controls element, with one extra case for a term of a kind the table's filter refuses. A chip of a table without a filter bar jumps to the destination its caller hands in.
  - A bound browse table names its entity in its caption, follows part 4's four cases, and shows its loading state when its entity changes.
  - Ids inside a table and its toolbar derive from the widget id. The toolbar draws go to day and Edit mode only when given them. `TransactionBrowser` knows apart whether it pages and whether it writes.
- **mina#7tmw ([full browser, one read](2026-12-25-full-browser-one-read.md)):** the full browser reads through the keyed transactions read with the full form's default and no binding. `withMemberScope` and the Member browser's own Member read are still there. The read's key is the server request and nothing else. The rows a table keeps while it loads are its instance's, so `TransactionsWidget` gives the browse form one instance per binding; the full form has no key of its own and is remounted only with its page instance. A failed lookups read offers Retry that repeats the lookups read alone. The Edit read and the write rule decide what is writable.
- **mina#qwr4 ([role addresses](2026-12-25-role-addresses.md)):** `frontend/src/models/page-routes.ts` is the only list of canonical addresses, one resolver in `frontend/src/store/page-instance.ts` says which page an address shows, and one screen renders every page. Every transaction jump targets `/transactions`, the Transactions role's address. A page instance's key holds the page read and the page's own entity, and no widget's URL input. Each widget kind declares in `features/widget-host` what it owns as its page's address owner, and a page's visit is decided from that declaration.
- **mina#5m5t ([exact page addresses](2026-12-25-exact-page-addresses.md)):**
  - An address owner's write keeps every key it does not own, the page's URL inputs included.
  - The session Transactions search is remembered at the Transactions role's address and holds the address owner's parameters only.
  - A new entry's date comes from the showing page's definition and the address, through the one test in `features/ledger` for "this definition holds a full browser".
  - `TransactionsWidget` shows the missing-input notice for a bound full browser before it chooses a form.
  - Both paged forms declare `visit`, and a visit starts when an address becomes bare from explicit.
  - `useWidgetControls` reports the hold, address controls while the page's defaults are pending, and the list-state module holds its prefill and stays not ready on that report alone.
- **mina#1nce ([navigation destinations](2026-12-25-navigation-destinations.md)):** the role guard has no `listed` requirement and reads no navigation. `destinations.ts` in `features/app-shell` is pure: one resolver serves the menu, the palette and the landing, each of which hands it the held lookups. It names an entity from them and, once they are loaded, warns that one they do not know is gone, for a destination's own entity and each id in its `inputs`. `AppShell` starts the lookups' load when a destination names an entity (`needsLookups`).
- **Group A of this plan:** a widget's controls carry `setParams`, `setParamsInPlace` and `defaultsPending`; `transactionDetailParams` lives in `features/widget-url`; `NamesControlsContext` from the widget host says whether a table names a controls widget; `TransactionsCaption` draws the line above the rows, and the full browser draws it only without a filter bar.
- **M18 ([period control](2026-12-25-period-control.md)):** only `flow_report` and the `browse` form take `reads`. A following browse table's caption shows its window's dates and always describes the rows on screen. A window change returns a primary table to page one by a replacing write through the list-state module, which under an open detail rewrites the entry behind the panel.

### Files

- Group A, browser only:
  - `frontend/src/features/widget-url/` and the callers of its writer: `frontend/src/features/reference/reference-toolbar.tsx`, `frontend/src/features/accounts/` (`accounts-toolbar.tsx`, `account-register-widget.tsx`), `frontend/src/features/categories/category-list-widget.tsx`, `frontend/src/features/recurring/recurring-list-widget.tsx`, and in `frontend/src/features/ledger/` the list-state module, `transaction-page-position.ts`, `use-transaction-date-jump.ts` and `use-transaction-browser-page.ts` for its one in-place write.
  - `frontend/src/features/ledger/`: `transaction-browser.tsx`, `transaction-browser-toolbar.tsx`, `transactions-browser-widget.tsx`, `browse-transactions-widget.tsx`, `report-preview.tsx` for the caption and the chip function, and the list-state module.
  - `frontend/src/features/widget-host/widget-host.tsx` and `frontend/src/features/widget-frame/controls.tsx`, for one fact: whether a widget names a controls widget.
  - `frontend/src/components/mobile-table-controls.tsx` only if the Edit controls need a slot it lacks.
  - `frontend/src/features/overlay-focus/`, only to share its fallback inside a widget with Reset list.
  - Browser specs under `frontend/tests/e2e/`, only for the assertions [Tests](#tests) names for this group.
- Group B:
  - `internal/services/pages/` (`placement.go`, `widgets.go`, `PACKAGE.md`), `internal/services/shell/` (`roles.go` for its comment, `PACKAGE.md`).
  - `api/openapi.yaml`, `api/client-surfaces.yaml` and generated code.
  - `internal/apptest/runtime/`: new `editor_placement_test.go`, and the rows named under [rejection rows](#rejection-rows) in `account_pages_test.go`, `member_pages_test.go`, `native_pages_test.go`, `report_pages_test.go`, `page_roles_test.go`, `page_scopes_test.go` and `read_only_lists_test.go`.
  - `frontend/src/features/ledger/`: the known-entity function and its hook, `use-transactions-resource.ts`, `scope-title.tsx`, `report-preview.tsx`, `transactions-widget.tsx`, `browse-transactions-widget.tsx`, `transactions-browser-widget.tsx`, the list-state module, `use-transaction-browser-page.ts`, `transaction-browser-toolbar.tsx`, `transaction-filter-controls.tsx`, `index.ts`.
  - `frontend/src/store/transactions.ts`, for the lookups read only.
  - `frontend/src/features/app-shell/` (`destinations.ts`, `app-shell.tsx`), `frontend/src/features/command-palette/command-palette.tsx` and `frontend/src/pages/landing.tsx`, only for how the shell asks the hook and how the three places that resolve take its answers.
  - `frontend/src/models/transaction-filters.ts`, to delete what only the Member rewrite called.
  - `frontend/tests/e2e/`: one new journey and the assertions [Tests](#tests) names for this group.
- Do not change: `defaults.go`, the route table and the resolver, the destinations module's rules, the keyed transactions read's key and refresh, the Edit read and the write rule, the detail panel, the entry modal, Status and Settings.
- If a rule here cannot land without another file or a wider change to a listed one, stop and report what and why to the PR owner.

### Docs

Quoted sentences are as on the branch when this plan was written. Where an earlier step reworded one, change the reworded sentence. Replace sentences; add none that repeat another doc.

- `docs/webui-design.md`:
  - Layout & Structure: "A table's search and filter row sits in its own controls widget, in the header band's toolbar row or in the page, and a table without one shows no row." gains: its caption, and for a full browser its Edit mode button, stay with the table.
  - Entity chips: "or when the table refuses that dimension, as a full Member browser does for Member" goes.
  - Keyboard: "Toggling Edit mode is available from the toolbar and the command palette" becomes: every full browser offers Edit mode through its own button and the command palette.
  - Transaction Edit mode:
    - "Entering swaps the toolbar for a compact `EDIT MODE` header…" becomes the [Edit controls rule](#edit-mode-without-a-controls-widget): the button sits in the browser's toolbar when it has one and above its rows otherwise, and entering replaces the toolbar, or that button, with the same header.
    - "places a persistent right-side control panel beside the table and pagination in the roomy shell" and "In the roomy shell, it stays visible and scrolls internally within the browser's fixed viewport height without moving below the table or displacing pagination" become the [width rule](#at-any-width).
    - "restores the normal toolbar" becomes "restores the browser's usual controls".
  - Tables and filtering: the sentences on the Advanced state's exact source and on the filter bar opening by itself are stated as behaviour of a table with a filter bar.
  - Stored list and detail pages:
    - "Any page may hold any widgets in any width, around its editor when it has one." becomes: any page may hold one editor, as its primary, among any widgets in any width.
    - "The Member page configures its browser, may draw its search row in the header band, and holds other widgets around it…" goes, as nothing in it is the Member page's alone.
    - One new bullet states [the caption and Reset list](#what-narrows-a-table-without-a-filter-bar).
  - Reference data:
    - "the Member page holds a full browser bound to its Member, which hides the member filter, has no New transaction button in its empty state, and shows a not-found notice in place of its toolbar and table for an unknown Member" becomes [the bound browser's rule](#the-full-browser-takes-every-binding), stated for any binding.
    - "an unknown entity shows a not-found notice in each" gains [when an entity counts as gone](#one-answer-on-whether-an-entity-exists).
  - One shared transaction presentation: "The Member page uses the same full browser, bound to its Member." becomes: Mina's Member page holds the full browser bound to its Member.
- `docs/webui-theme-arcade-cabinet.md`, Edit-mode tables: "the persistent right-side control panel" loses its side, as the panel may sit under the rows.
- `docs/frontend-architecture.md`, Pages and Widgets:
  - "One component serves the full browser, bound or not. A bound one scopes transactions by the Member ID its binding resolves to and reads that Member itself…" becomes: a bound one joins its entity outside its filter through the one request function, asks the one known-entity function, and is one instance per bound entity.
  - The `ScopeTitle` bullet and the Retry bullet take [the fresh answer](#one-answer-on-whether-an-entity-exists).
  - The `widget-url` bullet says the writer owns the push, the replace and the entry behind an open overlay.
- `api/openapi.yaml` and `api/client-surfaces.yaml`: the texts under [contract text](#contract-text).
- Package docs: `internal/services/pages`, `internal/services/shell`, `frontend/src/features/widget-url` (its "Address writes preserve the fragment and follow the caller's push or replace choice." becomes the writer's rule), `frontend/src/features/ledger`, `frontend/src/features/widget-frame`, `frontend/src/features/widget-host`, and `frontend/src/store`, `frontend/src/features/overlay-focus` and `frontend/src/features/app-shell` only where what they state changes.
- `PROJECT_STATE.md`: in the pages bullet, "and the page's own editor" becomes: and one editor, the full Transactions browser or an editable list, on any page, with the browser bound to any entity a preview takes.

### Tests

- Follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Go app tests carry the contract and every rejection. Nothing for injected, delayed or unrealistic failures, and no browser test per rule.
- Go app tests, in `internal/apptest/runtime/`, all in Task B2:
  - The rows under [rejection rows](#rejection-rows), each changed as that table says. The acceptance "Mina's default Member page under a custom id" is one of them.
  - New `editor_placement_test.go`, reusing the page and role helpers, with only:
    - Round trip: Overview holding an unbound full browser as its `primary_widget`, with no controls widget, beside one other widget. Then the `transactions` role mapped to `overview` is accepted and effective.
    - Round trip: a custom page with no scope of its own whose primary is a full browser that reads its own `account` URL input, with a filter that names an account.
    - Round trip: a custom page whose primary is a full browser fixed to a tag group. Then, rejected with 400 at `value.transactions`: the `transactions` role mapped to that page, because its browser is bound.
  - Keep the new file near 70 lines.
- One new browser journey, in `frontend/tests/e2e/custom-pages.spec.ts`, in Task B2. API setup stays apart from the visible checks, and the role map and Overview are reset at the end.
  - Setup: save Overview with its default widgets and a full Transactions browser as its `primary_widget`, with no controls widget, map the `transactions` role to `overview`, and load the app.
  - From another page, search a transaction in the palette and choose it: the Overview page shows at `/transactions` with that transaction's detail open. Close it.
  - Activate a category chip in a row: the caption names the filter and "Reset list" shows. Press it: the caption's filter and the button are gone and the full list is back.
  - Press "Edit mode" above the rows, select a row, make one change from the dock and press Done: the row shows the change.
- Existing specs change only where a rule here changes what they assert, in the task that changes the behaviour. Name each changed assertion and its rule in the final report.
  - Task A1: Back after a register's paging or a list's control change under an open detail.
  - Task B2: the Member page's hidden Member dimension and inert member chips, and the words of its not-found and failed states.

### Size

About 1,350 handwritten lines new or rewritten and about 400 deleted, generated code excluded. It is more than one sitting should hold, which is why it is two groups.

| Group | Part | Lines |
| --- | --- | --- |
| A | The address writer, its three operations and its callers | 120 |
| A | Edit controls without a controls widget | 120 |
| A | The caption as one component, Reset list and the controls fact | 160 |
| A | Layout against the widget's width, and the bounded height in Edit mode | 130 |
| B | The fresh known-entity answer: the lookups read, the awaited refresh, the hook and its readers | 200 |
| B | Every binding in the full browser, the bound-entity part shared, the Member rewrite deleted | 150 |
| B | `pages` and `shell`, contract text | 90 |
| B | Go app tests across eight files | 200 |
| B | The browser journey and changed assertions | 100 |
| both | Docs and package docs | 70 |

The width work is the least certain line: the browser's frame, table and dock are all still laid out by the viewport. If group A heads past about 640 lines or group B past about 900, stop and tell the PR owner.

## Decisions

Design calls made in this plan, for the PR owner to copy into the pull request.

- **Two task groups, split at the contract, browser first.** Group A makes the editor work without a controls widget, at any width and under an open detail, all of which a page the contract already takes can show. Group B then opens the contract. Reason: when the contract admits an editor on any page, every page it admits already works.
- **A fresh answer comes from asking, and the reader is the one who asks.** A reader that starts asking about an entity starts a new read of the shared lookups, and "gone" is said only by that read or a newer one. Reason: the lookups are the only source that can answer for a path, which has no row to fetch; a widget's own URL input can change without a new page instance, so the page cannot be the one who asks; and one rule in one hook covers the title, previews, both paged tables and the menu. Not chosen: a fetch per entity, which is a second answer and cannot serve a path; joining a read already in flight, which may have been sampled before the change being asked about; and a reread on every navigation whether or not anything asks.
- **An entity the held lookups do not know follows the newest lookups read: loading while it runs, failed when it failed, gone only when it succeeded.** Reason: the store keeps its earlier snapshot when a read fails, so a held absence is older than the question, and one precedence gives every reader the same answer at the same moment. The cost: a not-found notice or a menu warning shows its loading state for the moment any later lookups read takes.
- **An awaited lookups refresh settles with the newest read.** Reason: readers now start reads often, and a read that is overtaken resolves today without committing, so an Edit action waiting on it would act on the accounts held before. What such an action does after a failed read stays as it is.
- **Readers that mount apart may each start a read.** Readers that ask in one commit share one read; a title that mounts before its widgets may cost a second. Reason: at household scale a lookups read is four small requests, and a coordinator that made it exactly one would be more machinery than the cost it saves.
- **A held name shows while its fresh read is in flight.** For the moment a read takes, a renamed entity still shows its old name, and a link composed from it can fail. Reason: holding every bound widget in its loading state on every page entry costs more than that moment on a local server.
- **A reader that stays mounted on one entity is not asked again.** Reason: nothing new is said there, so nothing can be said wrongly; the next entry asks.
- **Lifecycles on the Member page do not change.** The hand-over for this step says the Member browser with no filter leaves expected transactions out today. The code says otherwise: `withMemberScope` always sends `member:#<id>` as the filter, and the list excludes expected transactions only when no filter is sent (`transactionListPredicate` in `internal/store/transactions.go`, and "Default exclusion" in `docs/transaction-filter-dsl.md`). So it lists every lifecycle today, and joining the Member outside the full form's every-lifecycle default lists the same rows. Task B2 confirms this on the branch before it changes the request.
- **Edit controls sit above the rows when the browser names no controls widget, and in its Controls sheet group on a phone.** Worked with the design helper, which weighed the palette alone, above the table on both shells, this, and beside the paging footer. Reason: a desktop user gets the action before the rows it acts on; a phone keeps the one place it has today, within reach at any scroll position; the paging footer is not drawn in the loading, empty, failed and filter-error states, so Done could vanish there. It reads only whether the browser names a controls widget, so r:pj51.r1 holds: no row is drawn for a table that names none.
- **What narrows a table without a filter bar is said in its caption, and "Reset list" shows only while that differs from its configuration.** Worked with the design helper, which first proposed an always-present "Clear filters" and withdrew it. Reason: a household that places a table with `filter: "tag:Trips"` and no controls wants it to look finished at rest, and a visitor who followed a chip wants a way back to Trips. A Clear would leave the configured list unreachable on the page serving Transactions, because menu links restore the remembered search and there is no bar to rebuild the filter. The cost: a reset also drops sort, page size and the selected day.
- **The caption rule reads the table, not the primary.** It applies to every paged transactions table that names no controls widget. Reason: a rule on primary status would be a presentation branch r:pj51.r1 forbids. A table that is not primary and names no controls widget has nothing that changes its list, so it shows its caption and no button.
- **The caption prints the filter as written.** It is the line part 4 lands, with the search and classes added. Reason: one caption for all three forms and no second way to print a filter. A filter that names an entity by id, which the palette's filtered-account jump, the Account header's Transactions button and the recurring editor's link write, prints that id here as its chip does in a filter bar. mina#0b1d owns that for every caption and chip, and its fix lands in this one line. A placeholder until then would be a rule the next issue deletes.
- **A bound full browser names its entity in its caption, so the Member page gains that line.** Reason: it is the rule a bound browse table and a bound preview follow, and on Overview nothing else says whose rows a bound browser lists.
- **A bound full browser's empty state offers no New transaction, whatever it is bound to.** This is today's Member rule, read from the binding. Reason: an entry does not start with the bound entity, so the row it saves may not appear in the list it was started from. The browser's own add button still follows `show_add`.
- **A bound full browser is one instance per entity.** Reason: a widget's own URL input can change while the page instance stays, and a conflict row, a draft, a selection or a pending jump of one entity must never be drawn or applied over another's rows. One key does it; no state is carried or cleared by hand.
- **The role guard's logic does not change.** With `editorHomes` gone, the `roles` table in `internal/services/shell/roles.go` is the one statement of what each role's page must hold, and `lacks` and `needs` both read it. The Member role asks for its scope only, so a Member page need not hold a browser.
- **Under an open overlay every control write rewrites the entry behind, pushed or replacing; prefill stays in place.** Reason: M18 returns a table to page one by a replacing write and needs Back to close the panel onto page one, so a plain replace is not enough there. Prefill is not a control write, and the writer takes it as its own operation: a link that opens a detail must leave Back leaving the page whether or not the page configures defaults.
- **The `primary_widget` message loses its page.** It reads `primary_widget: must be "<widget id>", the page's editable widget`. Reason: the rule no longer depends on the page.
- **In Edit mode a browser that does not fill takes the filling browser's bounded height, and the dock goes under the rows when the widget is too narrow for both.** The design helper asked for a bounded stack with rows and dock scrolling apart for the narrow case; the same bound is applied at any width so there is one rule. Reason: `docs/webui-design.md` already says the dock stays visible and scrolls inside itself in a roomy shell, which only a filling browser does today.
- **Rejection rows** change as [the table](#rejection-rows) says. One row is deleted because, after the change, it would test a rule another row tests the same way.
- **Transaction jumps need no new code.** After mina#qwr4 each already targets the Transactions role's address. This step makes a second page able to serve the role and proves the jumps by hand.

## Rules this step lands

### Group A: the editor works wherever it is placed

#### One address writer for every primary

- `features/widget-url` owns how a primary's write reaches the address. A caller hands it the next parameters and names the write as one of three: a control write that pushes, a control write that replaces, or an in-place write. A caller may still ask for the address to be committed before the next interaction, as paging does with `flushSync`. No caller holds history code.
- With no overlay key in the address, a pushed write pushes one entry and a replacing write replaces the current one, as today.
- With an overlay key in the address, a control write, pushed or replacing, replaces the current entry with the new list without any overlay key, then pushes the new list with the overlay keys. Both writes stay synchronous. Back then closes the overlay onto the new list.
- The overlay keys are `entry` and every detail key, the bare `transaction` and each `<widget id>.transaction`.
- The in-place write is the writer's third operation, because it and a replacing control write are both a replace and only the caller knows which it is. It is one replace that keeps the overlay keys and adds no entry. Its callers do exactly that today: prefill, the day jump's cancel, and the Edit-mode cleanup of a historical page in `use-transaction-browser-page.ts`.
- The control write is `pushTransactionList`, moved here from `transaction-page-position.ts`. Its two callers, the list-state module's write and the day jump, call the writer. M18's return to page one is the list-state module's replacing write and goes through it unchanged.
- Every primary follows it: both paged `transactions` forms, an account register's paging, and the controls of the six lists, which are search, include hidden, the account type, nonzero and hidden filters, the category intent and the Recurring search.
- What each of those does today under an open detail, and what changes:

| Write | Today | After |
| --- | --- | --- |
| A transactions table's list operations | After part 5: the entry behind is rewritten and the panel stays on top | Unchanged |
| An account register's paging, its own detail open (`setPage` in `account-register-widget.tsx`) | Pushes the new page with the detail key kept. Back returns to the earlier page with the panel still open | Back closes the panel onto the new page |
| A management list's control, another widget's detail open (`reference-toolbar.tsx`, `accounts-toolbar.tsx`, `category-list-widget.tsx`, the Recurring search) | Pushes with the detail key kept. Back undoes the control change and keeps the panel | Back closes the panel onto the changed list |

- A pointer press outside the detail panel closes it first, so these cases arise from the keyboard and from a delayed write such as a debounced search.
- A session write never touches history, as today.

#### Edit mode without a controls widget

- The Edit controls are the "Edit mode" button and, in Edit mode, the `EDIT MODE` header with the selection count, Select page, Clear and Done. They are one unit apart from the search and filter row.
- A full browser that names a controls widget draws them in its row there, as today.
- A full browser that names none draws them itself, on the line above its rows that also holds its caption. In Edit mode the header takes the button's place.
- In a compact shell they sit in the browser's group of the Controls sheet in both cases, through the mechanism the row uses today. The compact Edit action still opens the dock, and closing that sheet leaves Edit mode on.
- The line is drawn whenever it has something to hold: a caption, Reset list or the Edit controls. It is drawn in every state the browser has: rows, loading, empty, a failed read and a filter error. It does not depend on `show_header`, `show_add` or the paging footer.
  - The caption's text wraps within its own bounds. The actions stay together at the line's end and move under the text as one group when the widget is too narrow for both.
- Everything else about Edit mode is unchanged: when the button is enabled, the wording and tooltips, the focus handoff to Select page on entering and to the Edit mode button on Done, the Escape ladder, the palette's "Toggle transaction edit mode", and the pending and failed amount-save rules. The header keeps the marker that focus and Escape handling look for.
- A browser without a controls widget draws no search, classes, filter rows, sort control, amount display or go to day. Its add button is its frame's and follows `show_add`, with or without a controls widget.
- Whether a table names a controls widget is a fact of its definition. The widget host gives it to the table beside the controls element, because that element is also absent while a named controls widget is still mounting. A built-in browser never draws these controls for a moment before its row appears. The chip function's "has a filter bar" test reads the same fact.

#### What narrows a table without a filter bar

- A table has a filter bar when it pages and names a controls widget. This rule is for a paged transactions table without one, in either form, primary or not.
- The caption is the line `useReadOnlyTransactions` draws today, which stays when the heading is hidden. It becomes one component that all three forms draw, so the full browser, which does not use that hook, shows the same line.
- For a table without a filter bar it says what narrows its rows, after the bound entity and a followed period when it has them:
  - `matching <filter>`, the filter as written, in the caption's code style;
  - `search “<text>”`, the trimmed search;
  - `classes <names>`, by the names the class control shows.
- A part that is not set is not printed.
- Like the caption's other parts, these describe the rows on screen: while another request loads over rows the table keeps, they describe the kept rows.
- The caption shows in every state. In the filter-error state it prints the filter that could not be applied.
- "Reset list" shows on the caption's line while the table's filter, search or classes differ from the ones its configuration prefills. Its tooltip is "Restore this table's defaults and return to page 1."
  - The two are compared as the list-state module reads them from the parameters, the configured ones being those prefill would write. Sort, direction, page and page size are not compared.
  - The list compared is the one the table is showing or loading. An address that is bare until prefill writes it stands for the configured list, so the button does not show for that moment, the hold on pending defaults included.
  - An address that carries list parameters without a configured restriction differs, so the button shows even when the caption has nothing to print.
- Reset list is one operation of the list-state module: it removes every list parameter of the table's form.
  - For a primary it is a pushed write. The address becomes bare, which starts a visit, and prefill writes the configured list.
  - For any other table it drops the session parameters, and the table starts from its configuration.
  - It keeps the binding, a followed period, the page's URL inputs and an open overlay.
  - When the button was activated and still holds focus as it goes, focus moves where `overlay-opener.ts` sends it when an overlay's opener is gone: the widget's restore target, else its first row. Focus that is elsewhere is left alone.
- In Edit mode the caption stays and Reset list is not drawn, as the search and filter row is not. Entering Edit mode removes the button without moving focus, which goes to Select page as today.
- A table with a filter bar shows neither these caption parts nor the button: its bar shows and clears its filter.
- A preview has no list parameters, so its caption is the one part 4 gives it.

#### At any width

- The browser lays out against its widget's width, not the viewport's: the frame's two columns, the line above the rows, the table's column collapse and the paging footer follow container rules on the browser's frame.
- In a roomy shell, while Edit mode is on, a browser that does not fill is bounded by the viewport's height, as a filling one always is. Its rows scroll inside it, and its paging and dock stay in view. Outside Edit mode it keeps its natural height.
- The Edit dock sits beside the rows while the widget has room for both, by the frame's own minimums, 23rem of rows and 16rem of dock. Narrower, it sits under the rows and paging at the widget's full width. In both places it scrolls inside itself and never pushes paging out of view.
- That holds in every state: rows, loading, empty, a failed read and a filter error.
- Amounts, the selection column and an amount input stay inside the widget beside a sibling of either width hint and at full width.
- What is compact stays the shell's decision by the viewport: the Controls sheet, the Edit sheet and the app toolbar are unchanged.

### Group B: any page, any binding

#### One answer on whether an entity exists

- Part 4's function stays a pure test of one lookups snapshot. One hook in `features/ledger` wraps it, and every reader asks through that hook: `ScopeTitle`, both preview styles, the browse table, the full browser, and the shell for each entity a menu entry, a palette command or the landing names. None fetches an entity itself.
- The hook takes one entity or several and answers for each. It tells entities apart by kind and id or path, never by object identity: a URL scope resolves to a new object on every render, and a hook that took each for a new question would read without end.
  - `AppShell` asks once, where it starts the lookups' load for destinations today, for every distinct entity navigation and the landing name: a destination's own entity and each id in its `inputs`. One function in `destinations.ts` lists them, in place of `needsLookups`.
  - Its answers reach the three places that resolve, the menu, the palette and the landing. The resolver stays pure: it names an entity from the lookups it is handed, as today, and warns only for one answered gone.
  - A destination whose entity is answered loading or failed is treated as one is today before the lookups load: the menu and the palette show its page's title without a warning, and the landing opens its address.
- A reader asks when it mounts and when the entities it asks about change. Asking starts a new read of the shared lookups.
  - Readers that ask in one commit share the one read that commit starts.
  - A read already in flight is never joined. The lookups read already keeps an older read from committing once a newer one has started.
- The store already says how the newest lookups read stands: in flight, failed or succeeded. A failed read keeps the earlier snapshot, as today. A reader's answer for an entity is the first of these that holds:
  - known, at once and by the held name, when the held lookups know it. After a failed read the widget also shows that failure where it shows one today;
  - loading, until the reader has asked, its first render included, and while the newest read is in flight;
  - failed, with Retry, when the newest read failed. Retry starts a newer lookups read and nothing else;
  - gone: the newest read, the reader's own or a later one, succeeded without the entity.
- So gone is never said from a snapshot older than the reader's own read, nor after a read that failed.
- A reader that stays mounted on the same entity is not asked again; the next entry to a page asks.
- A path is known while a leaf that is not deleted lies at or under it, as in part 4. A flow report keeps the server's own answer for a group.
- The refresh after a write in this browser is the same newer read, and satisfies every reader that asked before it started.
- An awaited `refreshLedgerLookups` settles with the newest read, not with its own once a newer one has started. Today an overtaken read resolves without committing, and the Edit dock's settlement and Category actions in `use-transaction-browser-page.ts` would go on with the accounts held before it. Those actions keep their check that their result is still current, which is what stops the continuation of a browser instance that has been replaced.
- Deleted with this, in Task B2: the Member browser's own `getMember` read in the list-state module, its `MemberLookup` state, the wait of prefill on it, and the "Member not found" and "Member could not be loaded." states in `transactions-browser-widget.tsx`. The `getMember` calls behind a chip and in the entity pickers are not this read and stay.

#### The full browser takes every binding

- The `full` form binds what the `preview` and `browse` forms bind: nothing, the page's scope through `shell`, a fixed entity or a URL input, of an Account, Category, Tag or Member, leaf or group. In `widgetKinds` the three forms name one list.
- `TransactionsWidget` resolves the binding once for every form and hands the full browser the resolved entity, where it hands it a Member id today.
- A bound full browser is one instance per entity: `TransactionsWidget` keys both paged forms by the resolved binding, as it keys the browse form today. The page instance no longer does it, because a widget's own URL input changes without a new page instance. When the entity changes, the new instance starts in browse mode with no selection, draft, conflict row, kept rows or pending work of the earlier one.
- The full browser passes its binding to `transactionListRequest`, where it passes none today. The request is the full form's default, every lifecycle, with the entity's term joined outside the browser's own filter. The filter is never rewritten.
- The bound-entity part of `useReadOnlyTransactions`, which is the question to the hook, the loading, not-found and failed cases, the caption's entity and the destination, is split from its read of rows, and the full browser takes that part and keeps its own read. No second copy of those cases or of the destination is written. The missing-input notice is already chosen once in `TransactionsWidget` for every form.
- A filter that does not parse cannot be joined: a bound browser shows the filter error the browse table shows and sends no request. An unbound one sends its filter as written, as today.
- Deleted with the Member rewrite:
  - `withMemberScope`, and `withoutTransactionFilterMembership` when nothing else calls it;
  - the Member id and name the list-state module and `use-transaction-browser-page.ts` carry for it;
  - `hiddenDimensions` in `transaction-filter-controls.tsx` and the hidden Member dimension;
  - the branch that leaves member chips inert, and the chip function's case for a term of a kind the table's filter refuses. Chips then follow the one rule with no refused kind;
  - the filter error's words "the member's".
- A bound full browser otherwise behaves as a bound browse table does:
  - it names its entity in its caption, with a filter bar or without one, so it draws `TransactionsCaption` in both cases and hands it the narrowing parts, Reset list and the Edit controls only without one;
  - without a filter bar, its chips jump to the destination that carries its entity by name, where the Member browser's carry `member:#<id>` today;
  - a missing URL input shows the missing-input notice;
  - an entity that is loading shows the loading state, and one that is gone shows the not-found notice in place of its toolbar and rows, without Retry;
  - it reads rows only for an entity the hook reports as known, and never lists unscoped rows.
- A bound full browser's empty state offers no New transaction. Its add button follows `show_add`, and the page header's action, `n` and the palette's entry commands are unchanged.
- Unchanged for any binding and any page, because each already reads the browser and not its page: go to day, the entry date, the session Transactions search at the role's address, the Edit read and the write rule after a conflict, the published Recent rows, and Retry for a failed page read.

#### Editor placement

- `editorHomes`, `editorHome`, `widgetTest`, `kindIs`, `fullBrowser`, `unboundBrowser`, `shellBrowser`, the home branches of `admit` and the check that a home page holds its editor, all in `internal/services/pages/placement.go`, are deleted. The home branches include part 3's rejection of an editable list off its home page.
- `checkPlacement` keeps, in this order:
  - a second editor is rejected at `widgets[i]`, as today;
  - each widget's own checks: a required scope, and an account widget's `read_only`;
  - a page's editor must be its `primary_widget`, reported at `primary_widget` as `must be "<widget id>", the page's editable widget`.
- An editor is what it is today: a full browser, or a list that is not read-only.
- `decodeTransactionsFullConfig` in `internal/services/pages/widgets.go` no longer rejects a Member term in a bound browser's filter.
- Messages that say a full browser belongs on its home page go. The allowed forms are named as `preview`, `browse` or `full`.
- `pages.Profile` and its `Editor` do not change.

#### What a role's page must hold

- The `roles` table in `internal/services/shell/roles.go` is the one statement, and `lacks` and `needs` read it:
  - `overview`: a page that opens without an entity from its address.
  - `transactions`: such a page that holds a full browser without a binding.
  - `recurring`, `accounts`, `categories`, `tags`, `members`, `templates`: such a page that holds the role's editable list.
  - The seven entity roles, `member` included: a page whose scope is the role's URL scope. Nothing about an editor.
- The guard's logic and its messages do not change. A page write that leaves a role's page without what the role needs is still refused with 409, and a role write with 400 at its field.
- The type's comment and `internal/services/shell/PACKAGE.md` say this once and no longer point at a second rule in the pages service.

#### Contract text

- `PageDefinition` in `api/openapi.yaml`: "Accounts, Categories, Tags, Members, Templates and Recurring each require their own editable management list. Transactions requires a full `transactions` browser without a `scope`, and Member requires one bound to `{"source":"shell"}`. No other page takes an editor." becomes: any page may hold one editor, and a page that serves a role must also hold what the role needs, see `PageRoles`.
- `TransactionsFullWidgetConfig`: any words that place the browser on the Transactions and Member pages go. Its `filter` description loses "A browser bound to a Member rejects member terms."
- `PageWidgetScope`: "A full `transactions` browser takes no binding or a Member." becomes: it binds what a preview binds. The `pages put` text takes the same where it says what a full browser binds.
- "Only their built-in pages do." goes from the `replacePageRoles` description, the `PageRoles` schema and `set-page-roles` in `api/client-surfaces.yaml`.
- The widget table in `internal/services/pages/PACKAGE.md` loses its "Editor home" column. "Only the pages in `editorHomes` hold an editor, exactly one as `primary_widget`." becomes: any page may hold one editor, as its `primary_widget`. "A full browser bound to a Member rejects member filter terms." goes.

#### Rejection rows

Rows are named as on the branch when this plan was written; parts 3 and 5 change some fragments first, and part 3 adds `read_only_lists_test.go`.

- A row that becomes a round trip moves into the nearest round-trip test of its file and is read back identical with no notices. It takes with it the scenario rows its fixture names, such as a Member.
- A row that now fails at the role guard moves beside the guard's page-write rows in `TestPageRolesGuardPageAndNavigationWrites` in `page_roles_test.go`, which expect 409 and the guard's message. It takes its scenario rows too, `Food:Groceries` for the `page_scopes_test.go` row: the guard answers before references are checked, so a fixture that names an entity the test never created would be refused for the right rule while being invalid for another.

| File and row | Rejected today by | After this step |
| --- | --- | --- |
| `account_pages_test.go`, "editor off its home page": an `account_list` on `account`, whose primary is the register | The home rule | The fixture names the list as `primary_widget` and the row becomes a round trip: an editable list on a detail template. As written it would repeat the next row |
| `account_pages_test.go`, "editor that is not primary": `accounts` with a report as primary | `primary_widget` | Still rejected. The one row for an editor beside another primary; its fragment takes the new message |
| `member_pages_test.go`, "full browser for the list": `members` holding only an unbound full browser | The home rule | Rejected at the role guard, 409: `members` serves the `members` role, which needs its list. The guard's row for an editor of another kind. The same body is accepted once `members` is mapped to a custom page that holds an editable `member_list` |
| `member_pages_test.go`, "list beside the browser" | The second-editor rule | Unchanged |
| `member_pages_test.go`, "unbound browser" on `member` | The home rule | Round trip. The Member role asks only for its scope |
| `member_pages_test.go`, "browser fixed to a member" on `member` | The home rule | Round trip |
| `native_pages_test.go`, "misplaced editor": Overview holding an `account_list`, no primary named | The home rule | The fixture names the list as `primary_widget` and the row becomes a round trip: an editable list on Overview. As written it would repeat "non-primary full browser" |
| `native_pages_test.go`, "wrong primary list": `accounts` holding a `category_list` | The home rule | Deleted. It would fail at the role guard exactly as the `members` row above does |
| `native_pages_test.go`, "second editor" | The second-editor rule | Unchanged |
| `native_pages_test.go`, "full browser on a dashboard": Overview holding a full browser, no primary named | The home rule | The fixture names the browser as `primary_widget` and the row becomes a round trip: full Transactions on Overview |
| `native_pages_test.go`, "non-primary full browser": `transactions` with no primary named | `primary_widget` | Unchanged. The one row for an editor with no primary named |
| `native_pages_test.go`, "member term on the member template" | The Member-term rule | Round trip: a bound browser's filter may name its own kind |
| `native_pages_test.go`, "member group scope" | The scope rule | Unchanged |
| `report_pages_test.go`, "editor": a `tag_list` as the primary of `tag` | The home rule | Round trip. The Tag role asks only for its scope |
| `page_scopes_test.go`, "binding on a list page": `transactions` holding a full browser fixed to a category group | The binding rule | Rejected at the role guard, 409: `transactions` serves the `transactions` role, which needs an unbound browser. The guard's row for a bound editor |
| `read_only_lists_test.go`, an editable `tag_list` on a custom page | Part 3's home rule | The fixture names the list as `primary_widget` and the row becomes a round trip |
| `read_only_lists_test.go`, `tags` whose only `tag_list` is read-only | Part 3's home rule | Rejected at the role guard, 409: `tags` serves the `tags` role, which needs its editable list. The guard's row for a page left without its editor |
| `page_roles_test.go`, "Member browser off its home page" in `TestCustomPagesServeEntityRolesAsMinasDefaultsDo` | The home rule | `member` joins the test's loop of templates saved under a custom id and mapped to their role. The rejection and the preview-only page that stood in for it go |
| `page_roles_test.go`, the rows that map `transactions`, `recurring` and `accounts` to a page without the editor | The role guard | Unchanged |

- `TestBuiltInPagesKeepTheirEditorAndTheMemberBrowserItsShell` is renamed for what its remaining rows test.

#### Transaction jumps follow the role

- Nothing is built. Each jump below already targets the Transactions role's address, which shows whichever page serves the role: a result of the palette's transaction search, entered with a leading apostrophe or Space on an empty input; Cmd/Ctrl+Enter on an account result; Recent activity rows and "View all"; the link and chips of a table without a filter bar; a register's category chip; the Account header's Transactions button; "View transactions" in the recurring editor; and the menu's Transactions entry.
- The page that serves the role holds an unbound full browser as its primary, so the bare list parameters and the bare `transaction` key a jump writes are that browser's.
- If a jump is found that names a page or a pathname, fix it at its source and name it in the report.

## Success Criteria

- [ ] A page write is accepted or rejected exactly as [editor placement](#editor-placement), [the binding rule](#the-full-browser-takes-every-binding) and [the rejection rows](#rejection-rows) say, and every built-in default still round-trips.
- [ ] Mina's default Member page saved under a custom id is accepted and serves the Member role with its full browser.
- [ ] Overview, or a custom page, that holds an unbound full browser serves the Transactions role, and every transaction jump lands on it with no menu change.
- [ ] `grep` finds no `editorHomes` under `internal/` and no `withMemberScope` or `hiddenDimensions` under `frontend/src`, and the list-state module requests no entity.
- [ ] A bound full browser lists exactly its entity's transactions that match its filter, whatever the filter names. For an address whose filter names no Member, the Member page lists the rows it lists before this step.
- [ ] No reader of the known-entity hook says an entity is gone from a snapshot older than its own read or after a lookups read that failed, and none fetches an entity itself.
- [ ] A full browser without a controls widget offers Edit mode wherever one with a controls widget does, and Done in every state it has, by pointer, keyboard and touch.
- [ ] Outside Edit mode, a paged transactions table without a controls widget says what narrows its rows and offers Reset list exactly while that differs from its configuration. A table with a filter bar shows neither.
- [ ] Under an open overlay, a control write of any primary leaves Back closing the overlay onto the changed list, and no file outside `features/widget-url` holds that rule.
- [ ] In Edit mode in a roomy shell the dock stays in view and inside its widget, beside a sibling of either width hint and at full width, in every state.
- [ ] Apart from [what changes on screen](#what-changes-on-screen), built-in pages look and behave as before at 1440x900 and 390x844, and existing browser specs pass with only the assertions named in the report changed.
- [ ] Docs and package docs state the new rules within the [doc boundaries](#docs).
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.

## Tasks

### Group A: the editor works wherever it is placed

Nothing under `internal/` or `api/` changes in this group. It reads no shape mina#1nce leaves, so it may be built once mina#5m5t has landed; group B needs all three M14 steps. Each task can be seen on a page the contract already takes: Transactions or Member stored without a controls widget, or without `fill` and beside a sibling widget of the other width hint. A width hint alone on a line grows to the whole line, and `fill` needs full width.

#### Task A1: One address writer for every primary

Land [one address writer](#one-address-writer-for-every-primary). Update the `widget-url` package doc, the package doc of each caller whose sentence on history becomes false, and the `widget-url` bullet of `docs/frontend-architecture.md`.

- [ ] The list-state module, the day jump, the register and the six lists' controls hold no history code of their own.
- [ ] On a page whose primary browse table follows a period control, on page two with a row's detail open, a window change keeps the panel and Back closes it onto page one, as M18's own check says.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): rewrite the entry behind an open detail in the one address writer`.

#### Task A2: A browser without a controls widget

Land [Edit mode without a controls widget](#edit-mode-without-a-controls-widget) and [what narrows a table without a filter bar](#what-narrows-a-table-without-a-filter-bar). Update the `ledger`, `widget-frame` and `widget-host` package docs and the Layout, Keyboard, Transaction Edit mode, Tables and filtering and caption sentences of `docs/webui-design.md`.

- [ ] On Transactions stored without its controls widget, Edit mode is entered and left from the line above the rows at 1440x900 and from the Controls sheet at 390x844.
- [ ] On that page stored with a configured filter and opened with `page=2` alone in the address, Reset list shows with no caption text and returns the configured list. Entered at its bare address, it never shows Reset list while prefill writes.
- [ ] Mina's default Transactions and Member pages never show the standalone controls, the caption parts or Reset list, a slow first load included.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): edit and reset a transactions table that names no controls widget`.

#### Task A3: The browser lays out against its widget

Land [at any width](#at-any-width). Update the dock sentences of Transaction Edit mode in `docs/webui-design.md`, the Edit-mode tables sentence of `docs/webui-theme-arcade-cabinet.md`, and the `ledger` package doc if it states the layout.

- [ ] On Transactions stored without `fill`, with its browser `narrow` beside a `wide` widget and then `wide` beside a `narrow` one, Edit mode keeps the dock in view under or beside the rows, with nothing outside the widget, with rows and with a filter that matches nothing. The filter-error state is checked the same way on the Member page, whose bound browser shows it for an unparsable filter in the address.
- [ ] Mina's default Transactions page at 1440x900 and 390x844 looks as it does before this task.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(ui): lay out the transaction browser and its Edit dock by widget width`.

### Group B: any page, any binding

#### Task B1: One fresh answer on whether an entity exists

Land [one answer on whether an entity exists](#one-answer-on-whether-an-entity-exists) for every reader but the full browser, which Task B2 moves. Update the `ledger` package doc, the `store` and `app-shell` ones where what they state changes, the `ScopeTitle` bullet of `docs/frontend-architecture.md` and the not-found sentence of `docs/webui-design.md`.

- [ ] With Mina open, a tag created and used through the REST API shows on its page without a reload and without a not-found notice, and a tag renamed through the API shows its new name on the next entry to its page.
- [ ] A page whose title and widgets mount together sends one lookups read on entry.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(ui): ask the lookups afresh before saying an entity is gone`.

#### Task B2: An editor on any page, a browser with any binding

First confirm on the branch what [Decisions](#decisions) says about lifecycles: with no filter in its address, the Member page lists an expected transaction attributed to that Member. Demo data may hold none, and a definition alone creates none. Through the API, create a recurring definition whose record names a Member and whose anchor is today or earlier, start catch-up with `POST /api/background-operations/recurring-catch-up/runs`, and wait for that run to succeed. If the page does not then list the expected transaction, stop and report to the PR owner before changing the request.

Land [the binding rule](#the-full-browser-takes-every-binding), [editor placement](#editor-placement), [what a role's page must hold](#what-a-roles-page-must-hold), [contract text](#contract-text) and [the rejection rows](#rejection-rows) in one commit, so the contract never admits a page the browser cannot draw. Regenerate with `just openapi` and `just frontend-openapi`. Add the Go app tests and the browser journey under [Tests](#tests). Update the `pages`, `shell` and `ledger` package docs, the remaining sentences under [Docs](#docs) and `PROJECT_STATE.md`.

- [ ] Every row of [the rejection table](#rejection-rows) is changed as it says, and no row tests two rules.
- [ ] For the same address with no Member in its filter, the Member page lists the rows it listed before this task, the expected transaction above included.
- [ ] `just pre-commit`, `just frontend-check`, `just prose-fmt`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): place one editor on any page and bind the full browser to any entity`.

### Task C: Prove M15

Serve demo data with `just ui-evidence <free port>`. Scratch pages and role maps saved through its REST API are evidence, never committed. Reload the app after each role write made through the API, since the browser reads roles with the shell. Where two menu entries carry one title, tell the pages apart by the address. A fresh evidence database holds no expected transaction of a Member until one is made as Task B2's first step makes it.

Manual checks, recorded with their results for the PR owner and not automated. Each at 1440x900, and at 390x844 where it says:

- Save Mina's default Member page under a custom id and map the `member` role to it. A member's name in the Members list opens it with the full browser. The Member dimension is in its filter bar, a member chip adds to the filter, the caption names the Member, and an expected transaction of that Member shows with no filter.
- Save Overview with a full Transactions browser as its primary and no controls widget, and map the `transactions` role to it. Each jump lands on it at `/transactions`: a palette transaction search result, Cmd/Ctrl+Enter on an account result, a Recent activity row and "View all" of a preview, a chip in a table preview, a register's category chip, the Account header's Transactions button, "View transactions" in the recurring editor, and the menu's Transactions entry.
- With the role still mapped there: follow a category chip, so the caption shows the filter and Reset list. Go elsewhere and back by the menu's Transactions entry: the filter returns. At `/pages/overview` it does not. Reset list returns the full list. Then map the role back: each jump lands on Mina's Transactions page, with no navigation write either time.
- On that Overview: Edit mode from the button above the rows, the header's count, Select page, Clear and Done, the Escape ladder and the palette command. At 390x844: Controls, Edit mode, the Edit sheet for the dock, Controls, Done.
- With `anchor_date` in that Overview's address, `n` starts a new entry on that day, and without it on today's date.
- Save a custom page whose primary browse table has `filter: "tag:<a tag>"` and no controls widget. At rest it shows its caption and no button. Open it with another filter in the address: Reset list returns its own. A browse table that is not primary shows its caption and no button.
- Save a custom page with a URL Account scope whose primary is a full browser bound to the shell. At `/pages/<id>?account=<id>` its rows are that account's, an Account filter row narrows further, and Edit mode changes only those rows. With a group scope and `prefix` it lists the group's. Without the input it shows the missing-input notice, and with an unknown id the not-found notice.
- Save a custom page with no scope whose primary is a full browser reading its own `account` input, and two navigation entries for it with different `account` inputs. Open the first, enter Edit mode and select rows, then choose the second: the other account's rows show in browse mode with nothing selected. Typing in the address bar reloads the app and proves nothing here.
- The outside-change sequence, with the REST API standing in for an agent while Mina stays open: create a tag and tag a transaction, open Tags and then the tag's page, and see its title, report and preview with no not-found notice. Rename the tag and open its page again: the new name is in the title, the caption and "View all". Delete an account that a navigation entry fixes and choose that entry: its page shows the not-found state and the entry becomes its warning.
- On an Account page, open a detail from the register, move to paging with the keyboard and go to the next page: the panel stays, and Back closes it onto the second page. On Accounts stored with a table preview beside its list, open a detail from the preview and type in the list's search: Back closes the panel onto the searched list.
- Save a custom page whose primary is an editable Categories list that names a controls widget. A row's trailing Edit action opens the editor and closing returns focus to that button; `/` focuses its search; with its editor open, a second launch focuses the open editor and opens nothing; at 390x844 its controls are in the Controls sheet.
- The width checks of Task A3, repeated on a custom page.
- Through the API, try to save a page with two editors and a page whose editor is not its primary: each is refused with its field named.
- In two tabs on the bound browser of the Account check: cause an amount conflict, then Select page and a bulk change touch only rows of the fresh result.
- Transactions, the six lists and the Account, Category and Tag pages with nothing stored look as before at 1440x900 and 390x844.

Screenshots, each at 1440x900 unless said:

- Overview holding full Transactions without a controls widget: at rest, in Edit mode with rows selected, and after a category chip with the caption and Reset list.
- The same in Edit mode at 390x844: the Controls sheet with the header, and the Edit sheet.
- The custom Member page serving the Member role.
- The custom Account-scoped page with its bound browser.
- A primary browse table without a controls widget, at rest and with a filter from the address.
- Transactions with its browser `narrow` and `wide` in Edit mode, and its empty state at `narrow`.

- [ ] Screenshots are captured and show no overlap, no missing heading and no id or role key.
- [ ] Report to the PR owner: the commits, the checks run, each manual check with its result, the screenshot files, every existing assertion changed with the rule that changed it, any jump that was fixed, and the measured size against [the estimate](#size).
- [ ] No commit.
