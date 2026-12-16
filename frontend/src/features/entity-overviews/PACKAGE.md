# frontend/src/features/entity-overviews

## Purpose

- Owns the shared household and Category/Tag flow-report presentation, the `flow_report` widget kind, and the shared entity overview read.

## Implicit Contracts

- Generated REST datasets own every report value, rank, period, series, filtered total, comparison, sign, and selected trend point; the browser only chooses configuration, formats values, and maps the bounded response into chart props.
- Contributor selection is server-applied report configuration. The inline chart deck resets stale selections and disables the previous universe's checklist while a ranked window changes, retains the last successful dataset during refetch and transaction-save refreshes, ignores stale responses, and returns to the last successful configuration after a failed request while preserving that request for Retry. Each widget retries against the dataset the failed request started from. A newer source or destination read takes precedence over a delayed control response. A control response still commits after the report unmounts unless a newer control request for the same report key superseded it, so a household selection survives navigation. The request anchor stays fixed or omitted until the final period changes.
- The `flow_report` widget follows the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets); its controls overlay only the request fields they set, and its dataset comes from the household read or the scoped overview read shared with the header and ledger. The route seeds that read from the flow widget configuration.
- The inflation adjustment is report selection like trend and grain: it starts a new ranked universe, and a refetch that returns a changed effective anchor period or inflation disclosure while contributors are excluded is repeated once with none excluded (`fetchFlowReportForDisplayed`). A household snapshot loaded in an earlier local month is no basis for that reset, so saved exclusions apply as on reload.
- Each mounted flow report reads the inflation-index readiness on entry and again on `inflationIndexLoadedEvent`, which also refetches a mounted Category or Tag report; only `ready` and `stale` enable Real, Nominal is never gated, the hint row always reserves the tallest hint's height so readiness never moves the chart, and captions come only from the displayed dataset's disclosure, including its nullable area and coverage fields.
- On Category and Tag pages, Retry, transaction saves and index loads restart the overview read even after an initial failure. With a retained report they hide the previous alert immediately. Chart controls update only the dataset. When a page refresh had already failed as a chart request started, that request's success reruns the page refresh for the new selection, and only that refresh's success clears the alert; a page refresh that fails while a chart request is in flight keeps its alert and Retry.
- A failed household flow read shows "Household flow could not be refreshed." with the API message and Retry above any kept report, and no skeleton. Without a kept report, a failed Real read also offers Show Nominal.
- The range slider reads global accounting-history bounds on mount, after entry saves and when the local month changes. Until a read succeeds it spans the visible report window; a failed read keeps the last bounds and offers an inline retry. A drag keeps its draft until Radix commits on release, and a step that the 24-month limit clamps back to the current window changes nothing.
- Null amounts stay null for chart gaps and display as `Unavailable` in cards and hover summaries. The selected trend renders on an explicit layer above the stacks; the hover summary leads with that metric and totals, then uses the same magnitude ordering as the stacks. Contributor labels, checkboxes, signs, and tooltips remain sufficient when series colors repeat.
- Category breakdown links route groups by FQN prefix and leaves by numeric category ID.
- Report semantics are owned by [`docs/household-flow-reporting.md`](../../../../docs/household-flow-reporting.md); page composition is owned by [`docs/webui-design.md`](../../../../docs/webui-design.md).
- The report container’s actual width determines whether the checklist sits beside or below the graph. The count includes only returned series still selected.
- Household report controls survive unchanged definitions. A changed configuration resets that widget’s session. Mutation refresh drops superseded request snapshots and reloads the current ones; it retires sessions whose widget no loaded page definition still holds with the same configuration.

## Boundaries

- Owns: report control state, report loading, shared flow-chart layout, and the entity overview snapshot.
- Does not own: accounting aggregation, report configuration, hierarchy inference beyond link target resolution, or transaction mutations.
