import {
  getAccountsSnapshot,
  getPagesSnapshot,
  getTransactionsSnapshot,
  type TransactionEntryLaunchContext,
  type TransactionEntryRecentTransaction,
} from "@/store";
import { localTodayISODate } from "@/utils/date";

import { readTransactionAnchorDateFromSearchParams } from "./transaction-page-position";
import { loadedTransactionPreviewTransactions } from "./use-transaction-preview-resource";

const currentRegisterRecords = () => {
  const accountsSnapshot = getAccountsSnapshot();
  const registerPages = Object.values(accountsSnapshot.registerPages);
  const pathname = window.location.pathname.replace(/\/+$/, "");
  if (pathname === "/accounts/group") {
    const prefix = new URLSearchParams(window.location.search)
      .get("prefix")
      ?.trim();
    return {
      accountsSnapshot,
      records: prefix
        ? registerPages.flatMap((page) =>
            "accountFqnPrefix" in page.params &&
            page.params.accountFqnPrefix === prefix
              ? page.records
              : [],
          )
        : [],
    };
  }

  const accountMatch = /^\/accounts\/(\d+)$/.exec(pathname);
  const accountId = accountMatch ? Number(accountMatch[1]) : undefined;
  return {
    accountsSnapshot,
    records: accountId
      ? registerPages.flatMap((page) =>
          "accountId" in page.params && page.params.accountId === accountId
            ? page.records
            : [],
        )
      : [],
  };
};

/** Overview and custom pages render stored definitions; their previews feed the Recent rail. */
const storedPageIdFromPathname = (pathname: string): string | undefined => {
  if (pathname === "/overview") {
    return "overview";
  }
  const match = /^\/pages\/([^/]+)$/.exec(pathname);
  return match ? decodeURIComponent(match[1] ?? "") : undefined;
};

/** This page's loaded compact previews in widget then row order, each transaction once, up to 12. */
const storedPageRecentTransactions = (pageId: string) => {
  const definition = getPagesSnapshot().records[pageId]?.record?.definition;
  const previews = (definition?.widgets ?? []).flatMap((widget) =>
    widget.kind === "transactions" && widget.config.form === "preview"
      ? [{ filter: widget.config.filter, limit: widget.config.limit }]
      : [],
  );
  const seen = new Set<number>();
  return loadedTransactionPreviewTransactions(previews)
    .filter((transaction) => {
      if (seen.has(transaction.transaction_id)) {
        return false;
      }
      seen.add(transaction.transaction_id);
      return true;
    })
    .slice(0, 12);
};

export const captureTransactionEntryLaunchContext =
  (): TransactionEntryLaunchContext => {
    const initiatedDate =
      window.location.pathname === "/transactions"
        ? (readTransactionAnchorDateFromSearchParams(
            new URLSearchParams(window.location.search),
          ) ?? localTodayISODate())
        : undefined;
    const transactionsSnapshot = getTransactionsSnapshot();
    const storedPageId = storedPageIdFromPathname(
      window.location.pathname.replace(/\/+$/, ""),
    );
    if (storedPageId !== undefined) {
      return { recentTransactions: storedPageRecentTransactions(storedPageId) };
    }

    const registerTransactionIds = [
      ...new Set(
        Array.from(
          document.querySelectorAll<HTMLElement>(
            "[data-testid='account-register-row'][data-transaction-id]",
          ),
        )
          .map((row) => Number(row.dataset.transactionId))
          .filter((transactionId) => Number.isInteger(transactionId)),
      ),
    ];
    if (registerTransactionIds.length > 0) {
      const { accountsSnapshot, records } = currentRegisterRecords();
      const recordsByTransactionId = new Map(
        records.map((record) => [record.transaction_id, record] as const),
      );
      return {
        recentTransactions: registerTransactionIds
          .map(
            (transactionId): TransactionEntryRecentTransaction | undefined => {
              const cached =
                accountsSnapshot.transactionCache[transactionId]?.transaction;
              if (cached) {
                return cached;
              }
              const record = recordsByTransactionId.get(transactionId);
              if (!record?.transaction_display_title) {
                return undefined;
              }
              return {
                accountIds: record.transaction_account_ids ?? [],
                displayTitle: record.transaction_display_title,
                initiatedDate: record.initiated_date,
                kind: "register-summary",
                transactionId,
              };
            },
          )
          .filter(
            (transaction): transaction is TransactionEntryRecentTransaction =>
              transaction !== undefined,
          )
          .slice(0, 12),
      };
    }

    if (!document.querySelector("[data-transaction-detail-restore-target]")) {
      return { initiatedDate, recentTransactions: [] };
    }
    const page = transactionsSnapshot.lastLoadedPageKey
      ? transactionsSnapshot.pages[transactionsSnapshot.lastLoadedPageKey]
      : undefined;
    return {
      initiatedDate,
      recentTransactions: page?.transactions.slice(0, 12) ?? [],
    };
  };
