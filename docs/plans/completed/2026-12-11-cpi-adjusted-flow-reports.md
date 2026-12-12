# Plan: CPI-adjusted flow reports

## Goal

A household chooses a U.S. CPI area, Mina loads that index from BLS into the accounting database, and every flow report (Household, Category, Tag) can be read in constant dollars of a stated base month through REST, CLI, and MCP. The pull request is `feat(inflation): CPI-adjusted flow reports`.

- Household config section `inflation-index`, a built-in area catalog, and stored CPI observations.
- Background operation `inflation-index-loading` with a BLS provider, host configuration, and its typed Status module.
- Two read endpoints: the area catalog and the index with readiness, coverage, and the dense monthly series.
- `inflation_adjustment` and `inflation_base_period` on all five flow endpoints, with disclosure and refusals.
- Demo data with a chosen area and observations, so adjusted reports work offline.
- `docs/inflation-semantics.md`, `docs/household-flow-reporting.md`, `PROJECT_STATE.md`, and package docs for every touched package.

## Delivery Split

- Two pull requests: (1) this one, `feat(inflation): CPI-adjusted flow reports`; (2) `feat(webui): real-dollar toggle on flow reports`, stacked on it and planned separately.
- This pull request merges what was first outlined as "load CPI" and "adjusted reports".
- Reason: a load-only pull request shows that rows arrive, but nothing reads the coverage rules, the observation table, or the section shape for their purpose, and the migration and the section name and value shape are permanent once merged.
- Merged, the work is verified once where it does something (choose an area, load, read a report in real dollars), and the dense-index SQL is written once against both its consumers.
- Cost accepted: one larger full-scrutiny review, mitigated by ordered commits with loading before reports. The boundary after Task 3 is the split point if the PR owner decides the review is too large.

## Constraints

### Scope

