# frontend/src/features/report-loads

## Purpose

- Follow browser-started inflation and exchange-rate loads from the command palette and Status.

## Implicit Contracts

- Follow the started run to completion. Double the wait after failed reads and stop after five consecutive failures. Other starts and missed completions become visible on the next refetch.
- Successful inflation loads refresh flow reports, index readiness and loaded SQL widgets. Failed inflation loads write nothing.
- Exchange-rate completion refreshes loaded SQL widgets even on failure because backfill can still change records.

## Boundaries

- Owns browser starts and completion signals. Callers own notices and run presentation. The backend owns loading.
