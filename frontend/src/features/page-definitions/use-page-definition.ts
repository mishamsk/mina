import { useEffect, useState } from "react";
import { matchRoutes } from "react-router";

import {
  apiErrorMessage,
  getPage,
  listPages,
  type PageDefinition,
  type PageNotice,
  type PageRecord,
  type PageSummary,
} from "@/api";
import {
  getPagesSnapshot,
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
      readonly pendingFreshRead: boolean;
      readonly source: PageRecord["source"];
      readonly definition: PageDefinition;
      readonly notices: readonly PageNotice[];
    };

const pendingReads = new Map<string, { visit: symbol }>();

const loadPageDefinition = async (
  pageId: string,
  visit: symbol,
): Promise<void> => {
  const request = { visit };
  pendingReads.set(pageId, request);
  const result = await getPage({ path: { page_id: pageId } });
  if (pendingReads.get(pageId) !== request) return;
  pendingReads.delete(pageId);
  if (result.data) {
    setPageRecord(pageId, result.data, visit);
  } else if (result.response?.status === 404) {
    setPageRecordMissing(pageId);
  } else {
    setPageRecordError(pageId, apiErrorMessage(result.error));
  }
};

/**
 * Reads the current definition of a catalogued or custom page through the generated client on every mount. A loaded
 * definition stays mounted while the caller waits for a fresh record before applying defaults.
 */
export const usePageDefinition = (
  pageId: string,
  defaultsVisit?: string,
): PageResource => {
  const view = usePageRecordView(pageId);
  // Each bare entry owns a new read, even when Back returns to the same history key.
  // Prefill's own replacement keeps the token and does not start another read.
  const [visit, setVisit] = useState(() => ({
    defaultsVisit,
    token: Symbol(pageId),
  }));
  if (visit.defaultsVisit !== defaultsVisit) {
    setVisit({
      defaultsVisit,
      token: defaultsVisit ? Symbol(pageId) : visit.token,
    });
  }

  useEffect(() => {
    void loadPageDefinition(pageId, visit.token);
  }, [pageId, visit.token]);

  if (view.missing) {
    return { status: "missing" };
  }
  if (view.record) {
    return {
      status: "ready",
      pendingFreshRead: Boolean(defaultsVisit) && view.visit !== visit.token,
      source: view.record.source,
      definition: view.record.definition,
      notices: view.record.notices,
    };
  }
  if (view.errorMessage !== undefined) {
    return {
      status: "error",
      message: view.errorMessage,
      retry: () => void loadPageDefinition(pageId, visit.token),
    };
  }
  return { status: "loading" };
};

/** Match the same decoded params, casing and trailing slashes as the page router. */
export const currentStoredPageId = (): string | undefined => {
  const match = matchRoutes(
    [{ path: "/overview" }, { path: "/pages/:pageId" }],
    window.location.pathname,
  )?.[0];
  return match?.route.path === "/overview" ? "overview" : match?.params.pageId;
};

/** Native routes whose saved configuration can name entities that inline creation restores. */
const nativeNoticeRoutes = [
  { path: "/transactions", pageId: "transactions" },
  { path: "/members/:memberId", pageId: "member" },
  { path: "/categories/group", pageId: "category_group" },
  { path: "/categories/:categoryId", pageId: "category" },
  { path: "/tags/group", pageId: "tag_group" },
  { path: "/tags/:tagId", pageId: "tag" },
];

const currentNativePageId = (): string | undefined =>
  matchRoutes(nativeNoticeRoutes, window.location.pathname)?.[0]?.route.pageId;

/** Inline creation may restore a missing saved path while entry covers the page. */
export const refreshPageNotices = () => {
  const id = currentStoredPageId() ?? currentNativePageId();
  if (!id) return;
  const view = getPagesSnapshot().records[id];
  const visit =
    pendingReads.get(id)?.visit ??
    (view?.record?.notices.length ? view.visit : undefined);
  if (visit) void loadPageDefinition(id, visit);
};

/** Discovers pages for navigation once per mount; built-in links never wait on it. A retry keeps the failure shown while it loads. */
export const usePageSummaries = () => {
  const [view, setView] = useState<{
    summaries?: readonly PageSummary[];
    errorMessage?: string;
    loading: boolean;
  }>({ loading: true });
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let active = true;
    void listPages().then((result) => {
      if (active)
        setView(
          result.data
            ? { summaries: result.data.pages, loading: false }
            : { errorMessage: apiErrorMessage(result.error), loading: false },
        );
    });
    return () => {
      active = false;
    };
  }, [attempt]);
  return {
    ...view,
    retry: () => {
      setView((current) => ({ ...current, loading: true }));
      setAttempt((value) => value + 1);
    },
  };
};
