import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type {
  Account,
  AccountBalance,
  AccountRecordsPageParams,
  CreditLimitHistory,
  GroupRecordsPageParams,
  GroupState,
  JournalRecord,
  Transaction,
} from "@/api";

import { createSelectors } from "./selectors";

export interface AccountsPageSnapshot {
  readonly accounts: readonly Account[];
  readonly balances: readonly AccountBalance[];
  readonly groups: readonly GroupState[];
  readonly key: string;
  readonly loadedAt: string;
}

export interface AccountHeaderSnapshot {
  readonly account: Account;
  readonly balances: readonly AccountBalance[];
  readonly creditLimitHistory: readonly CreditLimitHistory[];
  readonly loadedAt: string;
}

export interface AccountRegisterPageSnapshot {
  readonly loadedAt: string;
  readonly params: AccountRecordsPageParams & { readonly accountId: number };
  readonly records: readonly JournalRecord[];
  readonly totalCount: number | undefined;
}

export interface GroupRegisterPageSnapshot {
  readonly loadedAt: string;
  readonly params: GroupRecordsPageParams;
  readonly records: readonly JournalRecord[];
  readonly totalCount: number | undefined;
}

export interface AccountTransactionSnapshot {
  readonly loadedAt: string;
  readonly transaction: Transaction;
}

/** One chart consumer's latest snapshot and the state of its current request. */
export interface AccountsChartState {
  readonly errorMessage: string | undefined;
  /** Advances with every load start, cache restore and invalidation; only the latest load may commit. */
  readonly generation: number;
  readonly loading: boolean;
  readonly requestKey: string | undefined;
  readonly snapshot: AccountsPageSnapshot | undefined;
  readonly stale: boolean;
}

interface AccountsState {
  readonly accountHeaderErrors: Readonly<Record<number, string>>;
  readonly accountHeaderGeneration: number;
  readonly accountHeaderLoading: Readonly<Record<number, boolean>>;
  readonly accountHeaders: Readonly<Record<number, AccountHeaderSnapshot>>;
  readonly registerLastLoadedPageKeyByAccountId: Readonly<
    Record<number, string>
  >;
  readonly registerLastLoadedPageKeyByGroupPrefix: Readonly<
    Record<string, string>
  >;
  readonly registerPageGeneration: number;
  readonly registerLoadingPageKey: string | undefined;
  readonly registerPageErrors: Readonly<Record<string, string>>;
  readonly registerPages: Readonly<
    Record<string, AccountRegisterPageSnapshot | GroupRegisterPageSnapshot>
  >;
  /** Chart state by consumer, such as a page widget or the group register. */
  readonly charts: Readonly<Record<string, AccountsChartState>>;
  readonly transactionCache: Readonly<
    Record<number, AccountTransactionSnapshot>
  >;
}

const initialAccountsState: AccountsState = {
  accountHeaderErrors: {},
  accountHeaderGeneration: 1,
  accountHeaderLoading: {},
  accountHeaders: {},
  registerLastLoadedPageKeyByAccountId: {},
  registerLastLoadedPageKeyByGroupPrefix: {},
  registerPageGeneration: 1,
  registerLoadingPageKey: undefined,
  registerPageErrors: {},
  registerPages: {},
  charts: {},
  transactionCache: {},
};

const accountsStore = create<AccountsState>()(
  devtools(() => initialAccountsState, { name: "AccountsStore" }),
);

export const useAccountsStore = createSelectors(accountsStore);

const emptyAccountsChart: AccountsChartState = {
  errorMessage: undefined,
  generation: 0,
  loading: false,
  requestKey: undefined,
  snapshot: undefined,
  stale: false,
};

/** One consumer's chart; a consumer that has not loaded yet has an empty chart. */
export const getAccountsChart = (consumer: string): AccountsChartState =>
  accountsStore.getState().charts[consumer] ?? emptyAccountsChart;

/** Consumers whose chart holds a snapshot or has a load in flight. */
export const getLoadedAccountsChartConsumers = (): readonly string[] =>
  Object.entries(accountsStore.getState().charts).flatMap(
    ([consumer, chart]) => (chart.snapshot || chart.loading ? [consumer] : []),
  );

