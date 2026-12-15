import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type { PageRecord, PageSummary } from "@/api";

import { createSelectors } from "./selectors";

/** One page definition read: the last record, a failure, or a page that does not exist. */
export interface PageRecordView {
  readonly errorMessage: string | undefined;
  readonly missing: boolean;
  readonly record: PageRecord | undefined;
}

interface PagesState {
  readonly records: Readonly<Record<string, PageRecordView>>;
  readonly summaries: readonly PageSummary[] | undefined;
  readonly summariesErrorMessage: string | undefined;
}

const pagesStore = create<PagesState>()(
  devtools(
    () => ({
      records: {},
      summaries: undefined,
      summariesErrorMessage: undefined,
    }),
    { name: "PagesStore" },
  ),
);

export const usePagesStore = createSelectors(pagesStore);

const emptyPageRecordView: PageRecordView = {
  errorMessage: undefined,
  missing: false,
  record: undefined,
};

export const getPagesSnapshot = (): PagesState => pagesStore.getState();

export const usePageRecordView = (pageId: string): PageRecordView =>
  usePagesStore(
    useShallow((state) => state.records[pageId] ?? emptyPageRecordView),
  );

export const usePageSummariesView = () =>
  usePagesStore(
    useShallow((state) => ({
      errorMessage: state.summariesErrorMessage,
      summaries: state.summaries,
    })),
  );

const setPageRecordView = (
  pageId: string,
  view: PageRecordView,
  action: string,
) =>
  pagesStore.setState(
    (state) => ({ records: { ...state.records, [pageId]: view } }),
    false,
    `PagesStore/${action}`,
  );

export const setPageRecord = (pageId: string, record: PageRecord): void =>
  setPageRecordView(
    pageId,
    { errorMessage: undefined, missing: false, record },
    "setPageRecord",
  );

export const setPageRecordError = (pageId: string, message: string): void =>
  setPageRecordView(
    pageId,
    { errorMessage: message, missing: false, record: undefined },
    "setPageRecordError",
  );

export const setPageRecordMissing = (pageId: string): void =>
  setPageRecordView(
    pageId,
    { errorMessage: undefined, missing: true, record: undefined },
    "setPageRecordMissing",
  );

export const setPageSummaries = (summaries: readonly PageSummary[]): void =>
  pagesStore.setState(
    { summaries, summariesErrorMessage: undefined },
    false,
    "PagesStore/setPageSummaries",
  );

export const setPageSummariesError = (message: string): void =>
  pagesStore.setState(
    { summaries: undefined, summariesErrorMessage: message },
    false,
    "PagesStore/setPageSummariesError",
  );