- The area is chosen only by replacing the `inflation-index` section through the existing household-config operations from CLI or MCP. No feature-owned write operation.
- No Settings Household area, no Inflation card, no browser toggle, no command-palette action, and no `docs/webui-design.md` change in this pull request.
- The only frontend application change is the typed Status module the new operation id forces, plus whatever the regenerated API types force. Test and evidence harness environment changes are allowed.
- Left out: category-specific CPI, non-U.S. indexes, census divisions and size classes, splicing or mixing series, using isolated older runs, manual observation entry, other indexes, and adjusted values outside flow reports.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md`, and `docs/settings-architecture.md` are protected. If the work seems to need a change there, stop and report it to the PR owner as an open question.

### Standing Rules

- Every commit is signed through a normal `git commit`; never bypass signing or hooks.
- Never push to `main`; push only this task branch.
- Never touch a deployed Mina instance.
- Migrations follow `docs/compatibility.md`: one new migration `00021`, no edit to an earlier one. Once merged, the table, the section name, and the section value shape are permanent.
- Tests use recorded or test-owned BLS responses only. No test, harness, or CI job reaches BLS; live BLS is for the demo evidence.
- Follow `docs/TESTING.md` and `docs/BACKEND-TESTING.md`: app-tests through REST, no unit tests, no SQL in tests.
- Before each code commit run `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e`. A docs-only commit runs none of them.
- Regenerate with `just openapi`, `just frontend-openapi`, and `just accounting-schema` when their sources change; run `just prose-fmt` after doc changes.

## Binding Decisions

### Source and Catalog

- Source: BLS CPI-U, all items, not seasonally adjusted, from the BLS Public Data API. Its section identifier is `bls-cpi-u`.
- The catalog is code, not data: each entry has the BLS area code, a label, and a kind (`national`, `region`, `metro`), listed nation first, then regions, then metro areas. Entries are never removed.
- Entries: `0000` U.S. city average; regions `0100` Northeast, `0200` Midwest, `0300` South, `0400` West; metro areas `S11A` Boston, `S12A` New York, `S12B` Philadelphia, `S23A` Chicago, `S23B` Detroit, `S24A` Minneapolis, `S24B` St. Louis, `S35A` Washington, `S35B` Miami, `S35C` Atlanta, `S35D` Tampa, `S35E` Baltimore, `S37A` Dallas, `S37B` Houston, `S48A` Phoenix, `S48B` Denver, `S49A` Los Angeles, `S49B` San Francisco, `S49C` Riverside, `S49D` Seattle, `S49E` San Diego, `S49F` Urban Hawaii, `S49G` Urban Alaska.
- Confirm every code and label against BLS before merge; report a mismatch to the PR owner instead of dropping an entry.
- The series id is `CUUR` + area code + `SA0`, for example `CUURS49BSA0`.
- The choice is explicit. Mina never derives it from an address and never substitutes another area's data. Coverage is read from stored observations, never from the catalog.

### Section Contract

- Name `inflation-index`. The value is exactly `{}` or exactly `{"source": "bls-cpi-u", "area": "<catalog code>"}`.
- One field without the other, any other field, an unknown source, or an area outside the catalog is rejected.
- Default `{}`: no index chosen. Reports stay nominal and an adjusted request is refused.
- No "automatic" or "national by default" value. A later source adds a `source` value and never changes what a stored value means.
- The validator needs only the catalog. A replacement validates and commits; it never loads.
- The typed value schema is published in OpenAPI next to the endpoints that consume it.

### Observations

- Table `inflation_index_observation`: `source`, `series` (the provider's series id), `month` (first day of the month), `index_value DECIMAL(18,8)`, `loaded_at`. Primary key `(source, series, month)`.
- Only published observations are stored: no interpolated rows, no adjusted amounts, no rewrite of ledger values, no dense cache.
- Changing the area keeps the old area's rows. Reads use only the chosen series.
- One write boundary, owned by the inflation service: a batch for one series is validated (positive values, first-of-month dates, no repeated month, series and window equal to what was requested) and upserted in one transaction. A republished value replaces the stored one. Rows are never deleted.
- Full database validation reports stored observations that break those row invariants.

### Loading

- Background operation `inflation-index-loading`, with status, start, and run endpoints like every other operation.
- Each run reads the section once. With no choice the run succeeds without touching the network.
- Window: whole calendar years from the earlier of (year of the earliest active accounting date − 1) and (current year − 9), floored at the source's first published year (1913 for `bls-cpi-u`), through the current year: first year = max(1913, min(earliest accounting year − 1, current year − 9)). The floor belongs to the source, not the area; there is no per-run request cap.
- Every run requests the whole window again, split to the provider's years-per-request limit, and commits all of it in one batch or nothing. A failed run leaves stored data untouched.
- It runs at long-running startup and on the host's daily UTC schedule when automatic operations and the inflation switch are enabled. A manual start works in every app profile.
- Outages are retryable; a spent quota is not.
- Reports never call the provider.

### Provider

- The provider contract is owned by the loading service. The BLS client lives under `internal/providers` and is constructed only by runtime.
- It keeps periods `M01`–`M12` only; annual and semiannual rows are dropped.
- A value of `-` is "no observation", never zero.
- It never asks for more years than the limit: 10 per request without a registration key, 20 with one. BLS silently truncates a longer range and still reports success.
- "No data available for year Y" on a successful response is a normal answer, not a failure.
- A non-success BLS status, with HTTP 200 or not, maps to the provider error taxonomy.
- The registration key is sent only when configured and never appears in logs, errors, settings, or the database.

### Index Semantics

- One rule: Mina never estimates across more than 6 months without a published value. `last` is the latest published month of the chosen series.
- Coverage is the latest unbroken run of published months: walking back from `last`, it ends at the first pair of published months more than 6 months apart. `first` is the start of that run. Older stored data stays unused.
- Inside `first`..`last`: a published month uses its value; a month between two published months is linearly interpolated by calendar-month distance.
- After `last`, for up to 6 months: the month carries the `last` value forward.
- Before `first`, or more than 6 months after `last`: no index.
- Readiness: `not_configured` when the section is `{}`; `no_data` when the chosen series has no stored observation; `stale` when the current month is more than 6 months after `last`; otherwise `ready`. The current month comes from the same server-local today the reports use, and the comparison is in calendar months, the same arithmetic as the carry limit: with `last` 2026-05, November is carried and `ready`, December is `stale`. `stale` describes the index, not a report: refusals stay activity-based, so a stale index still serves a report with no activity in the uncovered months.
- The retrieval time is the latest `loaded_at` of the chosen series.

### Arithmetic

- Scaled integers, as the existing summary SQL does; never floating point.
- An interpolated index is rounded half-even to 8 decimals.
- `adjusted = amount_usd × index(base month) ÷ index(month of initiated_date)`, computed exactly and rounded half-even once to 8 decimals. A result outside `DECIMAL(18,8)` fails the report.
- A record in the base month keeps its amount exactly. Signs are preserved.
- The adjustment is applied once, where the economic components are formed. Ranks, stacks, totals, top-line summaries, comparisons, and trends read the adjusted basis for month and year grain; a year bucket sums records each adjusted by its own month.
- Records that need an index are the scope's component records that have `amount_usd` and are dated from the report's analysis start (`Query.AnalysisStart`, the earlier of the trend lookback and the 14-month summary lookback) through today. Older records are neither adjusted nor checked. A record without `amount_usd` has nothing to adjust: it stays unconverted and disclosed as today and never causes refusal 5 or 6, whatever its month; once it is given a USD value, the refusals apply to it.

### Report Configuration and Disclosure

- All five flow endpoints accept `inflation_adjustment`: `none` (default) or `cpi`.
- All five accept `inflation_base_period`: `YYYY-MM`, only with `cpi`; default `last`; it must lie inside `first`..`last`.
- A request without the new fields is today's nominal report with no CPI prerequisite.
- The dataset echoes the effective values of both fields.
- When adjusted, the dataset carries an `inflation` disclosure: source, area and its label, base month, `first`, `last`, and the retrieval time. Its contract states that values are published through `last` and later months assume no further inflation.
- Amount fields keep their names; in adjusted mode they are USD of the base month.
- The adjustment, the base month, and the disclosure are part of the ranked universe: a client resets contributor selections when any of them changes.

### Refusals

Checked in this order, with the existing `code` + `message` error shape:

| Order | Case | Status, code | Message carries |
| --- | --- | --- | --- |
| 1 | Malformed base month, or base month without `cpi` | 400 `invalid_request` | The expected form. |
| 2 | No index chosen | 409 `conflict` | Choose a geography. |
| 3 | Nothing loaded for the chosen index | 409 `conflict` | Run the load. |
| 4 | Base month outside coverage | 400 `invalid_request` | `first` and `last`. |
| 5 | A record that needs an index is before `first` | 409 `conflict` | `first`; pick a later window or another geography. |
| 6 | A record that needs an index is more than 6 months after `last` | 409 `conflict` | `last`; run the load. |

- No structured error payload. Clients that need the state as data read the index endpoint.

### What Stays Nominal

- Every request that does not ask for `cpi`.
- The entity transaction preview and the excluded-activity counts.
- Records without `amount_usd`: they stay unconverted and are disclosed as today. Foreign-currency activity is adjusted from its stored USD value; nothing is re-valued.
- Everything outside flow reports: balances, month totals, transaction lists, and stored ledger values.

### Read Endpoints and Client Surfaces

- `GET /api/inflation/areas`: the catalog.
- `GET /api/inflation/index`: the chosen index, readiness, `first`, `last`, the retrieval time, the BLS notice (BLS cannot vouch for the data after retrieval), and the dense monthly series for an optional month range, each month marked `published`, `interpolated`, or `carried`. Months without an index are not listed. It answers every readiness state with 200.
- The three operation endpoints for `inflation-index-loading`.
- Every new operation is exposed on both CLI and MCP. The CLI start command is `start-inflation-index-loading` and waits for the run like the other start commands.
- The new report fields reach CLI and MCP through the existing flow operations.

### Host Configuration

- `[inflation] automatic_loading_enabled`, environment `MINA_INFLATION_AUTO_LOAD_ENABLED`, default `true`.
- `[inflation] load_schedule_utc`, a five-field UTC schedule, default `0 15 * * *`.
- `[inflation.bls] base_url`, environment `MINA_INFLATION_BLS_BASE_URL`, default `https://api.bls.gov/publicAPI/v2`.
- `MINA_BLS_REGISTRATION_KEY`: environment only, read through a dedicated accessor, never part of config, the settings snapshot, or the database.
- Each TOML key carries settings metadata, so the read-only Settings page shows them as a new Inflation group.
- A host with loading disabled or no network keeps serving adjusted reports from stored observations; the household's choice stays in place.