export const useAccountsPageView = (consumer: string) =>
  useAccountsStore(
    useShallow((state) => state.charts[consumer] ?? emptyAccountsChart),
  );

const updateAccountsChart = (
  consumer: string,
  update: (chart: AccountsChartState) => AccountsChartState,
  action: string,
): void => {
  useAccountsStore.setState(
    (state) => ({
      charts: {
        ...state.charts,
        [consumer]: update(state.charts[consumer] ?? emptyAccountsChart),
      },
    }),
    false,
    `AccountsStore/${action}`,
  );
};

export const accountRegisterPageKey = (
  params: AccountRecordsPageParams & { readonly accountId: number },
): string =>
  `${params.accountId}:${params.limit}:${params.offset}:${
    params.includeRunningBalance ? "running" : "plain"
  }`;

export const groupRegisterPageKey = (params: GroupRecordsPageParams): string =>
  `group:${encodeURIComponent(params.accountFqnPrefix)}:${params.limit}:${params.offset}`;

export const useAccountHeaderView = (accountId: number) =>
  useAccountsStore(
    useShallow((state) => ({
      errorMessage: state.accountHeaderErrors[accountId],
      generation: state.accountHeaderGeneration,
      loading: state.accountHeaderLoading[accountId] ?? false,
      snapshot: state.accountHeaders[accountId],
    })),
  );

export const useAccountRegisterPageView = (
  params: AccountRecordsPageParams & { readonly accountId: number },
) => {
  const key = accountRegisterPageKey(params);
  return useAccountsStore(
    useShallow((state) => {
      const snapshot = state.registerPages[key];
      const fallbackKey =
        state.registerLastLoadedPageKeyByAccountId[params.accountId];
      const fallbackSnapshot = fallbackKey
        ? state.registerPages[fallbackKey]
        : undefined;

      return {
        displayedSnapshot: snapshot ?? fallbackSnapshot,
        errorMessage: state.registerPageErrors[key],
        generation: state.registerPageGeneration,
        loading: state.registerLoadingPageKey === key,
        snapshot,
      };
    }),
  );
};

export const useGroupRegisterPageView = (params: GroupRecordsPageParams) => {
  const key = groupRegisterPageKey(params);
  return useAccountsStore(
    useShallow((state) => {
      const snapshot = state.registerPages[key] as
        GroupRegisterPageSnapshot | undefined;
      const fallbackKey =
        state.registerLastLoadedPageKeyByGroupPrefix[params.accountFqnPrefix];
      const fallbackSnapshot = fallbackKey
        ? (state.registerPages[fallbackKey] as
            GroupRegisterPageSnapshot | undefined)
        : undefined;

      return {
        displayedSnapshot: snapshot ?? fallbackSnapshot,
        errorMessage: state.registerPageErrors[key],
        generation: state.registerPageGeneration,
        loading: state.registerLoadingPageKey === key,
        snapshot,
      };
    }),
  );
};

export const useAccountTransactionCacheView = () =>
  useAccountsStore(
    useShallow((state) => ({
      transactionCache: state.transactionCache,
    })),
  );

export const getAccountsSnapshot = (): AccountsState =>
  useAccountsStore.getState();

/** Starts a load for one consumer and returns its generation. */
export const setAccountsPageLoading = (
  consumer: string,
  key: string,
): number => {
  const generation = getAccountsChart(consumer).generation + 1;
  updateAccountsChart(
    consumer,
    (chart) => ({
      ...chart,
      errorMessage: undefined,
      generation,
      loading: true,
      requestKey: key,
    }),
    "setAccountsPageLoading",
  );
  return generation;
};

export const clearAccountsPageLoading = (consumer: string): void => {
  updateAccountsChart(
    consumer,
    (chart) => ({ ...chart, loading: false, requestKey: undefined }),
    "clearAccountsPageLoading",
  );
};

