import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type { PageRecord } from "@/api";

import { createSelectors } from "./selectors";

/** One page definition read: the last record, a failure, or a page that does not exist. */
export interface PageRecordView {
  readonly errorMessage: string | undefined;
  readonly missing: boolean;
  readonly record: PageRecord | undefined;
  readonly visit?: symbol;
}

interface PagesState {
  readonly records: Readonly<Record<string, PageRecordView>>;
}

const pagesStore = create<PagesState>()(
  devtools(
    () => ({
      records: {},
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

export const setPageRecord = (
  pageId: string,
  record: PageRecord,
  visit: symbol,
): void =>
  setPageRecordView(
    pageId,
    { errorMessage: undefined, missing: false, record, visit },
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

/** Every widget in a loaded page definition with its page id; mutation refreshes retire snapshots that none of them uses. */
export const getLoadedPageWidgets = (): readonly {
  readonly pageId: string;
  readonly widget: PageRecord["definition"]["widgets"][number];
}[] =>
  Object.entries(pagesStore.getState().records).flatMap(([pageId, view]) =>
    (view.record?.definition.widgets ?? []).map((widget) => ({
      pageId,
      widget,
    })),
  );
