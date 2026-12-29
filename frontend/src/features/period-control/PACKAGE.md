# frontend/src/features/period-control

## Purpose

- Owns the shared Month/Year slider and the `period_control` widget under the [page contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- Resolve the saved window before the control mounts. Only a committed end change pins the anchor. A drag holds calendar periods so arriving history bounds preserve its dates.
- The slider counts both endpoints, so its minimum gap is one step for months and two for years. All sliders share one accounting-history snapshot, refreshed on mount, entry save and a local month change. A failed repeat keeps the bounds and offers Retry.
- The history start bounds the slider only. An unanchored follower waits for the first successful read and uses its server end date. An inline slider can use its own report until then.

## Boundaries

- Owns window selection and resolution. The store retains the control session and each follower owns its requests.
