import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

import type {
  Account,
  AccountBalance,
  Category,
  Member,
  Tag,
  Transaction,
} from "@/api";
import {
  normalizeTransactionFilters,
  type TransactionFilters,
  transactionFilterSignature,
} from "@/models/transaction-filters";
import type {
  TransactionSort,
  TransactionSortDirection,
} from "@/models/transaction-sorting";

import { createSelectors } from "./selectors";

export interface TransactionsPageParams {
  /** The route Member's ID; retained rows and saved-filter staleness follow it. */
  readonly memberScope?: string;
  /** The Member's current name, part of the snapshot key because a search can match it. */
  readonly memberName?: string;
  readonly anchorDate?: string;
  readonly filters?: Partial<TransactionFilters>;
  readonly includeExpectedByDefault?: boolean;
  readonly limit: number;
  readonly offset: number;
  readonly sort: TransactionSort;
  readonly sortDirection: TransactionSortDirection;
}

export interface TransactionPageSnapshot {
  readonly offset: number;
  readonly loadedAt: string;
  readonly params: TransactionsPageParams;
  readonly totalCount: number | undefined;
  readonly transactions: readonly Transaction[];
}

export interface LedgerLookupsSnapshot {
  readonly accounts: readonly Account[];
  readonly categories: readonly Category[];
  readonly loadedAt: string;
  readonly members: readonly Member[];
  readonly tags: readonly Tag[];
}

export interface FeaturedBalanceRow {
  readonly account: Account;
  readonly balance: AccountBalance;
}

export interface FeaturedBalancesSnapshot {
  readonly loadedAt: string;
  readonly rows: readonly FeaturedBalanceRow[];
}

interface TransactionPageError {
  readonly message: string;
}

interface TransactionsState {
  readonly featuredBalances: FeaturedBalancesSnapshot | undefined;
  readonly featuredBalancesErrorMessage: string | undefined;
  readonly featuredBalancesLoading: boolean;
  readonly lastTransactionsPageSearch: string;
  readonly lastLoadedPageKey: string | undefined;
  readonly loadingPageGeneration: number | undefined;
  readonly loadingPageKey: string | undefined;
  readonly lookupErrorMessage: string | undefined;
  readonly lookups: LedgerLookupsSnapshot | undefined;
  readonly lookupsLoading: boolean;
  readonly pageErrors: Readonly<Record<string, TransactionPageError>>;
  readonly pageGeneration: number;
  readonly pages: Readonly<Record<string, TransactionPageSnapshot>>;
  readonly refreshFailedPageKeys: Readonly<Record<string, boolean>>;
  readonly stalePageKeys: Readonly<Record<string, boolean>>;
}

const initialTransactionsState: TransactionsState = {
  featuredBalances: undefined,
  featuredBalancesErrorMessage: undefined,
  featuredBalancesLoading: false,
  lastTransactionsPageSearch: "",
  lastLoadedPageKey: undefined,
  loadingPageGeneration: undefined,
  loadingPageKey: undefined,
  lookupErrorMessage: undefined,
  lookups: undefined,
  lookupsLoading: false,
  pageErrors: {},
  pageGeneration: 0,
  pages: {},
  refreshFailedPageKeys: {},
  stalePageKeys: {},
};

const transactionsStore = create<TransactionsState>()(
  devtools(() => initialTransactionsState, { name: "TransactionsStore" }),
);

export const useTransactionsStore = createSelectors(transactionsStore);

export const transactionPageKey = (params: TransactionsPageParams): string => {
  const filterSignature = transactionFilterSignature(params.filters);
  return JSON.stringify([
    params.memberScope,
    params.memberName,
    params.limit,
    params.offset,
    params.sort,
    params.sortDirection,
    params.anchorDate ?? "",
    params.includeExpectedByDefault ?? false,
    filterSignature,
  ]);
};

export const transactionPageRequestKey = (
  params: TransactionsPageParams,
): string => transactionPageKey(params);

