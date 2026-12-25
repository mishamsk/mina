# frontend/src/features/sql-widget

## Purpose

- Displays a stored SQL report by page and widget ID.

## Implicit Contracts

- Mount, Retry and changes to the saved query or display reload the current ID pair. Successful writes, completed exchange-rate loads, successful inflation loads and successful recurring catch-up runs refresh loaded reports across navigation. Session teardown aborts reads and invalidates all SQL snapshots. Superseded reads cannot replace a snapshot and failed refreshes leave it visible across visits. A missing widget clears the old result and waits for remount. Retry moves focus to the widget's section before the button unmounts.
- The widget has no heading of its own: only its `title` heads and names it, and its "Refreshing report…" status, a trailing item, shows only beside that heading. The table and chart carry no label of their own.
- Only ordinal keys enter chart styles. Labels stay plain text, numeric cells and tooltips use exact locale formatting and only chart positions use approximate numbers.

## Boundaries

- The server selects and executes the saved query and validates the display. This feature owns presentation and request lifetime.
