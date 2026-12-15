import { useEffect } from "react";

import {
  apiErrorMessage,
  fetchAccountList,
  fetchMissingAccounts,
  fetchTransactionPage,
} from "@/api";
import { transactionFilterUsesRelativeTime } from "@/models/transaction-filters";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import {
  getLoadedWidgetResourceKeys,
  getWidgetResource,
  getWidgetsSnapshot,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";
import { localYearMonth } from "@/utils/date";

export interface TransactionPreviewParams {
  /** Fixed filter expression, sent as written. */
  readonly filter?: string;
  readonly limit: number;
}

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

/** Mutation refresh fan-out: reloads loaded previews and never bootstraps one. */
export const refreshTransactionPreviews = async (): Promise<void> => {
  await Promise.all(
    getLoadedWidgetResourceKeys("transactionPreview").map((key) =>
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
) => {
  const key = transactionPreviewKey(params);
  const view = useWidgetResourceView("transactionPreview", key);
  const month = localYearMonth();

  useEffect(() => {
    const keyParams = JSON.parse(key) as TransactionPreviewParams;
    const revalidate =
      transactionFilterUsesRelativeTime({ filterText: keyParams.filter }) &&
      !getWidgetResource("transactionPreview", key).loading;
    if (!revalidate && !widgetResourceNeedsLoad("transactionPreview", key)) {
      return;
    }
    void loadTransactionPreview(keyParams);
  }, [key, month]);

  return view;
};
