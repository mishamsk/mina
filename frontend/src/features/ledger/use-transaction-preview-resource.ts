import { useState } from "react";

import {
  allTransactionLifecycles,
  apiErrorMessage,
  fetchTransactionPage,
} from "@/api";
import type { ResolvedScope } from "@/models/page-definition";
import {
  type InitiatedRange,
  type TransactionFilters,
  transactionFilterScopeTerm,
} from "@/models/transaction-filters";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import { useListResource } from "@/store";
import { refreshListResources } from "@/store/widgets";

import {
  type readTransactionPageFromSearchParams,
  transactionOffsetFromPage,
} from "./transaction-page-position";

export const refreshTransactionPreviews = () =>
  refreshListResources(["transactionList"]);

type Position = ReturnType<typeof readTransactionPageFromSearchParams>;

/** Only a complete expression can be enclosed safely. A scope or date range alone includes every lifecycle. */
export const transactionListRequest = (
  { classes, search, filterText, expression }: TransactionFilters,
  scope: ResolvedScope | undefined,
  position: Position | { limit: number },
  range?: InitiatedRange,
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
  return {
    filters: {
      classes,
      search,
      filterText: scoped ?? (preview ? undefined : allTransactionLifecycles),
    },
    limit: preview ? position.limit : position.pageSize,
    offset: preview
      ? 0
      : transactionOffsetFromPage(position.page, position.pageSize),
    sort: preview ? defaultTransactionSort : position.sort,
    sortDirection: preview
      ? defaultTransactionSortDirection
      : position.sortDirection,
  };
};

/** A table remounts on binding changes, so retained rows always belong to the same entity. */
export const useTransactionListResource = (
  request: ReturnType<typeof transactionListRequest>,
  enabled: boolean,
  range?: InitiatedRange,
) => {
  const { snapshot, key, loading, errorMessage, retry } = useListResource(
    "transactionList",
    request ? JSON.stringify(request) : "",
    async () => {
      const result = await fetchTransactionPage(request!);
      if (!result.data) throw new Error(apiErrorMessage(result.error));
      return {
        transactions: result.data.transactions,
        totalCount: result.data.total_count,
      };
    },
    (snapshot) => snapshot.transactions.length > 0,
    enabled && !!request,
  );
  // The list holds the last settled rows during paging. Never carry those across windows.
  const dates = range && `${range.from}/${range.to}`;
  const [settledDates, setSettledDates] = useState(dates);
  if (!loading && dates !== settledDates) setSettledDates(dates);
  const matching = snapshot?.key === key;
  return {
    snapshot: matching || dates === settledDates ? snapshot : undefined,
    matching,
    loading,
    errorMessage,
    retry,
    filterError: !request
      ? "This transaction filter could not be applied."
      : undefined,
  };
};