export const freshTransactionPage = (
  key: string,
  state = getTransactionsSnapshot(),
) =>
  state.stalePageKeys[key] ||
  state.pageErrors[key] ||
  state.loadingPageKey === key
    ? undefined
    : state.pages[key];

export const useTransactionPageView = (
  params: TransactionsPageParams,
  displayedKey: string | undefined,
  pending: boolean,
) => {
  const key = pending ? undefined : transactionPageKey(params);
  return useTransactionsStore(
    useShallow((state) => {
      const snapshot = key ? state.pages[key] : undefined;
      const retained = displayedKey ? state.pages[displayedKey] : undefined;
      return {
        freshSnapshot: key ? freshTransactionPage(key, state) : undefined,
        displayedSnapshot:
          snapshot ??
          (retained?.params.memberScope === params.memberScope
            ? retained
            : undefined),
        errorMessage: key ? state.pageErrors[key]?.message : undefined,
        generation: state.pageGeneration,
        loading:
          pending || state.loadingPageKey === transactionPageRequestKey(params),
        refreshFailed: Boolean(key && state.refreshFailedPageKeys[key]),
        snapshot,
        stale: Boolean(key && state.stalePageKeys[key]),
      };
    }),
  );
};

export const useLedgerLookupsView = () =>
  useTransactionsStore(
    useShallow((state) => ({
      errorMessage: state.lookupErrorMessage,
      loading: state.lookupsLoading,
      snapshot: state.lookups,
    })),
  );

export const useFeaturedBalancesView = () =>
  useTransactionsStore(
    useShallow((state) => ({
      errorMessage: state.featuredBalancesErrorMessage,
      loading: state.featuredBalancesLoading,
      snapshot: state.featuredBalances,
    })),
  );

export const useLastTransactionsPageSearch = (): string =>
  useTransactionsStore((state) => state.lastTransactionsPageSearch);

export const getTransactionsSnapshot = (): TransactionsState =>
  useTransactionsStore.getState();

export const setLastTransactionsPageSearch = (search: string): void => {
  useTransactionsStore.setState(
    {
      lastTransactionsPageSearch: search,
    },
    false,
    "TransactionsStore/setLastTransactionsPageSearch",
  );
};

export const setTransactionPageLoading = (
  params: TransactionsPageParams,
): void => {
  useTransactionsStore.setState(
    (state) => ({
      loadingPageGeneration: state.pageGeneration,
      loadingPageKey: transactionPageRequestKey(params),
    }),
    false,
    "TransactionsStore/setTransactionPageLoading",
  );
};

export const clearTransactionPageLoading = (
  params: TransactionsPageParams,
  expectedGeneration?: number,
): void => {
  const key = transactionPageRequestKey(params);
  useTransactionsStore.setState(
    (state) => {
      const matches =
        state.loadingPageKey === key &&
        (expectedGeneration === undefined ||
          state.loadingPageGeneration === expectedGeneration);
      return {
        loadingPageGeneration: matches
          ? undefined
          : state.loadingPageGeneration,
        loadingPageKey: matches ? undefined : state.loadingPageKey,
      };
    },
    false,
    "TransactionsStore/clearTransactionPageLoading",
  );
};

