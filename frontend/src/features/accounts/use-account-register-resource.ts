import { useEffect, useMemo } from "react";

import {
  type AccountRecordsPageParams,
  apiErrorMessage,
  fetchAccountHeader,
  fetchAccountRecordsPage,
  fetchGroupRecordsPage,
  fetchLedgerLookups,
  type GroupRecordsPageParams,
  type JournalRecord,
} from "@/api";
import {
  accountRegisterPageKey,
  type AccountRegisterPageSnapshot,
  clearAccountHeaderLoading,
  clearAccountRegisterPageLoading,
  clearGroupRegisterPageLoading,
  clearLedgerLookupsLoading,
  getAccountsSnapshot,
  getTransactionsSnapshot,
  groupRegisterPageKey,
  type GroupRegisterPageSnapshot,
  invalidateAccountHeader,
  setAccountHeader,
  setAccountHeaderError,
  setAccountHeaderLoading,
  setAccountRegisterPage,
  setAccountRegisterPageError,
  setAccountRegisterPageLoading,
  setGroupRegisterPage,
  setGroupRegisterPageError,
  setGroupRegisterPageLoading,
  setLedgerLookups,
  setLedgerLookupsError,
  setLedgerLookupsLoading,
  useAccountHeaderView,
  useAccountRegisterPageView,
  useAccountTransactionCacheView,
  useGroupRegisterPageView,
  useLedgerLookupsView,
} from "@/store";

export type AccountRegisterParams = AccountRecordsPageParams & {
  readonly accountId: number;
};

export type GroupRegisterParams = GroupRecordsPageParams;

const emptyRecords: readonly { readonly transaction_id: number }[] = [];

type RegisterPageSnapshot =
  AccountRegisterPageSnapshot | GroupRegisterPageSnapshot;

interface RegisterPageView {
  readonly displayedSnapshot: RegisterPageSnapshot | undefined;
  readonly errorMessage: string | undefined;
  readonly generation: number;
  readonly loading: boolean;
  readonly snapshot: RegisterPageSnapshot | undefined;
}

type RegisterFetchResult =
  | Awaited<ReturnType<typeof fetchAccountRecordsPage>>
  | Awaited<ReturnType<typeof fetchGroupRecordsPage>>;

interface RegisterResourceOptions<Params> {
  readonly visible?: boolean;
  readonly clearRegisterPageLoading: (
    params: Params,
    generation: number,
  ) => void;
  readonly fetchRegisterPage: (params: Params) => Promise<RegisterFetchResult>;
  readonly params: Params;
  readonly register: RegisterPageView;
  readonly registerPageKey: (params: Params) => string;
  readonly setRegisterPage: (
    params: Params,
    totalCount: number | undefined,
    records: readonly JournalRecord[],
    generation: number,
  ) => void;
  readonly setRegisterPageError: (
    params: Params,
    errorMessage: string,
    generation: number,
  ) => void;
  readonly setRegisterPageLoading: (params: Params) => number;
}

const loadLedgerLookups = async (
  shouldCommit: () => boolean = () => true,
): Promise<void> => {
  setLedgerLookupsLoading();

  const result = await fetchLedgerLookups();
  if (!shouldCommit()) {
    return;
  }

  if (
    result.accounts.data &&
    result.categories.data &&
    result.tags.data &&
    result.members.data
  ) {
    setLedgerLookups({
      accounts: result.accounts.data.accounts,
      categories: result.categories.data.categories,
      members: result.members.data.members,
      tags: result.tags.data.tags,
    });
    return;
  }

  setLedgerLookupsError(
    apiErrorMessage(
      result.accounts.error ??
        result.categories.error ??
        result.tags.error ??
        result.members.error,
    ),
  );
};

export const refreshAccountRegisterPage = async (
  params: AccountRegisterParams,
): Promise<void> => {
  const generation = setAccountRegisterPageLoading(params);

  const result = await fetchAccountRecordsPage(params.accountId, params);
  if (result.data) {
    setAccountRegisterPage(
      params,
      result.data.total_count,
      result.data.records,
      generation,
    );
    return;
  }

  setAccountRegisterPageError(
    params,
    apiErrorMessage(result.error),
    generation,
  );
};

