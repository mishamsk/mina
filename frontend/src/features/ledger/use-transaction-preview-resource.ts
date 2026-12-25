import { useEffect } from "react";

import {
  apiErrorMessage,
  fetchAccountList,
  fetchMissingAccounts,
  fetchTransactionPage,
  type PageDefinition,
  type Transaction,
  type TransactionsPreviewWidgetConfig,
} from "@/api";
import { loadedFlowRead } from "@/features/entity-overviews";
import { boundScope, isMissingScope } from "@/features/page-scope";
import type { ResolvedScope } from "@/models/page-definition";
import { transactionFilterScopeTerm } from "@/models/transaction-filters";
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

import { readLiveSearchParams } from "./transaction-page-position";

export type TransactionPreviewParams = Pick<
  TransactionsPreviewWidgetConfig,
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

/**
 * The request a compact preview sends: its configured filter, narrowed to the fixed scope it resolves to. Without a
 * configured filter a scoped request keeps leaving out expected transactions, as an unfiltered one does.
 */
export const transactionPreviewParams = (
  config: TransactionsPreviewWidgetConfig,
  scope: ResolvedScope | undefined,
): TransactionPreviewParams => {
  if (!scope) return { filter: config.filter, limit: config.limit };
  const term = transactionFilterScopeTerm(scope);
  return {
    filter:
      config.filter === undefined
        ? `${term} and not lifecycle:expected`
        : `${term} and (${config.filter})`,
    limit: config.limit,
  };
};

/**
 * One page's previews in widget order with the entity each binding resolves to, URL inputs read from `urlInputs`; a
 * binding that names no entity yields none.
 */
const pagePreviews = (
  definition: PageDefinition | undefined,
  urlInputs: URLSearchParams,
) =>
  (definition?.widgets ?? []).flatMap((widget) => {
    if (widget.kind !== "transactions" || widget.config.form !== "preview")
      return [];
    const scope = boundScope(widget.scope, definition?.scope, urlInputs);
    if (isMissingScope(scope) || (widget.scope && !scope)) return [];
    return [{ config: widget.config, scope }];
  });

/** The requests of one page's compact previews in widget order. */
export const pagePreviewParams = (
  definition: PageDefinition | undefined,
  urlInputs: URLSearchParams,
): TransactionPreviewParams[] =>
  pagePreviews(definition, urlInputs).flatMap(({ config, scope }) =>
    config.style === "table" ? [] : [transactionPreviewParams(config, scope)],
  );

/**
 * How many mounted previews show each snapshot key. A preview bound to a detail route's entity, which its stored
 * definition does not name, still refreshes while on screen.
 */
const mountedPreviewKeys = new Map<string, number>();

/**
 * Mutation refresh fan-out: reloads the loaded previews that a mounted preview shows or a loaded page definition
 * previews, keeping each snapshot on screen while it reloads, and never bootstraps one. Any other snapshot retires, so
 * replaced and deleted pages stop refreshing it.
 */
export const refreshTransactionPreviews = async (): Promise<void> => {
  const previewed = new Set([
    ...mountedPreviewKeys.keys(),
    ...Object.values(getPagesSnapshot().records).flatMap(({ record }) =>
      record
        ? pagePreviewParams(record.definition, readLiveSearchParams()).map(
            transactionPreviewKey,
          )
        : [],
    ),
  ]);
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

/**
 * Transactions one page's loaded previews show, in widget then row order: a compact preview's own snapshot, and a
 * `table` preview's overview rows up to its limit.
 */
export const loadedPagePreviewTransactions = (
  definition: PageDefinition | undefined,
  urlInputs: URLSearchParams,
): readonly Transaction[] =>
  pagePreviews(definition, urlInputs).flatMap(({ config, scope }) =>
    config.style === "table"
      ? ((scope &&
          loadedFlowRead({ entity: scope, query: {} })?.transactions?.slice(
            0,
            config.limit,
          )) ??
        [])
      : (getWidgetsSnapshot().resources.transactionPreview[
          transactionPreviewKey(transactionPreviewParams(config, scope))
        ]?.snapshot?.transactions ?? []),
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
    mountedPreviewKeys.set(key, (mountedPreviewKeys.get(key) ?? 0) + 1);
    return () => {
      const count = (mountedPreviewKeys.get(key) ?? 1) - 1;
      if (count > 0) mountedPreviewKeys.set(key, count);
      else mountedPreviewKeys.delete(key);
    };
  }, [key]);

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
