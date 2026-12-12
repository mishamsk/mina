# Plan: Real-dollar toggle on flow reports

## Goal

Every flow report in the browser (Household overview, Category, Tag) can be switched between nominal dollars and CPI-adjusted dollars of the index's latest published month, on top of the adjusted reports the backend already serves. The pull request is `feat(webui): real-dollar toggle on flow reports`, the second and last of the CPI work.

- A Nominal / Real toggle in the chart deck, with a caption and a top-line marker while Real is on.
- A disabled Real state with a hint while the household has no usable index.
- A command-palette action that reloads the index, and open reports that refetch when that load finishes.
- `docs/webui-design.md`, `PROJECT_STATE.md`, and package docs for every touched frontend package.

## Constraints

### Scope

- Browser only. No backend behavior, OpenAPI, CLI, MCP, demo-seed, or migration change. If the browser needs something the backend does not provide, stop and report it to the PR owner.
- No base-month picker: the browser never sends `inflation_base_period`, so the base month is always the index's latest published month.
- No Settings Household area, no Inflation card, no geography picker, and no household default view. The geography is chosen only through the CLI or MCP.
- The BLS notice and the retrieval date stay CLI/MCP only; nothing shows them in the browser.
- No per-bar markers for interpolated or carried months.
- No new persistence: the toggle is not a URL parameter, an IndexedDB value, or a preference.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md`, and `docs/settings-architecture.md` are not changed. `docs/frontend-architecture.md` is not changed either; if a rule in it seems to need a change, stop and report it to the PR owner as an open question.

### Standing Rules

- Every commit is signed through a normal `git commit`; never bypass signing or hooks.
- Never push to `main`; push only this task branch.
- Never touch a deployed Mina instance.
- No test and no harness reaches BLS. A manual inflation-index load contacts BLS whenever an area is chosen, so a test starts one only on a household whose `inflation-index` section is `{}`.
- Follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`: frontend e2e tests only, no unit tests, no route interception, no waiting on requests.
- Before each code commit run `just pre-commit`, `just test`, and `just test-frontend-e2e`, each as its own command. A docs-only commit runs none of them. Run `just prose-fmt` after doc changes.
- A failure in a spec this work does not touch is reported in the pull request with its output, not fixed here.
- Use the `write-package-docs` skill for every touched package, in the same commit as the change.

## Binding Decisions

### State and Request

- The adjustment is chart control state with the same standing as trend and grain: it is part of the report selection, derived from the dataset's echoed `inflation_adjustment`, and sent as the `inflation_adjustment` report parameter (`none` or `cpi`) on all five flow endpoints.
- It persists exactly as trend and grain do today: Overview keeps it while the app stays open, a Category or Tag page keeps it until the page is left, and a browser reload returns every report to Nominal. Reports do not share it.
- The browser renders the returned dataset and performs no adjustment arithmetic.

### Toggle

- A two-state Nominal / Real control sits beside the trend selector in the chart deck of every flow report, using the deck's existing pressed-button toggle vocabulary and an accessible group name.
- Whether Real can be switched on comes from the `readiness` of `GET /api/inflation/index`:
  - `ready` and `stale`: enabled. The browser is never stricter than the server, whose refusals are activity-based.
  - `not_configured`: disabled, with a hint that no CPI geography is chosen and that it is chosen with the CLI or MCP.
  - `no_data`: disabled, with a hint that the index is not loaded yet and to run "Reload inflation index" from the command palette.
- `stale` has no hint. With recent activity and a truly stale index the toggle is enabled, and switching to Real produces the refusal alert described below, not a disabled control.
- A hint is visible text next to the control, like the deck's existing "Categories is unavailable" line, and is exposed to assistive technology. It links nowhere.
- While the displayed dataset is adjusted, Nominal stays available whatever the index state, readable or not, so a report can always return to nominal dollars.
- If the index read fails, Real stays disabled and the hint says the index state could not be read, with the same inline retry as the range slider's failed accounting-history read.
- The index readiness is read when a flow report is entered and again after a followed load succeeds (see Freshness). There is no timer.
- The control and its hint do not overflow or reorder the deck at compact widths.