export const setTransactionPage = (
  params: TransactionsPageParams,
  offset: number,
  totalCount: number | undefined,
  transactions: readonly Transaction[],
  pageErrorsAtRequestStart: TransactionsState["pageErrors"],
  ownsLoading = true,
): void => {
  const key = transactionPageKey({
    ...params,
    filters: normalizeTransactionFilters(params.filters),
  });
  const loadingKey = ownsLoading
    ? transactionPageRequestKey(params)
    : undefined;
  useTransactionsStore.setState(
    (state) => {
      const pageErrors = { ...state.pageErrors };
      const refreshFailedPageKeys = { ...state.refreshFailedPageKeys };
      const stalePageKeys = { ...state.stalePageKeys };
      if (pageErrors[key] === pageErrorsAtRequestStart[key]) {
        delete pageErrors[key];
      }
      delete refreshFailedPageKeys[key];
      delete stalePageKeys[key];
      return {
        lastLoadedPageKey: key,
        loadingPageGeneration:
          state.loadingPageKey === loadingKey
            ? undefined
            : state.loadingPageGeneration,
        loadingPageKey:
          state.loadingPageKey === loadingKey
            ? undefined
            : state.loadingPageKey,
        pageErrors,
        pages: {
          ...state.pages,
          [key]: {
            loadedAt: new Date().toISOString(),
            offset,
            params,
            totalCount,
            transactions,
          },
        },
        refreshFailedPageKeys,
        stalePageKeys,
      };
    },
    false,
    "TransactionsStore/setTransactionPage",
  );
};

/** Records the page the mounted browser shows, including one restored from the cache, for saves made elsewhere. */
export const setLastLoadedTransactionPageKey = (key: string): void => {
  useTransactionsStore.setState(
    (state) =>
      state.lastLoadedPageKey === key || !state.pages[key]
        ? state
        : { lastLoadedPageKey: key },
    false,
    "TransactionsStore/setLastLoadedTransactionPageKey",
  );
};

export const updateDisplayedTransactionPage = (
  params: TransactionsPageParams,
  transaction: Transaction,
): void => {
  const key = transactionPageKey(params);
  useTransactionsStore.setState(
    (state) => {
      const page = state.pages[key];
      if (!page) {
        return state;
      }

      const pageError = state.pageErrors[key];
      const transactionDisplayed = page.transactions.some(
        (current) => current.transaction_id === transaction.transaction_id,
      );
      return {
        lastLoadedPageKey: key,
        pageGeneration: state.pageGeneration + 1,
        pages: {
          [key]: {
            ...page,
            transactions: transactionDisplayed
              ? page.transactions.map((current) =>
                  current.transaction_id === transaction.transaction_id
                    ? transaction
                    : current,
                )
              : [...page.transactions, transaction],
          },
        },
        pageErrors: pageError ? { [key]: pageError } : {},
        refreshFailedPageKeys: {},
        // A locally patched row never stands in for an authoritative list result; the mounted list rereads it.
        stalePageKeys: { [key]: true },
      };
    },
    false,
    "TransactionsStore/updateDisplayedTransactionPage",
  );
};

// Whole rows compare, since projections and display titles change without a new revision.
const transactionPageChanged = (
  previous: TransactionPageSnapshot | undefined,
  totalCount: number | undefined,
  transactions: readonly Transaction[],
): boolean =>
  !previous ||
  previous.totalCount !== totalCount ||
  JSON.stringify(previous.transactions) !== JSON.stringify(transactions);

export const setRefreshedTransactionPage = (
  params: TransactionsPageParams,
  offset: number,
  totalCount: number | undefined,
  transactions: readonly Transaction[],
  pageAtRefreshStart: TransactionPageSnapshot | undefined,
  pageErrorAtRefreshStart: TransactionPageError | undefined,
): boolean => {
  const normalizedParams = {
    ...params,
    filters: normalizeTransactionFilters(params.filters),
  };
  const key = transactionPageKey(normalizedParams);
  let refreshed = false;
  useTransactionsStore.setState(
    (state) => {
      if (state.pages[key] !== pageAtRefreshStart) {
        return state;
      }

      refreshed = true;
      const pageErrors = { ...state.pageErrors };
      const refreshFailedPageKeys = { ...state.refreshFailedPageKeys };
      const stalePageKeys = { ...state.stalePageKeys };
      if (pageErrors[key] === pageErrorAtRefreshStart) {
        delete pageErrors[key];
      }
      delete refreshFailedPageKeys[key];
      delete stalePageKeys[key];
      // A changed result means the ledger moved, so other cached pages reread before they are shown as current.
      if (
        transactionPageChanged(pageAtRefreshStart, totalCount, transactions)
      ) {
        for (const otherKey of Object.keys(state.pages)) {
          if (otherKey !== key) stalePageKeys[otherKey] = true;
        }
      }
      const lastLoadedPageKey = state.lastLoadedPageKey ?? key;

      return {
        lastLoadedPageKey,
        pageErrors,
        pages: {
          ...state.pages,
          [key]: {
            loadedAt: new Date().toISOString(),
            offset,
            params: normalizedParams,
            totalCount,
            transactions,
          },
        },
        refreshFailedPageKeys,
        stalePageKeys,
      };
    },
    false,
    "TransactionsStore/setRefreshedTransactionPage",
  );
  return refreshed;
};

