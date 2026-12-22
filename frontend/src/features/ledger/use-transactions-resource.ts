import { useCallback, useEffect, useEffectEvent, useState } from "react";

import {
  apiErrorDetails,
  apiErrorMessage,
  fetchAccountingHistoryRange,
  fetchLedgerLookups,
  fetchTransactionPage,
  type Transaction,
  type TransactionPageParams,
} from "@/api";
import { refreshFeaturedBalances } from "@/features/featured-balances";
import { refreshOverview } from "@/features/overview";
import { transactionFilterUsesRelativeTime } from "@/models/transaction-filters";
import {
  clearTransactionPageLoading,
  getTransactionsSnapshot,
  invalidateAccountHeader,
  invalidateAccountRegisterPages,
  invalidateAccountsPage,
  invalidateAccountTransactionCache,
  invalidateCategoriesPage,
  invalidateGroupRegisterPages,
  invalidateMembersPage,
  invalidateTagsPage,
  invalidateTransactionPages,
  invalidateTransactionPagesPreservingSnapshots,
  markOtherTransactionPagesStale,
  markTransactionPageStale,
  seedAccountTransactionCache,
  setLastLoadedTransactionPageKey,
  setLedgerLookups,
  setLedgerLookupsError,
  setLedgerLookupsLoading,
  setRefreshedTransactionPage,
  setTransactionPage,
  setTransactionPageError,
  setTransactionPageLoading,
  transactionPageKey,
  transactionPageRequestKey,
  updateDisplayedTransactionPage,
  useLedgerLookupsView,
  useTransactionPageView,
} from "@/store";

interface LoadedTransactionPage {
  readonly offset: number;
  readonly totalCount: number | undefined;
  readonly transactions: readonly Transaction[];
}

interface BackgroundPageRefresh {
  readonly refreshed: boolean;
  readonly transactions: readonly Transaction[] | undefined;
}

let ledgerLookupRequestEpoch = 0;
const pendingPageRefreshCallbacks = new Map<string, Set<() => void>>();
const backgroundPageRefreshes = new Map<
  string,
  Promise<BackgroundPageRefresh>
>();
const backgroundPageRefreshEpochs = new Map<string, number>();

const queuePageRefreshCallback = (
  params: TransactionPageParams,
  callback: () => void,
): void => {
  const key = transactionPageKey(params);
  const callbacks = pendingPageRefreshCallbacks.get(key) ?? new Set();
  callbacks.add(callback);
  pendingPageRefreshCallbacks.set(key, callbacks);
};

const cancelPageRefreshCallback = (params: TransactionPageParams): void => {
  pendingPageRefreshCallbacks.delete(transactionPageKey(params));
};

const cancelAllPageRefreshCallbacks = (): void => {
  pendingPageRefreshCallbacks.clear();
};

const settlePageRefreshCallbacks = (params: TransactionPageParams): void => {
  const key = transactionPageKey(params);
  const callbacks = pendingPageRefreshCallbacks.get(key);
  if (!callbacks) {
    return;
  }

  pendingPageRefreshCallbacks.delete(key);
  for (const callback of callbacks) {
    callback();
  }
};

