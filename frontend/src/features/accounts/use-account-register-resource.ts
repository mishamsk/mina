import { useEffect, useMemo, useState } from "react";

import {
  type AccountRecordsPageParams,
  apiErrorMessage,
  fetchAccountHeader,
  fetchAccountRecordsPage,
  fetchGroupRecordsPage,
  type GroupRecordsPageParams,
} from "@/api";
import { useLedgerLookupsResource } from "@/features/ledger";
import {
  accountRegisterPageKey,
  getAccountsSnapshot,
  groupRegisterPageKey,
  invalidateAccountHeader,
  setAccountHeader,
  setAccountHeaderError,
  setAccountHeaderLoading,
  setRegisterPage,
  setRegisterPageError,
  setRegisterPageLoading,
  useAccountHeaderView,
  useAccountsStore,
  useAccountTransactionCacheView,
  useRegisterPageView,
} from "@/store";

export type AccountRegisterParams = AccountRecordsPageParams & {
  readonly accountId: number;
};

export type GroupRegisterParams = GroupRecordsPageParams;

const emptyRecords: readonly { readonly transaction_id: number }[] = [];

/** Reads one register page into the store, where every register showing that key shares it. */
const loadRegisterPage = async (
  key: string,
  params: AccountRegisterParams | GroupRegisterParams,
  fetchPage: () => ReturnType<
    typeof fetchAccountRecordsPage | typeof fetchGroupRecordsPage
  >,
): Promise<void> => {
  const generation = setRegisterPageLoading(key);
  const result = await fetchPage();
  if (result.data) {
    setRegisterPage(
      key,
      {
        params,
        records: result.data.records,
        totalCount: result.data.total_count,
      },
      generation,
    );
    return;
  }
  setRegisterPageError(key, apiErrorMessage(result.error), generation);
};

export const refreshAccountRegisterPage = (
  params: AccountRegisterParams,
): Promise<void> =>
  loadRegisterPage(accountRegisterPageKey(params), params, () =>
    fetchAccountRecordsPage(params.accountId, params),
  );

export const refreshGroupRegisterPage = (
  params: GroupRegisterParams,
): Promise<void> =>
  loadRegisterPage(groupRegisterPageKey(params), params, () =>
    fetchGroupRecordsPage(params),
  );

/**
 * One register instance. It reads its exact page unless that page is cached or already being read, and a read finishes
 * even if this instance unmounts, so any other register showing the same key gets the result. While its page loads it
 * keeps showing the page it last displayed for the same target, as long as that page stays cached.
 */
const useRegisterPageResource = <Params>(
  params: Params,
  key: string,
  target: string,
  refresh: (params: Params) => Promise<void>,
) => {
  const register = useRegisterPageView(key);
  const [shown, setShown] = useState<{ key: string; target: string }>();
  if (register.snapshot && shown?.key !== key) setShown({ key, target });
  const fallbackKey = shown?.target === target ? shown.key : undefined;
  const fallback = useAccountsStore((state) =>
    fallbackKey === undefined ? undefined : state.registerPages[fallbackKey],
  );
  const displayedSnapshot = register.snapshot ?? fallback;
  const lookups = useLedgerLookupsResource();
  const records = displayedSnapshot?.records ?? emptyRecords;
  const transactionIds = useMemo(
    () => records.map((record) => record.transaction_id),
    [records],
  );
  const transactionCache = useAccountTransactionCacheView();
  const transactions = useMemo(
    () =>
      [...new Set(transactionIds)].flatMap((transactionId) => {
        const transaction =
          transactionCache.transactionCache[transactionId]?.transaction;
        return transaction ? [transaction] : [];
      }),
    [transactionCache.transactionCache, transactionIds],
  );

  // An invalidation advances the generation and releases every loading flag, so each mounted register reads again.
  useEffect(() => {
    const snapshot = getAccountsSnapshot();
    if (snapshot.registerPages[key] || snapshot.registerPageLoading[key]) {
      return;
    }
    void refresh(params);
  }, [key, params, refresh, register.generation]);

  return {
    lookups,
    register: { ...register, displayedSnapshot },
    transactions,
  };
};

export const useAccountRegisterResource = (params: AccountRegisterParams) =>
  useRegisterPageResource(
    params,
    accountRegisterPageKey(params),
    `account:${params.accountId}`,
    refreshAccountRegisterPage,
  );

export const useGroupRegisterResource = (params: GroupRegisterParams) =>
  useRegisterPageResource(
    params,
    groupRegisterPageKey(params),
    `group:${params.accountFqnPrefix}`,
    refreshGroupRegisterPage,
  );

/** The shared account header; a read finishes even if its reader unmounts, so another reader of that account gets it. */
export const useAccountHeaderResource = (accountId: number) => {
  const header = useAccountHeaderView(accountId);
  useEffect(() => {
    const snapshot = getAccountsSnapshot();
    if (
      snapshot.accountHeaders[accountId] ||
      snapshot.accountHeaderLoading[accountId]
    ) {
      return;
    }

    const generation = setAccountHeaderLoading(accountId);
    void fetchAccountHeader(accountId).then((result) => {
      if (
        result.account.data &&
        result.balances.data &&
        result.creditLimitHistory.data
      ) {
        setAccountHeader(
          accountId,
          {
            account: result.account.data,
            balances: result.balances.data.balances,
            creditLimitHistory:
              result.creditLimitHistory.data.credit_limit_history,
          },
          generation,
        );
        return;
      }

      setAccountHeaderError(
        accountId,
        apiErrorMessage(
          result.account.error ??
            result.balances.error ??
            result.creditLimitHistory.error,
        ),
        generation,
      );
    });
  }, [header.generation, header.snapshot, accountId]);

  return {
    ...header,
    retry: () => invalidateAccountHeader(accountId),
  };
};
