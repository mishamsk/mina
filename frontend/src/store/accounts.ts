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

/** The Accounts list's current request, or the unfiltered chart that every group summary shares. */
export type AccountChart = "list" | "unfiltered";

export interface AccountChartState {
  readonly errorMessage: string | undefined;
  readonly loading: boolean;
  readonly requestKey: string | undefined;
  readonly snapshot: AccountsPageSnapshot | undefined;
  readonly stale: boolean;
}

export interface AccountHeaderSnapshot {
  readonly account: Account;
  readonly balances: readonly AccountBalance[];
  readonly creditLimitHistory: readonly CreditLimitHistory[];
  readonly loadedAt: string;
}

export interface RegisterPageSnapshot {
  readonly loadedAt: string;
  readonly params:
    | (AccountRecordsPageParams & { readonly accountId: number })
    | GroupRecordsPageParams;
  readonly records: readonly JournalRecord[];
  readonly totalCount: number | undefined;
}

export interface AccountTransactionSnapshot {
  readonly loadedAt: string;
  readonly transaction: Transaction;
}

interface AccountsState {
  /** Advances on every chart invalidation; a chart load commits only if none happened since it started. */
  readonly chartInvalidation: number;
  readonly charts: Readonly<Record<AccountChart, AccountChartState>>;
  readonly accountHeaderErrors: Readonly<Record<number, string>>;
  readonly accountHeaderGeneration: number;
  readonly accountHeaderLoading: Readonly<Record<number, boolean>>;
  readonly accountHeaders: Readonly<Record<number, AccountHeaderSnapshot>>;
  readonly registerPageGeneration: number;
  readonly registerPageErrors: Readonly<Record<string, string>>;
  /** Page keys with a read in flight. */
  readonly registerPageLoading: Readonly<Record<string, boolean>>;
  readonly registerPages: Readonly<Record<string, RegisterPageSnapshot>>;
  readonly transactionCache: Readonly<
    Record<number, AccountTransactionSnapshot>
  >;
}

const emptyChart: AccountChartState = {
  errorMessage: undefined,
  loading: false,
  requestKey: undefined,
  snapshot: undefined,
  stale: false,
};

const initialAccountsState: AccountsState = {
  chartInvalidation: 0,
  charts: { list: emptyChart, unfiltered: emptyChart },
  accountHeaderErrors: {},
  accountHeaderGeneration: 1,
  accountHeaderLoading: {},
  accountHeaders: {},
  registerPageGeneration: 1,
  registerPageErrors: {},
  registerPageLoading: {},
  registerPages: {},
  transactionCache: {},
};

const accountsStore = create<AccountsState>()(
  devtools(() => initialAccountsState, { name: "AccountsStore" }),
);

export const useAccountsStore = createSelectors(accountsStore);

export const useAccountChartView = (chart: AccountChart) =>
  useAccountsStore(useShallow((state) => state.charts[chart]));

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

/** Exactly one page key's snapshot, loading flag and error, with the shared register generation. */
export const useRegisterPageView = (key: string) =>
  useAccountsStore(
    useShallow((state) => ({
      errorMessage: state.registerPageErrors[key],
      generation: state.registerPageGeneration,
      loading: state.registerPageLoading[key] ?? false,
      snapshot: state.registerPages[key],
    })),
  );

export const useAccountTransactionCacheView = () =>
  useAccountsStore(
    useShallow((state) => ({
      transactionCache: state.transactionCache,
    })),
  );

export const getAccountsSnapshot = (): AccountsState =>
  useAccountsStore.getState();

const setChart = (
  chart: AccountChart,
  update: Partial<AccountChartState>,
  action: string,
): void => {
  useAccountsStore.setState(
    (state) => ({
      charts: {
        ...state.charts,
        [chart]: { ...state.charts[chart], ...update },
      },
    }),
    false,
    `AccountsStore/${action}`,
  );
};

export const setAccountChartLoading = (
  chart: AccountChart,
  key: string,
): void => {
  setChart(
    chart,
    { errorMessage: undefined, loading: true, requestKey: key },
    "setAccountChartLoading",
  );
};

export const clearAccountChartLoading = (chart: AccountChart): void => {
  setChart(
    chart,
    { loading: false, requestKey: undefined },
    "clearAccountChartLoading",
  );
};

