import { useCallback, useEffect } from "react";

import type {
  HouseholdFlowDataset,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorMessage,
  fetchHouseholdFlowReport,
  householdFlowSelectionFromDataset,
  householdFlowSelectionQuery,
} from "@/api";
import {
  getLoadedWidgetResourceKeys,
  getWidgetResource,
  getWidgetsSnapshot,
  invalidateHouseholdFlowRequest,
  setHouseholdFlowWidgetSession,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useHouseholdFlowWidgetSession,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";
import { localYearMonth } from "@/utils/date";

import { fetchFlowReportForDisplayed } from "./flow-report-refetch";

/** Normalized snapshot key: request fields sorted by name, omitted fields dropped. */
const householdFlowRequestKey = (query: HouseholdFlowReportQuery): string =>
  JSON.stringify(
    Object.entries(query)
      .filter(([, value]) => value !== undefined)
      .sort(([left], [right]) => left.localeCompare(right)),
  );

const householdFlowQueryFromKey = (key: string): HouseholdFlowReportQuery =>
  Object.fromEntries(JSON.parse(key) as [string, unknown][]);

/** The widget's request: its whole configuration overlaid by what its controls changed. */
export const householdFlowWidgetQuery = (
  config: HouseholdFlowReportQuery,
  controls?: HouseholdFlowReportQuery,
): HouseholdFlowReportQuery => {
  const query = { ...config, ...controls };
  if (query.inflation_adjustment !== "cpi") {
    delete query.inflation_base_period;
  }
  return query;
};

const commitFlowSelection = (
  widgetKey: string,
  config: HouseholdFlowReportQuery,
  dataset: HouseholdFlowDataset,
  anchorDate?: string,
) => {
  const controls = householdFlowSelectionQuery(
    householdFlowSelectionFromDataset(dataset, { anchor_date: anchorDate }),
  );
  setWidgetResource(
    "householdFlow",
    householdFlowRequestKey(householdFlowWidgetQuery(config, controls)),
    { dataset },
  );
  setHouseholdFlowWidgetSession(widgetKey, { config, controls });
};

const loadHouseholdFlow = async (
  query: HouseholdFlowReportQuery,
): Promise<void> => {
  const key = householdFlowRequestKey(query);
  const generation = setWidgetResourceLoading("householdFlow", key);
  const previous = getWidgetResource("householdFlow", key).snapshot;
  const result = await fetchFlowReportForDisplayed(
    previous?.dataset,
    undefined,
    (selection) =>
      fetchHouseholdFlowReport(
        selection
          ? householdFlowWidgetQuery(
              query,
              householdFlowSelectionQuery(selection),
            )
          : query,
      ),
    (dataset) => dataset,
  );
  if (getWidgetResource("householdFlow", key).generation !== generation) {
    return;
  }
  if (!result.data) {
    setWidgetResourceError(
      "householdFlow",
      key,
      apiErrorMessage(result.error),
      generation,
    );
    return;
  }
  // A changed anchor or CPI disclosure clears exclusions, moving the report to a new request key.
  if (
    previous &&
    previous.dataset.configuration.excluded_contributor_ids.length > 0 &&
    result.data.configuration.excluded_contributor_ids.length === 0
  ) {
    invalidateHouseholdFlowRequest(key);
    for (const [widgetKey, session] of Object.entries(
      getWidgetsSnapshot().householdFlowSessions,
    )) {
      const current = householdFlowWidgetQuery(
        session.config,
        session.controls,
      );
      if (householdFlowRequestKey(current) === key) {
        commitFlowSelection(
          widgetKey,
          session.config,
          result.data,
          query.anchor_date,
        );
      }
    }
    return;
  }
  setWidgetResource("householdFlow", key, { dataset: result.data }, generation);
};

/** Mutation refresh fan-out: reloads each household flow widget's loaded request and never bootstraps one. */
export const refreshHouseholdFlowWidgets = async (): Promise<void> => {
  const queries = new Map<string, HouseholdFlowReportQuery>();
  for (const session of Object.values(
    getWidgetsSnapshot().householdFlowSessions,
  )) {
    const query = householdFlowWidgetQuery(session.config, session.controls);
    const key = householdFlowRequestKey(query);
    const resource = getWidgetResource("householdFlow", key);
    if (resource.snapshot || resource.loading) {
      queries.set(key, query);
    }
  }
  for (const key of getLoadedWidgetResourceKeys("householdFlow")) {
    if (!queries.has(key)) invalidateHouseholdFlowRequest(key);
  }
  await Promise.all([...queries.values()].map(loadHouseholdFlow));
};

/**
 * Loads one household flow widget's report. Control changes become session
 * state keyed by `widgetKey`; a reload returns to `config`.
 */
export const useHouseholdFlowWidget = (
  widgetKey: string,
  config: HouseholdFlowReportQuery,
) => {
  const session = useHouseholdFlowWidgetSession(widgetKey);
  const sameConfig =
    session !== undefined &&
    householdFlowRequestKey(session.config) === householdFlowRequestKey(config);
  const query = householdFlowWidgetQuery(
    config,
    sameConfig ? session.controls : undefined,
  );
  const requestKey = householdFlowRequestKey(query);
  const view = useWidgetResourceView("householdFlow", requestKey);
  const month = localYearMonth();

  // Refresh finds loaded flow widgets through their sessions.
  useEffect(() => {
    if (!sameConfig) {
      setHouseholdFlowWidgetSession(widgetKey, { config, controls: undefined });
    }
  }, [config, sameConfig, widgetKey]);

  useEffect(() => {
    if (!widgetResourceNeedsLoad("householdFlow", requestKey)) {
      return;
    }
    void loadHouseholdFlow(householdFlowQueryFromKey(requestKey));
  }, [requestKey, month]);

  const loadSelection = useCallback(
    (selection: HouseholdFlowSelection) =>
      fetchHouseholdFlowReport(
        householdFlowWidgetQuery(
          config,
          householdFlowSelectionQuery(selection),
        ),
      ),
    [config],
  );

  const commitDataset = useCallback(
    (dataset: HouseholdFlowDataset, selection: HouseholdFlowSelection) =>
      commitFlowSelection(widgetKey, config, dataset, selection.anchorDate),
    [config, widgetKey],
  );

  const retry = () => loadHouseholdFlow(query);

  return { ...view, query, commitDataset, loadSelection, retry };
};
