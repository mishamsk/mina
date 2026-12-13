# Plan: Flow reports never fail because of CPI mina#hpbw

## Goal

A flow report request never fails because of CPI. Whatever the state of the index — no area chosen, nothing loaded, a base month without a CPI value, or months the index does not reach — a CPI-adjusted report answers 200, and every amount that covers a month without a CPI value is null. REST, CLI, and MCP behave the same whether or not CPI is set up; errors about the index belong only to the direct index operations. This revises pull request 36 on branch `hpbw-cpi-no-refusal`, on top of the implemented [first plan](completed/2026-12-12-cpi-no-refusal.md).

- Three request errors become a 200 with null amounts: Real with no CPI area chosen (409 today), Real with an area chosen but nothing loaded (409 today), and Real with a base month that has no CPI value (400 today). The base month is the month whose prices the Real amounts are expressed in.
- A month without CPI blanks every amount that covers it, whether or not the month holds transactions, so the disclosure's `first` and `last` alone tell which months are blank.
- The docs, the OpenAPI contract, the tests, the demo evidence, and the pull request description state the new rule.

## Constraints

### Relation to the First Plan

- The first plan is implemented and immutable. This plan changes only what this section lists; every other decision of the first plan stands.
- Replaced in its Scope: "Only the two activity refusals go" and the list of five kept refusals (two remain, named below); "The only schema change is that two existing amount fields become nullable" (the disclosure fields also become nullable and the 409 response goes).
- Replaced in its Binding Decisions: all of "Which Values Are Empty" (by "Which Amounts Are Null" below); in "Dataset Contract", the clause that the five flow operations keep their 409 response and the bullet on the `inflation` disclosure; in "Browser", the caption bullet and the statement that failed-request handling still serves kept refusals.
- Reworded everywhere it appears: an "uncovered month" was a month holding activity without an index; it is now any month without a CPI value.
- Kept from its Binding Decisions: the shape of an empty period, a year bucket being empty as a whole, the two trend rules, top-line values reading their own months, `change_percent`, unconverted counts, ranking over the periods that are not empty, the overflow rule, `Unavailable` rendering, the unbridged trend line, and Compatibility.

### Scope

- Two request errors remain for the inflation parameters, with today's status and message: a base month that is not a `YYYY-MM` month (400), and a base month sent without `inflation_adjustment=cpi` (400). They are mistakes in the request text itself and answer the same with or without CPI. Every other request validation is untouched.
- Not changed: the index rules (6-month interpolation and carry-forward, latest unbroken run, `first`, `last`, readiness, `inflationIndexCTE`), the index read endpoint and its errors, the area catalog, the loader, the BLS provider, the demo seed, and `just ui-evidence`.
- Nominal reports do not change: a nominal dataset never carries a null amount or an `inflation` object, and its bytes are the same as before.
- No migration, no persisted-state change, no new endpoint, parameter, or dataset field. The schema changes are: existing disclosure fields become nullable, and the 409 response leaves the five flow operations.
- No new browser element. The Nominal/Real toggle's enabling rule and its hints stay exactly as they are; hiding the toggle when CPI is not set up is separate backlog work.
- Protected docs are edited for this purpose only: `docs/household-flow-reporting.md`, `docs/inflation-semantics.md`, and `docs/webui-design.md`. `VISION.md`, `SCOPE.md`, `docs/architecture.md`, `docs/frontend-architecture.md`, `docs/compatibility.md`, and completed plans are not changed.

### Standing Rules

