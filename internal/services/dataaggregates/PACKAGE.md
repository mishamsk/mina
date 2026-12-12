# github.com/mishamsk/mina/internal/services/dataaggregates

## Purpose

- Owns backend-generated aggregate datasets; household flow reporting is its current capability.

## Implicit Contracts

- DuckDB returns presentation-ready periods, stable ranked contributors, filtered totals, conversion disclosure, and selected trends; this service does not aggregate accounting rows.
- Household flow semantics and scope behavior are owned by [`docs/household-flow-reporting.md`](../../../docs/household-flow-reporting.md).
- Every flow report resolves its configuration, the CPI index, and the dataset inside one `Snapshot` supplied by runtime, so the disclosed basis and the adjusted amounts come from the same read. CPI adjustment resolves the index through the consumer-owned `InflationIndexReader`, applies refusals 1-4 before the repository runs, and hands the repository an activity check for refusals 5 and 6 that it must call inside the report's read, before adjusting; the disclosure is attached after the dataset returns.
- Entity transaction previews delegate to the transaction service's classified list behavior through a leaf's stable entity ID or a group's descendant-scoped FQN and remain outside chart filtering and user-expression limits.

## Boundaries

- Owns: household-flow scope validation, effective report configuration, inflation refusal rules and disclosure, local civil-date and anchor alignment, global accounting-history range coordination, and entity preview scope.
- Does not own: SQL, HTTP DTOs, chart rendering, transaction classification, or materialized report state.
