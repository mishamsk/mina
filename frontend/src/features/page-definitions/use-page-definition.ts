import { useEffect, useState } from "react";

import {
  apiErrorMessage,
  getPage,
  type PageDefinition,
  type PageNotice,
  type PageRecord,
} from "@/api";
import type { PageRead } from "@/models/page-definition";
import {
  getPageInstance,
  getPagesSnapshot,
  pageReadKey,
  setPageRecord,
  setPageRecordError,
  setPageRecordMissing,
  usePageRecordView,
} from "@/store";

/** One page's definition read: loading, failed with Retry, deleted, or ready with its reference notices. */
export type PageResource =
  | { readonly status: "loading" }
  | {
      readonly status: "error";
      readonly message: string;
      readonly retry: () => void;
    }
  | { readonly status: "missing" }
  | {
      readonly status: "ready";
      readonly message: string | undefined;
      readonly retry: () => void;
      readonly pendingFreshRead: boolean;
      readonly source: PageRecord["source"];
      readonly definition: PageDefinition;
      readonly notices: readonly PageNotice[];
    };

const pendingReads = new Map<string, { visit: symbol }>();

const loadPageDefinition = async (
  pageRead: PageRead,
  visit: symbol,
): Promise<void> => {
  const key = pageReadKey(pageRead);
  const request = { visit };
  pendingReads.set(key, request);
  const result = await getPage({
    path: { page_id: pageRead.page_id },
    query: { view: pageRead.view },
  });
  if (pendingReads.get(key) !== request) return;
  pendingReads.delete(key);
  if (result.data) {
    setPageRecord(pageRead, result.data, visit);
  } else if (result.response?.status === 404) {
    setPageRecordMissing(pageRead);
  } else {
    setPageRecordError(pageRead, apiErrorMessage(result.error));
  }
};

/**
 * Reads the current definition of a catalogued or custom page through the generated client on every mount. A loaded
 * definition stays mounted while the caller waits for a fresh record before applying defaults.
 */
export const usePageDefinition = (
  pageRead: PageRead,
  defaultsVisit?: string,
): PageResource => {
  const view = usePageRecordView(pageRead);
  const { page_id, view: mode } = pageRead;
  // Each bare entry owns a new read, even when Back returns to the same history key.
  // Prefill's own replacement keeps the token and does not start another read.
  const [visit, setVisit] = useState(() => ({
    defaultsVisit,
    token: Symbol(page_id),
  }));
  if (visit.defaultsVisit !== defaultsVisit) {
    setVisit({
      defaultsVisit,
      token: defaultsVisit ? Symbol(page_id) : visit.token,
    });
  }

  useEffect(() => {
    void loadPageDefinition({ page_id, view: mode }, visit.token);
  }, [page_id, mode, visit.token]);

  if (view.missing) {
    return { status: "missing" };
  }
  const retry = () => void loadPageDefinition(pageRead, visit.token);
  if (view.record) {
    return {
      status: "ready",
      message: view.errorMessage,
      retry,
      pendingFreshRead: Boolean(defaultsVisit) && view.visit !== visit.token,
      source: view.record.source,
      definition: view.record.definition,
      notices: view.record.notices,
    };
  }
  if (view.errorMessage !== undefined) {
    return { status: "error", message: view.errorMessage, retry };
  }
  return { status: "loading" };
};

/** Inline creation may restore a missing saved path while entry covers the page. */
export const refreshPageNotices = () => {
  const pageRead = getPageInstance()?.pageRead;
  if (!pageRead) return;
  const id = pageReadKey(pageRead);
  const view = getPagesSnapshot().records[id];
  const visit =
    pendingReads.get(id)?.visit ??
    (view?.record?.notices.length ? view.visit : undefined);
  if (visit) void loadPageDefinition(pageRead, visit);
};
