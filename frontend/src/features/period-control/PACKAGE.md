# frontend/src/features/period-control

## Purpose

- Owns the shared Month/Year slider and the `period_control` widget under the [page contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- A window is a session input of its page by period variable, spelled here and kept by the store with the input controls' values. Setting the variable's own window, written the same way, ends it. The same month by another day is a window of its own.
- A report or table with `reads.period` resolves its window from the variable and the input alone, so it needs no control. Only a committed end change pins the anchor. A drag holds calendar periods so arriving history bounds preserve its dates.
- A control carries its variable's ID in `data-period`. The transaction panel of a table whose `reads.period` names that variable stays open while any such control is used.
- The slider counts both endpoints, so its minimum gap is one step for months and two for years. All sliders share one accounting-history snapshot, refreshed on mount, entry save and a local month change. A failed repeat keeps the bounds and offers Retry.
- The history start bounds the slider only. A report or table whose `reads.period` gives a window without an end date starts the shared history read itself, waits for its first success and uses its server end date. An inline slider can use its own report until then.

## Boundaries

- Owns window selection and resolution. The store retains the session input, and each report and table owns its requests.
