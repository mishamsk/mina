# frontend/src/features/inflation-index

## Purpose

- Starts inflation-index loads from the browser and keeps open flow reports current when those loads succeed.

## Implicit Contracts

- Every browser start of `inflation-index-loading`, from the command palette or Status "Run now", goes through `startInflationIndexLoad`, so both are followed.
- A started run is read through its own run endpoint until any terminal state. A failed read is retried with a doubling wait; after five failed reads in a row (about half a minute) the follow ends without invalidating, and open reports see the load at their next refetch, as for loads started elsewhere. Following lives only in this browser session and is never persisted.
- Only a succeeded run invalidates: it dispatches `inflationIndexLoadedEvent`, which loaded SQL widgets, mounted flow reports and their index readiness handle, and calls `refreshOverview` so the cached Overview report is not stale. A failed run wrote nothing.
- Loads started through the CLI, MCP, or the schedule are not followed; open reports see them at their next refetch.

## Boundaries

- Owns: browser-started inflation-index runs and their follow-up invalidation.
- Does not own: start notices or run presentation (callers), index readiness or report refetching (`features/entity-overviews`, `features/overview`), or loading itself (the backend operation).
