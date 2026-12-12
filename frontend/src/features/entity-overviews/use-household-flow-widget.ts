import { useCallback, useEffect } from "react";

import type {
  HouseholdFlowDataset,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorDetails,
  fetchHouseholdFlowReport,
  householdFlowSelectionFromDataset,
  householdFlowSelectionQuery,
} from "@/api";
import type { HouseholdFlowWidgetSession } from "@/store";
import {
  getWidgetResource,
  getWidgetsSnapshot,
  setHouseholdFlowWidgetSession,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useHouseholdFlowWidgetSession,
  useWidgetResourceView,
} from "@/store";

/** Normalized snapshot key: request fields sorted by name, omitted fields dropped. */
const householdFlowRequestKey = (query: HouseholdFlowReportQuery): string =>
  JSON.stringify(
    Object.entries(query)
      .filter(([, value]) => value !== undefined)
      .sort(([left], [right]) => left.localeCompare(right)),
  );

const householdFlowQueryFromKey = (key: string): HouseholdFlowReportQuery =>
  Object.fromEntries(JSON.parse(key) as [string, unknown][]);

const sameConfig = (
  session: HouseholdFlowWidgetSession | undefined,
  config: HouseholdFlowReportQuery,
): session is HouseholdFlowWidgetSession =>
  session !== undefined &&
  householdFlowRequestKey(session.config) === householdFlowRequestKey(config);

/** The widget's request: its whole configuration overlaid by what its controls changed. */
const householdFlowWidgetQuery = (
  config: HouseholdFlowReportQuery,
  session: HouseholdFlowWidgetSession | undefined,
): HouseholdFlowReportQuery =>
  sameConfig(session, config) && session.controls
    ? { ...config, ...session.controls }
    : config;

const loadHouseholdFlow = async (
  query: HouseholdFlowReportQuery,
): Promise<void> => {
  const key = householdFlowRequestKey(query);
  const generation = setWidgetResourceLoading("householdFlow", key);
  const result = await fetchHouseholdFlowReport(query);
  if (!result.data) {
    setWidgetResourceError(
      "householdFlow",
      key,
      apiErrorDetails(result.error),
      generation,
    );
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
    const query = householdFlowWidgetQuery(session.config, session);
    const key = householdFlowRequestKey(query);
    const resource = getWidgetResource("householdFlow", key);
    if (resource.snapshot || resource.loading) {
      queries.set(key, query);
    }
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
  const configKey = householdFlowRequestKey(config);
  const query = householdFlowWidgetQuery(config, session);
  const requestKey = householdFlowRequestKey(query);
  const view = useWidgetResourceView("householdFlow", requestKey);

  useEffect(() => {
    const widgetConfig = householdFlowQueryFromKey(configKey);
    const current = getWidgetsSnapshot().householdFlowSessions[widgetKey];
    if (!sameConfig(current, widgetConfig)) {
      setHouseholdFlowWidgetSession(widgetKey, {
        config: widgetConfig,
        controls: undefined,
      });
    }
  }, [configKey, widgetKey]);

  useEffect(() => {
    const resource = getWidgetResource("householdFlow", requestKey);
    if (resource.snapshot || resource.loading) {
      return;
    }
    void loadHouseholdFlow(householdFlowQueryFromKey(requestKey));
  }, [requestKey]);

  const loadSelection = useCallback(
    (selection: HouseholdFlowSelection) =>
      fetchHouseholdFlowReport({
        ...config,
        ...householdFlowSelectionQuery(selection),
      }),
    [config],
  );

  const commitDataset = useCallback(
    (dataset: HouseholdFlowDataset) => {
      const controls = householdFlowSelectionQuery(
        householdFlowSelectionFromDataset(dataset),
      );
      setWidgetResource(
        "householdFlow",
        householdFlowRequestKey({ ...config, ...controls }),
        { dataset },
      );
      setHouseholdFlowWidgetSession(widgetKey, { config, controls });
    },
    [config, widgetKey],
  );

  const retry = useCallback(() => loadHouseholdFlow(query), [query]);

  return { ...view, commitDataset, loadSelection, retry };
};
