import {
  apiErrorMessage,
  fetchTransactionPage,
  type TransactionsPreviewWidgetConfig,
} from "@/api";
import type { ResolvedScope } from "@/models/page-definition";
import { transactionFilterScopeTerm } from "@/models/transaction-filters";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import { useListResource } from "@/store";
import { refreshListResources } from "@/store/widgets";

export const refreshTransactionPreviews = () =>
  refreshListResources(["transactionPreview"]);

/** Supplying any expression disables the list's implicit exclusion of expected rows. */
export const useTransactionPreviewResource = (
  { filter, limit }: TransactionsPreviewWidgetConfig,
  scope: ResolvedScope | undefined,
  enabled: boolean,
) => {
  const filterText = scope
    ? `${transactionFilterScopeTerm(scope)} and ${filter === undefined ? "not lifecycle:expected" : `(${filter})`}`
    : filter;
  const request = {
    filters: { classes: [], filterText },
    limit,
    offset: 0,
    sort: defaultTransactionSort,
    sortDirection: defaultTransactionSortDirection,
  };
  const { snapshot, key, errorMessage, retry } = useListResource(
    "transactionPreview",
    JSON.stringify(request),
    async () => {
      const result = await fetchTransactionPage(request);
      if (!result.data) throw new Error(apiErrorMessage(result.error));
      return { transactions: result.data.transactions };
    },
    (snapshot) => snapshot.transactions.length > 0,
    enabled,
  );
  return {
    errorMessage,
    retry,
    transactions: snapshot?.key === key ? snapshot.transactions : undefined,
  };
};
