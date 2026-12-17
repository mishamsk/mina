import { useCallback, useEffect, useMemo } from "react";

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
  clearHouseholdFlowWidgetSessions,
  getLoadedPageWidgets,
  getLoadedWidgetResourceKeys,
  getWidgetResource,
  getWidgetsSnapshot,
  invalidateWidgetResource,
  setHouseholdFlowWidgetSession,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useHouseholdFlowWidgetSession,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
  widgetStateKey,
} from "@/store";
import { localYearMonth } from "@/utils/date";

import { rankedUniverseChanged } from "./flow-report-refetch";

/** Normalized snapshot key: request fields sorted by name, omitted fields dropped. */
export const householdFlowRequestKey = (
  query: HouseholdFlowReportQuery,
): string =>
  JSON.stringify(
    Object.entries(query)
      .filter(([, value]) => value !== undefined)
      .sort(([left], [right]) => left.localeCompare(right)),
  );

export const householdFlowQueryFromKey = (
  key: string,
): HouseholdFlowReportQuery =>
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

type FlowResources = ReturnType<
  typeof getWidgetsSnapshot
>["resources"]["householdFlow"];

const commitFlowSelection = (
  widgetKey: string,
  config: HouseholdFlowReportQuery,
  dataset: HouseholdFlowDataset,
  anchorDate: string | undefined,
  before: FlowResources,
  sourceKey?: string,
) => {
  const session = getWidgetsSnapshot().householdFlowSessions[widgetKey];
  // A response for a replaced definition leaves the replacement's session alone.
  if (
    session &&
    householdFlowRequestKey(session.config) !== householdFlowRequestKey(config)
  ) {
    return;
  }
  const controls = householdFlowSelectionQuery(
    householdFlowSelectionFromDataset(dataset, { anchor_date: anchorDate }),
  );
  const query = householdFlowWidgetQuery(config, controls);
  const key = householdFlowRequestKey(query);
  const destination = getWidgetResource("householdFlow", key);
  const sourceRefreshed =
    sourceKey !== undefined &&
    getWidgetResource("householdFlow", sourceKey).generation !==
      before[sourceKey]?.generation;
  // Follow the chosen controls, but never publish old totals over a newer read.
  // The accepted key may differ from the requested one after exclusions clear.
  if (
    !destination.loading &&
    destination.generation === (before[key]?.generation ?? 0)
  ) {
    setWidgetResource("householdFlow", key, { dataset });
    // A refresh landed during the request, so the shown response is reread in place.
    if (sourceRefreshed) void loadHouseholdFlow(query);
  }
  setHouseholdFlowWidgetSession(widgetKey, {
    config,
    controls,
    displayed: dataset,
  });
};

/** Reads one request into its shared snapshot; each widget compares the result with what it last displayed. */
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
      apiErrorMessage(result.error),
      generation,
    );
    return;
  }
  setWidgetResource("householdFlow", key, { dataset: result.data }, generation);
};

/** Configuration key of every household flow widget in a loaded page definition, by widget state key. */
const loadedFlowWidgetConfigKeys = (): ReadonlyMap<string, string> =>
  new Map(
    getLoadedPageWidgets().flatMap(({ pageId, widget }) =>
      widget.kind === "flow_report"
        ? [
            [
              widgetStateKey(pageId, widget.id),
              householdFlowRequestKey(widget.config),
            ] as const,
          ]
        : [],
    ),
  );

/**
 * Mutation refresh fan-out: reloads each household flow widget's loaded request and never bootstraps one. Sessions of
 * widgets that a replaced, failed or deleted page definition no longer holds with the same configuration retire.
 */
export const refreshHouseholdFlowWidgets = async (): Promise<void> => {
  const loadedWidgets = loadedFlowWidgetConfigKeys();
  const queries = new Map<string, HouseholdFlowReportQuery>();
  const retired: string[] = [];
  for (const [widgetKey, session] of Object.entries(
    getWidgetsSnapshot().householdFlowSessions,
  )) {
    if (
      loadedWidgets.get(widgetKey) !== householdFlowRequestKey(session.config)
    ) {
      retired.push(widgetKey);
      continue;
    }
    const query = householdFlowWidgetQuery(session.config, session.controls);
    const key = householdFlowRequestKey(query);
    const resource = getWidgetResource("householdFlow", key);
    if (resource.snapshot || resource.loading) {
      queries.set(key, query);
    }
  }
  clearHouseholdFlowWidgetSessions(retired);
  for (const key of getLoadedWidgetResourceKeys("householdFlow")) {
    if (!queries.has(key)) invalidateWidgetResource("householdFlow", key);
  }
  await Promise.all(
    [...queries.values()].map((query) => loadHouseholdFlow(query)),
  );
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
  const sameConfig =
    session !== undefined &&
    householdFlowRequestKey(session.config) === configKey;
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
    async (selection: HouseholdFlowSelection) => {
      const before = getWidgetsSnapshot().resources.householdFlow;
      const result = await fetchHouseholdFlowReport(
        householdFlowWidgetQuery(
          config,
          householdFlowSelectionQuery(selection),
        ),
      );
      return {
        ...result,
        commit: (dataset: HouseholdFlowDataset) =>
          commitFlowSelection(
            widgetKey,
            config,
            dataset,
            selection.anchorDate,
            before,
            requestKey,
          ),
      };
    },
    [config, widgetKey, requestKey],
  );

  // Each widget compares a settled report with the one it last displayed or accepted. A newly opened widget has none,
  // so its saved selection stands as on reload. When the window or CPI disclosure moved under its exclusions, the
  // report controller requests the same selection with none excluded, like any control change; otherwise the report
  // becomes the displayed one.
  const dataset = view.snapshot?.dataset;
  const controls = sameConfig ? session.controls : undefined;
  const displayed = sameConfig ? session.displayed : undefined;
  const changed =
    sameConfig &&
    dataset !== undefined &&
    !view.loading &&
    displayed !== dataset
      ? dataset
      : undefined;
  const staleExclusionReset = useMemo(
    () =>
      changed &&
      displayed &&
      changed.configuration.excluded_contributor_ids.length > 0 &&
      rankedUniverseChanged(displayed, changed)
        ? {
            ...householdFlowSelectionFromDataset(
              changed,
              householdFlowQueryFromKey(requestKey),
            ),
            excludedContributorIds: [],
          }
        : undefined,
    [changed, displayed, requestKey],
  );
  useEffect(() => {
    if (changed && !staleExclusionReset) {
      setHouseholdFlowWidgetSession(widgetKey, {
        config,
        controls,
        displayed: changed,
      });
    }
  }, [changed, config, controls, staleExclusionReset, widgetKey]);

  const retry = () => loadHouseholdFlow(query);

  // Nominal stays available when a Real report fails before any dataset shows its toggle.
  const showNominal = () =>
    setHouseholdFlowWidgetSession(widgetKey, {
      config,
      controls: {
        ...(sameConfig ? session.controls : undefined),
        excluded_contributor_id: [],
        inflation_adjustment: "none",
      },
    });

  return {
    ...view,
    query,
    reportKey: JSON.stringify([widgetKey, configKey]),
    loadSelection,
    retry,
    showNominal,
    staleExclusionReset,
  };
};
