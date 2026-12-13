import { useEffect } from "react";

import {
  apiErrorMessage,
  fetchAccountList,
  fetchMissingAccounts,
  fetchTransactionPage,
} from "@/api";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import {
  getLoadedWidgetResourceKeys,
  getWidgetsSnapshot,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";
import { localYearMonth } from "@/utils/date";

interface TransactionPreviewParams {
  readonly limit: number;
}

const transactionPreviewKey = (params: TransactionPreviewParams): string =>
  JSON.stringify({ limit: params.limit });

const loadTransactionPreview = async (
  params: TransactionPreviewParams,
): Promise<void> => {
  const key = transactionPreviewKey(params);
  const generation = setWidgetResourceLoading("transactionPreview", key);
  const [transactionsResult, accountsResult] = await Promise.all([
    fetchTransactionPage({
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

/** Transactions held by loaded preview snapshots, in snapshot and row order. */
export const loadedTransactionPreviewTransactions = () =>
  Object.values(getWidgetsSnapshot().resources.transactionPreview).flatMap(
    (resource) => resource.snapshot?.transactions ?? [],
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
    if (!widgetResourceNeedsLoad("transactionPreview", key)) {
      return;
    }
    void loadTransactionPreview(JSON.parse(key) as TransactionPreviewParams);
  }, [key, month]);

  return view;
};
