# frontend/src/features/sql-widget

## Purpose

- Displays a stored SQL report by page and widget ID.

## Implicit Contracts

- Mount, Retry, browser writes (excluding draft classification) and successful inflation loads refresh the current pair. Superseded reads cannot replace a snapshot and failed refreshes leave it visible across visits. A missing widget clears the old result. Retry moves focus to the stable heading before the button unmounts.
- Only ordinal keys enter chart styles. Labels stay plain text, numeric cells and tooltips use exact locale formatting and only chart positions use approximate numbers.

## Boundaries

- The server selects and executes the saved query and validates the display. This feature owns presentation and request lifetime.
