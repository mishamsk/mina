import { createContext, useContext, useEffect } from "react";
import { useShallow } from "zustand/react/shallow";

import {
  apiErrorMessage,
  fetchAccountingHistoryRange,
  type PagePeriodVariable,
  type PageRecord,
  type PageWidgetReads,
} from "@/api";
import { transactionEntrySavedEvent } from "@/features/ledger";
import type { PageRead } from "@/models/page-definition";
import {
  getPagesSnapshot,
  getWidgetsSnapshot,
  pageReadKey,
  setPageInput,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  usePageRecordView,
  useWidgetResourceView,
  useWidgetsStore,
} from "@/store";
import { localYearMonth } from "@/utils/date";

import {
  anchorDateFromPeriod,
  defaultCount,
  type PeriodWindow,
} from "./window-control";

export const WidgetReadsContext = createContext<PageWidgetReads | undefined>(
  undefined,
);

const requestHistoryRange = async () => {
  const generation = setWidgetResourceLoading("historyRange", "");
  const result = await fetchAccountingHistoryRange();
  if (result.data)
    setWidgetResource("historyRange", "", result.data, generation);
  else
    setWidgetResourceError(
      "historyRange",
      "",
      apiErrorMessage(
        result.error,
        "The full accounting history range could not be loaded.",
      ),
      generation,
    );
};

// Controls and readers can mount or receive the same save together. Share that refresh,
// but supersede any read already sent to the server.
let refreshQueued = false;
const refreshHistoryRange = () => {
  if (refreshQueued) return;
  refreshQueued = true;
  queueMicrotask(() => {
    refreshQueued = false;
    void requestHistoryRange();
  });
};

export const useHistoryRange = (enabled = true) => {
  const view = useWidgetResourceView("historyRange", "");
  const month = localYearMonth();
  useEffect(() => {
    if (!enabled) return;
    const refresh = () => refreshHistoryRange();
    refresh();
    window.addEventListener(transactionEntrySavedEvent, refresh);
    return () =>
      window.removeEventListener(transactionEntrySavedEvent, refresh);
  }, [enabled, month]);
  return { ...view, retry: requestHistoryRange };
};

const periodVariable = (record: PageRecord | undefined, id: string) =>
  record?.definition.variables?.find(
    (variable): variable is PagePeriodVariable =>
      variable.id === id && variable.kind === "period",
  );

const ownSelection = (variable: PagePeriodVariable): PeriodWindow => {
  const grain = variable.grain ?? "month";
  return {
    grain,
    periodCount: variable.period_count ?? defaultCount(grain),
    anchorDate: variable.anchor_date,
  };
};

/** A session input writes a window as `<grain>:<period_count>` with `:<anchor_date>` after it when its end is pinned. */
const selectionText = ({ grain, periodCount, anchorDate }: PeriodWindow) =>
  [grain, periodCount, ...(anchorDate ? [anchorDate] : [])].join(":");

const sessionSelection = (text: string): PeriodWindow => {
  const [grain, count, anchorDate] = text.split(":");
  return {
    grain: grain === "year" ? "year" : "month",
    periodCount: Number(count),
    anchorDate,
  };
};

/** The window a period holds: what the session set, else what its variable says. */
const periodSelection = (
  pageRead: PageRead,
  id: string,
  state: ReturnType<typeof getWidgetsSnapshot>,
  record: PageRecord | undefined,
) => {
  const session = state.inputs[pageReadKey(pageRead)]?.[id];
  if (session !== undefined) return sessionSelection(session);
  const variable = periodVariable(record, id);
  return variable && ownSelection(variable);
};

/** A period's label and window for a control. Setting the variable's own window again ends the session's. */
export const usePeriodInput = (pageRead: PageRead, id: string) => {
  const { record } = usePageRecordView(pageRead);
  const selection = useWidgetsStore(
    useShallow((state) => periodSelection(pageRead, id, state, record)),
  );
  const variable = periodVariable(record, id);
  if (!variable || !selection) return undefined;
  return {
    label: variable.label,
    selection,
    set: (next: PeriodWindow) => {
      const text = selectionText(next);
      const own = selectionText(ownSelection(variable));
      setPageInput(pageRead, id, text === own ? undefined : text);
    },
  };
};

/** A selection with its end worked out, undefined until the server's date is known to one without an end. */
const resolveWindow = (
  selection: PeriodWindow | undefined,
  today: string | undefined,
) => {
  const end = selection?.anchorDate ?? today;
  if (!selection || !end) return undefined;
  const { grain, periodCount } = selection;
  return {
    grain,
    period_count: periodCount,
    anchor_date: anchorDateFromPeriod(end.slice(0, grain === "year" ? 4 : 7)),
  };
};

/** The window of a period, read outside React. */
export const periodWindow = (pageRead: PageRead, id: string) => {
  const state = getWidgetsSnapshot();
  const { record } = getPagesSnapshot().records[pageReadKey(pageRead)] ?? {};
  return resolveWindow(
    periodSelection(pageRead, id, state, record),
    state.resources.historyRange[""]?.snapshot?.end_date,
  );
};

/** The window a report or table reads from its page. One without an end date needs the history read, so this starts it. */
export const usePeriodWindow = (pageRead: PageRead) => {
  const period = useContext(WidgetReadsContext)?.period;
  const { record } = usePageRecordView(pageRead);
  const selection = useWidgetsStore(
    useShallow((state) =>
      period ? periodSelection(pageRead, period, state, record) : undefined,
    ),
  );
  const history = useHistoryRange(!!selection && !selection.anchorDate);
  const window = resolveWindow(selection, history.snapshot?.end_date);
  return {
    period,
    window,
    waiting: period !== undefined && !window,
    errorMessage: history.errorMessage,
    retry: history.retry,
  };
};
