import { useContext, useEffect } from "react";

import type { JournalRecord, Transaction } from "@/api";
import { WidgetIdContext } from "@/features/overlay-focus";
import {
  getAccountsSnapshot,
  getPageInstance,
  getPagesSnapshot,
  type PageInstance,
  pageReadKey,
  type TransactionEntryLaunchContext,
  type TransactionEntryRecentTransaction,
} from "@/store";
import { localTodayISODate } from "@/utils/date";

import { readTransactionAnchorDateFromSearchParams } from "./transaction-page-position";

type Rows = readonly Transaction[] | readonly JournalRecord[];
const displayed = new WeakMap<PageInstance, Map<string, Rows>>();

/** The route publishes its instance in a layout effect, before these rows register. */
export const useEntryRows = (rows: Rows | undefined) => {
  const widgetId = useContext(WidgetIdContext);
  useEffect(() => {
    const page = getPageInstance();
    if (!page || !widgetId || !rows?.length) return;
    const widgets = displayed.get(page) ?? new Map<string, Rows>();
    displayed.set(page, widgets);
    widgets.set(widgetId, rows);
    return () => {
      widgets.delete(widgetId);
    };
  }, [rows, widgetId]);
};

const recentTransactions = (): TransactionEntryRecentTransaction[] => {
  const page = getPageInstance();
  if (!page?.pageRead) return [];
  const widgets = displayed.get(page);
  if (!widgets) return [];
  const definition =
    getPagesSnapshot().records[pageReadKey(page.pageRead)]?.record?.definition;
  const { transactionCache } = getAccountsSnapshot();
  const recent = new Map<number, TransactionEntryRecentTransaction>();
  for (const { id } of definition?.widgets ?? []) {
    for (const row of widgets.get(id) ?? []) {
      const transactionId = row.transaction_id;
      if (transactionId < 0) continue;
      // Replacing a register summary keeps its first position, even across widgets.
      if ("records" in row) recent.set(transactionId, row);
      else if (!recent.has(transactionId)) {
        const cached = transactionCache[transactionId]?.transaction;
        if (cached) recent.set(transactionId, cached);
        else if (row.transaction_display_title)
          recent.set(transactionId, {
            accountIds: row.transaction_account_ids ?? [],
            displayTitle: row.transaction_display_title,
            initiatedDate: row.initiated_date,
            kind: "register-summary",
            transactionId,
          });
      }
    }
  }
  return [...recent.values()].slice(0, 12);
};

export const captureTransactionEntryLaunchContext =
  (): TransactionEntryLaunchContext => ({
    initiatedDate:
      window.location.pathname === "/transactions"
        ? (readTransactionAnchorDateFromSearchParams(
            new URLSearchParams(window.location.search),
          ) ?? localTodayISODate())
        : undefined,
    recentTransactions: recentTransactions(),
  });