### Code Placement

- `internal/services/inflation`: section definition, catalog, observation write boundary, index reads, and the resolution a report needs.
- `internal/services/inflationloading`: provider contract, load window, error taxonomy.
- `internal/providers/inflation/bls`: the BLS client.
- `internal/store`: observation repository, migration, and one dense-index SQL shared by the index read and flow reports.
- `internal/services/dataaggregates`: the two fields, a consumer-owned reader contract for the resolved adjustment, and the refusal rules.
- `internal/appconfig`, `internal/runtime`, `internal/services/operationruns`: host keys; registration of the section, provider, and operation.

## Success Criteria

- [x] An adjusted flow report from each of the five endpoints matches the decisions above, and a request without the new fields returns the same dataset as before.
- [x] App-tests cover every index state, the arithmetic identities, and each refusal in order; the migration is covered by an archived-fixture upgrade test.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass on the final head (CI green; locally two `recurring-page.spec.ts` tests fail intermittently, as they do on `main`).
- [x] The pull request is open, ready for review, titled `feat(inflation): CPI-adjusted flow reports`, and its description states the intent and the validation run.
- [x] The description carries CLI output on demo data, offline: the index read; one category report nominal and adjusted side by side; an explicit base month; each of the six refusals.
- [x] The description carries CLI output against live BLS on a scratch database: set an area; run the load and wait; the index read showing coverage with October 2025 interpolated; Denver's coverage starting in 2017; an unknown area rejected; a load with no choice as a no-op.
- [x] The description states `UI impact: yes — the Status operation browser gains inflation index loading, and the read-only Settings page gains the Inflation group`, with 1440x900 screenshots from `just ui-evidence` attached for both.
- [x] The description, comments, and screenshots contain no local paths, hostnames, private names, or real financial data.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Open Questions

