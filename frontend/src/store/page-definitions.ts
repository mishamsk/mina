import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type { PageRecord } from "@/api";
import type { PageRead } from "@/models/page-definition";

import { createSelectors } from "./selectors";

export const pageReadKey = ({ page_id, view }: PageRead) =>
  `${page_id}/${view ?? ""}`;

/** The last page record and any refresh error, or a page that does not exist. */
export interface PageRecordView {
  readonly errorMessage: string | undefined;
  readonly missing: boolean;
  readonly record: PageRecord | undefined;
  readonly pageRead?: PageRead;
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

export const usePageRecordView = (pageRead: PageRead): PageRecordView =>
  usePagesStore(
    useShallow(
      (state) => state.records[pageReadKey(pageRead)] ?? emptyPageRecordView,
    ),
  );

const setPageRecordView = (
  pageRead: PageRead,
  view: PageRecordView,
  action: string,
) =>
  pagesStore.setState(
    (state) => ({
      records: { ...state.records, [pageReadKey(pageRead)]: view },
    }),
    false,
    `PagesStore/${action}`,
  );

export const setPageRecord = (
  pageRead: PageRead,
  record: PageRecord,
  visit: symbol,
): void =>
  setPageRecordView(
    pageRead,
    { errorMessage: undefined, missing: false, record, pageRead, visit },
    "setPageRecord",
  );

export const setPageRecordError = (pageRead: PageRead, message: string): void =>
  setPageRecordView(
    pageRead,
    {
      ...(getPagesSnapshot().records[pageReadKey(pageRead)] ??
        emptyPageRecordView),
      errorMessage: message,
      missing: false,
    },
    "setPageRecordError",
  );

export const setPageRecordMissing = (pageRead: PageRead): void =>
  setPageRecordView(
    pageRead,
    { errorMessage: undefined, missing: true, record: undefined },
    "setPageRecordMissing",
  );

/** Every widget in a loaded page definition with its page read. Mutation refreshes retire snapshots that none of them uses. */
export const getLoadedPageWidgets = (): readonly {
  readonly pageRead: PageRead;
  readonly widget: PageRecord["definition"]["widgets"][number];
}[] =>
  Object.values(pagesStore.getState().records).flatMap(
    ({ pageRead, record }) =>
      pageRead && record
        ? record.definition.widgets.map((widget) => ({ pageRead, widget }))
        : [],
  );
