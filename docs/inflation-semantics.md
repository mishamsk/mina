# Inflation Semantics

This document is the semantic ground truth for the household's CPI index choice. [`docs/household-flow-reporting.md`](household-flow-reporting.md) owns how flow reports use it, and [`api/openapi.yaml`](../api/openapi.yaml) owns the transport contract.

## Source and Geography

- The only source is BLS CPI-U, all items, not seasonally adjusted, from the BLS Public Data API; its identifier is `bls-cpi-u`.
- An area's series is `CUUR` + area code + `SA0`, for example `CUURS49BSA0`.
- The area catalog is built into Mina: the U.S. city average, the four census regions, then the published metro areas, each with its BLS area code, a label, and a kind (`national`, `region`, `metro`). Entries are never removed.
- The household chooses an area explicitly. Mina never derives it from an address and never substitutes another area's data.
- The catalog says nothing about coverage; which months an area has an index is read from stored observations.

## Household Choice

- The choice is the `inflation-index` household config section, replaced through the generic household config operations; see [household config sections](settings-architecture.md#household-config-sections).
- The value is exactly `{}` or exactly `{"source": "bls-cpi-u", "area": "<catalog code>"}`.
- One field without the other, any other field, an unknown source, or an area outside the catalog is rejected.
- `{}` is the default and means no index is chosen: reports stay nominal and an adjusted report has no amounts.
- There is no automatic or national-by-default value. A later source adds a `source` value and never changes what a stored value means.
- Replacing the value validates against the catalog and commits; it never loads data.

## Observations

- Mina stores only published monthly observations: provider series, first day of the month, value, and load time. It stores no interpolated rows, no adjusted amounts, and no dense cache, and never rewrites ledger values.
- Changing the area keeps the old area's observations; reads use only the chosen series.
- One write boundary takes a batch for one series and validates it against what was requested: positive values, first-of-month dates, no repeated month, the requested series, and months inside the requested window. The batch is upserted in one transaction; a republished value replaces the stored one, and rows are never deleted.
- Full database validation reports stored observations with a non-positive value, a date that is not the first of its month, or an empty source or series.

## Loading

- The `inflation-index-loading` background operation reads the section once per run. With no index chosen the run succeeds without contacting the provider.
- The window is whole calendar years from the earlier of (year of the earliest active accounting date − 1) and (current year − 9), through the current year, using the server-local date.
- The window never starts before 1913, the first year BLS CPI-U publishes. A window that reaches back that far costs up to 12 requests a run without a registration key, so several runs in one day can spend the daily allowance; a key removes that.
- Every run requests the whole window again, split to the provider's years-per-request limit, and commits all of it in one batch or nothing; a failed run leaves stored data untouched.
- Outages and timeouts — transport failures, HTTP 408, and HTTP 5xx — are retried unless the body is the BLS request-threshold notice. A spent quota (HTTP 429, or that notice under any HTTP status), a rejected key, any other refusal, or a malformed answer fails the run without retry.
- On long-running hosts, automatic operations start once startup and household setup are complete. The runner loads the index when it starts and then daily on the UTC schedule if `[inflation] automatic_loading_enabled` (`MINA_INFLATION_AUTO_LOAD_ENABLED`, default `true`) is on. `[inflation] load_schedule_utc` defaults to `0 15 * * *`. A manual start works in every app profile.
- `[inflation.bls] base_url` (`MINA_INFLATION_BLS_BASE_URL`) selects the BLS endpoint. A host with loading off or without network keeps serving adjusted reports from stored observations, and the household's choice stays in place.
- Reports and index reads never contact the provider.
- How flow reports use the index — adjustment arithmetic, disclosure, and missing amounts — is owned by [household flow reporting](household-flow-reporting.md#inflation-adjustment).

## BLS Provider

- Requests go to the BLS Public Data API v2 for one series at a time, at most 10 years per request without a registration key and 20 with one; BLS truncates a longer range, adding only a notice, and still reports success.
- Only periods `M01`–`M12` are observations; annual `M13` and semiannual `S01`–`S03` rows are dropped, any other period fails the run, and a value of `-` means no observation, never zero.
- "No data available" for a requested year on a successful answer is a normal answer, as is the requested series with no rows. A successful answer that is not complete — a missing or extra series, a year with neither rows nor that notice, a row outside the requested years, or any other notice — fails the run, as does a non-success BLS status, whatever the HTTP status.
- The registration key comes only from `MINA_BLS_REGISTRATION_KEY`, is sent only when set, and never appears in logs, errors, settings, or the database.

## Index Semantics

- Mina estimates a month only between published months at most 6 months apart, or up to 6 months after the last published month; both limits are calendar-month distances from a published month. `last` is the latest published month of the chosen series.
- Coverage is the latest unbroken run of published months: walking back from `last`, it ends at the first pair of published months more than 6 months apart; `first` is the start of that run. Older stored months are unused.
- Inside `first`..`last`, a published month uses its value and a month between two published months is linearly interpolated by calendar-month distance, rounded half-even to 8 decimals.
- Up to 6 months after the last published month, a month carries the `last` value forward. Before `first`, or more than 6 months after `last`, a month has no index.
- Only USD households with inflation country US can use BLS CPI-U. Other combinations report `unmatched` and expose no usable series. The area choice remains editable and loading still stores observations.
- For a matching household, readiness is `not_configured` when the section is `{}`; `no_data` when the chosen series has no stored observation; `stale` when the current server-local month is more than 6 calendar months after `last` (with `last` 2026-05, November is still `ready` and December is `stale`); otherwise `ready`. Readiness describes the index, not a report.
- For a matching household, `retrieved_at` is the latest load time of any observation of the chosen series. It is null without coverage.
- The index read lists the dense months, each marked `published`, `interpolated`, or `carried`, for an optional month range, with the BLS notice that BLS cannot vouch for the data after retrieval. For an unmatched household, both `retrieved_at` and `notice` are null.
