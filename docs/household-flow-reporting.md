# Household Flow Reporting

This document is the semantic ground truth for configurable household flow reporting across Household, Category, Tag and selected scopes. It defines attribution, configuration, metrics, periods, filtering, and accounting meaning. Page composition and responsive layout belong to [`docs/webui-design.md`](webui-design.md).

Owning documents:

- [`docs/accounting-semantics.md`](accounting-semantics.md) owns transaction roles, shapes, classes, and amounts.
- [`docs/hierarchy-semantics.md`](hierarchy-semantics.md) owns leaf and implicit group behavior.
- [`docs/architecture.md`](architecture.md) owns backend computation boundaries.
- [`docs/frontend-architecture.md`](frontend-architecture.md) owns browser data boundaries and charting technology.
- [`api/openapi.yaml`](../api/openapi.yaml) owns the transport contract.

## Scope and Attribution

- Household is the unfiltered household scope. It has no entity identity, group behavior, or transaction preview.
- Category and Tag leaves report the selected active entity. Groups report all active descendants, including hidden descendants; groups cannot own activity.
- A Category scope includes matching categorized economic-flow records only. A split transaction contributes only the records in the selected leaf or group.
- A Tag detail report matches a transaction when an active record carries the selected Tag or a descendant Tag. Every categorized economic-flow record in each matched transaction contributes once, even when multiple records or tags match.
- Hidden state affects ordinary discovery, not reporting attribution.
- Mina's default Category and Tag pages preview the eight newest active transactions through the server's local today. View all carries the leaf FQN or group path, active lifecycle and date cutoff. Chart selections affect neither the preview nor the link.

### Selections

