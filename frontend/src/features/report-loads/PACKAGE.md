# frontend/src/features/report-loads

## Purpose

- Follow browser-started inflation, exchange-rate, and bank loads and recurring catch-up.

## Implicit Contracts

- Follow the started run until completion or a change of authentication generation. Double the wait after failed reads and stop after five consecutive failures. Other starts and missed completions become visible on the next refetch.
- Successful recurring catch-up refreshes mounted SQL widgets. Successful inflation loads refresh flow reports, index readiness and mounted SQL widgets. Failed inflation loads write nothing.
- Exchange-rate completion refreshes mounted SQL widgets even on failure because backfill can still change records.
- Bank-load completion, failure included, refreshes everything mounted that shows transactions, balances, recurring definitions, or the [provider status](../provider-status/PACKAGE.md).
- The end of every followed run is announced on the window, whatever its outcome, so that open run history can follow it.

## Boundaries

- Owns browser starts and completion signals. Callers own notices and run presentation. The backend owns loading.
