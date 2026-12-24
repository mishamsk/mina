import { useCallback, useEffect, useEffectEvent, useMemo } from "react";

import type {
  EntityOverviewRequest,
  HouseholdFlowDataset,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorMessage,
  fetchEntityOverview,
  fetchHouseholdFlowReport,
  householdFlowSelectionFromDataset,
  householdFlowSelectionQuery,
} from "@/api";
import type { ResolvedScope } from "@/models/page-definition";
import {
  clearHouseholdFlowWidgetSessions,
  getLoadedPageWidgets,
  getLoadedWidgetResourceKeys,
  getWidgetResource,
  getWidgetsSnapshot,
  type HouseholdFlowSnapshot,
  type HouseholdFlowWidgetSession,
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

/** One flow read: the household or selection report without an entity, otherwise that Category or Tag's overview. */
interface FlowRead {
  readonly entity?: ResolvedScope;
  readonly query: HouseholdFlowReportQuery;
}

const queryEntries = (query: HouseholdFlowReportQuery) =>
  Object.entries(query)
    .filter(([, value]) => value !== undefined)
    .sort(([left], [right]) => left.localeCompare(right));

/** Normalized configuration key: request fields sorted by name, omitted fields dropped. */
export const householdFlowRequestKey = (
  query: HouseholdFlowReportQuery,
): string => JSON.stringify(queryEntries(query));

export const householdFlowQueryFromKey = (
  key: string,
): HouseholdFlowReportQuery =>
  Object.fromEntries(JSON.parse(key) as [string, unknown][]);

/** An entity as `[entity_kind, scope_kind, id or path]`, or null for the household. */
const entityKey = (entity: ResolvedScope | undefined) =>
  entity
    ? [
        entity.entity_kind,
        entity.scope_kind,
        entity.scope_kind === "leaf" ? entity.id : entity.path,
      ]
    : null;

/** Normalized snapshot key of a read: its entity, then its query's defined fields sorted by name. */
export const flowReadKey = ({ entity, query }: FlowRead): string =>
  JSON.stringify([entityKey(entity), ...queryEntries(query)]);

const sameEntity = (
  left: ResolvedScope | undefined,
  right: ResolvedScope | undefined,
): boolean =>
  JSON.stringify(entityKey(left)) === JSON.stringify(entityKey(right));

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

const overviewRequest = (
  entity: ResolvedScope,
): EntityOverviewRequest | undefined => {
  switch (entity.entity_kind) {
    case "category":
    case "tag":
      return entity.scope_kind === "leaf"
        ? {
            entityKind: entity.entity_kind,
            scopeKind: "leaf",
            entityId: entity.id,
          }
        : {
            entityKind: entity.entity_kind,
            scopeKind: "group",
            fqn: entity.path,
          };
  }
  return undefined;
};

/** Fetches one read; an overview is kept as returned, and one naming no Category or Tag the server knows is not found. */
const fetchFlowRead = async ({
  entity,
  query,
}: FlowRead): Promise<{
  readonly data?: HouseholdFlowSnapshot;
  readonly error?: unknown;
  readonly notFound?: boolean;
}> => {
  if (!entity) {
    const result = await fetchHouseholdFlowReport(query);
    return { ...result, data: result.data && { dataset: result.data } };
  }
  const request = overviewRequest(entity);
  if (!request) return { notFound: true };
  const result = await fetchEntityOverview(request, query);
  return { ...result, notFound: result.response?.status === 404 };
};

/** Reads one request into its shared snapshot; each widget compares the result with what it last displayed. */
const loadFlowRead = async (read: FlowRead): Promise<void> => {
  const key = flowReadKey(read);
  const generation = setWidgetResourceLoading("householdFlow", key);
  const result = await fetchFlowRead(read);
  if (result.data) {
    setWidgetResource("householdFlow", key, result.data, generation);
  } else if (result.notFound) {
    const label = read.entity?.entity_kind === "tag" ? "Tag" : "Category";
    setWidgetResourceError(
      "householdFlow",
      key,
      `${label} not found. It may have been deleted, or the URL may point to an unknown id.`,
      generation,
      true,
    );
  } else {
    setWidgetResourceError(
      "householdFlow",
      key,
      apiErrorMessage(result.error),
      generation,
    );
  }
};

/**
 * Overview reads a mounted report or preview shows, with how many show each. Mutation refresh reloads them, and one
 * that no mounted widget shows any more is dropped, so the next visit reads fresh.
 */
const shownOverviews = new Map<string, { read: FlowRead; count: number }>();

/** One shared read: the first mounted consumer loads it, the others wait on it, and each may retry it. */
export const useFlowRead = (read: FlowRead) => {
  const key = flowReadKey(read);
  const view = useWidgetResourceView("householdFlow", key);
  const month = localYearMonth();
  const currentRead = useEffectEvent(() => read);
  const overview = read.entity !== undefined;

  useEffect(() => {
    if (widgetResourceNeedsLoad("householdFlow", key))
      void loadFlowRead(currentRead());
  }, [key, month]);

  useEffect(() => {
    if (!overview) return;
    const shown = shownOverviews.get(key) ?? { read: currentRead(), count: 0 };
    shown.count += 1;
    shownOverviews.set(key, shown);
    return () => {
      shown.count -= 1;
      if (shown.count > 0) return;
      shownOverviews.delete(key);
      invalidateWidgetResource("householdFlow", key);
    };
  }, [key, overview]);

  return { ...view, retry: () => loadFlowRead(read) };
};

/** A read's loaded snapshot, outside React. */
export const loadedFlowRead = (read: FlowRead) =>
  getWidgetResource("householdFlow", flowReadKey(read)).snapshot;

/** Counts entity report visits; each new session of an entity report starts one. */
let flowVisits = 0;

/** Whether a session belongs to this configuration and entity. */
const sessionMatches = (
  session: HouseholdFlowWidgetSession,
  config: HouseholdFlowReportQuery,
  entity: ResolvedScope | undefined,
): boolean =>
  householdFlowRequestKey(session.config) === householdFlowRequestKey(config) &&
  sameEntity(session.entity, entity);

type FlowResources = ReturnType<
  typeof getWidgetsSnapshot
>["resources"]["householdFlow"];

const commitFlowSelection = (
  widgetKey: string,
  config: HouseholdFlowReportQuery,
  entity: ResolvedScope | undefined,
  visit: number | undefined,
  snapshot: HouseholdFlowSnapshot,
  anchorDate: string | undefined,
  before: FlowResources,
  sourceKey?: string,
) => {
  const session = getWidgetsSnapshot().householdFlowSessions[widgetKey];
  // A response for a replaced definition or entity leaves the replacement's session alone, and one an entity report
  // requested in an earlier visit is dropped.
  if (
    session
      ? !sessionMatches(session, config, entity) || session.visit !== visit
      : entity !== undefined
  ) {
    return;
  }
  const controls = householdFlowSelectionQuery(
    householdFlowSelectionFromDataset(snapshot.dataset, {
      anchor_date: anchorDate,
    }),
  );
  const read = { entity, query: householdFlowWidgetQuery(config, controls) };
  const key = flowReadKey(read);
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
    setWidgetResource("householdFlow", key, snapshot);
    // A refresh landed during the request, so the shown response is reread in place.
    if (sourceRefreshed) void loadFlowRead(read);
  }
  setHouseholdFlowWidgetSession(widgetKey, {
    config,
    controls,
    displayed: snapshot.dataset,
    entity,
    visit,
  });
};

