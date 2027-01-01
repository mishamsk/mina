import { useState } from "react";

import {
  allTransactionLifecycles,
  apiErrorMessage,
  fetchTransactionPage,
} from "@/api";
import { namesRead, type PageNames } from "@/features/page-names";
import type { ResolvedScope } from "@/models/page-definition";
import {
  filterVariables,
  type InitiatedRange,
  type TransactionFilters,
  transactionFilterScopeTerm,
} from "@/models/transaction-filters";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import {
  getWidgetResource,
  refreshWidgetResources,
  useListResource,
} from "@/store";

import {
  type readTransactionPageFromSearchParams,
  transactionOffsetFromPage,
} from "./transaction-page-position";

export const refreshTransactionLists = () =>
  refreshWidgetResources(["transactionList"]);

type Position = ReturnType<typeof readTransactionPageFromSearchParams>;

/** Only a complete expression can be enclosed safely. A scope or date range alone includes every lifecycle. */
export const transactionListRequest = (
  { classes, search, filterText, expression }: TransactionFilters,
  scope: ResolvedScope | undefined,
  position: Position | { limit: number },
  page: PageNames | undefined,
  range?: InitiatedRange,
  anchorDate?: string,
  suggestCategories?: boolean,
) => {
  if ((scope || range) && filterText !== undefined && !expression) return;
  const preview = "limit" in position;
  const filter =
    filterText ?? (preview && scope ? "not lifecycle:expected" : undefined);
  const terms = [
    scope && transactionFilterScopeTerm(scope),
    range && `initiated>=${range.from}`,
    range && `initiated<=${range.to}`,
  ].filter(Boolean);
  if (terms.length && filter) terms.push(`(${filter})`);
  const scoped = terms.length ? terms.join(" and ") : filter;
  const names = filterVariables(filterText);
  return {
    anchorDate,
    filters: {
      classes,
      search,
      filterText: scoped ?? (preview ? undefined : allTransactionLifecycles),
    },
    limit: preview ? position.limit : position.pageSize,
    offset: preview
      ? 0
      : transactionOffsetFromPage(position.page, position.pageSize),
    page: page && names.length ? namesRead(page, names) : undefined,
    sort: preview ? defaultTransactionSort : position.sort,
    sortDirection: preview
      ? defaultTransactionSortDirection
      : position.sortDirection,
    suggestCategories,
  };
};

export type TransactionListRequest = NonNullable<
  ReturnType<typeof transactionListRequest>
>;

export const transactionRequestKey = (request: TransactionListRequest) =>
  JSON.stringify(request);

export const fetchTransactionList = async (request: TransactionListRequest) => {
  const result = await fetchTransactionPage(request);
  if (!result.data) throw new Error(apiErrorMessage(result.error));
  return result.data;
};

export const transactionListResource = (key: string) =>
  getWidgetResource("transactionList", key);

/** A table remounts on binding changes, so retained rows always belong to the same entity. */
export const useTransactionListResource = (
  request: TransactionListRequest | undefined,
  enabled: boolean,
  range?: InitiatedRange,
  options?: { pending?: boolean; forceOnMount?: boolean },
) => {
  const key = request ? transactionRequestKey(request) : "";
  const fetchSnapshot = async (generation: number) => {
    const { transactions, total_count, offset } = await fetchTransactionList(
      request!,
    );
    return {
      generation,
      transactions,
      totalCount: total_count,
      offset,
      listKey: transactionRequestKey({
        ...request!,
        anchorDate: undefined,
        offset,
      }),
    };
  };

  const { snapshot, resource, loading, errorMessage, retry, whenSettled } =
    useListResource(
      "transactionList",
      key,
      fetchSnapshot,
      (snapshot) => snapshot.transactions.length > 0,
      enabled && !!request,
      options,
    );
  // The list holds the last settled rows during paging. Never carry those across windows.
  const dates = range && `${range.from}/${range.to}`;
  const [settledDates, setSettledDates] = useState(dates);
  if (!loading && dates !== settledDates) setSettledDates(dates);
  const matching = snapshot?.key === key;
  return {
    key,
    resource,
    snapshot: matching || dates === settledDates ? snapshot : undefined,
    whenSettled,
    matching,
    loading,
    errorMessage,
    retry,
    filterError: !request
      ? "This transaction filter could not be applied."
      : undefined,
  };
};