export const refreshGroupRegisterPage = async (
  params: GroupRegisterParams,
): Promise<void> => {
  const generation = setGroupRegisterPageLoading(params);

  const result = await fetchGroupRecordsPage(params);
  if (result.data) {
    setGroupRegisterPage(
      params,
      result.data.total_count,
      result.data.records,
      generation,
    );
    return;
  }

  setGroupRegisterPageError(params, apiErrorMessage(result.error), generation);
};

const fetchAccountRegisterPage = (
  params: AccountRegisterParams,
): Promise<RegisterFetchResult> =>
  fetchAccountRecordsPage(params.accountId, params);

const fetchGroupRegisterPage = (
  params: GroupRegisterParams,
): Promise<RegisterFetchResult> => fetchGroupRecordsPage(params);

const useRegisterPageResource = <Params>({
  clearRegisterPageLoading,
  fetchRegisterPage,
  params,
  register,
  registerPageKey,
  setRegisterPage,
  setRegisterPageError,
  setRegisterPageLoading,
  visible = true,
}: RegisterResourceOptions<Params>) => {
  const lookups = useLedgerLookupsView();
  // Start both reads immediately. A failed hidden read resumes on first display.
  const loadRecords = visible || !register.errorMessage;
  const loadLookups = visible || !lookups.errorMessage;
  const records = register.displayedSnapshot?.records ?? emptyRecords;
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

  useEffect(() => {
    if (!loadRecords) return;
    const snapshot = getAccountsSnapshot();
    const key = registerPageKey(params);
    if (
      snapshot.registerPages[key] ||
      snapshot.registerLoadingPageKey === key
    ) {
      return;
    }

    let active = true;
    const generation = setRegisterPageLoading(params);

    void fetchRegisterPage(params).then((result) => {
      if (!active) {
        return;
      }

      if (result.data) {
        setRegisterPage(
          params,
          result.data.total_count,
          result.data.records,
          generation,
        );
        return;
      }

      setRegisterPageError(params, apiErrorMessage(result.error), generation);
    });

    return () => {
      active = false;
      clearRegisterPageLoading(params, generation);
    };
  }, [
    clearRegisterPageLoading,
    fetchRegisterPage,
    loadRecords,
    params,
    register.generation,
    registerPageKey,
    register.snapshot,
    setRegisterPage,
    setRegisterPageError,
    setRegisterPageLoading,
  ]);

  useEffect(() => {
    if (!loadLookups) return;
    const snapshot = getTransactionsSnapshot();
    if (snapshot.lookups || snapshot.lookupsLoading) {
      return;
    }

    let active = true;
    void loadLedgerLookups(() => active);

    return () => {
      active = false;
      clearLedgerLookupsLoading();
    };
  }, [loadLookups]);

  return {
    lookups,
    register,
    transactions,
  };
};

export const useAccountRegisterResource = (params: AccountRegisterParams) => {
  const register = useAccountRegisterPageView(params);
  return useRegisterPageResource({
    clearRegisterPageLoading: clearAccountRegisterPageLoading,
    fetchRegisterPage: fetchAccountRegisterPage,
    params,
    register,
    registerPageKey: accountRegisterPageKey,
    setRegisterPage: setAccountRegisterPage,
    setRegisterPageError: setAccountRegisterPageError,
    setRegisterPageLoading: setAccountRegisterPageLoading,
  });
};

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

    let active = true;
    const generation = setAccountHeaderLoading(accountId);

    void fetchAccountHeader(accountId).then((result) => {
      if (!active) {
        return;
      }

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

    return () => {
      active = false;
      clearAccountHeaderLoading(accountId, generation);
    };
  }, [header.generation, header.snapshot, accountId]);

  return {
    ...header,
    retry: () => invalidateAccountHeader(accountId),
  };
};

export const useGroupRegisterResource = (
  params: GroupRegisterParams,
  visible: boolean,
) => {
  const register = useGroupRegisterPageView(params);

  return useRegisterPageResource({
    clearRegisterPageLoading: clearGroupRegisterPageLoading,
    fetchRegisterPage: fetchGroupRegisterPage,
    params,
    register,
    registerPageKey: groupRegisterPageKey,
    setRegisterPage: setGroupRegisterPage,
    setRegisterPageError: setGroupRegisterPageError,
    setRegisterPageLoading: setGroupRegisterPageLoading,
    visible,
  });
};
