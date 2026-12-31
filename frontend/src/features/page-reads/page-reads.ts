import { useEffect } from "react";

import {
  apiErrorDetails,
  apiMutationCompletedEvent,
  getSqlWidgetData,
  getWidgetFigures,
  type SqlWidgetResult,
  type WidgetFigures,
} from "@/api";
import { readPageAgain } from "@/features/page-definitions";
import {
  getPageNames,
  usePageNames,
  useVariableFailure,
  widgetNamesRead,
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

/** An answer is kept for the definition it was read with: the widget's configuration and the variables it reads. */
const blockKey = (...definition: [PageRead, string, unknown, unknown]) =>
  JSON.stringify(definition);

const loadBlock = async (kind: BlockKind, key: string) => {
  const [pageRead, widgetId] = JSON.parse(key) as Parameters<typeof blockKey>;
  active[kind].get(key)?.abort();
  const controller = new AbortController();
  active[kind].set(key, controller);
  const generation = setWidgetResourceLoading(kind, key);
  const names = getPageNames(pageRead);
  const response = await fetchBlock[kind]({
    path: { page_id: pageRead.page_id, widget_id: widgetId },
    query: {
      input: widgetNamesRead(names, widgetId).inputs,
    },
    signal: controller.signal,
  });
  if (controller.signal.aborted) return;
  active[kind].delete(key);
  if (response.data && response.data.version !== names.version) {
    // The answer belongs to another definition than the one on screen. Every block asks again when the page's version
    // changes, and this one also when the page read again still has the version it asked for.
    const page = await readPageAgain(pageRead);
    if (page) {
      if (page.version === names.version) void loadBlock(kind, key);
      return;
    }
    // The page says that it could not be read, and what it shows stays as it was.
    const { snapshot } = getWidgetResource(kind, key);
    if (snapshot) setWidgetResource(kind, key, snapshot, generation);
  } else if (response.data) {
    setWidgetResource(kind, key, response.data, generation);
  } else if (response.response?.status === 404) {
    setWidgetResource(kind, key, null, generation);
    // The page on screen still has the widget, so the stored one changed or is gone.
    void readPageAgain(pageRead);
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
 * What the server works out for one widget that reads the page's names, read again whenever the stored page or a session
 * input the widget reads changes and when the server's date ends. The last answer stays meanwhile, unless the widget's
 * configuration or a variable it reads changed. `snapshot` is null once the stored page lost the widget, and `failure`
 * is what an error about a variable says.
 */
export const usePageBlock = <TKind extends BlockKind>(
  kind: TKind,
  pageRead: PageRead,
  widgetId: string,
  config: unknown,
) => {
  const names = usePageNames(pageRead);
  const { version } = names;
  const read = widgetNamesRead(names, widgetId);
  const key = blockKey(pageRead, widgetId, config, read.variables);
  const { errorMessage, loading, snapshot } = useWidgetResourceView(kind, key);
  const failure = useVariableFailure(pageRead, errorMessage);
  const inputs = JSON.stringify(read.inputs);
  const endsAt = snapshot?.today_ends_at;
  useEffect(() => mountBlock(kind, key), [kind, key]);
  useEffect(() => {
    void loadBlock(kind, key);
  }, [kind, key, inputs, version]);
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