export const markTransactionPageStale = (
  params: TransactionsPageParams,
  expectedPage: TransactionPageSnapshot | undefined,
  repeatedFailureMessage?: string,
): boolean => {
  const key = transactionPageKey(params);
  let repeatedFailure = false;
  useTransactionsStore.setState(
    (state) => {
      if (state.pages[key] !== expectedPage) {
        return state;
      }
      if (state.refreshFailedPageKeys[key] && repeatedFailureMessage) {
        repeatedFailure = true;
        return {
          pageErrors: {
            ...state.pageErrors,
            [key]: { message: repeatedFailureMessage },
          },
        };
      }
      return {
        refreshFailedPageKeys: {
          ...state.refreshFailedPageKeys,
          [key]: true,
        },
        stalePageKeys: {
          ...state.stalePageKeys,
          [key]: true,
        },
      };
    },
    false,
    "TransactionsStore/markTransactionPageStale",
  );
  return repeatedFailure;
};

export const markOtherTransactionPagesStale = (
  currentParams: TransactionsPageParams,
): void => {
  const currentKey = transactionPageKey(currentParams);
  useTransactionsStore.setState(
    (state) => {
      const staleKeys = Object.keys(state.pages).filter(
        (key) => key !== currentKey,
      );
      return {
        refreshFailedPageKeys: Object.fromEntries(
          Object.entries(state.refreshFailedPageKeys).filter(
            ([key]) => !staleKeys.includes(key),
          ),
        ),
        stalePageKeys: Object.fromEntries(staleKeys.map((key) => [key, true])),
      };
    },
    false,
    "TransactionsStore/markOtherTransactionPagesStale",
  );
};

export const setTransactionPageError = (
  params: TransactionsPageParams,
  errorMessage: string,
  ownsLoading = true,
): void => {
  const pageKey = transactionPageKey(params);
  const requestKey = ownsLoading
    ? transactionPageRequestKey(params)
    : undefined;
  useTransactionsStore.setState(
    (state) => ({
      pageErrors: {
        ...state.pageErrors,
        [pageKey]: { message: errorMessage },
      },
      loadingPageGeneration:
        state.loadingPageKey === requestKey
          ? undefined
          : state.loadingPageGeneration,
      loadingPageKey:
        state.loadingPageKey === requestKey ? undefined : state.loadingPageKey,
    }),
    false,
    "TransactionsStore/setTransactionPageError",
  );
};

export const setLedgerLookupsLoading = (): void => {
  useTransactionsStore.setState(
    {
      lookupErrorMessage: undefined,
      lookupsLoading: true,
    },
    false,
    "TransactionsStore/setLedgerLookupsLoading",
  );
};

export const clearLedgerLookupsLoading = (): void => {
  useTransactionsStore.setState(
    {
      lookupsLoading: false,
    },
    false,
    "TransactionsStore/clearLedgerLookupsLoading",
  );
};

export const setLedgerLookups = (
  lookups: Omit<LedgerLookupsSnapshot, "loadedAt">,
): void => {
  useTransactionsStore.setState(
    {
      lookupErrorMessage: undefined,
      lookups: {
        ...lookups,
        loadedAt: new Date().toISOString(),
      },
      lookupsLoading: false,
    },
    false,
    "TransactionsStore/setLedgerLookups",
  );
};

