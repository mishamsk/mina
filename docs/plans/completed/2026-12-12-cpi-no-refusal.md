# Plan: CPI-adjusted reports render where the index has no data mina#hpbw

## Goal

A CPI-adjusted flow report never fails because the index is missing for part of its activity. Where a month has no index — activity before the area's coverage, or more than 6 months after the last published month — the values that read that month carry no adjusted amount, and the rest of the report renders. The pull request is `fix(inflation): render adjusted reports where CPI is missing`.

- REST, CLI, and MCP return 200 with null amounts where they returned the two activity 409s.
- The browser shows those periods empty with existing rendering, and the caption states the index's coverage.
- Every doc that promises the two removed refusals states the new rule.

## Constraints

### Scope

- Only the two activity refusals go: "a record that needs an index is before `first`" and "a record that needs an index is more than 6 months after `last`".
- Kept exactly as they are, same order, status, and message: a malformed base month (400), a base month without `cpi` (400), no index chosen (409), nothing loaded for the chosen index (409), and an explicit base month outside `first`..`last` (400).
- The index rules do not change: 6-month interpolation and carry-forward bounds, latest unbroken run, `first`, `last`, readiness, and `inflationIndexCTE`.
- Nominal reports do not change: a nominal dataset never carries a null amount, and its bytes are the same as before.
- No migration, no persisted-state change, no new endpoint, parameter, or dataset field. The only schema change is that two existing amount fields become nullable.
- No new browser element: no marker, badge, hint, alert, color, or tooltip is added for empty periods. The Real toggle's enabling rule and hints do not change.
- No change to the demo seed, the loader, the BLS provider, or `just ui-evidence`.
- Protected docs are edited for this purpose only: `docs/household-flow-reporting.md`, `docs/inflation-semantics.md`, and `docs/webui-design.md`. `VISION.md`, `SCOPE.md`, `docs/architecture.md`, `docs/frontend-architecture.md`, `docs/compatibility.md`, and completed plans are not changed.

### Standing Rules

