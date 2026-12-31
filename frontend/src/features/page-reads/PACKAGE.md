# frontend/src/features/page-reads

## Purpose

- Owns the reads of blocks the server works out from a page's names: a SQL widget's data and the figures of live text.

## Implicit Contracts

- A block reads by page and widget ID, so it always runs the stored definition. Mount, Retry and changes to the widget's configuration or any variable of the page start a new read. So does the end of the server's date the result was read on, by a timer and when a sleeping tab becomes visible.
- Successful writes, completed exchange-rate loads, successful inflation loads and successful recurring catch-up runs refresh mounted blocks, abort pending reads of unmounted ones and discard their snapshots. Session teardown aborts reads and invalidates every snapshot.
- Superseded reads cannot replace a snapshot and failed refreshes leave it visible, also on a return visit before the next refresh. A missing widget clears the old result and waits for remount.
- An error that starts with a variable's field is that variable's failure. The label comes from the definition the browser holds, because the error carries only the field.

## Boundaries

- Owns: request lifetime and the variable an error is about.
- Does not own: what a widget draws or says about an error (`sql-widget`, `page-figures`), or the snapshots themselves (`store`).
