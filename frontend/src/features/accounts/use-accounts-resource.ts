import { useEffect, useRef } from "react";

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
  clearAccountsPageLoading,
  getAccountsChart,
  getLoadedAccountsChartConsumers,
  invalidateAccountHeaders,
  invalidateAccountRegisterPages,
  invalidateAllAccountRegisterPages,
  invalidateAllAccountTransactionCache,
  invalidateTransactionPages,
  invalidateTransactionTemplates,
  mergeAccountHeaderAccount,
  setAccountsPage,
  setAccountsPageError,
  setAccountsPageFromCache,
  setAccountsPageLoading,
  useAccountsPageView,
} from "@/store";

/** The group register's chart consumer: every type, hidden accounts included, no search. */
export const accountGroupChartConsumer = "account-group";

const defaultAccountsPageParams: AccountsManagementParams = {
  accountTypes: [],
  includeHidden: true,
  q: "",
};
const accountsPageLoadGenerations = new Map<string, number>();
const currentAccountsPageParams = new Map<string, AccountsManagementParams>();
const accountsPageRefreshRetryDelayMs = 200;
const accountsPageRefreshAttempts = 8;

const normalizedAccountsPageParams = (
  params: AccountsManagementParams,
): AccountsManagementParams => ({
  accountTypes: [...params.accountTypes].sort(),
  includeHidden: params.includeHidden,
  q: params.q.trim(),
});

const accountsPageKey = (params: AccountsManagementParams): string =>
  `${params.includeHidden ? "hidden" : "visible"}:${params.accountTypes.join(",")}:${params.q.toLowerCase()}`;

const supersedeAccountsPageLoads = (consumer: string): number => {
  const generation = (accountsPageLoadGenerations.get(consumer) ?? 0) + 1;
  accountsPageLoadGenerations.set(consumer, generation);
  return generation;
};

const nextAccountsPageLoadGeneration = (
  consumer: string,
  params: AccountsManagementParams,
): number => {
  const generation = supersedeAccountsPageLoads(consumer);
  currentAccountsPageParams.set(consumer, params);
  setAccountsPageLoading(consumer, accountsPageKey(params));
  return generation;
};

const accountsPageLoaded = (
  result: Awaited<ReturnType<typeof fetchAccountsPage>>,
): boolean =>
  Boolean(result.accounts.data && result.balances.data && result.groups.data);

const waitForAccountsPageRetry = (): Promise<void> =>
  new Promise((resolve) => {
    window.setTimeout(resolve, accountsPageRefreshRetryDelayMs);
  });

const fetchAccountsPageWithRetries = async (
  params: AccountsManagementParams,
  shouldContinue: () => boolean,
): Promise<Awaited<ReturnType<typeof fetchAccountsPage>>> => {
  let result = await fetchAccountsPage(params, shouldContinue);
  for (
    let attempt = 1;
    attempt < accountsPageRefreshAttempts && !accountsPageLoaded(result);
    attempt += 1
  ) {
    if (!shouldContinue()) {
      return result;
    }
    await waitForAccountsPageRetry();
    if (!shouldContinue()) {
      return result;
    }
    result = await fetchAccountsPage(params, shouldContinue);
  }
  return result;
};

const loadAccountsPage = async (
  consumer: string,
  generation: number,
  params: AccountsManagementParams,
  shouldCommit: () => boolean = () => true,
): Promise<void> => {
  const isCurrentLoad = () =>
    accountsPageLoadGenerations.get(consumer) === generation;
  const commitCurrent = () => shouldCommit() && isCurrentLoad();

  const result = await fetchAccountsPageWithRetries(params, commitCurrent);
  if (!commitCurrent()) {
    if (isCurrentLoad()) {
      clearAccountsPageLoading(consumer);
    }
    return;
  }

  if (!result.accounts.data) {
    setAccountsPageError(consumer, apiErrorMessage(result.accounts.error));
    return;
  }

  if (!result.balances.data) {
    setAccountsPageError(consumer, apiErrorMessage(result.balances.error));
    return;
  }

  if (!result.groups.data) {
    setAccountsPageError(consumer, apiErrorMessage(result.groups.error));
    return;
  }

  setAccountsPage(consumer, {
    accounts: result.accounts.data.accounts,
    balances: result.balances.data.balances,
    groups: result.groups.data.groups,
    key: accountsPageKey(params),
  });
};

/** Reloads one consumer's current request; Retry for that chart. */
export const refreshAccountsPage = async (consumer: string): Promise<void> => {
  const params =
    currentAccountsPageParams.get(consumer) ?? defaultAccountsPageParams;
  await loadAccountsPage(
    consumer,
    nextAccountsPageLoadGeneration(consumer, params),
    params,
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
  await Promise.all(getLoadedAccountsChartConsumers().map(refreshAccountsPage));
  await Promise.all([
    refreshFeaturedBalances(),
    refreshOverview(),
    refreshLedgerLookups(),
  ]);
};

/** Loads one consumer's chart for its requested filters; each consumer keeps its own latest snapshot, request, error and Retry. */
export const useAccountsResource = (
  consumer: string,
  requestedParams: AccountsManagementParams = defaultAccountsPageParams,
) => {
  const accountsPage = useAccountsPageView(consumer);
  const mountedRef = useRef(false);
  const params = normalizedAccountsPageParams(requestedParams);
  const key = accountsPageKey(params);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    const chart = getAccountsChart(consumer);
    currentAccountsPageParams.set(consumer, params);
    if (chart.snapshot?.key === key && !chart.stale) {
      if (chart.requestKey !== key && (chart.loading || chart.errorMessage)) {
        supersedeAccountsPageLoads(consumer);
        setAccountsPageFromCache(consumer, key);
      }
      return;
    }
    if (chart.requestKey === key && (chart.loading || chart.errorMessage)) {
      return;
    }

    const generation = nextAccountsPageLoadGeneration(consumer, params);

    void loadAccountsPage(
      consumer,
      generation,
      params,
      () => mountedRef.current,
    );
  }, [
    accountsPage.errorMessage,
    accountsPage.loading,
    accountsPage.snapshot,
    accountsPage.stale,
    consumer,
    key,
  ]);

  return accountsPage;
};
