import { useEffect } from "react";

import { apiErrorMessage, fetchTransactionMonthTotalsByMonth } from "@/api";
import {
  getLoadedWidgetResourceKeys,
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

/** Mutation refresh fan-out: reloads loaded months and never bootstraps one. */
export const refreshMonthPulses = async (): Promise<void> => {
  await Promise.all(
    getLoadedWidgetResourceKeys("monthPulse").map(loadMonthPulse),
  );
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