- A report that does not follow its page's Category or Tag gives the Household report when it omits selectors. Include a single Category or Tag by ID or path to report on that target. Selections have no transaction preview.
- IDs follow active leaves through moves. Literal paths match active leaves at or below them by case-sensitive segments, including a leaf reusing a group path. Hidden leaves participate. Moving only some Categories out of an excluded path brings their otherwise eligible activity back without a notice. Any unresolved selector, including an exclusion, makes the report request invalid.
- Within Categories and within Tags, take the union of inclusions or start unrestricted when omitted. Count overlaps once. Exclusions win.
- A Tag inclusion requires a match to at least one included Tag on any active record. An excluded Tag on any active record drops the whole transaction. Tag exclusions alone keep untagged transactions.
- Apply Category inclusions, exclusions and optional expense or income intent to individual categorized economic-flow records. With any Category or intent rule, a transaction must have a retained record. Apply selection before summaries, ranking, contributor filters and trend lookback.
- A report on a page may also take one [filter variable](report-pages.md#variables) of that page beside its selectors. The report stays on active transactions through today, whatever the filter admits. The filter alone never changes the metric or the breakdown rule.
- A filter over transactions narrows the matched transactions, and each one it picks counts as it would without the filter.
- A filter over records narrows the records the report sums and the ones its adjustment and exchange counts look at. Tag selectors still test the whole transaction, while a Category or intent rule needs a retained record among the picked ones. So a tag on a balance record alone gives spend under a Tag selector and nothing under a filter over records.
- For any Category or intent rule, determine the metric from all eligible Categories before Tag matching or date limits. Include hidden and idle leaves. Expense alone gives net spend, income alone gives net income and mixed intent gives net flow. An empty set keeps the explicit intent or defaults to net flow.

### Members

- Member flow reporting is not yet specified and therefore is not implemented.

## Accounting Meaning

- Reportable flow is expense, refund, income, and clawback activity only. Transfer movement, adjustments, and exchanges do not contribute to metrics, ranks, stacks, totals, or trends.
- Net spend is spend less refunds. Net income is income less clawbacks. Both sum each record's [contribution](accounting-semantics.md#contributions).
- Net flow is the signed checkbook-accounting change in Mina's tracked household position: income and refunds are positive; spend and clawbacks are negative. It is not exact household net worth.
- Expense and income Category leaves follow their declared intent. A Category group is pure only when every active descendant, including hidden and zero-activity descendants, has the same intent. Tags alone and Household are mixed.
- Pure scopes use one conventional positive `net` stack. Mixed scopes use positive `inflow` and negative `outflow` stacks.
- Aggregate amounts and percentages, nominal or CPI-adjusted, are `values.Decimal` and DuckDB `DECIMAL(18,8)` results. Intermediate arithmetic uses exact scaled integers; a result that needs more than 8 decimals — an average, a percentage, or a CPI-adjusted amount — is rounded half-even once, and every other result is exact. A result outside `DECIMAL(18,8)` fails; values are never clamped or represented as internal strings. Decimal strings are permitted only at explicit parsing and rendering boundaries such as JSON.

## Shared Configuration

Every scope accepts the same chart and inflation settings. Omitted fields resolve to the defaults below, and the dataset echoes the effective configuration.

| Scope | Core metric | Default breakdown | Allowed breakdowns |
| --- | --- | --- | --- |
| Expense Category leaf | Net spend | Accounts | Accounts |
| Income Category leaf | Net income | Accounts | Accounts |
| Pure-expense Category group | Net spend | Categories | Accounts, Categories |
| Pure-income Category group | Net income | Categories | Accounts, Categories |
| Mixed Category group | Net flow | Categories | Accounts, Categories |
| Tag leaf or group | Net flow | Categories | Accounts, Categories |
| Household | Net flow | Categories | Accounts, Categories |
| Only included Category term is an ID | By eligible intent | Accounts | Accounts |
| Only included Category term is a path | By eligible intent | Categories | Accounts, Categories |
| Other selection with Category or intent rules | By eligible intent | Categories | Accounts, Categories |
| Tag rules alone | Net flow | Categories | Accounts, Categories |

- For selections, count only included Category IDs and paths before expansion. Tags, exclusions and intent never change the breakdown rule.
- Category breakdown uses immediate children for Category groups and when the only included Category term is a path. Child identities follow their paths even when a leaf replaces a child group. A leaf occupying the selected path itself is its sole possible Category contributor and uses its ID. Other Category breakdowns use leaves. Account breakdown uses contributing accounts and their effective display labels.
- Category leaf details and selections whose only included Category term is an ID require Accounts. Choosing Categories is invalid and returns a validation error.
- Grain is `month` or `year`. Month defaults to 12 calendar buckets and accepts integer counts from 2 through 24. Year defaults to 6 calendar buckets and accepts every integer count from 3 upward.
- The optional anchor date selects the final visible calendar bucket and defaults to today. It cannot be future-dated.
- Named-series count defaults to 5 and accepts every integer at least 5, with no product maximum.
- Trend is `rolling_average` or `rolling_sum`. On a grain change use the configured trend or, if omitted, rolling average for months and rolling sum for years. Same-grain changes keep the selected trend.
- Changing breakdown, grain, range, anchor, named-series count, inflation adjustment, base month, or the inflation disclosure creates a new ranked universe, so clients reset contributor selections. Resizing either end changes the range. Choosing the active grain restores its default count and does nothing at that count. Changing only contributor selection or trend retains the universe.

## Inflation Adjustment

[`docs/inflation-semantics.md`](inflation-semantics.md) owns the CPI area choice, the stored index, and its coverage.

- `inflation_adjustment` is `none` (default) or `cpi`. `inflation_base_period` is a `YYYY-MM` month accepted only with `cpi`; it defaults to the index's `last`. A request without either field is the nominal report with no CPI prerequisite.
- The dataset echoes both effective values; the base month is null when neither the request nor the index names one. Every adjusted dataset carries an `inflation` disclosure: source, area and its label (null when no area is chosen), base month, `first`, `last`, and the retrieval time (null when nothing is loaded). The index has values from `first` through 6 months after `last`.
- In adjusted mode every amount field keeps its name and is USD of the base month: `adjusted = amount_usd × index(base month) ÷ index(month of initiated_date)`, computed exactly in scaled integers and rounded half-even once to 8 decimals. A record in the base month keeps its amount, signs are preserved, and a result outside `DECIMAL(18,8)` fails the report.
- The adjustment is applied once, where the economic components are formed, so ranks, stacks, totals, top-line summaries, comparisons, and trends all read the adjusted basis; a year bucket sums records each adjusted by its own month.
- A month has CPI when the index has a value for it; with no area chosen or nothing loaded, no month has CPI. The base month is valued the same way, and when it has no CPI, no month counts as having CPI.
- Months count from the report's analysis start (the earlier of the trend lookback and the 14-month summary lookback) through the current month. Every amount that covers a month without CPI is null, whether or not the month holds transactions; it never depends on which records exist, have a USD value, or are filtered. Every other amount is computed, so a covered month without activity reads zero, and unconverted counts are unchanged.
- A period covering a month without CPI is empty: no stacks and a null total for every bar group, even for a partly covered year. Its records add zero to ranking magnitude but retain their contributors.
- A rolling average is null if any of the three preceding periods is empty, including in the lookback. A rolling sum is null from the first empty visible period onward. Top-line values always use their own months, including each comparison side, regardless of chart grain.
- A report request never fails because of CPI. Only two mistakes in the request text fail it, the same in every index state: a malformed base month (400 `invalid_request` naming the `YYYY-MM` form) and a base month without `cpi` (400 `invalid_request` saying it is accepted only with `inflation_adjustment=cpi`).
- A stale index still serves adjusted reports; the current month then has no CPI, so it and every top-line value that reads it are null. Clients that need the index state as data read the index endpoint.
- Entity transaction previews, excluded-activity counts, and everything outside flow reports stay nominal; foreign-currency activity is adjusted from its stored USD value and never re-valued.

## Period Dataset

- Periods are calendar-aligned by transaction `initiated_date`, oldest first. The current partial period is included through today; complete and zero-activity periods remain explicit.
- Configuration echoes the aligned anchor. A separate accounting-history range read returns the earliest active accounting date through today so clients can bound one movable, resizable window without coupling it to report scope.
- Contributors are ranked by absolute reportable activity over the selected visible range before contributor filters are applied. The requested number of named contributors remains stable while filtering; every remaining contributor is combined into stable `Other` identity when present.
- Each period supplies stable contributor identities, signed stacks, unconverted counts, filtered group totals, and the selected trend point.
- Tooltip data leads with the selected trend value and backend-supplied filtered totals. Contributors follow with inflows descending, then outflows ascending so the largest spend appears first; `Other` is last within either group. Stack order matches this tooltip order.
- Scope top-line cards remain whole-scope summaries. Contributor filtering changes only chart stacks, period totals, conversion disclosure, and trend.

## Whole-Scope Summaries

- All flow reports show the current calendar-month total through server-local today, independently of the chart anchor.
- Their monthly average is the arithmetic mean of the three complete calendar months before the current month; zero-activity months count as zero, and months without CPI in an adjusted report follow [Inflation Adjustment](#inflation-adjustment).
- Month-over-month compares the most recent complete month with its preceding complete month. Year-over-year compares that month with the same month one year earlier.
- A zero baseline or a null amount on either side produces an unavailable percentage, never zero or infinity.
- Summary values and the adjustment/exchange exclusion disclosure use the full report scope and never respond to chart contributor filters.

## Contributor Filtering

- Every named breakdown item and `Other` is a server-applied chart filter.
- Filters use stable identities from the ranked dataset. Ranking and `Other` membership do not change when contributors are excluded.
- Selecting all contributors returns the unfiltered chart. Selecting none returns the complete requested period spine with no stacks, zero unconverted counts, and totals and trends computed from zeros subject to the same CPI gaps.
- The server recomputes stacks, period group totals, conversion disclosure, and the selected trend from retained contributors. The browser performs no accounting or trend arithmetic.

## Trends

- Every chart exposes one selected trend line, painted in high contrast above every bar.
- Rolling average for a plotted bucket is the arithmetic mean of the three complete calendar buckets immediately before it. Zero-activity buckets count as zero, and empty buckets in an adjusted report follow [Inflation Adjustment](#inflation-adjustment); the current partial bucket uses the preceding three complete buckets.
- Rolling sum is range-to-date: each point sums from the first visible bucket through that bucket. Its final point equals the filtered net total for the entire selected range.
- Trend values retain signed net meaning and carry their own unconverted count.

## Experience Requirements

- Controls form one inline chart deck: the Nominal/Real toggle and trend sit in the graph's upper-right; the checklist footer holds named-series step buttons at left and the breakdown toggle at right; grain sits left of a two-thumb window below the x-axis unless the report follows a separate period control.
- Repeated series colors remain distinguishable through labels, checkboxes, tooltip text, and signs; color is never the only series identifier.
- Empty, sparse, filtered, and large-series reports stay responsive, accessible, theme-compatible, and local-first.
- During refetch, clients keep the last successful dataset visible, ignore or cancel stale responses, and present recoverable errors.