- Every commit is signed through a normal `git commit`; never bypass signing or hooks.
- Never push to `main`; push only this task branch. Never touch a deployed Mina instance.
- Follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md`, and `docs/FRONTEND-TESTING.md`: app-tests through the in-process REST client, no unit tests, no SQL in tests.
- No test fakes a failure: the uncovered months come from a real load of a deliberately short index through the existing fake BLS, as the current tests already do. No test or harness reaches BLS.
- No new frontend e2e test. The existing specs must pass; only the caption string they assert changes.
- Before each code commit run `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e`, each as its own command. Run `just prose-fmt` after doc changes.
- A failure in a spec or test this work does not touch is reported in the pull request with its output, not fixed here.
- Use the `write-package-docs` skill for every touched package, in the same commit as the change.

## Binding Decisions

### Which Values Are Empty

- A record needs an index exactly as today: a scope component record with `amount_usd`, dated from the report's analysis start through today. Older records and records without `amount_usd` never make anything empty.
- An uncovered month is a calendar month that holds at least one record that needs an index while the index has no value for that month. A month without such a record is never uncovered, so every report that succeeds today returns the same values.
- Uncovered months are decided from the whole scope before contributor filters. Excluding contributors never changes which values are null.
- A value that reads an uncovered month is null. A value that reads none is computed as today, and zero still means zero activity.

### Dataset Contract

- `amount_usd` becomes nullable on `HouseholdFlowMetricValue` and `HouseholdFlowBarGroupTotal`: null when the value reads a month without a CPI index, never null in a nominal dataset. Nothing else in the schema changes; the five flow operations keep their 409 response for the kept refusals.
- An empty period is a visible bucket that contains an uncovered month. Its `stacks` is `[]` and each entry of `bar_group_totals` keeps its bar group with a null `amount_usd`.
- A year bucket with any uncovered month is empty as a whole, even when most of its months have an index; a partial-year sum is never returned.
- A trend point is null when it reads an uncovered month: a rolling average when any of its three preceding buckets, visible or in the lookback, contains one; a range-to-date rolling sum from the first empty visible period through the last period. A trend point can therefore be null on a period with bars, and present on an empty period.
- Top-line values read months whatever the grain: the current-month total is null when the current month is uncovered, the 3-month average when any of its three months is, and each comparison side when its own month is. `change_percent` is null when either side is null, as it is for a zero baseline.
- Every `unconverted_count` is computed as today.
- Contributors are ranked by adjusted activity over the visible periods that are not empty. A record in an empty period adds nothing to its contributor's rank, and a contributor with activity only in empty periods stays in the ranked universe with zero magnitude, as an unconverted-only contributor does today. `Other` and filter stability follow the same ranks.
- The `inflation` disclosure keeps its seven fields. Its description states that the index has a value from `first` through 6 months after `last`, and that a null amount means the value reads a month outside that range.
- A result outside `DECIMAL(18,8)` still fails the report.

### Browser

- An empty period draws no bars, and a null trend point draws no point: the trend line breaks there and is not bridged across the gap.
- A null amount on a top-line card or in the chart's hover totals shows the existing `Unavailable` text; a null `change_percent` shows it as today. A period with neither bars nor a trend point needs no hover summary.
- The caption becomes `<base_period> dollars · CPI-U <area_label> · CPI <first> through <last>`, built only from the dataset's disclosure, on the chart and the top-line cards.
- The chart deck's failed-request handling is generic and stays as it is: a failed switch returns to the last successful configuration with the alert and Retry. It still serves the kept refusals when the index changes behind an open page, and ordinary failures. No frontend failure path is removed; only the doc text that names activity refusals goes.

### Compatibility

- `docs/compatibility.md` lets REST, CLI, and MCP change between `main` versions. Stored accounting data and its meaning are untouched; reports stay derived at read time.
- The generated Go and TypeScript types of the two amount fields change to optional values, so existing tests and mappers that read them get mechanical edits.

## Success Criteria

- [ ] An adjusted report whose scope has activity before `first`, more than 6 months after `last`, or both, returns 200 on all five flow endpoints, with null values exactly where the binding decisions say and every other value equal to what a report without that activity returns.
- [ ] The five kept refusals answer as before, in the same order.
- [ ] `docs/household-flow-reporting.md`, `docs/inflation-semantics.md`, `docs/webui-design.md`, `api/openapi.yaml`, `PROJECT_STATE.md`, and the package docs of every touched package no longer promise the two removed refusals and state the new rule once, in the owning doc.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [ ] The pull request is open and ready for review with the demo evidence of Task 3, and its description states: the intent; that the five kept refusals are kept on purpose; that a year bucket with any uncovered month is empty as a whole; that a rolling trend goes empty where it reads an uncovered month, including a rolling sum from the first empty period onward; the validation run; and `UI impact: yes`.
- [ ] Record the pull request on mina#hpbw and leave it open; whoever started the implementer closes it after the pull request merges.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Adjusted reports return null values instead of the two refusals

Backend, contract, generated surfaces, and the browser's handling of the nullable fields land together, because the regenerated TypeScript types do not compile against the current chart code.

- Current code: `resolveInflation` in `internal/services/dataaggregates/household_flow.go` installs `InflationQuery.CheckActivity`; `adjustComponents` in `internal/store/data_aggregates.go` calls it, then forms adjusted components in which a record without an index already gets a `NULL` amount that every later query coalesces to zero. The work is to drop the check and carry "reads an uncovered month" through ranks, stacks, totals, both trends, and the top-line summary.
- `CheckActivity` and `ActivityMonths` are removed with the check; no replacement callback from the repository into the service is added. Refusals 1–4 stay in the service before the repository runs.
- The top-line summary works on months and the chart on the report's grain; a year-grain report must not null a covered month's top-line value because its year bucket is empty.
- Regenerate with `just openapi` and `just frontend-openapi`; `HouseholdFlowInflationAdjustment`, `InflationIndexReadiness`, `HouseholdFlowInflationDisclosure`, `HouseholdFlowComparison.change_percent`, and the two amount fields carry the new wording.
- Browser: `frontend/src/features/entity-overviews/entity-overview-page.tsx` maps null amounts as the Browser decisions say and must not coerce null to a number. The caption does not change in this task.
- Tests: `TestCPIAdjustedReportRefusalsInOrder` in `internal/apptest/runtime/inflation_report_test.go` is the only test that asserts the removed refusals (activity before `first`, activity after the carry, both on the household report, and a record given a USD value before `first`). Keep its scenario and its kept-refusal assertions, and replace those four with dataset assertions; its name no longer fits. Add what is missing to show, through REST: an empty visible month with its neighbours valued, a null rolling-average point and a rolling sum that is null from the first empty period on, the null top-line values, an empty year bucket that is only partly uncovered next to a valued year, ranking that ignores an empty period, and that excluding contributors leaves the same values null. Other tests change only for the optional amount type. No frontend e2e asserts the removed refusals.
- Docs in this commit: `docs/household-flow-reporting.md` (the Inflation Adjustment section owns the rule; the refusal list drops items 5 and 6; "neither adjusted nor checked", the readiness sentence, and the zero-baseline sentence follow), `docs/inflation-semantics.md` where it points at refusals, `docs/webui-design.md` (the Real dollars bullets: empty periods and `Unavailable` replace the refused-switch narrative for activity; the generic failed-request behavior stays described once), `PROJECT_STATE.md` ("ordered refusals when the index cannot cover the report's activity"), and `PACKAGE.md` of `internal/services/dataaggregates`, `internal/store`, and `frontend/src/features/entity-overviews`.

- [ ] The first three success criteria hold.
- [ ] `git grep -n -i "refus"` over `docs/` (outside `docs/plans/`), `api/`, `PROJECT_STATE.md`, and package docs finds no promise of the two removed refusals.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(inflation): render adjusted reports where CPI is missing`.

