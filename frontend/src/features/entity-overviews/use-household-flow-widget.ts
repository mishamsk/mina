import { useEffectEvent, useLayoutEffect, useRef } from "react";

import type {
  EntityOverviewRequest,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorMessage,
  fetchEntityOverview,
  fetchHouseholdFlowReport,
  householdFlowSelectionQuery,
} from "@/api";
import {
  getPageNames,
  type NamesRead,
  namesRead,
  type PageNames,
  usePageNames,
} from "@/features/page-names";
import { periodWindow, usePeriodWindow } from "@/features/period-control";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import {
  clearHouseholdFlowWidgetSessions,
  getPagesSnapshot,
  getWidgetResource,
  getWidgetsSnapshot,
  type HouseholdFlowSnapshot,
  type HouseholdFlowWidgetSession,
  invalidateWidgetResource,
  pageReadKey,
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

/**
 * One flow read: the household or selection report without an entity, otherwise that Category or Tag's overview. The
 * page is there for a report that names one of its filters, with what that filter reads.
 */
interface FlowRead {
  readonly entity: ResolvedScope | undefined;
  readonly query: HouseholdFlowReportQuery;
  readonly page: NamesRead | undefined;
}

const filterNamesRead = (
  names: PageNames,
  { filter }: HouseholdFlowReportQuery,
) => (filter ? namesRead(names, [filter]) : undefined);

const queryEntries = (query: HouseholdFlowReportQuery) =>
  Object.entries(query)
    .filter(([, value]) => value !== undefined)
    .sort(([left], [right]) => left.localeCompare(right));

/** Normalized configuration key: request fields sorted by name, omitted fields dropped. */
export const householdFlowRequestKey = (
  query: HouseholdFlowReportQuery,
): string => JSON.stringify(queryEntries(query));

/** An entity as `[entity_kind, scope_kind, id or path]`, or null for the household. */
const entityKey = (entity: ResolvedScope | undefined) =>
  entity
    ? [
        entity.entity_kind,
        entity.scope_kind,
        entity.scope_kind === "leaf" ? entity.id : entity.path,
      ]
    : null;

/** Normalized snapshot key of a read: its entity, the page it reads names of, then its query's defined fields sorted by name. */
const flowReadKey = ({ entity, page, query }: FlowRead): string =>
  JSON.stringify([entityKey(entity), page ?? null, ...queryEntries(query)]);

const sameEntity = (
  left: ResolvedScope | undefined,
  right: ResolvedScope | undefined,
): boolean =>
  JSON.stringify(entityKey(left)) === JSON.stringify(entityKey(right));

/** What a report is defined by: its configuration and the variables its filter reads. */
const definitionKey = (
  config: HouseholdFlowReportQuery,
  variables: NamesRead["variables"] | undefined,
): string => JSON.stringify([queryEntries(config), variables ?? null]);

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

/** Fetches one read; an overview naming no Category or Tag the server knows is not found. */
const fetchFlowRead = async ({
  entity,
  page,
  query,
}: FlowRead): Promise<{
  readonly data?: HouseholdFlowSnapshot;
  readonly error?: unknown;
  readonly notFound?: boolean;
}> => {
  if (!entity) {
    const result = await fetchHouseholdFlowReport({
      ...query,
      page_id: page?.id,
      input: page?.inputs,
    });
    return { ...result, data: result.data && { dataset: result.data } };
  }
  const request = overviewRequest(entity);
  if (!request) return { notFound: true };
  const result = await fetchEntityOverview(request, query);
  return {
    data: result.data && { dataset: result.data.dataset },
    error: result.error,
    notFound: result.response?.status === 404,
  };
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

/** Release a bound snapshot with its last viewer so each visit starts fresh. */
const shownOverviews = new Map<string, number>();

/** One shared read: the first mounted consumer loads it, the others wait on it, and each may retry it. */
const useFlowRead = (read: FlowRead, enabled: boolean) => {
  const key = flowReadKey(read);
  const view = useWidgetResourceView("householdFlow", key);
  const month = localYearMonth();
  const currentRead = useEffectEvent(() => read);
  const overview = enabled && read.entity !== undefined;

  const previous = useRef<string>(undefined);
  useLayoutEffect(() => {
    if (!enabled) return;
    const changed = previous.current !== undefined && previous.current !== key;
    previous.current = key;
    if (
      widgetResourceNeedsLoad("householdFlow", key) ||
      (changed && !getWidgetResource("householdFlow", key).loading)
    )
      void loadFlowRead(currentRead());
  }, [key, month, enabled]);

  useLayoutEffect(() => {
    if (!overview) return;
    shownOverviews.set(key, (shownOverviews.get(key) ?? 0) + 1);
    return () => {
      const remaining = (shownOverviews.get(key) ?? 1) - 1;
      if (remaining > 0) {
        shownOverviews.set(key, remaining);
        return;
      }
      shownOverviews.delete(key);
      invalidateWidgetResource("householdFlow", key);
    };
  }, [key, overview]);

  return { ...view, retry: () => loadFlowRead(read) };
};

type WindowQuery = NonNullable<ReturnType<typeof periodWindow>>;

/** Apply the same ranking and trend rules to an inline change and to a resolved control. */
const changeWindow = (
  config: HouseholdFlowReportQuery,
  previous: HouseholdFlowReportQuery,
  next: HouseholdFlowReportQuery,
) => {
  const grain = next.grain ?? "month";
  const changedGrain = grain !== (previous.grain ?? "month");
  if (
    !changedGrain &&
    previous.period_count === next.period_count &&
    previous.anchor_date === next.anchor_date
  )
    return next;
  return {
    ...next,
    excluded_contributor_id: [],
    trend: changedGrain
      ? (config.trend ??
        (grain === "month" ? "rolling_average" : "rolling_sum"))
      : next.trend,
  };
};

const requestFor = (
  config: HouseholdFlowReportQuery,
  session: HouseholdFlowWidgetSession | undefined,
  window: WindowQuery | undefined,
) => {
  const request = session?.request ?? config;
  if (!window) return request;
  const next = { ...request, ...window };
  return session ? changeWindow(config, request, next) : next;
};

/** Refresh the requested selections, including failed first reads. */
export const refreshHouseholdFlowWidgets = async (): Promise<void> => {
  const reads = new Map<string, FlowRead>();
  const retired: string[] = [];
  for (const [widgetKey, session] of Object.entries(
    getWidgetsSnapshot().householdFlowSessions,
  )) {
    if (!getPagesSnapshot().records[pageReadKey(session.pageRead)]?.record) {
      retired.push(widgetKey);
      continue;
    }
    const window = session.period
      ? periodWindow(session.pageRead, session.period)
      : undefined;
    if (session.period && !window) continue;
    const query = requestFor(session.config, session, window);
    if (
      householdFlowRequestKey(query) !==
      householdFlowRequestKey(session.request)
    )
      setHouseholdFlowWidgetSession(widgetKey, { ...session, request: query });
    const read = {
      entity: session.entity,
      query,
      page: filterNamesRead(getPageNames(session.pageRead), query),
    };
    reads.set(flowReadKey(read), read);
  }
  clearHouseholdFlowWidgetSessions(retired);
  for (const key of Object.keys(getWidgetsSnapshot().resources.householdFlow)) {
    if (!reads.has(key)) invalidateWidgetResource("householdFlow", key);
  }
  await Promise.all([...reads.values()].map(loadFlowRead));
};

/** Every selection is a keyed read. Only that key can replace the session's displayed result. */
export const useHouseholdFlowWidget = (
  pageRead: PageRead,
  widgetId: string,
  config: HouseholdFlowReportQuery,
  entity?: ResolvedScope,
) => {
  const widgetKey = widgetStateKey(pageRead, widgetId);
  const binding = usePeriodWindow(pageRead);
  const { period, window, waiting } = binding;
  const stored = useHouseholdFlowWidgetSession(widgetKey);
  const page = filterNamesRead(usePageNames(pageRead), config);
  const session =
    stored &&
    stored.period === period &&
    sameEntity(stored.entity, entity) &&
    definitionKey(stored.config, stored.variables) ===
      definitionKey(config, page?.variables)
      ? stored
      : undefined;
  const query = requestFor(config, session, window);
  const read = { entity, page, query };
  const key = flowReadKey(read);
  const view = useFlowRead(read, !waiting);
  const displayed = session?.displayed;
  const variables = page?.variables;
  const inputs = page && JSON.stringify(page.inputs);
  const select = (request: HouseholdFlowReportQuery) => {
    if (
      view.errorMessage &&
      flowReadKey({ entity, page, query: request }) === key
    ) {
      void view.retry();
      return;
    }
    setHouseholdFlowWidgetSession(widgetKey, {
      pageRead,
      config,
      variables,
      entity,
      period,
      request,
      displayed,
    });
  };

  // Read the live generation after useFlowRead starts any load for this selection.
  useLayoutEffect(() => {
    if (waiting) return;
    const resource = getWidgetResource("householdFlow", key);
    const dataset = resource.snapshot?.dataset;
    const current = {
      pageRead,
      config,
      variables,
      entity,
      period,
      request: query,
      displayed,
    };
    if (
      dataset &&
      !resource.loading &&
      !resource.errorMessage &&
      displayed?.dataset !== dataset
    ) {
      if (
        displayed &&
        dataset.configuration.excluded_contributor_ids.length &&
        (displayed.inputs !== inputs ||
          rankedUniverseChanged(displayed.dataset, dataset))
      ) {
        setHouseholdFlowWidgetSession(widgetKey, {
          ...current,
          request: { ...query, excluded_contributor_id: [] },
        });
      } else {
        setHouseholdFlowWidgetSession(widgetKey, {
          ...current,
          displayed: { dataset, request: query, inputs },
        });
      }
    } else if (
      !session ||
      householdFlowRequestKey(session.request) !==
        householdFlowRequestKey(query)
    ) {
      setHouseholdFlowWidgetSession(widgetKey, current);
    }
  }, [
    pageRead,
    config,
    displayed,
    entity,
    inputs,
    key,
    period,
    query,
    session,
    variables,
    view.snapshot,
    view.loading,
    view.errorMessage,
    waiting,
    widgetKey,
  ]);

  const bound = entity !== undefined;
  useLayoutEffect(() => {
    if (bound) return () => clearHouseholdFlowWidgetSessions([widgetKey]);
  }, [bound, widgetKey]);

  const loadSelection = (
    previous: HouseholdFlowSelection,
    selection: HouseholdFlowSelection,
  ) => {
    const next = householdFlowWidgetQuery(
      config,
      householdFlowSelectionQuery(selection),
    );
    select(
      window
        ? { ...next, ...window }
        : changeWindow(config, householdFlowSelectionQuery(previous), next),
    );
  };
  return {
    ...view,
    query,
    displayed: waiting ? undefined : displayed,
    following: period !== undefined,
    loadSelection,
    errorMessage: waiting ? binding.errorMessage : view.errorMessage,
    notFound: !waiting && view.notFound,
    retry: waiting ? binding.retry : view.retry,
    canShowNominal:
      !waiting && !displayed && query.inflation_adjustment === "cpi",
    showNominal: () =>
      select({
        ...query,
        excluded_contributor_id: [],
        inflation_adjustment: "none",
        inflation_base_period: undefined,
      }),
  };
};
