# frontend/src/features/sql-widget

## Purpose

- Displays a stored SQL report by page and widget ID.

## Implicit Contracts

- Mount, Retry, browser mutations and successful inflation loads refresh the current pair. Superseded reads cannot replace a snapshot and failed refreshes leave it visible.
- Only ordinal keys enter chart styles. Labels and exact tooltip values remain text and only chart positions use approximate numbers.

## Boundaries

- The server selects and executes the saved query and validates the display. This feature owns presentation and request lifetime.
