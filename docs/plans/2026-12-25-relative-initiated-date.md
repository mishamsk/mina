# Plan: A relative date on `initiated` uses the server's calendar (mina#sz1q)

## Goal

A filter such as `initiated<=+0d` means "dated up to today" on the calendar the rest of Mina uses. Today the filter language turns a relative offset on `initiated` into the UTC date of the resolved instant, while reports, the recurring catch-up, credit limits and the rows the Category and Tag overviews return use the server's local date. On a clock behind UTC that filter therefore includes tomorrow's date from the evening on.

M13 part 4 (mina#c57y) sets that filter on Mina's default Category and Tag pages and starts after this merges.

## Constraints

- Owner decision r:bb4z.r1 (1.1); do not reopen it: relative initiated dates use the calendar of the machine Mina runs on, in every filter, saved ones included.
- Start on a branch from origin/main. First confirm these shapes; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `resolveTransactionFilter` in `internal/services/transactions/filter.go` passes `s.clock.Now().UTC()` to the parser, and the exported `ParseFilter` passes `now.UTC()`.
  - `parseFilterCivilDate` in `filter_parser.go` takes a relative offset's resolved instant and returns `values.CivilDateFromTime(instant.UTC())`. `parseFilterInstant` serves `pending` and `posted`.
  - `values.LocalCivilDateFromTime` reads the calendar date in its argument's own location. `internal/services/dataaggregates/household_flow.go` and the recurring catch-up call it on the service clock.
  - `internal/services/pages/widgets.go` checks saved filters through `ParseFilter`.
- Only one thing changes: which calendar a relative offset compared with `initiated` is counted on. These stay as they are.
  - A literal civil date on `initiated`.
  - An RFC3339 timestamp on `initiated`: the civil date of that instant in UTC.
  - `pending` and `posted`: every bound resolves to the instant it resolves to on main, a relative one included, with a bare civil date at midnight UTC.
  - Months and years normalize as documented.
- Match the target: local, household scale, one process. No setting for the zone: the server's clock is the household's. A server left on UTC keeps UTC dates.
- No users until the pages roadmap ends. Add no compatibility code and no test for the old reading.
- Files this PR changes:
  - `internal/services/transactions/{filter.go,filter_parser.go}`.
  - `internal/apptest/runtime/transaction_filter_dsl_test.go`: the relative-time test named under [Task 1](#task-1-the-one-step).
  - `docs/transaction-filter-dsl.md`, Reference zone: the sentence on relative offsets and the sentence on `initiated`.
  - `internal/services/transactions/PACKAGE.md`, only if a sentence becomes false.
- The meaning of a relative offset on `initiated` changes. Request and response shapes, files under `api/`, generated clients and the frontend do not: the frontend passes relative values through unresolved.
- Tests follow `docs/TESTING.md` and `docs/BACKEND-TESTING.md`: Go app tests for the contract, nothing for injected or unrealistic failures.
- Size is about 40 lines added or rewritten. If the work heads past about 90, stop and tell the PR owner.

## Rules this PR lands

- The parser receives the service clock's instant with its location. Neither entry point converts it to UTC first: `resolveTransactionFilter` calls `ParseFilter` with `s.clock.Now()`.
- The one helper that applies a relative offset takes its base instant from its caller.
- Compared with `initiated`, a relative offset is counted from that instant in the clock's location, and the result's civil date there is what is compared, through `values.LocalCivilDateFromTime`: the calendar reports and recurring use. So `-1mo` at 22:00 on 31 March is a month before 31 March, whatever UTC's date is then.
- Compared with `pending` or `posted`, a relative offset is counted from the same instant converted to UTC before the offset is applied, as on main, so no timestamp bound moves. Converting after would move month and year offsets.
- `d` counts calendar days, as `w` already does. In UTC that is the same instant as 24 hours each, so nothing moves for `pending` and `posted`; on the server's calendar it keeps `-1d` on yesterday across a clock change. Seconds, minutes and hours stay elapsed time.
- The Reference zone of `docs/transaction-filter-dsl.md` says, in its own two bullets: relative offsets use the transactions service clock; on `initiated` the offset is applied in the server clock's location and the resulting civil date there is compared; on `pending` and `posted` it is applied in UTC and instants are compared; days and weeks are calendar units, and seconds, minutes and hours elapsed ones. `initiated` still compares literal civil dates directly and takes the UTC civil date of an RFC3339 timestamp, bare civil dates on `pending` and `posted` still mean midnight UTC, and RFC3339 timestamps still need an explicit zone.
- `ParseFilter` and the service's own resolution follow one path, so a saved page filter and a typed one agree.

## Success Criteria

- [ ] With the clock at 21:00 on 14 August in a zone five hours behind UTC, and transactions dated 13, 14 and 15 August: `initiated<=+0d` returns those of the 14th and 13th, and `initiated>=+0d` those of the 15th and 14th.
- [ ] Every existing case of `TestTransactionFilterDSLRelativeTimeBoundary`, `TestTransactionFilterDSLCalendarRolloverBoundary` and `TestTransactionFilterDSLCivilTimestampBoundary` passes on its existing clock; the case whose name says "UTC civil date" for a relative `initiated` offset is renamed for the rule it now proves.
- [ ] `docs/transaction-filter-dsl.md` states the rule in its Reference zone, and the `ParseFilter` comment no longer says relative offsets resolve in UTC.
- [ ] These pass, each recipe run as its own command: `just prose-fmt`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
- [ ] One ready pull request, never a draft, titled `fix(transactions): resolve relative initiated dates on the server's calendar`.
  - It states the intent, the validation run and the reach: a relative `initiated` cutoff can change in every filter, saved ones included, wherever the server's calendar and UTC's differ. `+0d` can move by a day; month and year offsets can move farther, because calendar normalization starts from another date.
  - It states `UI impact: no — no screen changes; a filter with a relative initiated date can list a different day's transactions`.
- [ ] Return the pull request URL to the PR owner as soon as it is open; the PR owner records it on mina#sz1q. Do not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths and repoint the links to it in the plans still under `docs/plans/`.

## Tasks

### Task 1: The one step

Land the [rules](#rules-this-pr-lands) in `filter.go` and `filter_parser.go`, and update the `ParseFilter` comment and the Reference zone of `docs/transaction-filter-dsl.md`.

Keep the existing relative-time cases on their existing clock, noon UTC, where the two calendars agree. Add one subcase to `TestTransactionFilterDSLRelativeTimeBoundary` with its own client under `apptest.WithClock(apptest.NewFakeClock(now))`, where `now` is `time.Date(2026, 8, 14, 21, 0, 0, 0, time.FixedZone("server", -5*60*60))`: the fake clock keeps the location, and `apptest.Timestamp` would convert it to UTC. `internal/apptest/runtime/account_test.go` builds a clock this way already.

- [ ] Tests added or rewritten here stay near 20 lines.
- [ ] `just prose-fmt`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(transactions): resolve relative initiated dates on the server's calendar`.

### Task 2: Open the pull request

- [ ] Open the pull request described under [Success Criteria](#success-criteria) and return its URL to the PR owner.