- Every commit is signed through a normal `git commit`; never bypass signing or hooks.
- Never push to `main`; push only this task branch. Never touch a deployed Mina instance.
- Follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md`, and `docs/FRONTEND-TESTING.md`: app-tests through the in-process REST client, no unit tests, no SQL in tests.
- No test fakes a failure: every index state comes from the household config section and a real load through the existing fake BLS, as the current tests already do. No test or harness reaches BLS.
- No new frontend e2e test. The existing specs must pass unchanged.
- Before the code commit run `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e`, each as its own command. Run `just prose-fmt` after doc changes.
- A failure in a spec or test this work does not touch is reported in the pull request with its output, not fixed here.
- Use the `write-package-docs` skill for every touched package, in the same commit as the change.

## Binding Decisions

### Which Amounts Are Null

- A month has CPI when the dense index has a value for it: `first` through 6 months after `last`, whether published, interpolated, or carried. With no area chosen or nothing loaded, no month has CPI.
- The base month is looked up in the same index, the same way. A base month in the carried months is therefore valued like any other month, with `last`'s value. When the base month has no CPI, no amount can be expressed in its prices and every month counts as without CPI.
- Whether an amount is null depends only on the months it covers. It never depends on whether those months hold transactions, on which records have a USD value, or on contributor filters. Months count from the report's analysis start through the current month; later months are never read.
- An amount that covers a month without CPI is null:
  - a month bucket for its month, and a year bucket for any of its months through the current month; the bucket is an empty period, with `stacks` `[]` and a null amount on every bar-group total;
  - a rolling average when any of its three preceding buckets, visible or in the lookback, is empty;
  - a rolling sum from the first empty visible period through the last period;
  - the current-month total, the 3-month average, and each comparison side, each by its own months whatever the grain.
- An amount that covers only months with CPI is computed as today, and zero means a covered period with no activity.
- Consequences, each of which must hold:
  - with no area chosen, nothing loaded, or a base month without CPI, every amount in the report is null;
  - on a stale index the current month is empty before its first transaction, and so is every top-line value that reads it;
  - a year bucket is empty when any of its months through the current month lacks CPI, so an index shorter than a calendar year leaves every year bucket empty;
  - a year-grain rolling average is null wherever its three-year lookback reaches before `first`.
- Every `unconverted_count` is computed as today, and the breakdown still lists the scope's contributors. Ranking is unchanged from the first plan; when every visible period is empty all magnitudes are zero and the order is the existing tie-break.
- The all-null report comes out of the same adjusted query as any other adjusted report. There is no separate path that builds a null report by hand, and the service makes no readiness or coverage check on the report path.
- A null amount never fails the report: the branch's rule that an empty period's records are left out before a sum is cast stays.

### Dataset Contract

- `configuration.inflation_adjustment` echoes `cpi`. `configuration.inflation_base_period` is the requested month when the request names one, otherwise the index's `last`, otherwise null.
- The `inflation` object is present on every adjusted dataset and absent on nominal ones. It keeps its seven fields, which become nullable:
  - `source`, `area`, and `area_label` are null when no area is chosen;
  - `first`, `last`, and `retrieved_at` are null when nothing is loaded for the chosen area;
  - `base_period` equals `configuration.inflation_base_period`.
- The disclosure's description states the one rule: the index has a value from `first` through 6 months after `last`, and an amount that covers a month outside that range, or any amount when the base month is outside it, is null.
- The five flow operations lose their 409 response; nothing can return it. `inflation_adjustment` no longer mentions 409, and `inflation_base_period` reads: defaults to the index's `last`; any `YYYY-MM` month is accepted, and a base month without a CPI value makes every amount null.
- `amount_usd` on `HouseholdFlowMetricValue` and `HouseholdFlowBarGroupTotal` stays nullable; its description changes from "activity without a CPI index" to "a month without a CPI value". `InflationIndexReadiness` no longer says which states "support adjusted reports".

### Browser

- The caption stays the one existing element on the chart and the top-line cards, built only from the dataset's disclosure:
  - index loaded: `<base_period> dollars · CPI-U <area_label> · CPI <first> through <last>`, as today;
  - area chosen, nothing loaded: `Real dollars · CPI-U <area_label> · CPI index not loaded`;
  - no area chosen: `Real dollars · no CPI geography chosen`.
- A Real report can be on screen when the index changes behind it. Its next refetch then succeeds and shows the caption above, no bars, no trend line, and `Unavailable` on every card, all with existing rendering. No alert, hint, or other element is added, and the toggle does not change state.
- The chart deck's failed-request handling is generic and stays as it is for ordinary failures. No CPI state reaches it any more.

## Success Criteria

- [ ] On all five flow endpoints a CPI-adjusted request answers 200 with no area chosen, with an area chosen and nothing loaded, and with a base month without a CPI value, with the echo, disclosure, and null amounts the binding decisions state.
- [ ] A month without CPI and without transactions is an empty period, and each consequence listed under "Which Amounts Are Null" holds.
- [ ] The two kept request errors answer as before, also when no area is chosen. A nominal request answers the same bytes in every index state.
- [ ] `docs/household-flow-reporting.md`, `docs/inflation-semantics.md`, `docs/webui-design.md`, `api/openapi.yaml`, `PROJECT_STATE.md`, and the package docs of every touched package state the new rule once, in the owning doc, and promise no CPI error on a report request.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [ ] Pull request 36 is pushed with the rewritten description and the evidence of Task 2, and the earlier screenshots are no longer referenced.
- [ ] mina#hpbw already records the pull request; leave it open. Whoever started the implementer closes it after the pull request merges.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Adjusted reports answer in every index state

Backend, contract, generated surfaces, browser caption, tests, and docs land together, because the regenerated TypeScript types of the disclosure do not compile against the current caption code.

- Current code: `resolveInflation` in `internal/services/dataaggregates/household_flow.go` returns the two 409s and the base-month 400, and `InflationDisclosure` has no optional field. `adjustComponents` in `internal/store/data_aggregates.go` cross-joins the base month's index value, so a base month without one yields no component rows at all, and marks a record `uncovered` and its bucket `empty_period` only where a record that needs an index lacks one. The summary, ranks, totals, stacks, and trends read those two per-record flags.
- The work: coverage becomes a property of months instead of records. The set of months without CPI, from the analysis start through the current month, drives the summary by month and everything else by chart bucket; a base month without a value puts every month in that set.
- `needs_index` no longer decides what is null. A record dated before the analysis start is read by no amount, so nothing about "older records stay nominal" is observable; drop the wording where it is no longer true.
- Regenerate with `just openapi` and `just frontend-openapi`.
- Browser: `inflationCaption` in `frontend/src/features/entity-overviews/entity-overview-page.tsx` takes the nullable fields and returns the three captions; `flow-report-refetch.ts` already compares disclosure fields one by one. Nothing else in the browser changes.
- Tests, all in `internal/apptest/runtime/inflation_report_test.go` unless noted:
  - `TestCPIAdjustedReportPrerequisitesAndPartialCoverage` is the only test that asserts the three removed errors. Keep its scenario and its 400 assertions for the two kept errors. Replace the two 409s and the two base-month 400s with dataset assertions: no area and nothing loaded each return the echo and disclosure above with every amount null and unconverted counts intact; an explicit base month is echoed in both states; base `2025-11` (before `first`) returns every amount null with `first` and `last` disclosed; base `2026-06` (carried) returns the same amounts as the default base. Its name no longer fits.
  - Values in that test that change: the `2026-02` rolling average is null, because it reads November 2025; the unconverted-only November baseline has a null amount and still counts one unconverted record; add that the `Refusal:Covered` report's current month is an empty period and its current-month total null although the month holds no transaction of that category.
  - `TestCPIGapsAcrossScopesAndGrains`: the `2025-05` inflow and outflow totals are null where they are asserted as `0.00000000`, which is the month without CPI and without transactions; the `2024` rolling sum is null.
  - `TestCPIUncoveredComparisonMonth`: the August current-month total is null.
  - `requireDisclosure` and the other readers of disclosure fields get the mechanical edits for optional values, including `demo_inflation_test.go`.
  - `TestCPIRollingSumKeepsValueWhenOnlyTheLookbackIsUncovered` and every other test must pass unchanged. No launched-process test and no frontend e2e spec asserts the removed errors, and both real-dollar specs in `frontend/tests/e2e/overview-page.spec.ts` stay as they are.
- Docs in this commit:
  - `docs/household-flow-reporting.md`, Inflation Adjustment: the base month "must lie inside `first`..`last`" goes; the disclosure bullet names the nullable fields; the bullets on records that need an index and on uncovered months are replaced by the month rule; the refusal list shrinks to the two request mistakes and says a report request never fails because of CPI; "A stale index still serves adjusted reports" gains that the current month is then empty.
  - `docs/inflation-semantics.md`: for `{}`, "an adjusted request is refused" becomes that an adjusted report has no amounts; the pointer to flow reporting no longer says "request prerequisites".
  - `docs/webui-design.md`, Real dollars: add the two captions for a disclosure without coverage or without an area, and that such a report shows no bars and `Unavailable` on every card. "Nominal is always available, so an adjusted report can always return" is the remainder of the refused-switch narrative and shortens to "Nominal is always available". The toggle rule and the generic failed-request bullet stay.
  - `api/openapi.yaml`: as the Dataset Contract states, plus `HouseholdFlowConfiguration.inflation_base_period`.
  - `PROJECT_STATE.md`: "null amounts where activity lacks CPI coverage" becomes null amounts for every month without a CPI value, and that report requests never fail because of CPI.
  - `PACKAGE.md` of `internal/services/dataaggregates` ("validates the index and base month before the repository runs", "inflation refusal rules"), `internal/store` (the adjusted-components bullet), `frontend/src/features/entity-overviews` (captions), and any other touched package.

- [ ] The first four success criteria hold.
- [ ] `git grep -n -i -e "refus" -e "409"` over `docs/` (outside `docs/plans/`), `PROJECT_STATE.md`, package docs, and the flow operations and inflation schemas of `api/openapi.yaml` finds no CPI error on a report request other than the two kept ones.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(inflation): never fail a flow report because of CPI`.

