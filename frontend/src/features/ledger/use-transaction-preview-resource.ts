import { useEffect } from "react";

import {
  apiErrorMessage,
  fetchAccountList,
  fetchMissingAccounts,
  fetchTransactionPage,
  type PageDefinition,
} from "@/api";
import type { TransactionsPreviewConfig } from "@/models/page-definition";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import {
  getLoadedWidgetResourceKeys,
  getPagesSnapshot,
  getWidgetsSnapshot,
  invalidateWidgetResource,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  usePageRecordView,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";
import { localYearMonth } from "@/utils/date";

export type TransactionPreviewParams = Pick<
  TransactionsPreviewConfig,
  "filter" | "limit"
>;

/** Previews share snapshots by fixed filter and limit. */
const transactionPreviewKey = (params: TransactionPreviewParams): string =>
  JSON.stringify({ filter: params.filter, limit: params.limit });

const loadTransactionPreview = async (
  params: TransactionPreviewParams,
): Promise<void> => {
  const key = transactionPreviewKey(params);
  const generation = setWidgetResourceLoading("transactionPreview", key);
  const [transactionsResult, accountsResult] = await Promise.all([
    fetchTransactionPage({
      ...(params.filter === undefined
        ? {}
        : { filters: { classes: [], filterText: params.filter } }),
      limit: params.limit,
      offset: 0,
      sort: defaultTransactionSort,
      sortDirection: defaultTransactionSortDirection,
    }),
    fetchAccountList(),
  ]);
  if (!transactionsResult.data) {
    setWidgetResourceError(
      "transactionPreview",
      key,
      apiErrorMessage(transactionsResult.error),
      generation,
    );
    return;
  }
  if (!accountsResult.data) {
    setWidgetResourceError(
      "transactionPreview",
      key,
      apiErrorMessage(accountsResult.error),
      generation,
    );
    return;
  }

  const transactions = transactionsResult.data.transactions;
  const listedAccounts = accountsResult.data.accounts;
  const missingAccounts = await fetchMissingAccounts(
    listedAccounts,
    transactions.flatMap((transaction) =>
      transaction.records.map((record) => record.account_id),
    ),
  );
  if (!missingAccounts.data) {
    setWidgetResourceError(
      "transactionPreview",
      key,
      apiErrorMessage(missingAccounts.error),
      generation,
    );
    return;
  }

  setWidgetResource(
    "transactionPreview",
    key,
    {
      accounts: [...listedAccounts, ...missingAccounts.data],
      transactions,
    },
    generation,
  );
};

/** The compact previews of one page definition in widget order. */
export const pagePreviewParams = (
  definition: PageDefinition | undefined,
): TransactionPreviewParams[] =>
  (definition?.widgets ?? []).flatMap((widget) =>
    widget.kind === "transactions" && widget.config.form === "preview"
      ? [{ filter: widget.config.filter, limit: widget.config.limit }]
      : [],
  );

/**
 * Mutation refresh fan-out: reloads loaded previews and never bootstraps one. A snapshot that no loaded page definition
 * still previews retires instead, so replaced and deleted pages stop refreshing it.
 */
export const refreshTransactionPreviews = async (): Promise<void> => {
  const previewed = new Set(
    Object.values(getPagesSnapshot().records).flatMap(({ record }) =>
      record?.source === "custom" || record?.definition.id === "overview"
        ? pagePreviewParams(record.definition).map(transactionPreviewKey)
        : [],
    ),
  );
  const loaded = getLoadedWidgetResourceKeys("transactionPreview");
  for (const key of loaded) {
    if (!previewed.has(key))
      invalidateWidgetResource("transactionPreview", key);
  }
  await Promise.all(
    loaded
      .filter((key) => previewed.has(key))
      .map((key) =>
        loadTransactionPreview(JSON.parse(key) as TransactionPreviewParams),
      ),
  );
};

/** Transactions held by the loaded snapshots of the given previews, in preview then row order. */
export const loadedTransactionPreviewTransactions = (
  previews: readonly TransactionPreviewParams[],
) =>
  previews.flatMap(
    (params) =>
      getWidgetsSnapshot().resources.transactionPreview[
        transactionPreviewKey(params)
      ]?.snapshot?.transactions ?? [],
  );

export const retryTransactionPreview = (
  params: TransactionPreviewParams,
): Promise<void> => loadTransactionPreview(params);

export const useTransactionPreviewResource = (
  params: TransactionPreviewParams,
  pageId: string,
  widgetId: string,
) => {
  const key = transactionPreviewKey(params);
  const view = useWidgetResourceView("transactionPreview", key);
  const month = localYearMonth();
  const { record } = usePageRecordView(pageId);
  const notices = JSON.stringify(
    record?.notices.filter((notice) => notice.widget_id === widgetId) ?? [],
  );

  useEffect(() => {
    const keyParams = JSON.parse(key) as TransactionPreviewParams;
    if (
      keyParams.filter === undefined &&
      !widgetResourceNeedsLoad("transactionPreview", key)
    ) {
      return;
    }
    void loadTransactionPreview(keyParams);
  }, [key, month, notices]);

  return view;
};
