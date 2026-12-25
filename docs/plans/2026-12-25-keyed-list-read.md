# Plan: The six management lists read by request (mina#c57y, part 1 of 5)

## Goal

Part 1 of M13 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md). Tags, Categories, Members, Accounts, Templates and Recurring each keep one current request today, so a page can hold one list of a kind (design audit S7). After this PR every list reads its rows through the keyed widget resource by its own request, and two lists of one kind can load side by side.

Nothing in the contract changes and built-in pages look and behave as on main. Two things differ, both in a failed read: it shows its error with Retry at once instead of after eight silent attempts, and all six lists follow one rule for which rows stay beside it.

[Part 2](2026-12-25-local-controls.md) keeps the controls of widgets that are not primary out of the address. [Part 3](2026-12-25-read-only-lists.md) gives all six lists a read-only form. [Part 4](2026-12-25-previews-one-read.md) gives transaction previews one read. [Part 5](2026-12-24-browse-transactions-table.md) adds the `browse` transactions table.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: a block is configured by its own fields. Nothing depends on position, siblings or page id.
  - r:w058.r1 (H1): read-only lists repeat on a page, each with its own filters.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- Start after the audit batch PR (mina#yt5m) merges, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `frontend/src/store/widgets.ts` holds the keyed resource: per kind and key a generation, loading, error and snapshot. A new read keeps the key's snapshot, a failed one records its error beside it, and `invalidateWidgetResource` empties a key but keeps its entry and generation.
  - Tags, Categories, Members and the Accounts `list` chart each keep one slot in their own store with a `stale` mark, plus a module-level generation and current parameters in their resource hook and a loop that repeats a failed read.
  - The Accounts `unfiltered` chart is a second slot that group summaries and pickers read, and the summary that started its read drops the answer when it unmounts.
  - Templates draws the complete rows of `store/templates.ts` without a search and keeps a search's rows in component state. Recurring keeps its rows in hook state with one module-level generation and one mounted refresh callback.
  - `frontend/src/store/page-instance.ts` publishes the showing page instance, and `StoredPage` keys the whole page frame, header included, by it. A custom page with a URL scope remounts its frame once, when its definition first arrives.
- No contract change: nothing under `api/` or `internal/` changes, and no generated file.
- No users until the pages roadmap ends. Add no compatibility code.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- The boundary is the typed keyed resource. Each feature keeps its fetch function, row types, mutations, editor lifecycle and how it draws a result.
- A list stays its page's primary and editable here. Read-only lists are part 3, and control state is part 2: this PR leaves `widget-url` and every control alone.
- Files this PR changes:
  - `frontend/src/store/{widgets,accounts,index}.ts`; `frontend/src/store/{tags,categories,members}.ts` are deleted.
  - In `frontend/src/features/{tags,categories,members,accounts,templates,recurring}/`: the list's resource hook, the list widget and page content that call it, and the callers of its refresh.
  - `frontend/src/features/accounts/account-group-summary.tsx` and the account pickers, for their read of every account.
  - Callers of a list's refresh or invalidation in other features, for the call only.
  - The docs listed below.
- If a rule here cannot land without another file, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the fetched-data bullet and the refresh bullet, only if a sentence becomes false.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `store`, `accounts`, `categories`, `tags`, `members`, `templates` and `recurring`. Each list's "one current request" and "at most one list per page" sentences go.
- Tests follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. Add no test: nothing a person does changes, and the existing browser specs are the proof. Nothing for injected, delayed or unrealistic failures.
- Size is about 700 non-generated lines added or rewritten, and about twice that deleted. If the work heads past about 900, stop and tell the PR owner.

## Rules this PR lands

### The keyed resource

- Each list kind is one more resource kind in `store/widgets.ts`. Its key is the list's normalized request and its snapshot is what the list draws.
- A read belongs to its key, not to the list that started it. Lists that ask for a key while it loads share that read, it commits whichever of them is still mounted, and a list that leaves the page cancels nothing.
- The store counts the mounted lists per kind and key. This is written once and used by all six.
- A kind has one refresh, called after any change that can alter its rows. It reloads every key a mounted list shows, with the rows kept on screen meanwhile, and removes every other key of that kind. It bootstraps none, and no caller passes a filter into it.
- The resource has no stale mark. A key is either shown and reloading or gone, so a list that mounts later reads afresh.
- Removing a key deletes its entry. Generations come from one counter for the store, so a read that was in flight for a removed, reloaded or re-created key can never commit.
- Key removal and the one counter hold for every kind in the resource. The mount count and the one refresh serve the six lists here; part 4 moves transaction previews onto them.

### What a list shows

- A list instance remembers the result it last settled on and shows it until its current request settles. An empty result is not kept: the list shows its loading state.
- One rule for a failed read, in all six lists. Rows of the same request stay beside the error. Rows of another request give way to it. Retry repeats that key's read.
- A feature decides which of its rows can be acted on while their reload is pending, as today. Templates keeps retained rows inert until the reload settles.
- After its own mutation a list awaits its kind's refresh and then reads its own key. Focus and success feedback follow that key's read, as today, and no other list's read affects them.
- No DOM focus is moved from inside a fetch. The list that asked moves focus once its key settles.

### Each list

- Tags, Categories, Members: the request is the search and hidden visibility, with Categories' intent. Their stores, module-level state and retry loops are deleted.
- Accounts:
  - One snapshot per request holds accounts, balances and groups together.
  - Every account, for group summaries and pickers, is the request with no types, hidden included and no search. A list with those parameters shares it. There is no second chart.
  - The zero-balance filter stays a local presentation filter.
  - `store/accounts.ts` keeps headers, register pages and the transaction cache, and an account mutation keeps every side effect it has today.
- Templates:
  - The complete rows in `store/templates.ts` stay a shared lookup with their synchronous upsert, delete and restructure. The palette reads them, and a list without a search draws them.
  - A search is a keyed read. It never fills or reads the complete rows.
- Recurring:
  - The read keeps its restart when paging turns out inconsistent. That is the only repeat of a read left in the six.
  - The definition address still resolves against the list's own request, as today.
- Callers in other features call the kind's refresh where they marked a list stale or refreshed it: transaction saves, inline creation, recurring confirmation and projection changes. The Members refresh loses its `includeHidden` override.
- If an existing spec fails once the retry loops are gone, stop and report the failing read to the PR owner. Do not restore a retry.

## Success Criteria

- [ ] All six lists read through the keyed resource; the three stores, both Accounts charts, the module-level request state and the four retry loops are gone from the tree.
- [ ] Two lists of one kind with different requests never cancel, overwrite or reload each other, and two with the same request share one read.
- [ ] The unfiltered accounts are read once however many summaries and pickers ask, whichever of them mounted first. This closes that item of mina#3rpe.
- [ ] Built-in pages look and behave as on main at 1440x900, and existing browser specs pass unchanged.
- [ ] Package docs state the new contracts within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`. `just test-integration` is not run: no CLI, REST or process behavior changes.
- [ ] One ready pull request, never a draft, titled `refactor(ui): read the six management lists by request`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), the two failed-read differences from main, and the Task 3 manual checks with their results.
  - It states `UI impact: no — the lists draw the same rows from one shared read; only a failed read differs, and it is not captured`.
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
- [ ] The account pickers and the group summary still list every account.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): read Accounts, Templates and Recurring through the keyed widget resource`.

### Task 3: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Manual checks, recorded with their results in the PR and not automated:

- Renaming a tag, hiding a member, creating an account and editing a template each update their list without a reload, and focus lands where it does on main.
- Saving a transaction from the entry modal on Accounts updates the list's balances.
- On an Account group page, moving to another group while the page loads still fills the summary.
- A Recurring `#definition-<id>` address opens its editor, and Cancel on a definition's row removes the row.
- Searching a list for text that matches nothing, then for text that matches, shows loading and then rows, never the earlier empty state.
- `/` focuses the list's search on each of the six list pages.

- [ ] The six built-in list pages look as on main at 1440x900, compared by eye.
- [ ] Push the branch and open the pull request described in [Success Criteria](#success-criteria).
- [ ] No commit.
