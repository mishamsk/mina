# Plan: Every page opens at its exact address (mina#5m5t, M14.3)

## Goal

Third step of M14 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md), after [role addresses](2026-12-25-role-addresses.md) (mina#qwr4). `/pages/<id>` renders any page, Mina's built-in pages and the seven detail templates included, and the behaviours that still test a pathname or a page id read the showing page instead: its destination, or the widgets on it.

Five behaviours move: the session Transactions search, a new entry's date, the wait before a primary prefills its address, the recurring definition editor's hold on its page, and the definition link's fragment.

## What changes on screen

- `/pages/transactions`, `/pages/member?member=7` and every other built-in page open at their exact address. An id that names no page shows "Page not found" in place of today's redirect to Overview.
- On a Member page a new entry starts on the day selected by Go to day, and on today's date without one. Its date is blank today. Transactions behaves as today.
- While a recurring definition is edited, the rest of its page stays usable: the list, its search, navigation and the actions on other definitions. Only a second change to the definition being edited is refused. The editor still lies over the right side of the list, as every side-panel editor does.
- A page whose primary is a browse table waits for a fresh read of its definition on a bare visit before it fills its address, as Transactions does.
- `/pages/member` without a member shows the missing-input notice where its browser would be, in place of nothing.
- A definition link opens its editor whatever the Recurring list shows or searches. Searching the list with the editor open keeps the draft and the address's fragment.
- The session Transactions search remembers the list's own parameters only, so a Transactions link never reopens an entry or a detail.
- Nothing changes in menus, the landing or the last visit; those are mina#1nce's.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1 and audit S17: `primary_widget` is read for one thing here, who owns the bare URL keys. No behaviour below reads it for anything else.
  - r:rkqe.r1 (3.1) and r:bb4z.r1 (3.1): every full browser gives its selected day to a new entry, and today's date when no day is selected, whatever the browser is bound to.
  - r:rkqe.r1 (A1): the recurring definition editor leaves its page usable and refuses only a second change to the open definition. (B1): a definition's link opens the editor on the Recurring role's address.
  - r:qezy.r1, r:ewsc.r1 and r:w058.r1 (F1): role keys and canonical addresses stay; `/pages/<id>` is the exact address of a page.
  - r:phq2.r1: no id or internal key is user text.
- Not here:
  - Refresh after an entry save. mina#7tmw owns it, and with it the DOM row query and pathname test in `EntryModal`'s `onSaved` in `app-shell.tsx`. Leave them as they are.
  - Entry's Recent rows. M13 part 4 takes them from the transactions on screen.
  - Menus, palette page commands, the landing and the last visit: mina#1nce. No link changes its target here.
  - A full browser or an editable list off its home page: mina#t3wh.
  - The side-panel layout. The definition editor stays the fixed panel it is, and no editor gains reserved room beside it.
- No rule keyed by a pathname, a page id or the primary's position, no per-kind condition outside the widget registry and the feature that owns the kind, no temporal comments, no compatibility code.
- No backend change, and `api/` does not change.
- Package docs go through the `write-package-docs` skill. `docs/architecture.md`, `VISION.md` and `SCOPE.md` are not edited.

### Confirm these shapes

Confirm each before writing code; if one is missing or materially different, stop and report to the PR owner.

- **[Role addresses](2026-12-25-role-addresses.md) (mina#qwr4):**
  - One resolver in `frontend/src/store/page-instance.ts` returns, for an address, the page read, the entity and the matched route-table row; `leavesPageInstance` compares two addresses through it; the published instance carries page id and view.
  - One screen renders every page address and still redirects a `/pages/<id>` that names no custom page, which the resolver reports as showing no page.
  - `frontend/src/features/widget-host` returns, for a definition, the address owner's parameters and how its kind takes its page's defaults, from one declaration per kind and form in `widget-registry.ts`: `visit` for the `full` form of `transactions`, `mount` for the six lists. `frontend/src/features/page-scope` returns the URL inputs a definition declares.
  - `useBrowserPageDefinition` takes the page read and that declaration, and reads no page id and no `hasTransactionListParams`.
  - The screen keeps the session Transactions search effect while the showing address is the row of the `transactions` role.
- **M13 part 2 ([local controls](2026-12-25-local-controls.md)):** the Recurring list's search write keeps the address's fragment. `useWidgetControls` in `features/widget-url` gives the primary the address and every other widget a session, and reads `WidgetDefaultsPendingContext`, which the page sets while its address owner's wait is running.
- **M13 part 3 ([read-only lists](2026-12-25-read-only-lists.md)):** a read-only Recurring list never resolves a definition address and its rows carry no `definition-<id>` DOM id. The field that makes a list read-only is the one this plan's "list editor" test reads.
- **M13 part 4 ([previews, one read](2026-12-25-previews-one-read.md)):** `captureTransactionEntryLaunchContext` takes Recent rows from what mounted widgets publish and computes the launch date first, on `/transactions` only. That date line is what this plan replaces.
- **M13 part 5 ([browse table](2026-12-24-browse-transactions-table.md)):** each `transactions` form owns one list of its parameters; prefill is all or nothing against that list; a primary browse table prefills from its page's loaded definition; one list-state module, `use-transaction-list-url.ts`, owns every list write and holds the `full` form's prefill while `WidgetDefaultsPendingContext` is set.
- **mina#7tmw, whichever lands first:** the session search stays in `frontend/src/store/transactions.ts` as one value with `setLastTransactionsPageSearch`, and the full browser still dispatches Confirm next and Defer on a projection through `confirmNextRecurringDefinitionPosted` and `deferRecurringDefinition`. If mina#7tmw moved either, apply the rule at the new place.

### Files

- Changed:
  - `frontend/src/pages/`: the page screen and `stored-page-widgets.tsx`.
  - `frontend/src/store/`: `page-instance.ts`, `transaction-entry.ts`, `recurring-definition-editor.ts` for the launch rule, `transactions.ts` only for what the search memory holds.
  - `frontend/src/features/widget-host/` (`widget-registry.ts` and the function beside it).
  - `frontend/src/features/ledger/`: `entry-launch-context.ts`, the callers of `captureTransactionEntryLaunchContext` only where its result's shape changes, `transactions-widget.tsx` for the missing-input notice of a bound full browser, and `use-transaction-list-url.ts` for [what holds a prefill](#the-wait-before-a-primary-prefills).
  - `frontend/src/features/widget-url/widget-url.ts` for the hold its controls report.
  - `frontend/src/features/app-shell/app-shell.tsx`.
  - `frontend/src/features/command-palette/command-palette.tsx`.
  - `frontend/src/features/recurring/`: `recurring-list-widget.tsx`, `recurring-page-content.tsx`, one new module for the outside actions, `index.ts`; and the two dispatch sites in `frontend/src/features/ledger/`.
  - Browser specs under `frontend/tests/e2e/`, only where [Tests](#tests) says.
- Do not change: the route table, the resolver's rule for a canonical address, `pagePath`, `pageDestination`, the menu, `landing.tsx`, `definition-editor-panel.tsx`'s own Save and conflict check, `internal/`, `api/`.

### Docs

- `docs/webui-design.md`:
  - Transaction entry: the two sentences that say only Transactions seeds blank dates, in the entry points bullet and in the deep links bullet, become one rule in the entry points bullet: on a page with a full Transactions browser a new entry fills blank dates from that browser's selected day, or from today's date when none is selected; pages without one leave blank dates empty; a date already set is kept. The deep links bullet keeps only that `new` restores an explicitly saved draft.
  - Overlay close bullets gain one clause: a palette command that changes what the same page shows leaves focus on the page's primary table.
  - The recurring-definition editor bullet: "The Recurring route is inert while the editor is open; other route content and navigation remain interactive." becomes the [second-change rule](#the-recurring-definition-editor).
  - Recurring: "Definition backlinks use `/recurring#definition-<id>` and resolve after the active-definition snapshot loads." becomes: they open the Recurring address with `#definition-<id>`, and the definition is read by its id, whatever the list shows or searches. "Explicitly closing the editor on `/recurring` removes its definition fragment" loses "on `/recurring`" and gains "and keeps the query".
  - Custom pages: "Open custom pages at `/pages/:pageId`" becomes: every page opens at `/pages/<id>`, a detail page with its entity in the standard query key.
  - Stored list and detail pages: "A full browser waits for the current definition and applies its defaults only when the URL carries no list parameter." becomes the [prefill rule](#the-wait-before-a-primary-prefills).
  - Shareable state: "Sidebar and palette links restore this session's last Transactions search." gains what the search holds: the list's own parameters, remembered at the Transactions address.
- `docs/frontend-architecture.md`, Pages and Widgets: the prefill bullet states the one rule and where it is declared.
- Package docs: `frontend/src/pages`, `frontend/src/store`, `frontend/src/features/widget-host`, `frontend/src/features/widget-url` (the hold its controls report), `frontend/src/features/ledger` (the launch-date sentences, and which form waits on a bare address), `frontend/src/features/app-shell` (the captured route date, the inert Recurring route and the fragment), `frontend/src/features/recurring`, `frontend/src/features/command-palette`.
- `PROJECT_STATE.md`: its launch-date sentence, if it has one after M13, takes the rule above; one clause says every page opens at its exact address and a definition's page stays usable under its editor.

### Tests

- Follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. No unit tests, nothing for injected or unrealistic failures, no browser test per rule.
- One browser journey grows, the definition backlink in `frontend/tests/e2e/transactions/detail.spec.ts`: once the link has opened the editor, type in the list's search so the definition's row leaves the list, and see the draft in the editor with the fragment and the new search in the address. Then clear the search, choose Pause on the edited definition's own row, and see the refusal and the definition still active.
  - At the spec's viewport the editor panel covers the list's right-hand columns, its row actions included. Reach a covered control from the keyboard, as a keyboard user would, never by a forced click.
- Existing specs change only where a rule here changes what they assert: the redirect of a `/pages/<id>` that names no custom page, and a new entry's blank date on a Member page. No spec asserts the inert page today. Name each changed assertion and its rule in the final report.
- No Go test changes.

### Size

About 500 handwritten lines new or rewritten. If they head past about 650, stop and tell the PR owner.

## Decisions

Design calls made in this plan, for the PR owner to copy into the pull request.

- **The editable Recurring list resolves the definition fragment, not the app shell.** The issue says the shell resolves it. The list editor is the widget whose presence defines "the page that holds the Recurring list editor", so it needs no second test of the showing definition, and its failed-read alert with Retry and its row as the opener stay as they are. What the issue asks of the behaviour holds: the definition is read by id, once for a visit or a changed target, whatever the list shows or searches.
- **Closing the editor removes a definition fragment at any address.** No test of the page is needed: only a page that holds the list editor acts on the fragment.
- **The second-change rule lives in one module of `features/recurring` that every outside action goes through.** The list's four row actions and the full browser's two projection actions call it. Reason: "checked when the action is dispatched" then has one place, and a dialog opened earlier is covered because the check is in the dispatch, not in the button.
- **A refused action says so where that action's failure shows today**, with one sentence: "This definition is open in its editor. Save or close the editor first." Reason: no new surface.
- **The `browse` form joins the `full` form's declaration, `visit`.** mina#qwr4 already put the declaration in the registry, because its one screen had to choose the wait by something. Reason: the issue asks for one declaration per kind and form, and one rule for every primary that prefills its address.
- **A paged form holds its prefill by its controls, not by its form.** The list-state module holds for the `full` form only today, which stood for "the address owner" while the full browser was the one paged form. `useWidgetControls` already chooses the address or a session and already reads the page's pending defaults, so it reports the hold and the list-state module asks nothing else. Reason: a primary browse table then waits as the full browser does, a browse table on session controls shows at once as it does today, and no code asks whether a browse table is primary. Removing the form test alone would hold every browse table on a waiting page for nothing: a changed definition already retires a session.
- **The editor panel stays where it is, over the right side of the list.** At 1440 wide it covers the list from its schedule column on, the row actions included, and at 390 the whole list, as the Categories panel covers most of its list. Under the panel the list is reached from the keyboard. Reason: the issue's measure is "as beside every other editor" and "as reachable as the Categories list is beside its editor at that width"; room beside a side panel is a layout change for every editor and no part of this step.
- **A second definition launch while one is open is refused by the editor guard and changes no address.** New definition and a row's Edit clear the fragment before they launch today, which was harmless while the page was inert. Reason: every launch asks the guard before it changes state, and a refused launch must leave the open definition's address alone.
- **A bound full browser that lacks its Member shows the missing-input notice.** It renders nothing today, which no address could reach. Reason: `/pages/member` is an address now, and every other widget already says what it lacks.
- **A new visit of a bare address is a pushed navigation that carries nothing but the page's declared URL inputs.** Today it is a push to an empty query, which an exact address with a scope input never is.
- **A create launch opens once its date is settled.** The shell holds the entry modal of a create launch while the showing page's definition has never been read, then gives the launch its date once. Reason: the panel seeds blank dates as it initializes, so the date must be there first, and nothing may set it again.
- **`features/ledger` holds the test for "this definition holds a full browser".** Reason: it owns the `transactions` kind and the entry date; the test is on the widget's kind and form, never on a page.
- **A fragment-opened editor whose row is not on screen closes by the address rule**, onto the table that takes page-entry focus. Reason: the shared overlay rule already says so; the row is the opener only when the list shows it.

## Rules this step lands

### Every page opens at `/pages/<id>`

- The resolver's exact-address branch takes any id, so the screen renders Mina's built-in pages and the seven detail templates at `/pages/<id>` as it renders custom pages. The redirect for an id that is not a custom page goes.
- A detail template reads its entity from the standard query key of its declared URL scope: `account`, `category`, `tag`, `member`, or `prefix` for a group. Without it, each widget that needs it shows its missing-input notice, as on any page. The `full` form of `transactions` joins them: `TransactionsWidget` in `features/ledger/transactions-widget.tsx` shows the notice for a missing binding before it chooses a form, where it returns nothing for the full form today.
- An id that names no page shows the neutral frame with "Page not found" and "This page no longer exists.", as a deleted custom page does.
- The placeholder, the heading focus rule and the page read key are mina#qwr4's and need nothing new: `/pages/transactions` shows Transactions' own placeholder and reads the stored definition.
- The showing page is the one the route table resolves for a canonical address, or the one `/pages/<id>` names. Each rule below reads that page's destination, which is the route-table row its address matched, or the widgets in its definition. None reads a pathname or a page id.

### Page inputs survive list edits

- An address owner's write changes its own parameters and the overlay keys its rule names, and keeps every other key, the page's declared URL inputs included.
- So at `/pages/member?member=7` the browser stays on Member 7 through filter changes, search, paging, sorting, Go to day and Clear. The list-state module's write, the day jump and prefill already write onto the live query and remove only their own keys, so this is a check and no change: fix a write only where the check proves it drops a key.

### The session Transactions search

- It is remembered by destination: while the showing address is the canonical address of the `transactions` role, whichever page serves the role. The same page at `/pages/<id>` neither records nor reads it.
- It stays one memory and holds the address owner's parameters only, picked from the address through the widget host's function. It never holds an entry, a detail, another widget's key or a scope input.
- Palette transaction results reuse the live list under the same test: when the showing address is that role's address they keep the address owner's parameters and add the detail key; otherwise they use the remembered search. `activateTransaction` in `command-palette.tsx` asks the resolver, not `location.pathname`.
- Menu and palette page links keep reading the memory through `pageDestination` until mina#1nce.

### A new entry's date

- On a page that holds a full browser, a new entry fills its blank dates from the browser's committed day, or from today's date when no day is selected, whatever the browser is bound to. On any other page, and where no page shows, blank dates stay empty.
- The full browser is its page's address owner, so its day is the bare `anchor_date` in the address, read with `readTransactionAnchorDateFromSearchParams`. Today's date is the browser's local date, `localTodayISODate`.
- It is read from the address and the showing page's definition in the store, never from a mounted widget, so a link that carries both a day and `entry=new` works before the browser has loaded. A page holds at most one full browser, so nothing is ambiguous.
- One function in `features/ledger/entry-launch-context.ts` answers it for the showing page: the date, none, or not known yet while that page's definition has never been read and its read is in flight. A failed or missing definition means none. The test for a full browser, a `transactions` widget of form `full`, sits in `features/ledger` and nowhere else.
- A create launch's date is captured once, when it opens. The shell mounts the entry modal of a create launch only once the answer is known, and stores the date with the launch. It waits for the showing page's definition and for nothing else: not the transaction rows, not a mounted browser. A draft already open is never given a date again, and Edit, Duplicate and Split copy their source date as today.
- `captureTransactionEntryLaunchContext` returns Recent rows only; no caller computes a date, and the `/transactions` test goes.

### The wait before a primary prefills

- One rule for every address owner, declared per kind and form in `features/widget-host/widget-registry.ts` as mina#qwr4 left it. This step completes it:
  - `visit`: the two paged `transactions` forms, `full` and now `browse`. Each prefills a bare address from its configuration, so a bare address waits for this visit's definition read.
  - `mount`, the six management lists, and nothing declared, every other kind, are unchanged.
- A bare address is one with none of the owner's own parameters, whatever else it carries. Scope inputs, another widget's keys and an overlay make an address neither explicit nor bare.
- A visit is one stay at a bare address. It starts:
  - when the address becomes bare from explicit, by any navigation, Back included;
  - when a pushed navigation arrives at a bare address whose query holds nothing but the page's declared URL inputs, which is how a link chooses the page again. Today the test is an empty query, which an exact address with a scope input never has;
  - when a bare address changes page instance.
- Opening or closing an entry or a detail stays within the visit, and prefill's own replacement starts none.
- A widget that is not the address owner never delays a definition and never prefills the address.
- A paged `transactions` form holds its prefill, and stays not ready, while its controls are the address and its page's defaults are pending:
  - `useWidgetControls` in `features/widget-url/widget-url.ts` reports that on the controls it returns. It is false for session controls, whatever the page waits for.
  - `useTransactionListUrl` holds on that report alone. Its `config.form === "full"` test and its own read of `WidgetDefaultsPendingContext` go.
  - So a primary browse table at a bare address shows nothing of the cached definition's filter and prefills once the fresh one is read, and a browse table that is not the address owner is never held.
- `useBrowserPageDefinition` holds no page id, no kind and no parameter name.

### The recurring definition editor

- No page is made inert. The `inert` attribute on the page under the editor in `app-shell.tsx` goes, and the list, its search, navigation and the actions on other definitions work beside the editor, as beside every other editor. The panel keeps its place and size.
- A second definition launch while one is open changes nothing. New definition and a row's Edit ask the editor guard with `canLaunchEditor("definition", { relaunch: false })`, which focuses the open editor, before they touch the address, and clear a fragment only for a launch that was accepted. The two launch functions in `store/recurring-definition-editor.ts` ask the same way, so no caller can launch past an open definition and none is refused in silence.
- Only a second change to the definition being edited is refused: Confirm next, Pause or Resume, Defer and Cancel definition on that definition from outside its editor.
  - One module in `features/recurring` performs those four actions for every caller: the Recurring list's rows and the full browser's Confirm next and Defer on a projection. It refuses when the open editor's launch holds that definition, read from `store/recurring-definition-editor.ts` at dispatch.
  - So an action confirmed in a dialog that was opened before the editor is refused too, and so is one against a draft with no edits.
  - A new draft holds no definition and refuses nothing. The editor's own Save, with its pause or resume and its conflict check, does not go through the module.
  - The list's busy state, which disables rows while an action is in flight, stays what it is and refuses nothing here.
  - A refused action shows "This definition is open in its editor. Save or close the editor first." where that action's failure shows today, and sends no request.
- A definition's link targets the Recurring role's address with `#definition-<id>` and opens the editor there. No link changes: the detail panel's already does.
- The editable Recurring list resolves the fragment, and only it: a read-only list never does.
  - It reads the definition by id with `getRecurringDefinition`, whatever the list shows, searches or is still loading. The lookup in the list's snapshot and the branch on a search go.
  - It resolves once for a visit or a changed target: once per page instance mount and definition id. A search write, which keeps the fragment, resolves nothing again, and returning to the history entry from another page resolves afresh. The list remembers a resolved fragment by history entry today, so each search write would resolve again and, with an editor open, clear its fragment; that memory becomes the mount and the id.
  - Unchanged: it waits behind the command palette, a fragment never replaces an open definition editor, an unknown id clears the fragment and shows "Recurring definition is no longer available.", and a failed read shows its alert with Retry.
- A search write keeps the draft and the fragment. Closing the editor removes its fragment and keeps the query, at any address: the pathname test in the panel's `onClose` goes. Leaving the page leaves that history entry as it was, so Back returns to the editor's address.
- Neither rule reads a pathname or the primary. The fragment is acted on by the page that holds the Recurring list editor because that editor is what acts.

### Palette focus

- `docs/webui-design.md` gains the clause under [Docs](#docs). The browser already does this; this step changes that palette path for transaction results and keeps the behaviour.

## Success Criteria

- [ ] Every built-in page and every detail template opens at `/pages/<id>` and, while it serves its role, shows what the role's address shows for the same entity.
- [ ] `/pages/member?member=7` stays scoped to Member 7 through every list write and Clear.
- [ ] `grep` finds no comparison of a pathname with `/transactions` or `/recurring` under `frontend/src` outside the lines mina#7tmw owns, and no page id in `stored-page-widgets.tsx`.
- [ ] A new entry on a Member page starts on the selected day or today, a link with `anchor_date` and `entry=new` starts on that day on a fresh load, and a page without a full browser leaves the date blank.
- [ ] With a definition's editor open, the Recurring page is not inert, and each of the four outside actions on that definition is refused at dispatch while the same actions on another definition work.
- [ ] With a definition's editor open, New definition and another row's Edit focus the open editor and leave the address as it was.
- [ ] The session Transactions search never carries an `entry`, a detail key or a scope input.
- [ ] Docs and package docs state the new rules within the [doc boundaries](#docs).
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`.

## Tasks

### Task 1: Exact addresses and the one prefill rule

Land [every page opens at `/pages/<id>`](#every-page-opens-at-pagesid), [page inputs survive list edits](#page-inputs-survive-list-edits) and [the wait before a primary prefills](#the-wait-before-a-primary-prefills). Update the `pages`, `widget-host`, `widget-url` and `ledger` package docs, the prefill bullet in `docs/frontend-architecture.md`, and the custom-pages and prefill sentences in `docs/webui-design.md`.

- [ ] Transactions, Member and the six list pages wait exactly as they do before this task at their role addresses, and a page whose primary is a browse table waits on a bare visit.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): open every page at its exact address and prefill by one rule`.

### Task 2: Search memory and entry date follow the showing page

Land [the session Transactions search](#the-session-transactions-search), [a new entry's date](#a-new-entrys-date) and the doc clause under [palette focus](#palette-focus). Update the `ledger`, `app-shell`, `store` and `command-palette` package docs, the Transaction entry and shareable-state sentences in `docs/webui-design.md`, and `PROJECT_STATE.md`.

- [ ] A create launch from `n`, the palette, a header action, a template's Use and a deep link all take the same date on the same page.
- [ ] `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): take search memory and a new entry's date from the showing page`.

### Task 3: A definition's page stays usable under its editor

Land [the recurring definition editor](#the-recurring-definition-editor) and grow the browser journey under [Tests](#tests). Update the `recurring` and `app-shell` package docs and the two Recurring passages in `docs/webui-design.md`.

- [ ] The Recurring specs pass unchanged; name any that relied on the inert page.
- [ ] `just frontend-check`, `just prose-fmt`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): keep a definition's page usable while it is edited`.

### Task 4: Prove the pages

Serve demo data with `just ui-evidence <free port>`. Scratch data saved through its REST API is evidence, never committed.

Manual checks, recorded with their results for the PR owner and not automated:

- At 1440x900 and at 390x844: open a definition's editor from its link, search the list, and run Pause on another definition, by pointer where the control shows beside the panel and from the keyboard where the panel covers it. The draft and the fragment stay. Record what of the list shows beside the panel at each width and the same for the Categories list beside its editor: nothing of the Recurring list is harder to reach than the panel's own width makes it.
- With the editor open, press New definition and then another row's name: each time focus returns to the open editor, and the draft and the fragment stay.
- With the editor open on a definition, each of Confirm next, Pause or Resume, Defer and Cancel definition on that definition's row is refused with the sentence above. If a confirmation for that definition can be on screen while its editor opens, such as Forward to the editor's address with the Cancel confirmation open, confirming is refused too; say what was possible.
- A new definition draft open beside the list refuses nothing.
- Close the editor at `/recurring?q=rent#definition-<id>`: the address becomes `/recurring?q=rent`. Leave the page with the editor open and press Back: the editor reopens.
- `/pages/transactions`, `/pages/accounts`, `/pages/account?account=<id>`, `/pages/tag_group?prefix=<path>` and `/pages/member?member=<id>` each show what the role address shows. `/pages/account` and `/pages/member` without their keys show the missing-input notices, the Member page's browser included.
- At `/pages/member?member=<id>`: add a filter, search, sort, page, Go to day and Clear. The member key stays in the address and the rows stay that Member's.
- On a Member page: Go to day on a past day, then `n`: the entry starts on that day. Without a day: today's date. On Overview: blank.
- Load `/transactions?anchor_date=<past day>&entry=new` in a fresh tab: the entry starts on that day.
- On Transactions with a filter and a detail open, go to Overview and back by the menu: the filter is restored and no detail opens. From `/pages/transactions` with another filter, the menu link still restores the first.
- With a primary browse table on a custom page that sets a filter: a bare entry waits and then shows the configured filter in the address; an address with `q=x` shows at once with no prefill.
- From the palette on Transactions, open a transaction result: the list's filter stays and the detail opens. Then run a command that changes what the same page shows: focus stays on the table.

Screenshots:

- At 1440x900 and at 390x844: Recurring with a definition's editor open and a search typed in the list.
- At 1440x900: the refusal on the edited definition's row; `/pages/member?member=<id>` with a filter applied; a new entry on a Member page showing the selected day.

- [ ] Screenshots are captured and show no overlap, no missing heading and no id as text.
- [ ] Report to the PR owner: the commits, the checks run, each manual check with its result, the screenshot files, and every existing assertion changed with the rule that changed it.
- [ ] No commit.
