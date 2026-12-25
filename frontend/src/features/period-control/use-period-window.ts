import { createContext, useContext, useEffect } from "react";
import { useShallow } from "zustand/react/shallow";

import {
  apiErrorMessage,
  fetchAccountingHistoryRange,
  type PageWidgetReads,
  type PeriodControlPageWidget,
} from "@/api";
import { transactionEntrySavedEvent } from "@/features/ledger";
import type { PageRead } from "@/models/page-definition";
import {
  getPagesSnapshot,
  getWidgetsSnapshot,
  pageReadKey,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  usePageRecordView,
  useWidgetResourceView,
  useWidgetsStore,
  widgetStateKey,
} from "@/store";
import { localYearMonth } from "@/utils/date";

import { anchorDateFromPeriod, defaultCount } from "./window-control";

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

// Multiple controls can mount or receive the same save together. Share that refresh,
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

// The control can render after a follower. Its saved entry alone gives the initial window.
export const periodWindow = (
  pageRead: PageRead,
  id: string,
  state = getWidgetsSnapshot(),
  record = getPagesSnapshot().records[pageReadKey(pageRead)]?.record,
) => {
  const key = widgetStateKey(pageRead, id);
  const control = record?.definition.widgets.find(
    (widget) => widget.id === id,
  ) as PeriodControlPageWidget | undefined;
  const config = state.periods[key] ?? control?.config;
  if (!config) return undefined;
  const end =
    config.anchor_date ?? state.resources.historyRange[""]?.snapshot?.end_date;
  if (!end) return undefined;
  const grain = config.grain ?? "month";
  return {
    grain,
    period_count: config.period_count ?? defaultCount(grain),
    anchor_date: anchorDateFromPeriod(end.slice(0, grain === "year" ? 4 : 7)),
  };
};

export const usePeriodWindow = (pageRead: PageRead) => {
  const period = useContext(WidgetReadsContext)?.period;
  const { record } = usePageRecordView(pageRead);
  const window = useWidgetsStore(
    useShallow((state) =>
      period ? periodWindow(pageRead, period, state, record) : undefined,
    ),
  );
  const history = useHistoryRange(false);
  return {
    period,
    window,
    waiting: period !== undefined && !window,
    errorMessage: history.errorMessage,
    retry: history.retry,
  };
};
