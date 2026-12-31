# frontend/src/features/sql-widget

## Purpose

- Displays a stored SQL report by page and widget ID.

## Implicit Contracts

- Mount, Retry and changes to the saved query, display or any variable of the page reload the current ID pair. So does the end of the server's date the result was read on, by a timer and when a sleeping tab becomes visible. Successful writes, completed exchange-rate loads, successful inflation loads and successful recurring catch-up runs refresh mounted reports, abort pending reads of unmounted ones and discard their snapshots. Session teardown aborts reads and invalidates all SQL snapshots. Superseded reads cannot replace a snapshot and failed refreshes leave it visible, also on a return visit before the next refresh. A missing widget clears the old result and waits for remount. Retry moves focus to the widget's section before the button unmounts.
- The widget has no heading of its own: only its `title` heads and names it, and its "Refreshing report…" status, a trailing item, shows only beside that heading. The table and chart carry no label of their own.
- Only ordinal keys enter chart styles. Trend tooltips move with the active period without animation. Labels stay plain text, numeric cells and tooltips use exact locale formatting and only chart positions use approximate numbers.

## Boundaries

- The server selects and executes the saved query and validates the display. This feature owns presentation and request lifetime.
