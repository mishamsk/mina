import { useEffect } from "react";

import {
  apiErrorDetails,
  apiMutationCompletedEvent,
  getSqlWidgetData,
  getWidgetFigures,
  type SqlWidgetResult,
  type WidgetFigures,
} from "@/api";
import {
  getPageNames,
  usePageNames,
  useVariableFailure,
} from "@/features/page-names";
import { reportDataChangedEvent } from "@/features/report-loads";
import type { PageRead } from "@/models/page-definition";
import {
  getWidgetResource,
  getWidgetsSnapshot,
  invalidateWidgetResource,
  mountWidgetResource,
  refreshWidgetResources,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetStateIds,
  widgetStateKey,
} from "@/store";

interface BlockResults {
  readonly figures: WidgetFigures;
  readonly sql: SqlWidgetResult;
}
type BlockKind = keyof BlockResults;

const fetchBlock: {
  readonly [TKind in BlockKind]: (options: {
    readonly path: { readonly page_id: string; readonly widget_id: string };
    readonly query: { readonly input: string[] };
    readonly signal: AbortSignal;
  }) => Promise<{
    readonly data?: BlockResults[TKind];
    readonly error?: unknown;
    readonly response?: Response;
  }>;
} = { figures: getWidgetFigures, sql: getSqlWidgetData };

const blockKinds = Object.keys(fetchBlock) as BlockKind[];

const active: {
  readonly [TKind in BlockKind]: Map<string, AbortController>;
} = { figures: new Map(), sql: new Map() };

const loadBlock = async (kind: BlockKind, key: string) => {
  const { page_id, view, widgetId } = widgetStateIds(key);
  active[kind].get(key)?.abort();
  const controller = new AbortController();
  active[kind].set(key, controller);
  const generation = setWidgetResourceLoading(kind, key);
  const response = await fetchBlock[kind]({
    path: { page_id, widget_id: widgetId },
    query: { input: getPageNames({ page_id, view }).inputs },
    signal: controller.signal,
  });
  if (controller.signal.aborted) return;
  active[kind].delete(key);
  if (response.data) {
    setWidgetResource(kind, key, response.data, generation);
  } else if (response.response?.status === 404) {
    setWidgetResource(kind, key, null, generation);
  } else {
    setWidgetResourceError(
      kind,
      key,
      apiErrorDetails(response.error),
      generation,
    );
  }
};

/** Refreshes the block while it is mounted. A removed widget waits for remount. */
const mountBlock = (kind: BlockKind, key: string) =>
  mountWidgetResource(kind, key, async () => {
    const { loading, snapshot } = getWidgetResource(kind, key);
    if (loading || snapshot !== null) await loadBlock(kind, key);
  });

const retryWait = 60_000;

/**
 * Reloads the block when the server's date it was read on ends. A tab that slept through that moment catches up when it
 * becomes visible. A block read with a date that has already ended by the browser's clock is read again after a wait, so
 * a browser ahead of the server does not read in a loop.
 */
const watchDate = (kind: BlockKind, key: string, endsAt: string) => {
  const end = Date.parse(endsAt);
  const remaining = end - Date.now();
  const timer = window.setTimeout(
    () => void loadBlock(kind, key),
    remaining > 0 ? remaining : retryWait,
  );
  const catchUp = () => {
    if (document.visibilityState === "visible" && Date.now() >= end)
      void loadBlock(kind, key);
  };
  document.addEventListener("visibilitychange", catchUp);
  return () => {
    window.clearTimeout(timer);
    document.removeEventListener("visibilitychange", catchUp);
  };
};

/**
 * What the server works out for one widget that reads the page's names, read again whenever its configuration, any
 * variable of the page or a session input changes and when the server's date ends. `snapshot` is null once the stored page lost the widget,
 * and `failure` is what an error about a variable says.
 */
export const usePageBlock = <TKind extends BlockKind>(
  kind: TKind,
  pageRead: PageRead,
  widgetId: string,
  config: unknown,
) => {
  const key = widgetStateKey(pageRead, widgetId);
  const { errorMessage, loading, snapshot } = useWidgetResourceView(kind, key);
  const { inputs, variables } = usePageNames(pageRead);
  const failure = useVariableFailure(pageRead, errorMessage);
  const asked = JSON.stringify([config, variables, inputs]);
  const endsAt = snapshot?.today_ends_at;
  useEffect(() => mountBlock(kind, key), [kind, key]);
  useEffect(() => {
    void loadBlock(kind, key);
  }, [kind, key, asked]);
  useEffect(
    () => (endsAt ? watchDate(kind, key, endsAt) : undefined),
    [kind, key, endsAt, snapshot],
  );
  return {
    errorMessage,
    failure,
    loading,
    reload: () => void loadBlock(kind, key),
    snapshot,
  };
};

/** Refreshes every mounted block after a write or a load that changes stored data, until the returned cleanup runs. */
export const watchPageReads = () => {
  const refresh = (event: Event) => {
    if (event instanceof CustomEvent && event.detail === "skip-reports") return;
    for (const kind of blockKinds) {
      for (const [key, controller] of active[kind]) {
        if (getWidgetResource(kind, key).mounted) continue;
        controller.abort();
        active[kind].delete(key);
      }
    }
    void refreshWidgetResources(blockKinds);
  };
  window.addEventListener(apiMutationCompletedEvent, refresh);
  window.addEventListener(reportDataChangedEvent, refresh);
  return () => {
    window.removeEventListener(apiMutationCompletedEvent, refresh);
    window.removeEventListener(reportDataChangedEvent, refresh);
    for (const kind of blockKinds) {
      for (const controller of active[kind].values()) controller.abort();
      active[kind].clear();
      for (const key of Object.keys(getWidgetsSnapshot().resources[kind])) {
        invalidateWidgetResource(kind, key);
      }
    }
  };
};