- Answered — demo observations: deterministic synthetic values relative to the seed's anchor date, under the real source and the national area `0000` (monthly), as demo exchange rates already are. Recorded values would go stale 6 months after their last month, so a demo anchored at today would start refusing adjusted reports offline. A live load on a demo database upserts real values over the months BLS returns; synthetic months BLS does not return stay beside them, because rows are never deleted. That is acceptable for demo data; the upsert contract does not change for the demo.

## Tasks

### Task 1: The household can choose a CPI area

Register the `inflation-index` section with the built-in catalog and serve `GET /api/inflation/areas`, exposed on CLI and MCP. Start `docs/inflation-semantics.md` with source, geography, and the section contract.

- [x] App-tests show the default `{}`, an accepted choice, and each rejected shape through the existing household-config operations, plus the catalog read.
- [x] Existing tests and package docs that assume no production section are updated.
- [x] Commit as `feat(inflation): add the household CPI area choice`.

### Task 2: A manual load stores CPI observations and the index can be read

Add migration `00021` and the write boundary, the loading service with its provider contract, the BLS client, the `inflation-index-loading` operation with its endpoints and client exposure, `GET /api/inflation/index` with the shared dense-index SQL, `[inflation.bls] base_url`, and the registration-key accessor. The operation is manual-only in this task.