export const setLedgerLookupsError = (errorMessage: string): void => {
  useTransactionsStore.setState(
    {
      lookupErrorMessage: errorMessage,
      lookupsLoading: false,
    },
    false,
    "TransactionsStore/setLedgerLookupsError",
  );
};

export const invalidateFeaturedBalances = (): void => {
  useTransactionsStore.setState(
    {
      featuredBalances: undefined,
      featuredBalancesErrorMessage: undefined,
      featuredBalancesLoading: false,
    },
    false,
    "TransactionsStore/invalidateFeaturedBalances",
  );
};

export const setFeaturedBalancesLoading = (): void => {
  useTransactionsStore.setState(
    {
      featuredBalancesErrorMessage: undefined,
      featuredBalancesLoading: true,
    },
    false,
    "TransactionsStore/setFeaturedBalancesLoading",
  );
};

export const setFeaturedBalances = (
  rows: readonly FeaturedBalanceRow[],
): void => {
  useTransactionsStore.setState(
    {
      featuredBalances: {
        loadedAt: new Date().toISOString(),
        rows,
      },
      featuredBalancesErrorMessage: undefined,
      featuredBalancesLoading: false,
    },
    false,
    "TransactionsStore/setFeaturedBalances",
  );
};

export const setFeaturedBalancesError = (errorMessage: string): void => {
  useTransactionsStore.setState(
    {
      featuredBalancesErrorMessage: errorMessage,
      featuredBalancesLoading: false,
    },
    false,
    "TransactionsStore/setFeaturedBalancesError",
  );
};

/** Automatic saved-filter prefill invalidates every cached offset for that filter in this scope. */
export const markTransactionFilterPagesStale = (
  filterText: string,
  memberScope?: string,
): void => {
  useTransactionsStore.setState(
    (state) => {
      const pages = { ...state.pages };
      const pageErrors = { ...state.pageErrors };
      const stalePageKeys = { ...state.stalePageKeys };
      const refreshFailedPageKeys = { ...state.refreshFailedPageKeys };
      for (const [key, page] of Object.entries(pages)) {
        if (
          page.params.memberScope !== memberScope ||
          page.params.filters?.filterText !== filterText
        )
          continue;
        // Give this visit a distinct snapshot so an older refresh cannot certify it.
        pages[key] = { ...page };
        stalePageKeys[key] = true;
        delete pageErrors[key];
        delete refreshFailedPageKeys[key];
      }
      return { pages, pageErrors, stalePageKeys, refreshFailedPageKeys };
    },
    false,
    "TransactionsStore/markTransactionFilterPagesStale",
  );
};

export const invalidateTransactionPages = (): void => {
  useTransactionsStore.setState(
    (state) => ({
      lastLoadedPageKey: undefined,
      loadingPageGeneration: undefined,
      loadingPageKey: undefined,
      pageErrors: {},
      pageGeneration: state.pageGeneration + 1,
      pages: {},
      refreshFailedPageKeys: {},
      stalePageKeys: {},
    }),
    false,
    "TransactionsStore/invalidateTransactionPages",
  );
};

export const invalidateTransactionPagesPreservingSnapshots = (): void => {
  useTransactionsStore.setState(
    (state) => ({
      loadingPageGeneration: undefined,
      loadingPageKey: undefined,
      pageErrors: {},
      pageGeneration: state.pageGeneration + 1,
      pages: Object.fromEntries(
        Object.entries(state.pages).map(([key, page]) => [key, { ...page }]),
      ),
      refreshFailedPageKeys: {},
      stalePageKeys: Object.fromEntries(
        Object.keys(state.pages).map((key) => [key, true]),
      ),
    }),
    false,
    "TransactionsStore/invalidateTransactionPagesPreservingSnapshots",
  );
};
