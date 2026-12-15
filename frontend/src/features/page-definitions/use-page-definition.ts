import { useEffect } from "react";

import {
  apiErrorMessage,
  getPage,
  listPages,
  type PageDefinition,
  type PageNotice,
  type PageRecord,
} from "@/api";
import {
  setPageRecord,
  setPageRecordError,
  setPageRecordMissing,
  setPageSummaries,
  setPageSummariesError,
  usePageRecordView,
  usePageSummariesView,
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
 * definition renders at once while the read repeats; nothing renders a default in its place.
 */
export const usePageDefinition = (pageId: string): PageResource => {
  const view = usePageRecordView(pageId);

  useEffect(() => {
    void loadPageDefinition(pageId);
  }, [pageId]);

  if (view.missing) {
    return { status: "missing" };
  }
  if (view.record) {
    return {
      status: "ready",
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

const loadPageSummaries = async (): Promise<void> => {
  const result = await listPages();
  if (result.data) {
    setPageSummaries(result.data.pages);
  } else {
    setPageSummariesError(apiErrorMessage(result.error));
  }
};

/** Discovers pages for navigation once per mount; built-in links never wait on it. */
export const usePageSummaries = () => {
  const view = usePageSummariesView();

  useEffect(() => {
    void loadPageSummaries();
  }, []);

  return { ...view, retry: () => void loadPageSummaries() };
};
