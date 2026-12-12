# frontend/src/features/entity-overviews

## Purpose

- Owns the shared household and Category/Tag flow-report presentation plus entity-page composition.

## Implicit Contracts

- Generated REST datasets own every report value, rank, period, series, filtered total, comparison, sign, and selected trend point; the browser only chooses configuration, formats values, and maps the bounded response into chart props.
- Contributor selection is server-applied report configuration. The inline chart deck resets stale selections and disables the previous universe's checklist while a ranked window changes, retains the last successful dataset during refetch and transaction-save refreshes, ignores stale responses, and returns to the last successful configuration after a failed request while preserving that request for Retry.
- The inflation adjustment is report selection like trend and grain: it starts a new ranked universe, and any refetch whose inflation disclosure differs from the displayed one is repeated with no excluded contributors (`fetchFlowReportForDisplayed`).
- Each mounted flow report reads the inflation-index readiness on entry and again on `inflationIndexLoadedEvent`, which also refetches a mounted Category or Tag report; only `ready` and `stale` enable Real, Nominal is never gated, and captions come only from the displayed dataset's disclosure.
- The page owner holds the one displayed report; cards, chart, caption, and toggle all render it. One generation per page orders page refreshes and chart loads (`FlowReportLoader`): only the newest request commits, and a superseded one commits nothing.
- The chart deck renders the displayed dataset directly and keeps only a pending request's selection, so it never remounts on a new dataset and controls keep focus. A failed readiness read keeps its hint and Retry index until a retry succeeds; code moves focus only when Retry index still held focus as that success removed it and focus fell to the page, and then only to the dollar toggle.
- A Category or Tag chart load commits the whole entity response it fetched, so the preview stays current and a stale page-level refresh alert clears.
- The range slider loads global accounting-history bounds separately from the scoped report and falls back to the visible report window with an inline retry when that read fails.
- The selected trend renders on an explicit layer above the stacks; the hover summary leads with that metric and totals, then uses the same magnitude ordering as the stacks. Contributor labels, checkboxes, signs, and tooltips remain sufficient when series colors repeat.
- The fixed preview configures the shared transaction browser/detail presentation without paging, filters, sorting, Edit mode, row actions, or internal scrolling.
- Preview entity-chip actions re-read the entity by stable ID for its current FQN or name, then open Transactions with the fixed report scope retained alongside the activated filter; failures warn without navigating.
- Back and unmount cancel unresolved preview entity-filter lookups through ledger's shared lifecycle guard; a newer preview activation also cancels the previous lookup so only the latest selection can navigate.
- Group transaction links use DSL FQN-prefix terms, while leaf transaction links use backend-supplied exact FQNs. Category breakdown links route groups by FQN prefix and leaves by numeric category ID.
- Report semantics are owned by [`docs/household-flow-reporting.md`](../../../../docs/household-flow-reporting.md); page composition is owned by [`docs/webui-design.md`](../../../../docs/webui-design.md).

## Boundaries

- Owns: report control state, report loading, shared flow-chart layout, route-scoped transaction links, and entity preview composition.
- Does not own: accounting aggregation, report configuration, hierarchy inference beyond link target resolution, or transaction mutations.