/** Configuration key of every flow widget in a loaded page definition, by widget state key. */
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
 * Mutation refresh fan-out: reloads each flow widget's loaded request and every overview a mounted widget shows, and
 * never bootstraps one. Sessions of widgets that a replaced, failed or deleted page definition no longer holds with the
 * same configuration retire.
 */
export const refreshHouseholdFlowWidgets = async (): Promise<void> => {
  const loadedWidgets = loadedFlowWidgetConfigKeys();
  const loaded = new Set(getLoadedWidgetResourceKeys("householdFlow"));
  const reads = new Map<string, FlowRead>();
  const retired: string[] = [];
  const keep = (read: FlowRead) => {
    const key = flowReadKey(read);
    if (loaded.has(key)) reads.set(key, read);
  };
  for (const [widgetKey, session] of Object.entries(
    getWidgetsSnapshot().householdFlowSessions,
  )) {
    if (
      loadedWidgets.get(widgetKey) !== householdFlowRequestKey(session.config)
    ) {
      retired.push(widgetKey);
      continue;
    }
    keep({
      entity: session.entity,
      query: householdFlowWidgetQuery(session.config, session.controls),
    });
  }
  for (const { read } of shownOverviews.values()) keep(read);
  clearHouseholdFlowWidgetSessions(retired);
  for (const key of loaded) {
    if (!reads.has(key)) invalidateWidgetResource("householdFlow", key);
  }
  await Promise.all([...reads.values()].map((read) => loadFlowRead(read)));
};

