# Plan: Widgets that are not primary keep their controls for the session (mina#c57y, part 2 of 5)

## Goal

Part 2 of M13 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md), after [part 1](2026-12-25-keyed-list-read.md). A widget that is not its page's primary keeps paging, filters and search for the session and writes nothing to the address. One switch in `widget-url` decides between the address and session state, so no widget kind asks whether it is primary.

No contract changes. Built-in pages behave as on main, with one difference a person can see: a read-only account register no longer puts its paging in the address.

[Part 3](2026-12-25-read-only-lists.md) gives all six lists a read-only form, which is where a list first meets the session side of the switch. [Part 5](2026-12-24-browse-transactions-table.md) moves the transactions list state onto it.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: `primary_widget` means only the bare URL keys, the page's one editor and entry focus. Nothing depends on position, siblings or page id.
  - r:w058.r1 (G1, H1): only the primary owns URL keys; every other widget keeps its control state for the session and returns to its configuration on reload.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- Start after part 1 merges, on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `useWidgetUrl` in `frontend/src/features/widget-url` reads and writes the `URLSearchParams` its caller passes, and prefixes names with `<widget id>.` for a widget that is not primary.
  - Its callers for control state are the six list widgets, `ReferenceToolbar`, the account list toolbar and filters, the category intent control and the paging state in `account-register-widget.tsx`. The register is the only widget that can write a prefixed control key today.
  - `frontend/src/store/widgets.ts` keeps session state by `widgetStateKey(pageId, widgetId)`.
  - `StoredPage` keys the whole page frame by the page instance (`frontend/src/store/page-instance.ts`), so every widget remounts when the page's entity changes.
