# frontend/src/features/page-reads

## Purpose

- Owns the reads of blocks the server works out from a page's names: a SQL widget's data and the figures of live text.

## Implicit Contracts

- A block reads by page and widget ID, so it always runs the stored definition. Mount, Retry and a change to the page's version or to a session input it reads start a new read, which sends those inputs. So does the end of the server's date the result was read on, by a timer and when a sleeping tab becomes visible.
- An answer belongs to the definition it was read with, the widget's configuration and the variables it reads, so no old answer is drawn with new formats or settings. A changed session input keeps the answer in view until the next one.
- `loadBlock` compares the version an answer names with the one the page had when the block asked, and drops an answer from another version: it has the page read again, and the blocks follow the version that brings. A page that still has the version asked for makes the dropped block ask once more, so nothing repeats while the stored page stays as it is, and a page that cannot be read again leaves the last answer in view. An error names no version and is shown as it comes.
- Successful writes, completed exchange-rate loads, successful inflation loads and successful recurring catch-up runs refresh mounted blocks, abort pending reads of unmounted ones and discard their snapshots. Session teardown aborts reads and invalidates every snapshot.
- Superseded reads cannot replace a snapshot and failed refreshes leave it visible, also on a return visit before the next refresh. A missing widget clears the old result, has the page read again and waits for remount.

## Boundaries

- Owns: request lifetime.
- Does not own: what a widget draws about an error (`sql-widget`, `page-figures`), the words for a failed variable (`page-names`), or the snapshots themselves (`store`).
