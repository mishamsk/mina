import { useEffect } from "react";

import { apiErrorMessage, fetchTransactionMonthTotalsByMonth } from "@/api";
import {
  getLoadedPageWidgets,
  getLoadedWidgetResourceKeys,
  invalidateWidgetResource,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";

// Month totals are keyed by their only request parameter, the year-month.
const loadMonthPulse = async (month: string): Promise<void> => {
  const generation = setWidgetResourceLoading("monthPulse", month);
  const result = await fetchTransactionMonthTotalsByMonth(month);
  if (!result.data) {
    setWidgetResourceError(
      "monthPulse",
      month,
      apiErrorMessage(result.error),
      generation,
    );
    return;
  }
  setWidgetResource(
    "monthPulse",
    month,
    { month, monthTotals: result.data },
    generation,
  );
};

/** Mutation refresh fan-out: reloads loaded months and never bootstraps one; with no loaded page showing the pulse they retire. */
export const refreshMonthPulses = async (): Promise<void> => {
  const loaded = getLoadedWidgetResourceKeys("monthPulse");
  if (
    !getLoadedPageWidgets().some(({ widget }) => widget.kind === "month_pulse")
  ) {
    for (const key of loaded) invalidateWidgetResource("monthPulse", key);
    return;
  }
  await Promise.all(loaded.map(loadMonthPulse));
};

export const retryMonthPulse = (month: string): Promise<void> =>
  loadMonthPulse(month);

export const useMonthPulseResource = (month: string) => {
  const view = useWidgetResourceView("monthPulse", month);

  useEffect(() => {
    if (!widgetResourceNeedsLoad("monthPulse", month)) {
      return;
    }
    void loadMonthPulse(month);
  }, [month]);

  return view;
};