### Task 2: Demo evidence and the pull request

Evidence comes from demo data plus transactions created through the CLI, on the throwaway server `just ui-evidence` starts (port 18083, no login). No index is edited and nothing is faked. The dates below assume the capture happens in December 2026; in a later month keep the same shape and shift the two months after the carried range.

- State of that server: the demo is anchored at 2026-05-31 while the server's clock is the real date. Its national index is published for 2025-05 through 2026-04 and carried through 2026-10, so months before 2025-05 and from 2026-11 on have no CPI. Demo transactions cover 2025-12 through 2026-05, all inside the index, which is why demo data alone shows nothing.
- Through `./bin/mina client --server http://127.0.0.1:18083`, create one income and one expense in each of six months, each on the scale of a demo month's income and spending so the bars are plainly visible: 2025-03 and 2025-04 (no CPI), 2025-05 (first covered month), 2026-10 (last carried month), 2026-11 and the current month, dated no later than today (no CPI).
- Screenshots at 1440x900, Overview, each pair showing the same window in Nominal and in Real:
  - month grain, 2025-03 through 2026-12, rolling average. Real: 2025-03, 2025-04, 2026-11, and 2026-12 are blank although Nominal shows income and spending there; 2025-05 and 2026-10 next to them have bars; the trend line runs only from 2025-08 through 2026-11; all four top-line cards read `Unavailable`.
  - month grain, 2025-05 through 2026-12, rolling sum. Real: the line runs through 2026-10 and stops, while Nominal's continues to the last month.
  - year grain, 3 periods. Real: 2024, 2025, and 2026 are all blank and there is no trend line, because 2025 lacks January through April and 2026 lacks November and December; Nominal shows 2025 and 2026.
