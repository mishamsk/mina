import { useEffect } from "react";

import type { Account, AccountBalance } from "@/api";
import {
  apiErrorMessage,
  fetchAccountBalances,
  fetchAccountList,
  fetchMissingAccounts,
} from "@/api";
import type { BalanceRow } from "@/store";
import {
  getLoadedWidgetResourceKeys,
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetResourceNeedsLoad,
} from "@/store";
import { localYearMonth } from "@/utils/date";

// The balances read takes no parameters, so one snapshot key serves every widget.
const balancesKey = "";

const balanceRows = (
  accounts: readonly Account[],
  balances: readonly AccountBalance[],
): readonly BalanceRow[] => {
  const accountsById = new Map(
    accounts.map((account) => [account.account_id, account]),
  );

  return balances.flatMap((balance) => {
    const account = accountsById.get(balance.account_id);
    return account ? [{ account, balance }] : [];
  });
};

const loadBalances = async (key: string): Promise<void> => {
  const generation = setWidgetResourceLoading("balances", key);
  const [accountsResult, balancesResult] = await Promise.all([
    fetchAccountList(),
    fetchAccountBalances(),
  ]);
  if (!accountsResult.data) {
    setWidgetResourceError(
      "balances",
      key,
      apiErrorMessage(accountsResult.error),
      generation,
    );
    return;
  }
  if (!balancesResult.data) {
    setWidgetResourceError(
      "balances",
      key,
      apiErrorMessage(balancesResult.error),
      generation,
    );
    return;
  }

  const listedAccounts = accountsResult.data.accounts;
  const balances = balancesResult.data.balances;
  const missingAccounts = await fetchMissingAccounts(
    listedAccounts,
    balances.map((balance) => balance.account_id),
  );
  if (!missingAccounts.data) {
    setWidgetResourceError(
      "balances",
      key,
      apiErrorMessage(missingAccounts.error),
      generation,
    );
    return;
  }

  setWidgetResource(
    "balances",
    key,
    {
      balanceRows: balanceRows(
        [...listedAccounts, ...missingAccounts.data],
        balances,
      ),
    },
    generation,
  );
};

export const retryBalances = (): Promise<void> => loadBalances(balancesKey);

/** Mutation refresh fan-out: reloads loaded balances and never bootstraps them. */
export const refreshBalances = async (): Promise<void> => {
  await Promise.all(getLoadedWidgetResourceKeys("balances").map(loadBalances));
};

export const useBalancesResource = () => {
  const view = useWidgetResourceView("balances", balancesKey);
  const month = localYearMonth();

  useEffect(() => {
    if (!widgetResourceNeedsLoad("balances", balancesKey)) {
      return;
    }
    void loadBalances(balancesKey);
  }, [month]);

  return view;
};