/** Restores the loaded snapshot as the current request, superseding pending loads. */
export const setAccountsPageFromCache = (
  consumer: string,
  key: string,
): void => {
  updateAccountsChart(
    consumer,
    (chart) => ({
      ...chart,
      errorMessage: undefined,
      generation: chart.generation + 1,
      loading: false,
      requestKey: key,
    }),
    "setAccountsPageFromCache",
  );
};

export const setAccountsPage = (
  consumer: string,
  snapshot: Omit<AccountsPageSnapshot, "loadedAt">,
): void => {
  updateAccountsChart(
    consumer,
    (chart) => ({
      errorMessage: undefined,
      generation: chart.generation,
      loading: false,
      requestKey: snapshot.key,
      snapshot: {
        ...snapshot,
        loadedAt: new Date().toISOString(),
      },
      stale: false,
    }),
    "setAccountsPage",
  );
};

export const setAccountsPageError = (
  consumer: string,
  errorMessage: string,
): void => {
  updateAccountsChart(
    consumer,
    (chart) => ({ ...chart, errorMessage, loading: false }),
    "setAccountsPageError",
  );
};

/** Marks every consumer's chart stale and supersedes its pending load, so each reloads when next used. */
export const invalidateAccountsPage = (): void => {
  useAccountsStore.setState(
    (state) => ({
      charts: Object.fromEntries(
        Object.entries(state.charts).map(([consumer, chart]) => [
          consumer,
          {
            ...chart,
            errorMessage: undefined,
            generation: chart.generation + 1,
            loading: false,
            stale: true,
          },
        ]),
      ),
    }),
    false,
    "AccountsStore/invalidateAccountsPage",
  );
};

export const setAccountHeaderLoading = (accountId: number): number => {
  const generation = useAccountsStore.getState().accountHeaderGeneration;
  useAccountsStore.setState(
    (state) => {
      const accountHeaderErrors = { ...state.accountHeaderErrors };
      delete accountHeaderErrors[accountId];
      return {
        accountHeaderErrors,
        accountHeaderLoading: {
          ...state.accountHeaderLoading,
          [accountId]: true,
        },
      };
    },
    false,
    "AccountsStore/setAccountHeaderLoading",
  );
  return generation;
};

export const clearAccountHeaderLoading = (
  accountId: number,
  generation: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      if (state.accountHeaderGeneration !== generation) {
        return state;
      }
      return {
        accountHeaderLoading: {
          ...state.accountHeaderLoading,
          [accountId]: false,
        },
      };
    },
    false,
    "AccountsStore/clearAccountHeaderLoading",
  );
};

export const setAccountHeader = (
  accountId: number,
  snapshot: Omit<AccountHeaderSnapshot, "loadedAt">,
  generation: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      if (state.accountHeaderGeneration !== generation) {
        return state;
      }
      const accountHeaderErrors = { ...state.accountHeaderErrors };
      delete accountHeaderErrors[accountId];
      return {
        accountHeaderErrors,
        accountHeaderLoading: {
          ...state.accountHeaderLoading,
          [accountId]: false,
        },
        accountHeaders: {
          ...state.accountHeaders,
          [accountId]: {
            ...snapshot,
            loadedAt: new Date().toISOString(),
          },
        },
      };
    },
    false,
    "AccountsStore/setAccountHeader",
  );
};

export const setAccountHeaderError = (
  accountId: number,
  errorMessage: string,
  generation: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      if (state.accountHeaderGeneration !== generation) {
        return state;
      }
      return {
        accountHeaderErrors: {
          ...state.accountHeaderErrors,
          [accountId]: errorMessage,
        },
        accountHeaderLoading: {
          ...state.accountHeaderLoading,
          [accountId]: false,
        },
      };
    },
    false,
    "AccountsStore/setAccountHeaderError",
  );
};

export const invalidateAccountHeaders = (): void => {
  useAccountsStore.setState(
    (state) => ({
      accountHeaderErrors: {},
      accountHeaderGeneration: state.accountHeaderGeneration + 1,
      accountHeaders: {},
    }),
    false,
    "AccountsStore/invalidateAccountHeaders",
  );
};

