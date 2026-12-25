import {
  type Account,
  type AccountsManagementParams,
  apiErrorMessage,
  fetchAccountsPage,
} from "@/api";
import { refreshFeaturedBalances } from "@/features/featured-balances";
import { refreshLedgerLookups } from "@/features/ledger";
import { refreshOverview } from "@/features/overview";
import {
  invalidateAccountHeaders,
  invalidateAccountRegisterPages,
  invalidateAllAccountRegisterPages,
  invalidateAllAccountTransactionCache,
  invalidateTransactionPages,
  invalidateTransactionTemplates,
  mergeAccountHeaderAccount,
  refreshManagementLists,
  useListResource,
} from "@/store";

const defaultAccountsPageParams: AccountsManagementParams = {
  accountTypes: [],
  includeHidden: true,
  q: "",
};

const normalizedAccountsPageParams = (
  params: AccountsManagementParams,
): AccountsManagementParams => ({
  accountTypes: [...params.accountTypes].sort(),
  includeHidden: params.includeHidden,
  q: params.q.trim(),
});

const accountsPageKey = (params: AccountsManagementParams): string =>
  `${params.includeHidden ? "hidden" : "visible"}:${params.accountTypes.join(",")}:${params.q.toLowerCase()}`;

export const useAccountsResource = (requested = defaultAccountsPageParams) => {
  const params = normalizedAccountsPageParams(requested);
  return useListResource(
    "accounts",
    accountsPageKey(params),
    async () => {
      const { accounts, balances, groups } = await fetchAccountsPage(params);
      if (!accounts.data) throw new Error(apiErrorMessage(accounts.error));
      if (!balances.data) throw new Error(apiErrorMessage(balances.error));
      if (!groups.data) throw new Error(apiErrorMessage(groups.error));
      return {
        accounts: accounts.data.accounts,
        balances: balances.data.balances,
        groups: groups.data.groups,
      };
    },
    (snapshot) => snapshot.accounts.length > 0,
  );
};

export const refreshAccountsAfterMutation = async (options?: {
  readonly account?: Account;
  readonly bulk?: boolean;
  readonly preserveAccountHeader?: boolean;
  readonly registerAccountId?: number;
  readonly templateCompatibilityChanged?: boolean;
}): Promise<void> => {
  if (options?.account && options.preserveAccountHeader) {
    mergeAccountHeaderAccount(options.account);
  } else {
    invalidateAccountHeaders();
  }
  if (options?.bulk) {
    invalidateAllAccountRegisterPages();
    invalidateAllAccountTransactionCache();
    invalidateTransactionPages();
  } else if (options?.registerAccountId !== undefined) {
    invalidateAccountRegisterPages(options.registerAccountId);
  }
  if (options?.templateCompatibilityChanged) {
    invalidateTransactionTemplates();
  }
  await Promise.all([
    refreshManagementLists(),
    refreshFeaturedBalances(),
    refreshOverview(),
    refreshLedgerLookups(),
  ]);
};