- Two more Real screenshots for the changed caption, taken on the Real report already on screen without reloading the page, each after a control change refetches it: first with the section replaced by another catalog area, for which nothing is loaded (`Real dollars · CPI-U <area label> · CPI index not loaded`), then with the section replaced by `{}` (`Real dollars · no CPI geography chosen`). Take these last, since they change the server's index.
- CLI evidence, trimmed to the parts named, from the generated `overview flow` command with `inflation_adjustment=cpi`:
  - the first month window: the `inflation` disclosure, the empty 2025-04 period next to the valued 2025-05 period, and the null top-line amounts;
  - year grain: three periods with null totals and null trend;
  - a base month without CPI, `inflation_base_period=2024-06`: status 200, the echoed base month, `first` and `last`, and null amounts;
  - with the section `{}`: status 200, the disclosure with its null fields, a null `inflation_base_period`, and null amounts; then the same request without `inflation_adjustment`, valued as before;
  - the two kept request errors, one line each.
- Rewrite the pull request description with `--body-file`, in plain words, so that it references only the new evidence:
  - what a user gets: with CPI not set up, or with a base month that has no CPI value, a Real report returns and every amount is blank; inside a report, every amount that covers a month without CPI is blank, with or without transactions;
  - what follows from that rule: the whole report is blank without an index; on a stale index the current month and the cards that read it are blank; a year with any month without CPI is blank as a whole; a rolling sum is blank from the first such month on, and a rolling average wherever its three preceding periods include one;
  - the two request errors that remain, with the reason in one sentence: they are mistakes in the request text and answer the same with or without CPI;
  - that the demo index never covers a whole calendar year, so the year screenshot is blank throughout, and which app test shows a covered year valued next to an empty one;
  - that hiding the Nominal/Real buttons when CPI is not set up is separate work;
  - `UI impact: yes`, the validation run, and the evidence.
- Retitle the pull request `fix(inflation): never fail a flow report because of CPI`.
- Pull request text, comments, and screenshots are public: no local paths, hostnames, private names, or real financial data.

- [ ] The branch is pushed and pull request 36 carries the new title, the rewritten description, the eight screenshots, and the CLI output.
- [ ] The description references none of the earlier screenshots.
