# github.com/mishamsk/mina/internal/services/dataaggregates

## Purpose

- Owns backend-generated aggregate datasets; household flow reporting is its current capability.

## Implicit Contracts

- DuckDB returns presentation-ready periods, stable ranked contributors, filtered totals, conversion disclosure, and selected trends; this service does not aggregate accounting rows.
- Household flow semantics and scope behavior are owned by [`docs/household-flow-reporting.md`](../../../docs/household-flow-reporting.md).
- Every flow report resolves its configuration, the CPI index, and the dataset inside one `Snapshot` supplied by runtime, so the disclosed basis and the adjusted amounts come from the same read. CPI adjustment resolves the index through the consumer-owned `InflationIndexReader` and passes whatever it finds, even no area or no coverage, to the repository, which decides which months lack CPI; the service makes no readiness or coverage check, and the disclosure is attached after the dataset returns.
- Selected and detail reads hold the shared reference lease from active leaf expansion through the dataset and any preview. Only the general selection echoes authored terms with current names. The repository receives eligible Category IDs separately from transaction-wide Tag matches and vetoes.
- A page filter is a selector the injected `PageFilterReader` works out, entity IDs included, before the reference lease is taken, because it may run the page's queries. The repository receives it parsed and resolved and compiles it as any transaction filter. The selection echoes its variable's ID.
- Entity transaction previews delegate to the transaction service's classified list behavior through a leaf's stable entity ID or a group's descendant-scoped FQN and remain outside chart filtering and user-expression limits.
- `CheckConfiguration` and `CheckAnchorDate` apply the same grain-specific period limits and other configuration rules to saved page widgets without running a report; their errors carry the request field name. `WindowDays` gives the days a report of that window covers, so a page period and a chart cannot drift.

## Boundaries

- Owns: household-flow scope validation, effective report configuration, the base-month default and inflation disclosure, local civil-date and anchor alignment, global accounting-history range coordination, and entity preview scope.
- Does not own: SQL, HTTP DTOs, chart rendering, transaction classification, or materialized report state.
