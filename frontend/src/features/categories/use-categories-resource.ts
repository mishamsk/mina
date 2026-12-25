import {
  apiErrorMessage,
  type CategoriesManagementParams,
  fetchCategoriesPage,
} from "@/api";
import { refreshLedgerLookups } from "@/features/ledger";
import { refreshOverview } from "@/features/overview";
import {
  invalidateTransactionPages,
  refreshManagementLists,
  useListResource,
} from "@/store";

const normalizedCategoriesPageParams = (
  params: CategoriesManagementParams,
): CategoriesManagementParams => ({
  economicIntent: params.economicIntent,
  includeHidden: params.includeHidden,
  q: params.q.trim(),
});

const categoriesPageKey = (params: CategoriesManagementParams): string =>
  `${params.includeHidden ? "hidden" : "visible"}:${params.economicIntent ?? "all"}:${params.q.toLowerCase()}`;

export const useCategoriesResource = (
  requested: CategoriesManagementParams | undefined,
) => {
  const params = normalizedCategoriesPageParams(
    requested ?? { includeHidden: true, q: "" },
  );
  return useListResource(
    "categories",
    categoriesPageKey(params),
    async () => {
      const result = await fetchCategoriesPage(params);
      if (!result.categories.data)
        throw new Error(apiErrorMessage(result.categories.error));
      if (!result.groups.data)
        throw new Error(apiErrorMessage(result.groups.error));
      return {
        categories: result.categories.data.categories,
        groups: result.groups.data.groups,
      };
    },
    (snapshot) => snapshot.categories.length > 0,
    requested !== undefined,
  );
};

export const refreshCategoriesAfterMutation = async (options?: {
  readonly bulk?: boolean;
}): Promise<void> => {
  if (options?.bulk) invalidateTransactionPages();
  await Promise.all([
    refreshManagementLists(),
    refreshLedgerLookups(),
    refreshOverview(),
  ]);
};
