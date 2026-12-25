# Plan: The six management lists read by request (mina#c57y, part 1 of 5)

## Goal

Part 1 of M13 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md). Tags, Categories, Members, Accounts, Templates and Recurring each keep one current request today, so a page can hold one list of a kind (design audit S7). After this PR every list reads its rows through the keyed widget resource by its own request, and two lists of one kind can load side by side.

Nothing in the contract changes and built-in pages look as on main. Five things a person can meet differ:

- A failed read shows its error with Retry at once instead of after eight silent attempts.
- All six lists follow one rule for which rows stay beside a failed read.
- A list rereads when a person returns to it, showing the rows it holds meanwhile.
- A row's Delete follows a template or recurring-definition write without a reload.
- When an inline row action removes its row, such as hiding a tag or a member, focus moves to the row now in its place, by the rule every overlay follows. Today it goes to the list itself for a tag or a recurring definition, and to the search field or the Controls button for a member.

[Part 2](2026-12-25-local-controls.md) keeps the controls of widgets that are not primary out of the address. [Part 3](2026-12-25-read-only-lists.md) gives all six lists a read-only form. [Part 4](2026-12-25-previews-one-read.md) gives transaction previews one read. [Part 5](2026-12-24-browse-transactions-table.md) adds the `browse` transactions table.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: a block is configured by its own fields. Nothing depends on position, siblings or page id.
  - r:w058.r1 (H1): read-only lists repeat on a page, each with its own filters.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- Start after the audit batch PR (mina#yt5m) merges, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `frontend/src/store/widgets.ts` holds the keyed resource: per kind and key a generation, loading, error and snapshot. A new read keeps the key's snapshot, a failed one records its error beside it, and `invalidateWidgetResource` empties a key but keeps its entry and generation.
  - Tags, Categories, Members and the Accounts `list` chart each keep one slot in their own store with a `stale` mark, plus a module-level generation and current parameters in their resource hook and a loop that repeats a failed read.
  - The Accounts `unfiltered` chart is a second slot that only group summaries read, and the summary that started its read drops the answer when it unmounts.
  - Templates draws the complete rows of `store/templates.ts` without a search and keeps a search's rows in component state. Recurring keeps its rows in hook state, with one generation, one mounted refresh callback and a search-focus fallback by fixed DOM id at module level.
  - After an inline row action, Tags and Members return focus through a local `restoreToggleFocus` and Recurring through a local `restoreFocus`, which its Cancel and Defer confirmations use too. Tags and Recurring fall back to their own container through a `focusFallbackRef`. Members falls back to a search field found by DOM id and then to the compact Controls trigger found anywhere in the document. `captureOverlayOpener` and `restoreOverlayOpener` in `features/overlay-focus` are the one rule every overlay closes by.
  - Tags, Categories, Members and Accounts reuse a loaded result when they mount, a Templates search and Recurring read on every mount, and resource generations in `store/widgets.ts` are kept per key.
  - Transaction saves mark all four reference lists stale through one function in `features/ledger/use-transactions-resource.ts`. Template and recurring-definition writes refresh none of them.
  - `frontend/src/store/page-instance.ts` publishes the showing page instance, and `StoredPage` keys the whole page frame, header included, by it. A custom page with a URL scope remounts its frame once, when its definition first arrives.
- No contract change: nothing under `api/` or `internal/` changes, and no generated file.
- No users until the pages roadmap ends. Add no compatibility code.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- The boundary is the typed keyed resource. Each feature keeps its fetch function, row types, mutations, editor lifecycle and how it draws a result.
- A list stays its page's primary and editable here. Read-only lists are part 3, and control state is part 2: this PR leaves `widget-url` and every control alone.
- Files this PR changes:
  - `frontend/src/store/{widgets,accounts,index}.ts`; `frontend/src/store/{tags,categories,members}.ts` are deleted.
  - In `frontend/src/features/{tags,categories,members,accounts,templates,recurring}/`: the list's resource hook, the list widget and page content that call it, and the callers of its refresh.
  - `frontend/src/features/accounts/account-group-summary.tsx`, for its read of every account. Account pickers search on their own and are not touched.
  - Callers of a list's refresh or invalidation in other features, and the template and recurring-definition writes in `features/app-shell`, `features/templates` and `features/recurring`, for the call only.
  - `frontend/src/store/templates.ts` is not changed.
  - The docs listed below.
- If a rule here cannot land without another file, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the fetched-data bullet and the refresh bullet, only if a sentence becomes false.
  - `docs/webui-design.md`, the overlay close bullets: one clause, that an inline row action of the Tags, Members and Recurring lists and Recurring's Cancel and Defer confirmations return focus in the same order.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `store`, `accounts`, `categories`, `tags`, `members`, `templates` and `recurring`. Each list's "one current request" and "at most one list per page" sentences go.
- Tests follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. Add no test: no journey changes, and the existing browser specs are the proof. Nothing for injected, delayed or unrealistic failures.
- Size is about 800 non-generated lines added or rewritten, and about twice that deleted. If the work heads past about 1,000, stop and tell the PR owner.

## Rules this PR lands

### The keyed resource

- Each list kind is one more resource kind in `store/widgets.ts`. Its key is the list's normalized request and its snapshot is what the list draws.
- A read belongs to its key, not to the list that started it. A list that leaves the page cancels nothing, and the read commits for whichever list still asks for the key.
- The store counts the lists that ask for each kind and key. The request a list is waiting for is the one counted, whatever rows it still shows. This is written once and used by all six.
- A list reads its key when it mounts and whenever its request changes, and joins a read already in flight for that key. Rows the store holds for the key show while it loads. No list reuses a held result without reading.
- The six kinds share one refresh, because their rows depend on one another: a rename shows in Templates and Recurring rows, and a template, a definition or a transaction decides whether a row can be deleted.
  - It is called after every write to an account, category, tag, member, template, recurring definition or transaction. No caller names kinds or passes a filter.
  - It never joins a read. It starts a newer read for every key a mounted list asks for, whether that key is loaded, loading or failed, keeps the rows on screen meanwhile, and removes every other key of the six. It bootstraps none.
  - It settles when the reads it started settle.
- The resource has no stale mark. A key is either asked for and read, or gone.
- Removing a key deletes its entry. Generations come from one counter for the store, so a read in flight for a removed, reloaded or re-created key can never commit, and neither can one that started before a snapshot was set directly.
- Key removal and the one counter hold for every kind in the resource. Reading on mount, the mount count and the shared refresh are the six lists' here; part 4 gives transaction previews the same count and reading rule with their own refresh. The kinds already on the resource keep their own freshness test.

### What a list shows

- A list instance remembers the result it last settled on and shows it until its current request settles. An empty result is not kept: the list shows its loading state.
- One rule for a failed read, in all six lists. Rows of the same request stay beside the error. Rows of another request give way to it. Retry repeats that key's read.
- Rows kept beside an error or during a reload are shown, not trusted. A feature decides which of them can be acted on, as today: Templates keeps rows retained across a mutation inert until a read made after it succeeds, and a failed one leaves them inert.
- After its own mutation a list awaits the shared refresh and then looks at its own key as it then is.
  - Focus and success feedback follow that key's read, and only while the list still asks for that key. No other list's read affects them.
  - The mutation's success is reported as today even when the refresh fails. The list then shows the read's error.
- No DOM focus is moved from inside a fetch. The list that asked moves focus once its key settles.
- An inline row action is a mutation like any other: hiding, unhiding or featuring a tag, hiding or unhiding a tag group or a member, and a recurring definition's row actions with their Cancel and Defer confirmations.
  - It records its opener with `captureOverlayOpener` and returns focus with `restoreOverlayOpener` once its key settles. When the read removes the row, focus goes on in the overlay close order: the row now in its place, what the widget shows instead of rows, its add button, the page heading.
  - `restoreToggleFocus` in the Tags and Members content and `restoreFocus` in the Recurring content are deleted. With them go the `focusFallbackRef` of the Tags and Recurring content, with the `tabIndex` their containers carry only for it, and Members' lookups of a search field by DOM id and of the Controls trigger. So every list returns focus inside itself in one order, without a controls widget and beside a second list too.
  - This closes the inline-toggle item of mina#k5m9. `features/overlay-focus` is used as it is; if it must change, stop and report.

### Each list

- Tags, Categories, Members: the request is the search and hidden visibility, with Categories' intent. Their stores, module-level state and retry loops are deleted.
  - Categories' extra read of a selected category that its filtered tree no longer holds is the keyed read of that request: the category's intent, hidden included, no search.
  - Members keeps its recovery after a create whose hide failed, and still closes the panel when a saved member leaves the list. Its refresh loses the `includeHidden` override, since every list reads its own request.
- Accounts:
  - One snapshot per request holds accounts, balances and groups together.
  - Every account, for group summaries, is the request with no types, hidden included and no search. An Accounts list with those parameters shares it. There is no second chart.
  - The zero-balance filter stays a local presentation filter.
  - `store/accounts.ts` keeps headers, register pages and the transaction cache. An account mutation keeps every side effect it has today: headers, register pages, the transaction cache, transaction pages, template choices, featured balances, Overview and the ledger lookups.
- Templates:
  - The complete rows in `store/templates.ts` are a lookup, not a list read. The palette reads them, they keep their own load, their synchronous upsert, delete and restructure, and their refresh, whose result the app shell reports.
  - A list without a search draws the lookup and asks for no key. When it mounts it starts the lookup's own refresh, unless a load is in flight, and shows the held rows meanwhile, so it rereads on return as every list does.
  - A search is a keyed read. It never fills or reads the lookup, and it never shows the lookup's rows as its earlier result.
- Recurring:
  - The read keeps its restart when paging turns out inconsistent. That is the only repeat of a read left in the six.
  - The definition address still resolves against the list's own request, as today, and only against a successful result of it. Rows kept beside an error do not count.
  - The mounted refresh callback becomes the list instance's, and the search-focus fallback goes with `restoreFocus`, so nothing about a Recurring list is held once per page.
- Every caller that marks one of the six lists stale or refreshes one calls the shared refresh instead: transaction saves and conflict winners, inline creation in Entry, recurring confirmation, deferral and projection changes, and account mutations. Template and recurring-definition writes call it too, which they do not today.
- If an existing spec fails once the retry loops are gone, stop and report the failing read to the PR owner. Do not restore a retry.

## Success Criteria

- [ ] All six lists read through the keyed resource, a Templates list without a search drawing the template lookup; the three stores, both Accounts charts, the module-level request state and the four retry loops are gone from the tree.
- [ ] Two lists of one kind with different requests never cancel, overwrite or reload each other, and two with the same request share one read.
- [ ] The unfiltered accounts are read once however many summaries ask, whichever of them mounted first. This closes that item of mina#3rpe.
- [ ] Built-in pages look and behave as on main at 1440x900, and existing browser specs pass unchanged.
- [ ] Package docs state the new contracts within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`. `just test-integration` is not run: no CLI, REST or process behavior changes.
- [ ] One ready pull request, never a draft, titled `refactor(ui): read the six management lists by request`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), the four differences from main named in the Goal, and the Task 3 manual checks with their results.
  - It states `UI impact: no — the lists draw the same rows from one shared read; what differs is a failed read and when a list rereads, and neither is captured`.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths.

## Tasks

### Task 1: The keyed resource carries lists, and Tags, Categories and Members read through it

Land [the keyed resource](#the-keyed-resource) and [what a list shows](#what-a-list-shows), and move Tags, Categories and Members onto them. Update the `store` package docs and the three features'.

- [ ] Each of the three pages loads, searches, toggles hidden, and refreshes after its own mutations and after a transaction save, as on main.
- [ ] Widgets already on the keyed resource behave as on main.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): read Tags, Categories and Members through the keyed widget resource`.

### Task 2: Accounts, Templates and Recurring read through it

Move the other three lists and the unfiltered accounts onto the resource as [each list](#each-list) says. Update their package docs.

- [ ] Each of the three pages loads, searches, filters and refreshes after its own mutations, as on main.
- [ ] A group summary still totals every account under its path, with an Accounts list on the page or without one.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): read Accounts, Templates and Recurring through the keyed widget resource`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Manual checks, recorded with their results in the PR and not automated:

- Renaming a tag, hiding a member, creating an account and editing a template each update their list without a reload, and focus stays on the control used.
- With hidden members not shown, hiding a member removes its row and focus lands on the row now in its place. The same on a Members page saved without a controls widget, and after Cancel on a recurring definition's row.
- On Categories, saving a template that uses a category from the entry modal removes that category's Delete without a reload.
- A Templates search that held rows before a template was deleted keeps them inert until its reload succeeds.
- Saving a transaction from the entry modal on Accounts updates the list's balances.
- On an Account group page, moving to another group while the page loads still fills the summary.
- A Recurring `#definition-<id>` address opens its editor, and Cancel on a definition's row removes the row.
- Searching a list for text that matches nothing, then for text that matches, shows loading and then rows, never the earlier empty state.
- `/` focuses the list's search on each of the six list pages.

- [ ] The six built-in list pages look as on main at 1440x900, compared by eye.
- [ ] Push the branch and open the pull request described in [Success Criteria](#success-criteria).
- [ ] No commit.
