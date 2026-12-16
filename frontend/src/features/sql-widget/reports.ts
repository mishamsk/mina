import {
  apiErrorDetails,
  apiMutationCompletedEvent,
  getSqlWidgetData,
} from "@/api";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import { exchangeRateLoadFinishedEvent } from "@/features/report-loads";
import {
  getLoadedWidgetResourceKeys,
  getWidgetsSnapshot,
  invalidateWidgetResource,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
} from "@/store";

const active = new Map<string, AbortController>();

export const loadReport = async (key: string) => {
  const [pageId, widgetId] = key.split("/");
  if (!pageId || !widgetId) return;
  active.get(key)?.abort();
  const controller = new AbortController();
  active.set(key, controller);
  const generation = setWidgetResourceLoading("sql", key);
  const response = await getSqlWidgetData({
    path: { page_id: pageId, widget_id: widgetId },
    signal: controller.signal,
  });
  if (controller.signal.aborted) return;
  active.delete(key);
  if (response.data) {
    setWidgetResource("sql", key, response.data, generation);
  } else if (response.response?.status === 404) {
    setWidgetResource("sql", key, null, generation);
  } else {
    setWidgetResourceError(
      "sql",
      key,
      apiErrorDetails(response.error),
      generation,
    );
  }
};

export const watchSqlReports = () => {
  const refresh = (event: Event) => {
    if (event instanceof CustomEvent && event.detail === "skip-reports") return;
    for (const key of getLoadedWidgetResourceKeys("sql")) void loadReport(key);
  };
  window.addEventListener(apiMutationCompletedEvent, refresh);
  window.addEventListener(inflationIndexLoadedEvent, refresh);
  window.addEventListener(exchangeRateLoadFinishedEvent, refresh);
  return () => {
    window.removeEventListener(apiMutationCompletedEvent, refresh);
    window.removeEventListener(inflationIndexLoadedEvent, refresh);
    window.removeEventListener(exchangeRateLoadFinishedEvent, refresh);
    for (const controller of active.values()) controller.abort();
    active.clear();
    for (const key of Object.keys(getWidgetsSnapshot().resources.sql)) {
      invalidateWidgetResource("sql", key);
    }
  };
};