### Caption and Top-Line Marker

- While the displayed dataset carries an `inflation` disclosure, the chart shows a caption built only from that disclosure: `<base_period> dollars · CPI-U <area_label> · CPI through <last>`, for example `2026-04 dollars · CPI-U U.S. city average · CPI through 2026-04`.
- `area_label` is rendered verbatim; the browser appends nothing to it. `CPI-U` is how the browser names the source `bls-cpi-u`.
- The top-line cards show the same caption text, so the cards read as real dollars without the chart.
- A nominal dataset shows neither. The caption and marker follow the displayed dataset, not the pending selection.
- Real mode is never conveyed by color alone.
- The entity transaction preview and the excluded-activity disclosure stay nominal and carry no marker.

### Contributor Selections

- Switching the adjustment starts a new ranked universe: the request carries no excluded contributors, and the checklist is disabled until the new dataset arrives, as it already is for breakdown, grain, and window changes.
- When a refetch returns an `inflation` disclosure that differs in any field from the displayed dataset's, the displayed report ends with no excluded contributors.

### Refused and Failed Requests

- The existing failed-request behavior applies unchanged; no new error surface is built and no refusal message is parsed.
- Switching to Real when the server refuses (for example activity before coverage, or activity more than 6 months after the last published month): the chart keeps its last successful dataset, the toggle returns to Nominal, and the inline report alert shows the server's message with Retry.
- A refresh refused while Real is displayed (a saved transaction, a finished load, or returning to Overview): the page keeps the last successful dataset and shows its existing "could not be refreshed" alert with the server's message and Retry.
- From that state, switching to Nominal succeeds and leaves no stale alert on the page, on Overview and on Category and Tag pages alike.

### Freshness

- When an inflation-index load started from this browser succeeds, the browser re-reads the index and refetches every flow report it holds: a mounted Overview, Category, or Tag report refetches with its current selection, and the cached Overview report is not served stale on the next visit.
- A failed load changed nothing, because the index write is atomic, so it triggers no re-read or refetch; Status already shows the failure.
- The browser learns that a load finished only for a run it started, from the palette action or from Status "Run now", by reading that run's existing status endpoint until it completes. It does not poll operations in general, and following stops at any terminal state.
- Following belongs to the browser session that started the run and is not persisted; a page reload reads the index again.
- A choice or a load made through the CLI, MCP, or the schedule reaches an open browser at its next refetch; the changed disclosure then resets contributor selections.

### Command Palette

- The Actions group gains "Reload inflation index". It starts an `inflation-index-loading` run and reports the started run or the failure with the same notices as "Reload exchange rates".

## Success Criteria

- [x] On Overview, a Category page, and a Tag page, switching to Real refetches the report with `inflation_adjustment=cpi`, shows the caption and the top-line marker, and switching back removes both.
- [x] Real is disabled with the matching hint on `not_configured` and on `no_data`, and enabled on `ready` and `stale`.
- [x] A refused adjusted request leaves the last successful dataset visible with the server's message, and the report can always be returned to Nominal.
- [x] "Reload inflation index" starts a run from the command palette, and an open report refetches when a browser-started run succeeds.
- [x] `docs/webui-design.md` describes the toggle, the caption and marker, both disabled hints, the stale consequence stated above, and the palette action; `PROJECT_STATE.md` and the touched package docs are current.
- [x] `just pre-commit`, `just test`, and `just test-frontend-e2e` pass on the final head (CI green; locally two `recurring-page.spec.ts` tests fail intermittently, as they do on `main`, and `categories-page.spec.ts`, `members-page.spec.ts` and `transactions/entry.spec.ts` each failed intermittently and passed on rerun).
- [x] The pull request is open against base branch `ckjw-cpi`, ready for review and never a draft, titled `feat(webui): real-dollar toggle on flow reports`, and its description states the intent and the validation run. It is retargeted to `main` after the pull request it is stacked on merges.
- [x] The description states `UI impact: yes — flow reports gain a Nominal / Real toggle with a caption, and the command palette gains "Reload inflation index"`, with 1440x900 screenshots from `just ui-evidence` attached through `gh pr edit --attach '<file>#<one-line scenario>'`: Overview nominal; Overview real; a Category page nominal; the same Category page real; the disabled toggle with its hint on a household with no index chosen; the palette listing the action.
- [x] The nominal and real screenshots of one page show a visible difference in amounts, not only the caption.
- [x] The description, comments, and screenshots contain no local paths, hostnames, private names, or real financial data.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Flow reports switch between nominal and real dollars