- Before adding the migration, produce the `v00020` fixture archive from `main` by the workflow in `internal/apptest/testdata/migrations/README.md`.
- The new operation id forces the typed Status module, the operation registry entry, and the typed apptest run helper in the same commit.
- Prove provider behaviors against the real BLS client fed recorded or test-owned responses through an injected HTTP transport, following the exchange-rate provider precedents.
- [x] App-tests cover: every readiness state; monthly and every-other-month series; an unpublished month interpolated; a gap over 6 months ending coverage; carried months; the optional range; an area switch that keeps old rows; a republished value; a failed run that changes nothing; a no-choice run with no provider request; both window bounds; the years-per-request limit with and without a key; and each provider behavior.
- [x] The migration app-test upgrades `v00020`, asserts preserved data, the section default, and a `not_configured` index read.
- [x] One launched-process smoke proves base-URL and key wiring and the CLI run-wait against a test-owned stub.
- [x] `docs/inflation-semantics.md` owns observations, loading, and index semantics; package docs exist for the new packages.
- [x] Commit as `feat(inflation): load CPI observations and read the index`.

### Task 3: Long-running hosts load the index automatically

Add `[inflation] automatic_loading_enabled` and `load_schedule_utc` with settings metadata, startup and scheduled runs, and the operation's observable enabled state and schedule.

- Turn the switch off in every harness that already turns off automatic exchange-rate loading: the frontend e2e backend lifecycle, the `ui-evidence` recipe, the launched-process scripts, and the Docker lifecycle script. This must land before Task 5 gives demo data a chosen area.
- If the Docker lifecycle script changes, run `just test-docker` once and report the result in the pull request.
- [x] App-tests show a startup run and a scheduled run when enabled, neither when disabled, and manual runs in both cases; the settings read shows the new group.
- [x] Commit as `feat(inflation): load the index at startup and on a schedule`.

### Task 4: Flow reports can be read in CPI-adjusted dollars

Add the two fields to the shared flow configuration and all five endpoints, the SQL adjustment, the disclosure, the refusals, and the 409 response in OpenAPI. Update `docs/household-flow-reporting.md`.

- [x] App-tests cover: an unchanged nominal default with no index; all five endpoints; same-month identity; negative amounts; half-even ties; overflow failing the report; a year bucket summing per-month adjusted records; records in interpolated and carried months; the default and an explicit base month; unconverted records, including an unconverted record in a month with no index that does not refuse the report while the same record with a USD value does; a nominal preview and excluded counts; records older than the analysis start neither adjusted nor refused; the echo and disclosure; and each refusal, including order between two that both apply.
- [x] Commit as `feat(reports): adjust flow reports by CPI`.

### Task 5: Demo data reads in real dollars offline

Seed a chosen area and its observations through the inflation service's write boundary, inside the existing atomic seed.

- Observations follow the open question's answer: the national area `0000`, deterministic, relative to the anchor date, with at least one interpolated month inside coverage and the anchor month carried.
- Every refusal must be reachable on demo data with CLI commands only, for example by replacing the section, switching area, adding a transaction, or seeding at an earlier anchor date.
- [x] An app-test seeds demo data and reads a `ready` index for area `0000` and an adjusted category report with no provider request. No test claims that a live load fully replaces the synthetic observations.
- [x] Commit as `feat(demo): seed a CPI area and observations`.

### Task 6: Project state and the pull request

Update `PROJECT_STATE.md` for the first production section, the new operation, the index reads, and adjusted flow reports. Push the branch and open the pull request with the demo and UI evidence from the success criteria.

- A manual run on the `ui-evidence` server reaches live BLS unless the section is first replaced with `{}`; either run is acceptable for the Status screenshot.
- If live BLS shows something other than the expected coverage, report it in the pull request instead of changing the rules.
- [x] Commit as `docs: record CPI-adjusted flow reports in project state`.