const loadLedgerLookups = async (
  shouldCommit: () => boolean = () => true,
): Promise<void> => {
  const requestEpoch = ++ledgerLookupRequestEpoch;
  setLedgerLookupsLoading();

  const result = await fetchLedgerLookups();
  if (!shouldCommit() || requestEpoch !== ledgerLookupRequestEpoch) {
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

interface BrowserPageParams extends TransactionPageParams {
  readonly filterError?: string;
}

export const useTransactionsResource = (
  params: BrowserPageParams,
  pending: boolean,
) => {
  const pageKey = transactionPageKey(params);
  const requestKey = transactionPageRequestKey(params);
  // Retain only this browser's last successful key while the next definition or page loads.
  const [displayedKey, setDisplayedKey] = useState<string>();
  const page = useTransactionPageView(params, displayedKey, pending);
  if (page.snapshot && !params.filterError && displayedKey !== pageKey) {
    setDisplayedKey(pageKey);
  }
  // Saves made outside this browser refresh the page it shows, even one restored from the cache.
  useEffect(() => {
    if (displayedKey) setLastLoadedTransactionPageKey(displayedKey);
  }, [displayedKey]);
  const lookups = useLedgerLookupsView();
  const [pageRetryToken, setPageRetryToken] = useState(0);
  const [revalidateToken, setRevalidateToken] = useState(0);
  // The server's civil day decides whether paging needs the projected sequence.
  const anchorDate =
    pending || params.filterError ? undefined : params.anchorDate;
  const [anchor, setAnchor] = useState<{
    date: string;
    historical?: boolean;
    error?: string;
  }>();
  useEffect(() => {
    if (!anchorDate) return;
    let active = true;
    void fetchAccountingHistoryRange().then(({ data, error }) => {
      if (!active) return;
      setAnchor(
        data
          ? { date: anchorDate, historical: anchorDate <= data.end_date }
          : { date: anchorDate, error: apiErrorMessage(error) },
      );
    });
    return () => {
      active = false;
      setAnchor(undefined);
    };
  }, [anchorDate, pageRetryToken]);

  const usesRelativeTime = transactionFilterUsesRelativeTime(params.filters);

  useEffect(
    () => () => {
      pendingPageRefreshCallbacks.delete(pageKey);
    },
    [pageKey, requestKey],
  );

  useEffect(() => {
    if (!usesRelativeTime) return;
    return () => {
      const snapshot = getTransactionsSnapshot().pages[pageKey];
      if (snapshot) markTransactionPageStale(snapshot.params, snapshot);
    };
  }, [pageKey, usesRelativeTime]);

  const loadPage = useEffectEvent(() => {
    const requestParams = params;
    const snapshot = getTransactionsSnapshot();
    const key = transactionPageKey(requestParams);
    const pageAtLoadStart = snapshot.pages[key];
    const pageGenerationAtLoadStart = snapshot.pageGeneration;
    if (!pageAtLoadStart) {
      cancelPageRefreshCallback(requestParams);
    }
    if (
      (pageAtLoadStart && !snapshot.stalePageKeys[key]) ||
      (snapshot.loadingPageKey === requestKey &&
        snapshot.loadingPageGeneration === pageGenerationAtLoadStart)
    ) {
      return;
    }

    if (!pageAtLoadStart) {
      setTransactionPageLoading(requestParams);
    }

    let active = true;
    void fetchTransactionPage(requestParams)
      .then((result) => {
        if (
          !active ||
          getTransactionsSnapshot().pageGeneration !== pageGenerationAtLoadStart
        )
          return;

        if (result.data) {
          if (pageAtLoadStart) {
            const refreshed = setRefreshedTransactionPage(
              requestParams,
              result.data.offset,
              result.data.total_count,
              result.data.transactions,
              pageAtLoadStart,
              snapshot.pageErrors[key],
            );
            if (refreshed) {
              settlePageRefreshCallbacks(requestParams);
            }
          } else {
            setTransactionPage(
              requestParams,
              result.data.offset,
              result.data.total_count,
              result.data.transactions,
              snapshot.pageErrors,
            );
          }
          return;
        }

        if (pageAtLoadStart) {
          const repeatedFailure = markTransactionPageStale(
            requestParams,
            pageAtLoadStart,
            apiErrorDetails(result.error),
          );
          if (repeatedFailure) {
            settlePageRefreshCallbacks(requestParams);
          }
        } else {
          setTransactionPageError(requestParams, apiErrorMessage(result.error));
        }
      })
      .catch((error: unknown) => {
        const errorMessage =
          error instanceof Error ? error.message : apiErrorMessage(error);
        const errorDetails =
          error instanceof Error ? error.message : apiErrorDetails(error);
        if (
          !active ||
          getTransactionsSnapshot().pageGeneration !== pageGenerationAtLoadStart
        )
          return;
        if (pageAtLoadStart) {
          const repeatedFailure = markTransactionPageStale(
            requestParams,
            pageAtLoadStart,
            errorDetails,
          );
          if (repeatedFailure) {
            settlePageRefreshCallbacks(requestParams);
          }
        } else {
          setTransactionPageError(requestParams, errorMessage);
        }
      });
    return () => {
      active = false;
      if (!pageAtLoadStart) {
        clearTransactionPageLoading(requestParams, pageGenerationAtLoadStart);
      }
    };
  });

  useEffect(() => {
    if (pending || params.filterError) return;
    return loadPage();
  }, [
    pending,
    params.filterError,
    page.generation,
    page.refreshFailed,
    page.snapshot,
    page.stale,
    pageRetryToken,
    requestKey,
    revalidateToken,
  ]);

  useEffect(() => {
    const snapshot = getTransactionsSnapshot();
    if (snapshot.lookups || snapshot.lookupsLoading) {
      return;
    }

    void loadLedgerLookups();
  }, []);

  const retryPage = useCallback(() => {
    const snapshot = getTransactionsSnapshot();
    const currentPage = snapshot.pages[pageKey];
    if (!anchor?.error && currentPage && !snapshot.stalePageKeys[pageKey]) {
      markTransactionPageStale(params, currentPage);
    }
    setPageRetryToken((current) => current + 1);
  }, [anchor?.error, pageKey, params]);

  // Rereads a loaded page through the ordinary stale refresh, keeping its rows on screen meanwhile. A page whose reread
  // already failed reads again.
  const revalidatePage = useCallback(() => {
    const snapshot = getTransactionsSnapshot();
    const currentPage = snapshot.pages[pageKey];
    if (!currentPage) return;
    if (!snapshot.stalePageKeys[pageKey]) {
      markTransactionPageStale(params, currentPage);
    } else if (snapshot.pageErrors[pageKey]) {
      setRevalidateToken((current) => current + 1);
    }
  }, [pageKey, params]);

  return {
    lookups,
    page,
    retryPage,
    revalidatePage,
    anchor: anchor?.date === anchorDate ? anchor : undefined,
  };
};

export const useLedgerLookupsResource = (enabled = true) => {
  const lookups = useLedgerLookupsView();

  useEffect(() => {
    if (!enabled) {
      return;
    }
    const snapshot = getTransactionsSnapshot();
    if (snapshot.lookups || snapshot.lookupsLoading) {
      return;
    }
    void loadLedgerLookups();
  }, [enabled]);

  return lookups;
};

export const refreshTransactionPage = async (
  params: TransactionPageParams,
): Promise<readonly Transaction[]> => {
  cancelAllPageRefreshCallbacks();
  invalidateTransactionPages();
  setTransactionPageLoading(params);

  const snapshotAtRequestStart = getTransactionsSnapshot();
  const result = await fetchTransactionPage(params);
  if (result.data) {
    setTransactionPage(
      params,
      result.data.offset,
      result.data.total_count,
      result.data.transactions,
      snapshotAtRequestStart.pageErrors,
    );
    return result.data.transactions;
  }

  setTransactionPageError(params, apiErrorMessage(result.error));
  return [];
};

const refreshTransactionPageInBackground = (
  params: TransactionPageParams,
): Promise<BackgroundPageRefresh> => {
  const key = transactionPageKey(params);
  const refreshEpoch = (backgroundPageRefreshEpochs.get(key) ?? 0) + 1;
  backgroundPageRefreshEpochs.set(key, refreshEpoch);
  const snapshotAtRefreshStart = getTransactionsSnapshot();
  const pageAtRefreshStart = snapshotAtRefreshStart.pages[key];
  const refresh = (async (): Promise<BackgroundPageRefresh> => {
    const result = await fetchTransactionPage(params);
    if (backgroundPageRefreshEpochs.get(key) !== refreshEpoch) {
      return (
        backgroundPageRefreshes.get(key) ?? {
          refreshed: true,
          transactions: getTransactionsSnapshot().pages[key]?.transactions,
        }
      );
    }
    if (!result.data) {
      markTransactionPageStale(
        params,
        pageAtRefreshStart,
        apiErrorDetails(result.error),
      );
      return {
        refreshed: false,
        transactions: pageAtRefreshStart?.transactions,
      };
    }

    const refreshed = setRefreshedTransactionPage(
      params,
      result.data.offset,
      result.data.total_count,
      result.data.transactions,
      pageAtRefreshStart,
      snapshotAtRefreshStart.pageErrors[key],
    );
    if (refreshed) {
      settlePageRefreshCallbacks(params);
    } else {
      const currentPage = getTransactionsSnapshot().pages[key];
      markTransactionPageStale(params, currentPage);
    }
    return {
      refreshed,
      transactions: refreshed
        ? result.data.transactions
        : getTransactionsSnapshot().pages[key]?.transactions,
    };
  })();
  backgroundPageRefreshes.set(key, refresh);
  void refresh.then(
    () => {
      if (backgroundPageRefreshEpochs.get(key) === refreshEpoch) {
        backgroundPageRefreshes.delete(key);
        backgroundPageRefreshEpochs.delete(key);
      }
    },
    () => {
      if (backgroundPageRefreshEpochs.get(key) === refreshEpoch) {
        backgroundPageRefreshes.delete(key);
        backgroundPageRefreshEpochs.delete(key);
      }
    },
  );
  return refresh;
};

export const refreshTransactionPagePreservingSnapshot = async (
  params: TransactionPageParams,
): Promise<readonly Transaction[]> => {
  markOtherTransactionPagesStale(params);
  const refresh = await refreshTransactionPageInBackground(params);
  if (!refresh.refreshed) {
    throw new Error("Transactions could not be refreshed.");
  }
  return refresh.transactions ?? [];
};

export const refreshLedgerLookups = async (): Promise<void> => {
  await loadLedgerLookups();
};

export const recurringDefinitionMutationEvent =
  "mina:recurring-definition-mutated";

export const invalidateTransactionsForRecurringDefinitionMutation =
  (): void => {
    invalidateTransactionPagesPreservingSnapshots();
    window.dispatchEvent(new Event(recurringDefinitionMutationEvent));
  };

export const invalidateReferencePagesAfterTransactionMutation = (): void => {
  invalidateAccountsPage();
  invalidateCategoriesPage();
  invalidateTagsPage();
  invalidateMembersPage();
};

export const invalidateAccountRegistersForTransaction = (
  transaction: Transaction,
  previousTransactions: readonly Transaction[] = [],
): void => {
  const accountIds = new Set(
    [...previousTransactions, transaction].flatMap((value) =>
      value.records.map((record) => record.account_id),
    ),
  );

  invalidateAccountTransactionCache(transaction.transaction_id);
  invalidateGroupRegisterPages();

  for (const accountId of accountIds) {
    invalidateAccountHeader(accountId);
    invalidateAccountRegisterPages(accountId);
  }
};

export const refreshTransactionPageAfterSave = async (
  params: BrowserPageParams,
  transactionId: number,
  transaction?: Transaction,
  previousTransactions: readonly Transaction[] = [],
  options: {
    readonly onPageRefresh?: (rowRemainsVisible: boolean) => void;
    readonly pageRefreshMode?:
      "background" | "blocking" | "blocking-preserving";
  } = {},
): Promise<boolean> => {
  invalidateReferencePagesAfterTransactionMutation();
  if (transaction) {
    invalidateAccountRegistersForTransaction(transaction, previousTransactions);
  }

  if (params.filterError) {
    invalidateTransactionPages();
    await Promise.all([refreshFeaturedBalances(), refreshOverview()]);
    return false;
  }

  if (options.pageRefreshMode === "blocking-preserving") {
    const [transactions] = await Promise.all([
      refreshTransactionPagePreservingSnapshot(params),
      refreshFeaturedBalances(),
      refreshOverview(),
    ]);
    return transactions.some(
      (current) => current.transaction_id === transactionId,
    );
  }

  if (options.pageRefreshMode !== "blocking") {
    // The patch marks the page stale, so the mounted list rereads it before selection or bulk writes.
    if (transaction) {
      updateDisplayedTransactionPage(params, transaction);
    }
    if (options.onPageRefresh) {
      queuePageRefreshCallback(params, () => {
        options.onPageRefresh?.(
          Boolean(
            getTransactionsSnapshot().pages[
              transactionPageKey(params)
            ]?.transactions.some(
              (current) => current.transaction_id === transactionId,
            ),
          ),
        );
      });
    }
    void Promise.all([refreshFeaturedBalances(), refreshOverview()]);
    return Boolean(
      getTransactionsSnapshot().pages[
        transactionPageKey(params)
      ]?.transactions.some(
        (current) => current.transaction_id === transactionId,
      ),
    );
  }

  const [transactions] = await Promise.all([
    refreshTransactionPage(params),
    refreshFeaturedBalances(),
    refreshOverview(),
  ]);
  return transactions.some(
    (current) => current.transaction_id === transactionId,
  );
};

export const publishTransactionConflictWinner = (
  params: TransactionPageParams,
  transaction: Transaction,
  previousTransaction: Transaction,
): boolean => {
  const displayedTransaction = getTransactionsSnapshot().pages[
    transactionPageKey(params)
  ]?.transactions.find(
    (current) => current.transaction_id === transaction.transaction_id,
  );
  if (
    displayedTransaction &&
    normalizedTimestampSortKey(displayedTransaction.updated_at) >
      normalizedTimestampSortKey(transaction.updated_at)
  ) {
    return false;
  }
  invalidateReferencePagesAfterTransactionMutation();
  invalidateAccountRegistersForTransaction(transaction, [previousTransaction]);
  updateDisplayedTransactionPage(params, transaction);
  void Promise.all([refreshFeaturedBalances(), refreshOverview()]);
  return true;
};

const normalizedTimestampSortKey = (value: string): string => {
  const utc = /^(.*?)(?:\.(\d+))?Z$/.exec(value);
  return utc ? `${utc[1]}.${(utc[2] ?? "").padEnd(9, "0")}Z` : value;
};

export const refreshViewsAfterEntrySave = async (
  transaction: Transaction,
  previousTransactions: readonly Transaction[] = [],
  options: {
    readonly onPageRefresh?: (rowRemainsVisible: boolean) => void;
    readonly pageRefreshMode?: "background" | "blocking";
    readonly retainAccountTransactionSnapshot?: boolean;
  } = {},
): Promise<boolean> => {
  const retainAccountTransactionSnapshot = () => {
    if (!options.retainAccountTransactionSnapshot) {
      return;
    }
    seedAccountTransactionCache(transaction);
  };
  const snapshot = getTransactionsSnapshot();
  const currentPage = snapshot.lastLoadedPageKey
    ? snapshot.pages[snapshot.lastLoadedPageKey]
    : undefined;
  if (currentPage) {
    const refresh = refreshTransactionPageAfterSave(
      currentPage.params,
      transaction.transaction_id,
      transaction,
      previousTransactions,
      {
        onPageRefresh: options.onPageRefresh,
        pageRefreshMode: options.pageRefreshMode ?? "blocking",
      },
    );
    retainAccountTransactionSnapshot();
    return refresh;
  }

  invalidateReferencePagesAfterTransactionMutation();
  invalidateAccountRegistersForTransaction(transaction, previousTransactions);
  retainAccountTransactionSnapshot();
  cancelAllPageRefreshCallbacks();
  invalidateTransactionPages();
  await Promise.all([refreshFeaturedBalances(), refreshOverview()]);
  return false;
};

export const refreshTransactionPageAfterEditModeSave = async (
  params: TransactionPageParams,
  transactions: readonly Transaction[],
  additionalAccountIds: readonly number[] = [],
): Promise<BackgroundPageRefresh> => {
  invalidateReferencePagesAfterTransactionMutation();
  markOtherTransactionPagesStale(params);
  for (const transaction of transactions) {
    invalidateAccountRegistersForTransaction(transaction);
  }
  for (const accountId of additionalAccountIds) {
    invalidateAccountHeader(accountId);
    invalidateAccountRegisterPages(accountId);
  }

  const [pageRefresh] = await Promise.all([
    refreshTransactionPageInBackground(params),
    refreshFeaturedBalances(),
    refreshOverview(),
  ]);
  return pageRefresh;
};

export const jumpToTransactionDatePage = async (
  params: TransactionPageParams & { readonly anchorDate: string },
  isActive: () => boolean = () => true,
): Promise<LoadedTransactionPage | { error: string } | undefined> => {
  const snapshotAtRequestStart = getTransactionsSnapshot();
  const result = await fetchTransactionPage(params);
  if (
    !isActive() ||
    snapshotAtRequestStart.pageGeneration !==
      getTransactionsSnapshot().pageGeneration
  )
    return undefined;

  if (result.data) {
    const loadedPage = {
      offset: result.data.offset,
      totalCount: result.data.total_count,
      transactions: result.data.transactions,
    };
    // Anchor responses must return a page-aligned offset so this effective key satisfies the URL page without a second fetch.
    const effectiveParams = { ...params, offset: loadedPage.offset };
    setTransactionPage(
      effectiveParams,
      loadedPage.offset,
      loadedPage.totalCount,
      loadedPage.transactions,
      snapshotAtRequestStart.pageErrors,
      false,
    );
    // A jump is a fresh read under another key, so the pages Back and Forward restore reread first.
    markOtherTransactionPagesStale(effectiveParams);
    return loadedPage;
  }

  return { error: apiErrorMessage(result.error) };
};
