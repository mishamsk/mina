import {
  apiErrorDetails,
  apiMutationCompletedEvent,
  getSqlWidgetData,
} from "@/api";
import { reportDataChangedEvent } from "@/features/report-loads";
import {
  getWidgetResource,
  getWidgetsSnapshot,
  invalidateWidgetResource,
  mountWidgetResource,
  refreshWidgetResources,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  widgetStateIds,
} from "@/store";

const active = new Map<string, AbortController>();

export const loadReport = async (key: string) => {
  const { page_id, widgetId } = widgetStateIds(key);
  active.get(key)?.abort();
  const controller = new AbortController();
  active.set(key, controller);
  const generation = setWidgetResourceLoading("sql", key);
  const response = await getSqlWidgetData({
    path: { page_id, widget_id: widgetId },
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

/** Refreshes the report while it is mounted. A removed widget waits for remount. */
export const mountReport = (key: string) =>
  mountWidgetResource("sql", key, async () => {
    const { loading, snapshot } = getWidgetResource("sql", key);
    if (loading || snapshot !== null) await loadReport(key);
  });

const retryWait = 60_000;

/**
 * Reloads the report when the server's date it was read on ends. A tab that slept through that moment catches up when it
 * becomes visible. A report read with a date that has already ended by the browser's clock is read again after a wait,
 * so a browser ahead of the server does not read in a loop.
 */
export const watchReportDate = (key: string, endsAt: string) => {
  const end = Date.parse(endsAt);
  const remaining = end - Date.now();
  const timer = window.setTimeout(
    () => void loadReport(key),
    remaining > 0 ? remaining : retryWait,
  );
  const catchUp = () => {
    if (document.visibilityState === "visible" && Date.now() >= end)
      void loadReport(key);
  };
  document.addEventListener("visibilitychange", catchUp);
  return () => {
    window.clearTimeout(timer);
    document.removeEventListener("visibilitychange", catchUp);
  };
};

export const watchSqlReports = () => {
  const refresh = (event: Event) => {
    if (event instanceof CustomEvent && event.detail === "skip-reports") return;
    for (const [key, controller] of active) {
      if (getWidgetResource("sql", key).mounted) continue;
      controller.abort();
      active.delete(key);
    }
    void refreshWidgetResources(["sql"]);
  };
  window.addEventListener(apiMutationCompletedEvent, refresh);
  window.addEventListener(reportDataChangedEvent, refresh);
  return () => {
    window.removeEventListener(apiMutationCompletedEvent, refresh);
    window.removeEventListener(reportDataChangedEvent, refresh);
    for (const controller of active.values()) controller.abort();
    active.clear();
    for (const key of Object.keys(getWidgetsSnapshot().resources.sql)) {
      invalidateWidgetResource("sql", key);
    }
  };
};
