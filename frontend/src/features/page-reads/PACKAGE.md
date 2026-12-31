# frontend/src/features/page-reads

## Purpose

- Owns the reads of blocks the server works out from a page's names: a SQL widget's data and the figures of live text.

## Implicit Contracts

- A block reads by page and widget ID, so it always runs the stored definition. Mount, Retry and a change to the widget's configuration or to a variable or session input it reads start a new read, which sends those inputs. So does the end of the server's date the result was read on, by a timer and when a sleeping tab becomes visible.
- An answer belongs to the definition it was read with, the widget's configuration and the variables it reads, so no old answer is drawn with new formats or settings. A changed session input keeps the answer in view until the next one.
- Successful writes, completed exchange-rate loads, successful inflation loads and successful recurring catch-up runs refresh mounted blocks, abort pending reads of unmounted ones and discard their snapshots. Session teardown aborts reads and invalidates every snapshot.
- Superseded reads cannot replace a snapshot and failed refreshes leave it visible, also on a return visit before the next refresh. A missing widget clears the old result and waits for remount.

## Boundaries

- Owns: request lifetime.
- Does not own: what a widget draws about an error (`sql-widget`, `page-figures`), the words for a failed variable (`page-names`), or the snapshots themselves (`store`).
