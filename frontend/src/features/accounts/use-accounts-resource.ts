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
  type AccountChart,
  clearAccountChartLoading,
  getAccountsSnapshot,
  invalidateAccountHeaders,
  invalidateAccountRegisterPages,
  invalidateAccountsPage,
  invalidateAllAccountRegisterPages,
  invalidateAllAccountTransactionCache,
  invalidateTransactionPages,
  invalidateTransactionTemplates,
  mergeAccountHeaderAccount,
  setAccountChart,
  setAccountChartError,
  setAccountChartFromCache,
  setAccountChartLoading,
  useAccountChartView,
} from "@/store";

const accountCharts: readonly AccountChart[] = ["list", "unfiltered"];
const chartLoadGenerations: Record<AccountChart, number> = {
  list: 0,
  unfiltered: 0,
};
const defaultAccountsPageParams: AccountsManagementParams = {
  accountTypes: [],
  includeHidden: true,
  q: "",
};
/** The Accounts list's current request; the unfiltered chart always uses the default parameters. */
let currentAccountsPageParams = defaultAccountsPageParams;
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

const chartParams = (chart: AccountChart): AccountsManagementParams =>
  chart === "list" ? currentAccountsPageParams : defaultAccountsPageParams;

const nextChartLoadGeneration = (
  chart: AccountChart,
  params: AccountsManagementParams,
): number => {
  chartLoadGenerations[chart] += 1;
  if (chart === "list") currentAccountsPageParams = params;
  setAccountChartLoading(chart, accountsPageKey(params));
  return chartLoadGenerations[chart];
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
  chart: AccountChart,
  generation: number,
  params: AccountsManagementParams,
  shouldCommit: () => boolean = () => true,
): Promise<void> => {
  const { chartInvalidation } = getAccountsSnapshot();
  const isCurrentLoad = () => chartLoadGenerations[chart] === generation;
  // A load that an invalidation overtook may hold pre-mutation data; the chart stays stale instead.
  const commitCurrent = () =>
    shouldCommit() &&
    isCurrentLoad() &&
    getAccountsSnapshot().chartInvalidation === chartInvalidation;

  const result = await fetchAccountsPageWithRetries(params, commitCurrent);
  if (!commitCurrent()) {
    if (isCurrentLoad()) {
      clearAccountChartLoading(chart);
    }
    return;
  }

  if (!result.accounts.data) {
    setAccountChartError(chart, apiErrorMessage(result.accounts.error));
    return;
  }

  if (!result.balances.data) {
    setAccountChartError(chart, apiErrorMessage(result.balances.error));
    return;
  }

  if (!result.groups.data) {
    setAccountChartError(chart, apiErrorMessage(result.groups.error));
    return;
  }

  setAccountChart(chart, {
    accounts: result.accounts.data.accounts,
    balances: result.balances.data.balances,
    groups: result.groups.data.groups,
    key: accountsPageKey(params),
  });
};

const refreshAccountChart = async (chart: AccountChart): Promise<void> => {
  const params = chartParams(chart);
  await loadAccountsPage(chart, nextChartLoadGeneration(chart, params), params);
};

/** Reloads the Accounts list's current request. */
export const refreshAccountsPage = (): Promise<void> =>
  refreshAccountChart("list");

/** Reloads the unfiltered chart that group summaries render. */
export const refreshUnfilteredAccounts = (): Promise<void> =>
  refreshAccountChart("unfiltered");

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
  // Stale first so no pre-mutation snapshot is restored from cache; refresh only a chart that has loaded or is loading.
  const { charts } = getAccountsSnapshot();
  invalidateAccountsPage();
  await Promise.all(
    accountCharts
      .filter((chart) => charts[chart].snapshot || charts[chart].loading)
      .map(refreshAccountChart),
  );
  await Promise.all([
    refreshFeaturedBalances(),
    refreshOverview(),
    refreshLedgerLookups(),
  ]);
};

const useAccountChartResource = (
  chart: AccountChart,
  requestedParams: AccountsManagementParams,
) => {
  const accountsPage = useAccountChartView(chart);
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
    const snapshot = getAccountsSnapshot().charts[chart];
    if (chart === "list") currentAccountsPageParams = params;
    if (snapshot.snapshot?.key === key && !snapshot.stale) {
      if (
        snapshot.requestKey !== key &&
        (snapshot.loading || snapshot.errorMessage)
      ) {
        chartLoadGenerations[chart] += 1;
        setAccountChartFromCache(chart, key);
      }
      return;
    }
    if (
      snapshot.requestKey === key &&
      (snapshot.loading || snapshot.errorMessage)
    ) {
      return;
    }

    const generation = nextChartLoadGeneration(chart, params);

    void loadAccountsPage(chart, generation, params, () => mountedRef.current);
  }, [
    accountsPage.errorMessage,
    accountsPage.loading,
    accountsPage.snapshot,
    accountsPage.stale,
    chart,
    key,
  ]);

  return {
    ...accountsPage,
    resultReady:
      accountsPage.snapshot?.key === key ||
      (accountsPage.requestKey === key &&
        accountsPage.errorMessage !== undefined),
  };
};

/** The Accounts list's chart for its current request. */
export const useAccountsResource = (params: AccountsManagementParams) =>
  useAccountChartResource("list", params);

/** The unfiltered chart, shared by every group summary and never by the Accounts list. */
export const useUnfilteredAccountsResource = () =>
  useAccountChartResource("unfiltered", defaultAccountsPageParams);