export const invalidateAccountHeader = (accountId: number): void => {
  useAccountsStore.setState(
    (state) => {
      const accountHeaderErrors = { ...state.accountHeaderErrors };
      const accountHeaders = { ...state.accountHeaders };
      delete accountHeaderErrors[accountId];
      delete accountHeaders[accountId];
      return {
        accountHeaderErrors,
        accountHeaderGeneration: state.accountHeaderGeneration + 1,
        accountHeaders,
      };
    },
    false,
    "AccountsStore/invalidateAccountHeader",
  );
};

export const mergeAccountHeaderAccount = (account: Account): void => {
  useAccountsStore.setState(
    (state) => {
      const snapshot = state.accountHeaders[account.account_id];
      if (!snapshot) {
        return state;
      }
      return {
        accountHeaders: {
          ...state.accountHeaders,
          [account.account_id]: {
            ...snapshot,
            account,
          },
        },
      };
    },
    false,
    "AccountsStore/mergeAccountHeaderAccount",
  );
};

export const setAccountRegisterPageLoading = (
  params: AccountRecordsPageParams & { readonly accountId: number },
): number => {
  const generation = useAccountsStore.getState().registerPageGeneration;
  const key = accountRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      const registerPageErrors = { ...state.registerPageErrors };
      delete registerPageErrors[key];
      return {
        registerLoadingPageKey: key,
        registerPageErrors,
      };
    },
    false,
    "AccountsStore/setAccountRegisterPageLoading",
  );
  return generation;
};

export const setGroupRegisterPageLoading = (
  params: GroupRecordsPageParams,
): number => {
  const generation = useAccountsStore.getState().registerPageGeneration;
  const key = groupRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      const registerPageErrors = { ...state.registerPageErrors };
      delete registerPageErrors[key];
      return {
        registerLoadingPageKey: key,
        registerPageErrors,
      };
    },
    false,
    "AccountsStore/setGroupRegisterPageLoading",
  );
  return generation;
};

export const clearAccountRegisterPageLoading = (
  params: AccountRecordsPageParams & { readonly accountId: number },
  generation: number,
): void => {
  const key = accountRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      return {
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
      };
    },
    false,
    "AccountsStore/clearAccountRegisterPageLoading",
  );
};

export const clearGroupRegisterPageLoading = (
  params: GroupRecordsPageParams,
  generation: number,
): void => {
  const key = groupRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      return {
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
      };
    },
    false,
    "AccountsStore/clearGroupRegisterPageLoading",
  );
};

export const setAccountRegisterPage = (
  params: AccountRecordsPageParams & { readonly accountId: number },
  totalCount: number | undefined,
  records: readonly JournalRecord[],
  generation: number,
): void => {
  const key = accountRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      const registerPageErrors = { ...state.registerPageErrors };
      delete registerPageErrors[key];
      return {
        registerLastLoadedPageKeyByAccountId: {
          ...state.registerLastLoadedPageKeyByAccountId,
          [params.accountId]: key,
        },
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
        registerPageErrors,
        registerPages: {
          ...state.registerPages,
          [key]: {
            loadedAt: new Date().toISOString(),
            params,
            records,
            totalCount,
          },
        },
      };
    },
    false,
    "AccountsStore/setAccountRegisterPage",
  );
};

export const setGroupRegisterPage = (
  params: GroupRecordsPageParams,
  totalCount: number | undefined,
  records: readonly JournalRecord[],
  generation: number,
): void => {
  const key = groupRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      const registerPageErrors = { ...state.registerPageErrors };
      delete registerPageErrors[key];
      return {
        registerLastLoadedPageKeyByGroupPrefix: {
          ...state.registerLastLoadedPageKeyByGroupPrefix,
          [params.accountFqnPrefix]: key,
        },
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
        registerPageErrors,
        registerPages: {
          ...state.registerPages,
          [key]: {
            loadedAt: new Date().toISOString(),
            params,
            records,
            totalCount,
          },
        },
      };
    },
    false,
    "AccountsStore/setGroupRegisterPage",
  );
};

