import { apiErrorMessage, fetchTransactionPage } from "@/api";
import type { ResolvedScope } from "@/models/page-definition";
import {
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

/** Only a complete expression can be enclosed safely. A scope alone already includes every lifecycle. */
export const transactionListRequest = (
  { classes, search, filterText, expression }: TransactionFilters,
  scope: ResolvedScope | undefined,
  position: Position | { limit: number },
) => {
  if (filterText !== undefined && !expression) return;
  const preview = "limit" in position;
  const filter =
    filterText ?? (preview && scope ? "not lifecycle:expected" : undefined);
  const term = scope && transactionFilterScopeTerm(scope);
  const scoped = term && filter ? `${term} and (${filter})` : (term ?? filter);
  return {
    filters: { classes, search, filterText: scoped },
    includeExpectedByDefault: scoped === undefined && !preview,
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
  return {
    snapshot,
    matching: snapshot?.key === key,
    loading,
    errorMessage,
    retry,
    filterError: !request
      ? "This transaction filter could not be applied."
      : undefined,
  };
};
