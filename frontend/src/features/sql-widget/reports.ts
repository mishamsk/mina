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

const minimumWait = 60_000;

/**
 * Reloads the report once the server's date it was read on has ended. A tab that slept through that moment catches up
 * when it becomes visible, and the minimum wait keeps a browser clock ahead of the server's from reading in a loop.
 */
export const watchReportDate = (key: string, endsAt: string) => {
  const end = Date.parse(endsAt);
  const timer = window.setTimeout(
    () => void loadReport(key),
    Math.max(end - Date.now(), minimumWait),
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