/**
 * Loads one flow widget's report, for the household or the Category or Tag `entity`. Control changes become session
 * state keyed by `widgetKey`; a reload returns to `config`, and so does a new visit for an entity report.
 */
export const useHouseholdFlowWidget = (
  widgetKey: string,
  config: HouseholdFlowReportQuery,
  entity?: ResolvedScope,
) => {
  const session = useHouseholdFlowWidgetSession(widgetKey);
  const configKey = householdFlowRequestKey(config);
  const sameConfig =
    session !== undefined && sessionMatches(session, config, entity);
  const query = householdFlowWidgetQuery(
    config,
    sameConfig ? session.controls : undefined,
  );
  const visit = sameConfig ? session.visit : undefined;
  const queryKey = householdFlowRequestKey(query);
  const requestKey = flowReadKey({ entity, query });
  const view = useFlowRead({ entity, query });

  // Refresh finds loaded flow widgets through their sessions.
  useEffect(() => {
    if (!sameConfig) {
      setHouseholdFlowWidgetSession(widgetKey, {
        config,
        controls: undefined,
        entity,
        visit: entity ? ++flowVisits : undefined,
      });
    }
  }, [config, entity, sameConfig, widgetKey]);

  // An entity report keeps its selection for the visit only.
  const bound = entity !== undefined;
  useEffect(() => {
    if (!bound) return;
    return () => clearHouseholdFlowWidgetSessions([widgetKey]);
  }, [bound, widgetKey]);

  const loadSelection = useCallback(
    async (selection: HouseholdFlowSelection) => {
      const before = getWidgetsSnapshot().resources.householdFlow;
      const result = await fetchFlowRead({
        entity,
        query: householdFlowWidgetQuery(
          config,
          householdFlowSelectionQuery(selection),
        ),
      });
      return {
        data: result.data?.dataset,
        error: result.error,
        commit: (dataset: HouseholdFlowDataset) =>
          commitFlowSelection(
            widgetKey,
            config,
            entity,
            visit,
            { ...result.data, dataset },
            selection.anchorDate,
            before,
            requestKey,
          ),
      };
    },
    [config, entity, visit, widgetKey, requestKey],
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
              householdFlowQueryFromKey(queryKey),
            ),
            excludedContributorIds: [],
          }
        : undefined,
    [changed, displayed, queryKey],
  );
  useEffect(() => {
    if (changed && !staleExclusionReset) {
      setHouseholdFlowWidgetSession(widgetKey, {
        config,
        controls,
        displayed: changed,
        entity,
        visit,
      });
    }
  }, [
    changed,
    config,
    controls,
    entity,
    staleExclusionReset,
    visit,
    widgetKey,
  ]);

  // Nominal stays available when a Real report fails before any dataset shows its toggle.
  const showNominal = () =>
    setHouseholdFlowWidgetSession(widgetKey, {
      config,
      controls: {
        ...(sameConfig ? session.controls : undefined),
        excluded_contributor_id: [],
        inflation_adjustment: "none",
      },
      entity,
      visit,
    });

  return {
    ...view,
    query,
    reportKey: JSON.stringify([widgetKey, configKey, entityKey(entity)]),
    loadSelection,
    showNominal,
    staleExclusionReset,
  };
};
