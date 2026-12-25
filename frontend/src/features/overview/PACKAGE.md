# frontend/src/features/overview

## Purpose

- Owns the `balances` and `month_pulse` widget kinds and Overview's mutation refresh fan-out.

## Implicit Contracts

- `refreshOverview` reloads mounted transaction requests, datasets retained by [flow reports](../entity-overviews/PACKAGE.md), and loaded balances and cached pulse months for kinds still used by loaded page definitions.
- The widget width determines the balance group columns and each card width determines whether rows stack. Skeletons mirror loaded content: each balance placeholder uses the ordinary single-standing row shape.
- Follow the [balance display rules](../../../../docs/webui-design.md#balances), then group rendered accounts by type and FQN root. Headers count only rendered account rows. Featured status changes account order only; group subtotals and unconverted counts include every server-provided balance row even when no native standing remains, and subtotals use signed current-balance USD values rather than remaining credit.
- The month pulse reads the current local month; snapshots are keyed by year-month.

## Boundaries

- Owns: balances and month-pulse loading, refresh and presentation, and dashboard-specific balance grouping.
- Does not own: `/overview` route and header composition, the flow-report or transaction-preview kinds, persisted state, API setup, or mutation workflows.
