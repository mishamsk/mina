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

const pendingReads = new Map<string, symbol>();

const loadPageDefinition = async (pageId: string): Promise<void> => {
  const request = Symbol(pageId);
  pendingReads.set(pageId, request);
  const result = await getPage({ path: { page_id: pageId } });
  if (pendingReads.get(pageId) !== request) return;
  pendingReads.delete(pageId);
  if (result.data) {
    setPageRecord(pageId, result.data);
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
  // A return from explicit list state to a bare URL is a new read, even on the same route.
  const [visit, setVisit] = useState({ defaultsVisit, cached: view.record });
  if (visit.defaultsVisit !== defaultsVisit) {
    setVisit({
      defaultsVisit,
      cached: defaultsVisit ? view.record : visit.cached,
    });
  }

  useEffect(() => {
    void loadPageDefinition(pageId);
  }, [pageId, visit.cached]);

  if (view.missing) {
    return { status: "missing" };
  }
  if (view.record) {
    return {
      status: "ready",
      pendingFreshRead: Boolean(defaultsVisit) && view.record === visit.cached,
      source: view.record.source,
      definition: view.record.definition,
      notices: view.record.notices,
    };
  }
  if (view.errorMessage !== undefined) {
    return {
      status: "error",
      message: view.errorMessage,
      retry: () => void loadPageDefinition(pageId),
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
  if (
    id &&
    (pendingReads.has(id) ||
      getPagesSnapshot().records[id]?.record?.notices.length)
  )
    void loadPageDefinition(id);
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