Add the adjustment to the flow-report selection and its API helpers, the index readiness read, the toggle with its disabled states and hints, the caption, the top-line marker, the contributor-selection resets, and the Nominal recovery from a refused refresh. The shared chart deck lives in `frontend/src/features/entity-overviews` and serves Overview and the Category and Tag pages.

- Demo data chooses the national area with observations through the month before the anchor. The e2e backend pins the anchor to 2026-05-31 and follows the wall clock, so its index reads `stale` and Real is enabled; adjusted reports are served because seeded activity ends inside the carried months.
- Each e2e test owns its backend. Replacing the `inflation-index` section with `{}` through API setup reaches the `not_configured` state.
- A transaction dated today on that backend lies more than 6 months after the last published month, so an adjusted report that includes it is refused; no test is required for it.
- Frontend e2e coverage, at most two new tests: one journey that switches a report to Real and back and asserts the caption and marker, with a shallow check that the toggle is present on the other report kind; one check of the disabled toggle and its hint on a household with no index chosen.
- Update `docs/webui-design.md` for the toggle, caption, marker, hints, and the stale consequence. Add the toggle to the chart-deck line of `docs/household-flow-reporting.md` only if that line would otherwise be inaccurate; change no semantics there.
- [x] The first four binding-decision groups and "Refused and Failed Requests" hold on Overview, a Category page, and a Tag page.
- [x] Commit as `feat(webui): add the real-dollar toggle to flow reports`.

### Task 2: The index reloads from the palette and open reports refetch

Add the "Reload inflation index" action, the following of a browser-started run to completion, and the invalidation of the index read and report snapshots. Status "Run now" for the same operation uses the same following.

- Frontend e2e coverage, at most one new test: the palette offers the action and reports the started run, on a household whose section is `{}` so nothing leaves the machine. Refetch after a finished load cannot be shown offline and needs no test.
- Update `docs/webui-design.md` for the palette action.
- [x] The Freshness and Command Palette decisions hold.
- [x] Commit as `feat(webui): reload the inflation index from the command palette`.

### Task 3: Project state and the pull request

Update the Web UI section of `PROJECT_STATE.md`, push the branch, and open the pull request against `ckjw-cpi` with the evidence from the success criteria.

- `just ui-evidence` serves demo data anchored at 2026-05-31 on port 18083 with no login, and its index also reads `stale`, so Real is enabled and works offline.
- The server follows the wall clock, so the current-month cards may be empty in both modes. Move the chart window onto the seeded months and open one period's tooltip so both screenshots of a page show amounts.
- Reach the no-index state last: read the section's revision with `mina client --server http://127.0.0.1:18083 household-config get inflation-index`, replace it with `household-config replace inflation-index --json '{"expected_revision":<revision>,"value":{}}'`, and reload the page.
- Running "Reload inflation index" on the evidence server contacts BLS while an area is chosen. The palette screenshot shows the action listed; run it only after the section is `{}`.
- [x] Commit as `docs: record the real-dollar toggle in project state`.
