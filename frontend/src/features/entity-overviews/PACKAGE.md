# frontend/src/features/entity-overviews

## Purpose

- Owns the shared household and Category/Tag flow-report presentation, the `flow_report` widget kind, and the shared entity overview read.

## Implicit Contracts

- Generated REST datasets own every report value, rank, period, series, filtered total, comparison, sign, and selected trend point; the browser only chooses configuration, formats values, and maps the bounded response into chart props.
- The requested selection determines the shared read key for every load, including Retry and mutation refresh after failure. The displayed dataset retains its own request until that key succeeds. An earlier window keeps its axis and a disabled contributor checklist.
- The `flow_report` widget follows the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets); its controls overlay only the request fields they set, and its dataset comes from the household read or, with a binding, its entity's overview read; a binding missing its URL input shows `MissingScopeNotice`, without a heading.
- Each widget compares a settled result with its own displayed result. Under exclusions, a change of anchor period, inflation disclosure or a session input that its filter reads requests the selection again without them. The first result keeps authored exclusions.
- Each mounted flow report reads the inflation-index readiness on entry and again on `inflationIndexLoadedEvent`; only `ready` and `stale` enable Real, Nominal is never gated, the hint row always reserves the tallest hint's height so readiness never moves the chart, and the CPI line comes only from the displayed dataset's disclosure, including its nullable area and coverage fields.
- Category and Tag reports share the overview dataset keyed by entity and query. Each shows its own skeleton, error and Retry. An entity the server does not know gets a not-found notice without Retry.
- A bound report's session ends on unmount. The last viewer releases the shared overview snapshot and invalidates its pending read. Mutation refresh reloads the selections requested by mounted reports and by household reports no longer on screen.
- General requests retain authored selectors through control changes and refresh. The heading and the details indicator come from the displayed dataset, so a failed refresh keeps its names and amounts together. A report that names a filter of its page carries what that filter reads in its read key, and its details popover takes the filter's label from [page names](../page-names/PACKAGE.md). An unresolved selector fails the whole read, so every displayed selector has a current FQN. Household, selected and entity errors show the API message, or the labelled sentence for a failed variable of the page, and Retry above any kept report, and no skeleton. Without a kept report, a failed Real read also offers Show Nominal.
- The details popover carries `data-hover-preview` until it is pinned, so resting the pointer on the indicator leaves the [global shortcuts](../app-shell/PACKAGE.md) on.
- A report with `reads.period` lays that period's window over every request. The [period hook](../period-control/PACKAGE.md) that gives the window starts the history read when it has no end date. Any other report draws the shared window control inline.
- Null amounts stay null for chart gaps and display as `Unavailable` in cards and hover summaries. The selected trend renders on an explicit layer above the stacks; the hover summary leads with that metric and totals, then uses the same magnitude ordering as the stacks. Contributor labels, checkboxes, signs, and tooltips remain sufficient when series colors repeat.
- Category breakdown links route groups by FQN prefix and leaves by numeric category ID.
- Report semantics are owned by [`docs/household-flow-reporting.md`](../../../../docs/household-flow-reporting.md); page composition is owned by [`docs/webui-design.md`](../../../../docs/webui-design.md).
- The report container’s actual width determines whether the checklist sits beside or below the graph. The count includes only returned series still selected.
- Household selections survive navigation. Bound selections last for one visit. A change of a report's `reads.period` starts a fresh session.

## Boundaries

- Owns: report control state, report loading, shared flow-chart layout, and the entity overview snapshot.
- Does not own: accounting aggregation, report configuration, hierarchy inference beyond link target resolution, or transaction mutations.