export const setAccountRegisterPageError = (
  params: AccountRecordsPageParams & { readonly accountId: number },
  errorMessage: string,
  generation: number,
): void => {
  const key = accountRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      return {
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
        registerPageErrors: {
          ...state.registerPageErrors,
          [key]: errorMessage,
        },
      };
    },
    false,
    "AccountsStore/setAccountRegisterPageError",
  );
};

export const setGroupRegisterPageError = (
  params: GroupRecordsPageParams,
  errorMessage: string,
  generation: number,
): void => {
  const key = groupRegisterPageKey(params);
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      return {
        registerLoadingPageKey:
          state.registerLoadingPageKey === key
            ? undefined
            : state.registerLoadingPageKey,
        registerPageErrors: {
          ...state.registerPageErrors,
          [key]: errorMessage,
        },
      };
    },
    false,
    "AccountsStore/setGroupRegisterPageError",
  );
};

export const invalidateAccountRegisterPages = (accountId: number): void => {
  useAccountsStore.setState(
    (state) => {
      const registerPages = Object.fromEntries(
        Object.entries(state.registerPages).filter(
          ([key]) => !key.startsWith(`${accountId}:`),
        ),
      );
      const registerPageErrors = Object.fromEntries(
        Object.entries(state.registerPageErrors).filter(
          ([key]) => !key.startsWith(`${accountId}:`),
        ),
      );
      const registerLastLoadedPageKeyByAccountId = {
        ...state.registerLastLoadedPageKeyByAccountId,
      };
      delete registerLastLoadedPageKeyByAccountId[accountId];

      return {
        registerLastLoadedPageKeyByAccountId,
        registerPageGeneration: state.registerPageGeneration + 1,
        registerLoadingPageKey: state.registerLoadingPageKey?.startsWith(
          `${accountId}:`,
        )
          ? undefined
          : state.registerLoadingPageKey,
        registerPageErrors,
        registerPages,
      };
    },
    false,
    "AccountsStore/invalidateAccountRegisterPages",
  );
};

export const invalidateGroupRegisterPages = (): void => {
  useAccountsStore.setState(
    (state) => {
      const registerPages = Object.fromEntries(
        Object.entries(state.registerPages).filter(
          ([key]) => !key.startsWith("group:"),
        ),
      );
      const registerPageErrors = Object.fromEntries(
        Object.entries(state.registerPageErrors).filter(
          ([key]) => !key.startsWith("group:"),
        ),
      );

      return {
        registerLastLoadedPageKeyByGroupPrefix: {},
        registerPageGeneration: state.registerPageGeneration + 1,
        registerLoadingPageKey: state.registerLoadingPageKey?.startsWith(
          "group:",
        )
          ? undefined
          : state.registerLoadingPageKey,
        registerPageErrors,
        registerPages,
      };
    },
    false,
    "AccountsStore/invalidateGroupRegisterPages",
  );
};

export const invalidateAllAccountRegisterPages = (): void => {
  useAccountsStore.setState(
    (state) => ({
      registerLastLoadedPageKeyByAccountId: {},
      registerLastLoadedPageKeyByGroupPrefix: {},
      registerPageGeneration: state.registerPageGeneration + 1,
      registerLoadingPageKey: undefined,
      registerPageErrors: {},
      registerPages: {},
    }),
    false,
    "AccountsStore/invalidateAllAccountRegisterPages",
  );
};

export const invalidateAllAccountTransactionCache = (): void => {
  useAccountsStore.setState(
    {
      transactionCache: {},
    },
    false,
    "AccountsStore/invalidateAllAccountTransactionCache",
  );
};

export const invalidateAccountTransactionCache = (
  transactionId: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      const transactionCache = { ...state.transactionCache };
      delete transactionCache[transactionId];
      return {
        transactionCache,
      };
    },
    false,
    "AccountsStore/invalidateAccountTransactionCache",
  );
};

export const seedAccountTransactionCache = (transaction: Transaction): void => {
  useAccountsStore.setState(
    (state) => ({
      transactionCache: {
        ...state.transactionCache,
        [transaction.transaction_id]: {
          loadedAt: new Date().toISOString(),
          transaction,
        },
      },
    }),
    false,
    "AccountsStore/seedAccountTransactionCache",
  );
};