### Task 2: The caption states the index's coverage

Change the caption on the chart and the top-line cards to `<base_period> dollars · CPI-U <area_label> · CPI <first> through <last>`.

- `docs/webui-design.md` defines the caption and changes with it; `PROJECT_STATE.md` already says the caption carries coverage.
- `frontend/tests/e2e/overview-page.spec.ts` asserts the old string and is updated to the new one; no test is added.

- [ ] On the demo backend the caption reads `2026-04 dollars · CPI-U U.S. city average · CPI 2025-05 through 2026-04` on Overview, a Category page, and a Tag page.
- [ ] `just pre-commit`, `just test`, and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(webui): state CPI coverage in the real-dollar caption`.

### Task 3: Demo evidence and the pull request

Evidence comes from demo data plus two transactions, on the throwaway server `just ui-evidence` starts (port 18083, no login). No index is edited and nothing is faked.

- State of that server: the demo is anchored at 2026-05-31, so its national index covers 2025-05 through 2026-04 and carries through 2026-10, while the server's clock is the real date. A month from 2026-11 on is past the carry, and a month before 2025-05 is before coverage.
- Through `./bin/mina client --server http://127.0.0.1:18083`, create one expense dated 2025-03-15 in `Food:Groceries` and one expense dated today in any other demo category. Both scenarios the removed refusals covered are then present.
- Household report, Real, month grain, rolling average, over the widest window the range slider then allows (2025-03 through the current month): 2025-03 and the current month are empty, the trend has no point for 2025-04 through 2025-06, the current-month total is unavailable, and every other period renders.
- `Food:Groceries` report, Real, year grain, 3 periods, rolling sum: 2025 is empty although the index covers May through December, 2026 has its bars, and the trend has a point for 2024 only.
- CLI evidence: the output of the generated `overview flow` and `categories overview` client commands for those two reports with `inflation_adjustment=cpi`, showing the `inflation` disclosure, the null amounts with empty `stacks`, and valued neighbours; the output may be trimmed to those parts.
- Browser evidence at 1440x900: Overview in Real with that month window, and the `Food:Groceries` page in Real at year grain, attached with `gh pr edit --attach '<file>#<one-line scenario>'`.
- Pull request text, comments, and screenshots are public: no local paths, hostnames, private names, or real financial data.

- [ ] The pull request is pushed and open, ready for review, with the description, CLI output, and both screenshots the success criteria name.
- [ ] The pull request is recorded on mina#hpbw.
