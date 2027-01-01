import { useEffect, useState } from "react";

import {
  apiErrorMessage,
  fetchAccountingHistoryRange,
  fetchLedgerLookups,
  type Transaction,
} from "@/api";
import { refreshFeaturedBalances } from "@/features/featured-balances";
import { refreshReview } from "@/features/match-links";
import { refreshOverview } from "@/features/overview";
import { refreshProviderStatus } from "@/features/provider-status";
import {
  getTransactionsSnapshot,
  invalidateAccountHeader,
  invalidateAccountRegisterPages,
  invalidateAccountTransactionCache,
  invalidateGroupRegisterPages,
  refreshManagementLists,
  seedAccountTransactionCache,
  setLedgerLookups,
  setLedgerLookupsError,
  setLedgerLookupsLoading,
  useLedgerLookupsView,
} from "@/store";

let newestLookupsRead: Promise<void> = Promise.resolve();

const readLedgerLookups = async (): Promise<void> => {
  setLedgerLookupsLoading();
  const { lookupsReads } = getTransactionsSnapshot();
  const result = await fetchLedgerLookups();
  if (lookupsReads !== getTransactionsSnapshot().lookupsReads)
    return newestLookupsRead;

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

/** Starts a read that supersedes any pending one, and settles with the newest. */
export const refreshLedgerLookups = (): Promise<void> =>
  (newestLookupsRead = readLedgerLookups());

export const useTransactionAnchor = (anchorDate?: string) => {
  const [pageRetryToken, setPageRetryToken] = useState(0);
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

  return {
    anchor: anchor?.date === anchorDate ? anchor : undefined,
    retryAnchor: () => setPageRetryToken((current) => current + 1),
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
    void refreshLedgerLookups();
  }, [enabled]);

  return lookups;
};

export const recurringDefinitionMutationEvent =
  "mina:recurring-definition-mutated";

export const publishRecurringDefinitionMutation = () => {
  window.dispatchEvent(new Event(recurringDefinitionMutationEvent));
};

export const refreshAfterTransactionWrite = async (
  transactions: readonly Transaction[],
  previousTransactions: readonly Transaction[] = [],
  options: {
    readonly additionalAccountIds?: readonly number[];
    readonly retainAccountTransactionSnapshot?: boolean;
  } = {},
): Promise<void> => {
  const affected = [...transactions, ...previousTransactions];
  const accountIds = new Set(options.additionalAccountIds);
  for (const transaction of affected) {
    for (const record of transaction.records) accountIds.add(record.account_id);
  }
  invalidateGroupRegisterPages();
  for (const accountId of accountIds) {
    invalidateAccountHeader(accountId);
    invalidateAccountRegisterPages(accountId);
  }
  for (const transaction of transactions) {
    invalidateAccountTransactionCache(transaction.transaction_id);
    if (options.retainAccountTransactionSnapshot)
      seedAccountTransactionCache(transaction);
  }
  await Promise.all([
    refreshManagementLists(),
    refreshFeaturedBalances(),
    refreshOverview(),
    refreshProviderStatus(),
    refreshReview(),
  ]);
};