export const setAccountChartFromCache = (
  chart: AccountChart,
  key: string,
): void => {
  setChart(
    chart,
    { errorMessage: undefined, loading: false, requestKey: key },
    "setAccountChartFromCache",
  );
};

export const setAccountChart = (
  chart: AccountChart,
  snapshot: Omit<AccountsPageSnapshot, "loadedAt">,
): void => {
  setChart(
    chart,
    {
      errorMessage: undefined,
      loading: false,
      requestKey: snapshot.key,
      snapshot: { ...snapshot, loadedAt: new Date().toISOString() },
      stale: false,
    },
    "setAccountChart",
  );
};

export const setAccountChartError = (
  chart: AccountChart,
  errorMessage: string,
): void => {
  setChart(chart, { errorMessage, loading: false }, "setAccountChartError");
};

/** Stales both charts. */
export const invalidateAccountsPage = (): void => {
  useAccountsStore.setState(
    (state) => {
      const stale = (chart: AccountChartState): AccountChartState => ({
        ...chart,
        errorMessage: undefined,
        loading: false,
        stale: true,
      });
      return {
        chartInvalidation: state.chartInvalidation + 1,
        charts: {
          list: stale(state.charts.list),
          unfiltered: stale(state.charts.unfiltered),
        },
      };
    },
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
      accountHeaderLoading: {},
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
        accountHeaderLoading: {},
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

const withoutKeys = <Value>(
  record: Readonly<Record<string, Value>>,
  drop: (key: string) => boolean,
): Record<string, Value> =>
  Object.fromEntries(Object.entries(record).filter(([key]) => !drop(key)));

/** Returns the generation that the read must still match when it commits. */
export const setRegisterPageLoading = (key: string): number => {
  const generation = useAccountsStore.getState().registerPageGeneration;
  useAccountsStore.setState(
    (state) => ({
      registerPageErrors: withoutKeys(
        state.registerPageErrors,
        (other) => other === key,
      ),
      registerPageLoading: { ...state.registerPageLoading, [key]: true },
    }),
    false,
    "AccountsStore/setRegisterPageLoading",
  );
  return generation;
};

export const setRegisterPage = (
  key: string,
  page: Omit<RegisterPageSnapshot, "loadedAt">,
  generation: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      const isKey = (other: string) => other === key;
      return {
        registerPageErrors: withoutKeys(state.registerPageErrors, isKey),
        registerPageLoading: withoutKeys(state.registerPageLoading, isKey),
        registerPages: {
          ...state.registerPages,
          [key]: { ...page, loadedAt: new Date().toISOString() },
        },
      };
    },
    false,
    "AccountsStore/setRegisterPage",
  );
};

export const setRegisterPageError = (
  key: string,
  errorMessage: string,
  generation: number,
): void => {
  useAccountsStore.setState(
    (state) => {
      if (state.registerPageGeneration !== generation) {
        return state;
      }
      return {
        registerPageErrors: {
          ...state.registerPageErrors,
          [key]: errorMessage,
        },
        registerPageLoading: withoutKeys(
          state.registerPageLoading,
          (other) => other === key,
        ),
      };
    },
    false,
    "AccountsStore/setRegisterPageError",
  );
};

/**
 * Drops the matching pages and errors. The new generation rejects every read in flight, so every loading flag is
 * released and each mounted register reads its page again.
 */
const invalidateRegisterPages = (
  drop: (key: string) => boolean,
  action: string,
): void => {
  useAccountsStore.setState(
    (state) => ({
      registerPageErrors: withoutKeys(state.registerPageErrors, drop),
      registerPageGeneration: state.registerPageGeneration + 1,
      registerPageLoading: {},
      registerPages: withoutKeys(state.registerPages, drop),
    }),
    false,
    `AccountsStore/${action}`,
  );
};

export const invalidateAccountRegisterPages = (accountId: number): void => {
  invalidateRegisterPages(
    (key) => key.startsWith(`${accountId}:`),
    "invalidateAccountRegisterPages",
  );
};

export const invalidateGroupRegisterPages = (): void => {
  invalidateRegisterPages(
    (key) => key.startsWith("group:"),
    "invalidateGroupRegisterPages",
  );
};

export const invalidateAllAccountRegisterPages = (): void => {
  invalidateRegisterPages(() => true, "invalidateAllAccountRegisterPages");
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
