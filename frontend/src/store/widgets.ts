import {
  useCallback,
  useEffectEvent,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type {
  Account,
  AccountBalance,
  AccountingHistoryRange,
  Category,
  GroupState,
  HouseholdFlowDataset,
  HouseholdFlowReportQuery,
  Member,
  PageDefinition,
  PageVariable,
  PageWidget,
  PeriodControlWidgetConfig,
  RecurringDefinition,
  SqlWidgetResult,
  Tag,
  Transaction,
  TransactionMonthTotalsResponse,
  TransactionTemplate,
  WidgetFigures,
} from "@/api";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import { localYearMonth } from "@/utils/date";

import { pageReadKey, usePagesStore } from "./page-definitions";
import { createSelectors } from "./selectors";

export interface BalanceRow {
  readonly account: Account;
  readonly balance: AccountBalance;
}

export interface BalancesSnapshot {
  readonly balanceRows: readonly BalanceRow[];
}

/** A report or the dataset from an entity overview. */
export interface HouseholdFlowSnapshot {
  readonly dataset: HouseholdFlowDataset;
}

export interface MonthPulseSnapshot {
  readonly month: string;
  readonly monthTotals: TransactionMonthTotalsResponse;
}

export interface TransactionListSnapshot {
  readonly generation: number;
  readonly listKey: string;
  readonly offset: number;
  readonly totalCount: number;
  readonly transactions: readonly Transaction[];
}

interface ListSnapshots {
  readonly accounts: {
    readonly accounts: readonly Account[];
    readonly balances: readonly AccountBalance[];
    readonly groups: readonly GroupState[];
  };
  readonly recurring: { readonly definitions: readonly RecurringDefinition[] };
  readonly templates: {
    readonly templates: readonly TransactionTemplate[];
    readonly mutationVersion: number;
  };
  readonly categories: {
    readonly categories: readonly Category[];
    readonly groups: readonly GroupState[];
  };
  readonly members: { readonly members: readonly Member[] };
  readonly tags: {
    readonly tags: readonly Tag[];
    readonly groups: readonly GroupState[];
  };
}
type ListKind = keyof ListSnapshots | "transactionList";
const listKinds: readonly ListKind[] = [
  "accounts",
  "categories",
  "members",
  "recurring",
  "tags",
  "templates",
];

interface WidgetSnapshots extends ListSnapshots {
  readonly historyRange: AccountingHistoryRange;
  readonly balances: BalancesSnapshot;
  readonly figures: WidgetFigures | null;
  readonly householdFlow: HouseholdFlowSnapshot;
  readonly monthPulse: MonthPulseSnapshot;
  readonly sql: SqlWidgetResult | null;
  readonly transactionList: TransactionListSnapshot;
}

/** A kind of fetched widget data; each kind keys its snapshots by normalized request params. */
export type WidgetResourceKind = keyof WidgetSnapshots;

export interface WidgetResource<TSnapshot> {
  readonly errorMessage: string | undefined;
  readonly generation: number;
  readonly mounted?: {
    readonly count: number;
    readonly reload: () => Promise<void>;
  };
  readonly loadedMonth: string | undefined;
  readonly loading: boolean;
  /** The failed read named nothing the server knows, so retrying cannot help. */
  readonly notFound: boolean;
  readonly snapshot: TSnapshot | undefined;
}

/** Flow report session state for one page widget: its definition, its entity and the person's control changes. */
export interface HouseholdFlowWidgetSession {
  readonly pageRead: PageRead;
  /** The configuration and the variables its filter reads. A report defined another way starts a new session. */
  readonly config: HouseholdFlowReportQuery;
  readonly variables?: readonly PageVariable[];
  readonly period?: string;
  readonly entity?: ResolvedScope;
  /** The last request, including a pending or failed selection, and the result on screen with its own request. */
  readonly request: HouseholdFlowReportQuery;
  readonly displayed?: {
    readonly dataset: HouseholdFlowDataset;
    readonly request: HouseholdFlowReportQuery;
    /** The session inputs its filter read. */
    readonly inputs?: string;
  };
}

type WidgetResources = {
  readonly [TKind in WidgetResourceKind]: Readonly<
    Record<string, WidgetResource<WidgetSnapshots[TKind]>>
  >;
};

export interface WidgetControlSession {
  readonly pageRead: PageRead;
  readonly widgetId: string;
  readonly entry: string;
  readonly entity: string | undefined;
  readonly token: symbol;
  readonly params: URLSearchParams;
}

interface WidgetsState {
  /** What orders every transaction read against the writes: a write without an answer, then the reads its refresh starts. */
  readonly transactionWrites: {
    readonly sending: number;
    /** The newest generation when the latest refresh of transaction lists started. */
    readonly refreshedAt: number;
  };
  readonly periods: Readonly<Record<string, PeriodControlWidgetConfig>>;
  /** What input controls set for the session: the text of a value by variable ID, for each page read. */
  readonly inputs: Readonly<Record<string, Readonly<Record<string, string>>>>;
  readonly controlSessions: Readonly<Record<string, WidgetControlSession>>;
  readonly householdFlowSessions: Readonly<
    Record<string, HouseholdFlowWidgetSession>
  >;
  readonly resources: WidgetResources;
}

const initialWidgetsState: WidgetsState = {
  transactionWrites: { sending: 0, refreshedAt: 0 },
  periods: {},
  inputs: {},
  controlSessions: {},
  householdFlowSessions: {},
  resources: {
    accounts: {},
    balances: {},
    recurring: {},
    templates: {},
    categories: {},
    members: {},
    tags: {},
    figures: {},
    historyRange: {},
    householdFlow: {},
    monthPulse: {},
    sql: {},
    transactionList: {},
  },
};

const widgetsStore = create<WidgetsState>()(
  devtools(() => initialWidgetsState, { name: "WidgetsStore" }),
);

export const useWidgetsStore = createSelectors(widgetsStore);

let nextGeneration = 0;

const emptyWidgetResource: WidgetResource<never> = {
  errorMessage: undefined,
  generation: 0,
  loadedMonth: undefined,
  loading: false,
  notFound: false,
  snapshot: undefined,
};

/** Widget sessions follow the definition view across entities. */
export const widgetStateKey = (
  { page_id, view }: PageRead,
  widgetId: string,
): string => JSON.stringify({ page_id, view, widgetId });

export const getWidgetsSnapshot = (): WidgetsState => widgetsStore.getState();

export const setPeriodWindow = (
  pageRead: PageRead,
  widgetId: string,
  window: PeriodControlWidgetConfig,
) => {
  const key = widgetStateKey(pageRead, widgetId);
  widgetsStore.setState(
    (state) => ({
      periods: { ...state.periods, [key]: window },
    }),
    false,
    "WidgetsStore/setPeriodWindow",
  );
};

/** Sets one page value for the session. Without a value the page's own returns. */
export const setPageInput = (
  pageRead: PageRead,
  variable: string,
  value: string | undefined,
) => {
  const key = pageReadKey(pageRead);
  widgetsStore.setState(
    (state) => {
      const values = { ...state.inputs[key] };
      if (value === undefined) delete values[variable];
      else values[variable] = value;
      return { inputs: { ...state.inputs, [key]: values } };
    },
    false,
    "WidgetsStore/setPageInput",
  );
};

const inputSource = (definition: PageDefinition | undefined, id: string) =>
  JSON.stringify([
    definition?.variables?.find((variable) => variable.id === id),
    definition?.widgets.filter(
      (widget) => widget.kind === "input" && widget.config.variable === id,
    ),
  ]);

const reportSource = (widget: PageWidget) =>
  JSON.stringify([
    widget.kind,
    widget.config,
    "reads" in widget ? widget.reads : undefined,
  ]);

// A definition may change while its widgets are unmounted. A report follows its own config and binding,
// while a control resets for any change to its entry, and an input also for a change to its variable. Changing a control
// alone preserves report sessions.
usePagesStore.subscribe(({ records }, previous) => {
  for (const [readKey, view] of Object.entries(records)) {
    const before = previous.records[readKey];
    if (!before?.pageRead || view === before || (!view.missing && !view.record))
      continue;
    const entries = new Map(
      view.record?.definition.widgets.map((widget) => [widget.id, widget]),
    );
    const { inputs, periods, householdFlowSessions } = getWidgetsSnapshot();
    for (const id of Object.keys(inputs[readKey] ?? {})) {
      if (
        inputSource(before.record?.definition, id) !==
        inputSource(view.record?.definition, id)
      )
        setPageInput(before.pageRead, id, undefined);
    }
    const retired: string[] = [];
    for (const widget of before.record?.definition.widgets ?? []) {
      const key = widgetStateKey(before.pageRead, widget.id);
      const next = entries.get(widget.id);
      if (periods[key] && JSON.stringify(widget) !== JSON.stringify(next)) {
        widgetsStore.setState(
          (state) => {
            const periods = { ...state.periods };
            delete periods[key];
            return { periods };
          },
          false,
          "WidgetsStore/clearPeriodWindow",
        );
      }
      if (
        householdFlowSessions[key] &&
        (!next || reportSource(next) !== reportSource(widget))
      )
        retired.push(key);
    }
    clearHouseholdFlowWidgetSessions(retired);
  }
});

export const setWidgetControlSession = (
  key: string,
  session: WidgetControlSession | undefined,
): void => {
  widgetsStore.setState(
    (state) => {
      const controlSessions = { ...state.controlSessions };
      if (session) controlSessions[key] = session;
      else delete controlSessions[key];
      return { controlSessions };
    },
    false,
    "WidgetsStore/setWidgetControlSession",
  );
};

export const getWidgetResource = <TKind extends WidgetResourceKind>(
  kind: TKind,
  key: string,
): WidgetResource<WidgetSnapshots[TKind]> =>
  widgetsStore.getState().resources[kind][key] ?? emptyWidgetResource;

/** Whether a mounting widget must load: nothing is loaded or loading for the key, or its snapshot was loaded in an earlier local month. */
export const widgetResourceNeedsLoad = (
  kind: WidgetResourceKind,
  key: string,
): boolean => {
  const resource = getWidgetResource(kind, key);
  return !resource.loading && resource.loadedMonth !== localYearMonth();
};

/** Keys of one kind that hold a snapshot or have a load in flight. */
export const getLoadedWidgetResourceKeys = (
  kind: WidgetResourceKind,
): readonly string[] =>
  Object.entries<WidgetResource<unknown>>(
    widgetsStore.getState().resources[kind],
  ).flatMap(([key, resource]) =>
    resource.snapshot || resource.loading ? [key] : [],
  );

export const useWidgetResourceView = <TKind extends WidgetResourceKind>(
  kind: TKind,
  key: string,
) =>
  useWidgetsStore(
    useShallow((state) => {
      const resource: WidgetResource<WidgetSnapshots[TKind]> =
        state.resources[kind][key] ?? emptyWidgetResource;
      return {
        errorMessage: resource.errorMessage,
        loading: resource.loading,
        notFound: resource.notFound,
        snapshot: resource.snapshot,
      };
    }),
  );

const updateWidgetResource = <TKind extends WidgetResourceKind>(
  kind: TKind,
  key: string,
  update: (
    resource: WidgetResource<WidgetSnapshots[TKind]>,
  ) => WidgetResource<WidgetSnapshots[TKind]> | undefined,
  action: string,
): void => {
  widgetsStore.setState(
    (state) => {
      const next = update(state.resources[kind][key] ?? emptyWidgetResource);
      if (!next) {
        return state;
      }
      return {
        resources: {
          ...state.resources,
          [kind]: { ...state.resources[kind], [key]: next },
        },
      };
    },
    false,
    `WidgetsStore/${action}`,
  );
};

/** Starts a load for one snapshot key and returns its generation; only the latest generation may commit. */
export const setWidgetResourceLoading = (
  kind: WidgetResourceKind,
  key: string,
): number => {
  const generation = ++nextGeneration;
  updateWidgetResource(
    kind,
    key,
    (resource) => ({
      ...resource,
      errorMessage: undefined,
      generation,
      loading: true,
      notFound: false,
    }),
    "setWidgetResourceLoading",
  );
  return generation;
};

/** Commits a snapshot; a `generation` that a newer load superseded is ignored, and an omitted one supersedes every pending load. */
export const setWidgetResource = <TKind extends WidgetResourceKind>(
  kind: TKind,
  key: string,
  snapshot: WidgetSnapshots[TKind],
  generation?: number,
): void => {
  updateWidgetResource(
    kind,
    key,
    (resource) =>
      generation !== undefined && generation !== resource.generation
        ? undefined
        : {
            ...resource,
            errorMessage: undefined,
            generation: generation ?? ++nextGeneration,
            loadedMonth: localYearMonth(),
            loading: false,
            notFound: false,
            snapshot,
          },
    "setWidgetResource",
  );
};

/** Records a failed load beside any retained snapshot unless a newer load superseded it. */
export const setWidgetResourceError = (
  kind: WidgetResourceKind,
  key: string,
  errorMessage: string,
  generation: number,
  notFound = false,
): void => {
  updateWidgetResource(
    kind,
    key,
    (resource) =>
      generation !== resource.generation
        ? undefined
        : { ...resource, errorMessage, loading: false, notFound },
    "setWidgetResourceError",
  );
};

export const useHouseholdFlowWidgetSession = (
  widgetKey: string,
): HouseholdFlowWidgetSession | undefined =>
  useWidgetsStore((state) => state.householdFlowSessions[widgetKey]);

export const setHouseholdFlowWidgetSession = (
  widgetKey: string,
  session: HouseholdFlowWidgetSession,
): void => {
  widgetsStore.setState(
    (state) => ({
      householdFlowSessions: {
        ...state.householdFlowSessions,
        [widgetKey]: session,
      },
    }),
    false,
    "WidgetsStore/setHouseholdFlowWidgetSession",
  );
};
/** Drops household flow session state for widgets that no loaded page definition still holds. */
export const clearHouseholdFlowWidgetSessions = (
  widgetKeys: readonly string[],
): void => {
  if (widgetKeys.length === 0) return;
  widgetsStore.setState(
    (state) => ({
      householdFlowSessions: Object.fromEntries(
        Object.entries(state.householdFlowSessions).filter(
          ([widgetKey]) => !widgetKeys.includes(widgetKey),
        ),
      ),
    }),
    false,
    "WidgetsStore/clearHouseholdFlowWidgetSessions",
  );
};

/** Drops a superseded or retired request without allowing an earlier load to republish it. */
export const invalidateWidgetResource = (
  kind: WidgetResourceKind,
  key: string,
): void => {
  widgetsStore.setState(
    (state) => {
      const entries = { ...state.resources[kind] };
      delete entries[key];
      return { resources: { ...state.resources, [kind]: entries } };
    },
    false,
    "WidgetsStore/invalidateWidgetResource",
  );
};

/** Counts one mounted reader of the key, whose `reload` answers refreshes, until the returned cleanup runs. */
export const mountWidgetResource = (
  kind: WidgetResourceKind,
  key: string,
  reload: () => Promise<void>,
): (() => void) => {
  updateWidgetResource(
    kind,
    key,
    (entry) => ({
      ...entry,
      mounted: { count: (entry.mounted?.count ?? 0) + 1, reload },
    }),
    "mountWidgetResource",
  );
  return () =>
    updateWidgetResource(
      kind,
      key,
      (entry) => {
        const mounted = entry.mounted;
        if (!mounted) return;
        return {
          ...entry,
          mounted:
            mounted.count === 1
              ? undefined
              : { ...mounted, count: mounted.count - 1 },
        };
      },
      "unmountWidgetResource",
    );
};

/** Start a newer read of one mounted list, even when a read is pending. */
export const refreshListResource = (kind: ListKind, key: string) =>
  getWidgetResource(kind, key).mounted?.reload();

export const retryListResource = (kind: ListKind, key: string) => {
  if (!getWidgetResource(kind, key).loading)
    void refreshListResource(kind, key);
};

const updateTransactionWrites = (
  update: (
    writes: WidgetsState["transactionWrites"],
  ) => Partial<WidgetsState["transactionWrites"]>,
  action: string,
): void =>
  widgetsStore.setState(
    ({ transactionWrites }) => ({
      transactionWrites: { ...transactionWrites, ...update(transactionWrites) },
    }),
    false,
    `WidgetsStore/${action}`,
  );

/** Sends a write that can move a definition's next occurrence. The caller starts the refresh as soon as it is answered. */
export const sendDefinitionWrite = async <T>(
  send: () => Promise<T>,
): Promise<T> => {
  updateTransactionWrites(
    ({ sending }) => ({ sending: sending + 1 }),
    "sendDefinitionWrite",
  );
  try {
    return await send();
  } finally {
    updateTransactionWrites(
      ({ sending }) => ({ sending: sending - 1 }),
      "answerDefinitionWrite",
    );
  }
};

/** Whether the read of this generation started after the last write was answered, so its rows still name each definition's next occurrence. */
export const useReadAfterTransactionWrites = (
  generation: number | undefined,
): boolean =>
  useWidgetsStore(
    ({ transactionWrites: { sending, refreshedAt } }) =>
      generation !== undefined && sending === 0 && generation > refreshedAt,
  );

/** Refresh every mounted key, including failed reads, and retire the rest. */
export const refreshWidgetResources = async (
  kinds: readonly WidgetResourceKind[],
): Promise<void> => {
  if (kinds.includes("transactionList"))
    updateTransactionWrites(
      () => ({ refreshedAt: nextGeneration }),
      "refreshTransactionLists",
    );
  const reads: Promise<void>[] = [];
  for (const kind of kinds) {
    for (const key of Object.keys(getWidgetsSnapshot().resources[kind])) {
      const read = getWidgetResource(kind, key).mounted?.reload();
      if (read) reads.push(read);
      else invalidateWidgetResource(kind, key);
    }
  }
  await Promise.all(reads);
};

export const refreshManagementLists = () => refreshWidgetResources(listKinds);

const readList = async <K extends ListKind>(
  kind: K,
  key: string,
  fetchSnapshot: (generation: number) => Promise<WidgetSnapshots[K]>,
) => {
  const generation = setWidgetResourceLoading(kind, key);
  try {
    setWidgetResource(kind, key, await fetchSnapshot(generation), generation);
  } catch (error) {
    setWidgetResourceError(
      kind,
      key,
      error instanceof Error ? error.message : String(error),
      generation,
    );
  }
};

/** Count the requested key independently of the rows this instance keeps on screen. */
export const useListResource = <K extends ListKind>(
  kind: K,
  key: string,
  fetchSnapshot: (generation: number) => Promise<WidgetSnapshots[K]>,
  hasRows: (snapshot: WidgetSnapshots[K]) => boolean,
  enabled = true,
  options?: { pending?: boolean; forceOnMount?: boolean },
) => {
  const resource: WidgetResource<WidgetSnapshots[K]> = useWidgetsStore(
    useShallow((state) =>
      enabled
        ? (state.resources[kind][key] ?? emptyWidgetResource)
        : emptyWidgetResource,
    ),
  );
  const current = useRef<string | undefined>(undefined);
  const getRead = useEffectEvent(() => ({
    fetchSnapshot,
    force: options?.forceOnMount,
  }));
  useLayoutEffect(() => {
    current.current = key;
    if (!enabled)
      return () => {
        current.current = undefined;
      };
    const { fetchSnapshot: fetch, force } = getRead();
    const reload = () => readList(kind, key, fetch);
    const unmount = mountWidgetResource(kind, key, reload);
    if (force || !getWidgetResource(kind, key).loading) void reload();
    return () => {
      current.current = undefined;
      unmount();
    };
  }, [kind, key, enabled]);

  // A held result can paint on entry, but only the read for this visit can settle it.
  const [visit, setVisit] = useState({ key, enabled, before: resource });
  const entering = visit.key !== key || visit.enabled !== enabled;
  if (entering) setVisit({ key, enabled, before: resource });
  const loading =
    options?.pending ||
    (enabled && (entering || visit.before === resource || resource.loading));
  const errorMessage = enabled && !loading ? resource.errorMessage : undefined;
  const held = useMemo(
    () =>
      enabled && resource.snapshot ? { ...resource.snapshot, key } : undefined,
    [enabled, resource.snapshot, key],
  );
  const [last, setLast] = useState<typeof held>();
  const rows = held && hasRows(held) ? held : undefined;
  if (!loading && last !== rows) setLast(rows);
  const snapshot = loading ? (held ?? last) : errorMessage ? rows : held;

  const retry = useCallback(() => retryListResource(kind, key), [kind, key]);
  // Another write may have superseded the refresh this action awaited.
  const whenSettled = useCallback(
    (apply: () => void, onLeave?: () => void) => {
      if (current.current !== key) return onLeave?.();
      if (!enabled || !getWidgetResource(kind, key).loading) return apply();
      const stop = widgetsStore.subscribe(() => {
        if (current.current === key && getWidgetResource(kind, key).loading)
          return;
        stop();
        if (current.current === key) apply();
        else onLeave?.();
      });
    },
    [enabled, kind, key],
  );

  return {
    key,
    resource,
    loading,
    errorMessage,
    snapshot,
    retry,
    whenSettled,
  };
};