- No contract change: nothing under `api/` or `internal/` changes, and no generated file.
- No users until the pages roadmap ends. Add no compatibility code for older links, and no tests for them. A prefixed control key in an old link is ignored.
- `defaults.go` stays as it is. Evidence uses stored or scratch definitions.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Files this PR changes:
  - `frontend/src/features/widget-url/*` and `frontend/src/store/{widgets,index}.ts`.
  - The callers named above, for where their control state comes from.
  - `frontend/tests/e2e/account-widgets.spec.ts`: the paging assertions named under [Task 1](#task-1-the-switch).
  - The docs listed below.
- Do not change `frontend/src/features/ledger/*`, `frontend/src/features/app-shell/*`, `frontend/src/pages/*`, `frontend/src/features/page-definitions/*` or `frontend/src/features/overlay-focus/*`. The transactions list state moves to the switch in part 5. If a rule here cannot land without one of these, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the two URL bullets that give other widgets `<widget id>.<name>`, the account bullet's "each register pages under its own widget URL keys", the controls bullet's "and URL keys", and the session-state bullet.
  - `docs/webui-design.md`: the Shareable state and management-list default bullets, so URL state is the primary's and other widgets keep theirs for the session.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `widget-url`, `store`, `accounts` and `reference`.
  - `PROJECT_STATE.md` belongs to part 5.
- Tests follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. Add no browser journey: the visible rule is covered by the changed assertions and part 3's journey. Nothing for injected, delayed or unrealistic failures.
- Size is about 300 non-generated lines added or rewritten. If the work heads past about 450, stop and tell the PR owner.

## Rules this PR lands

- `widget-url` owns the one switch between the address and session state. No widget kind tests whether it is primary.
- It gives a widget three things: its control parameters, a setter that takes a value or an updater, and a reader of the current value for handlers that run later.
  - For the page's primary these are the router's search parameters, with the caller's push or replace.
  - For every other widget they are one `URLSearchParams` value held in `store/widgets.ts` with the widget's other session state.
- `read` and `write` stay the one code path for both: an absent parameter means the configured default, a present one wins, an explicit clear is a present parameter, and a value equal to its default is removed once the definition's defaults are known, as today.
- Session parameters start empty, so the widget starts from its configuration. They are kept per page and widget id, last for the session and are dropped:
  - on reload;
  - when the widget's own entry in the page definition changes in any field, or leaves the definition;
  - when the widget becomes the page's primary;
  - when the entity the widget is bound to changes, whichever source gives that entity.
- Nothing else drops them: not another widget's change, not the page's own fields, not leaving the page and returning.
- A setter belongs to the session it was made for. A write that arrives after that session was dropped changes nothing.
- A widget bound to no entity keeps its session parameters when the page's entity changes. The frame remounts then, so session parameters live in the store, never in component state, and only the three rules above drop them.
- A widget that is not primary neither reads nor writes `<widget id>.<name>` control keys in the address, and its control changes add no history entry.
- `key("transaction")` is unchanged: a widget that is not primary still names its detail in the address as `<widget id>.transaction`, and a register's detail stays on the router.
- The address writer keeps the fragment for every caller, so Recurring's own search adapter goes.
- Every caller named in [Constraints](#constraints) takes its control state from the switch and drops `useSearchParams`, `window.location.search` and `readLiveSearchParams()` for that purpose. A list is always primary until part 3, so the lists behave as before.

## Success Criteria

- [ ] A control change in a widget that is not primary changes only that widget, leaves the address unchanged and is gone after a reload, while a primary's URL state behaves as on main.
- [ ] No widget kind tests whether it is primary, and nothing writes `<widget id>.<name>` except the detail key.
- [ ] Built-in pages look and behave as on main at 1440x900, and existing browser specs pass with only the edit named in Task 1.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`. `just test-integration` is not run: no CLI, REST or process behavior changes.
- [ ] One ready pull request, never a draft, titled `feat(pages): keep controls of widgets that are not primary out of the address`.
  - It states the intent, the validation run, the decisions in [rules](#rules-this-pr-lands), the assertions it changed with the rule that changed them, and the Task 2 manual checks with their results.
  - It names the `account-widgets.spec.ts` change: a read-only register that is not primary no longer puts paging in the address.
  - It states `UI impact: yes` and attaches the Task 2 screenshot, served by `just ui-evidence <free port>` with demo data only.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#c57y. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths.

## Tasks

### Task 1: The switch

Land the [rules](#rules-this-pr-lands): the switch in `widget-url`, the session parameters in `store/widgets.ts`, and every caller named in [Constraints](#constraints). Update the docs and package docs that state URL and session rules.

Edit `frontend/tests/e2e/account-widgets.spec.ts` only where it asserts a read-only register's prefixed paging keys: set the page size through its control, page forward, and expect the next rows with no `page` or `pageSize` key of that widget in the address. Its detail-key assertions stay.

- [ ] Every primary's URL state behaves as on main; existing browser specs pass with only that edit.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): keep controls of widgets that are not primary out of the address`.

### Task 2: Prove the pages and open the pull request

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions through its REST API; they are evidence, never committed. A screenshot shows the page only; where the address matters, quote its path and query in the scenario line, never the origin.

Manual checks, recorded with their results in the PR and not automated:

- On Transactions with a read-only account register after its browser: paging the register leaves the address alone, Back leaves the page rather than undoing the paging, and a reload returns the register to its first page.
- On an Account page whose register is primary, paging still writes `page` to the address and Back undoes it.
- On an Account page with a second, read-only register bound to the page's account: paging it and then opening another account starts that register on its first page.
- On Recurring opened at `/recurring#top`, typing in the search keeps the fragment. The same check with a definition's editor open belongs to mina#5m5t: the page is inert under that editor until then.
- `/` focuses the list's search on each of the six list pages.

Screenshot at 1440x900: Transactions with a read-only account register after its browser, paged forward.

- [ ] The screenshot is captured and shows no overlap, no missing heading and no page-level error block.
- [ ] Push the branch, open the pull request described in [Success Criteria](#success-criteria) and attach the screenshot with `gh pr edit --attach '<file>#<scenario>'`.
- [ ] No commit.
