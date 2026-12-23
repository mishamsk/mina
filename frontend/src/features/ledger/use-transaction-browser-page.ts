import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  NavigationType,
  type SetURLSearchParams,
  useLocation,
  useNavigationType,
} from "react-router";

import {
  type Account,
  apiErrorMessage,
  cancelTransactionById,
  confirmExpectedTransactionById,
  deferRecurringDefinition,
  deleteTransactionById,
  dismissExpectedTransactionById,
  fetchTransactionById,
  getRecurringDefinition,
  type RecurringDefinition,
  type RecurringDefinitionDeferRequest,
  replaceLedgerTransaction,
  replaceTransactionAccount,
  restoreTransactionById,
  type Transaction,
  type TransactionPageParams,
  updateJournalRecordsCategory,
  updateJournalRecordsMember,
  updateJournalRecordsReconciliation,
  updateJournalRecordsSettlement,
  updateJournalRecordsTagsOperation,
} from "@/api";
import {
  confirmNextRecurringDefinitionPosted,
  getPendingPostedRecurringDefinitionConfirmationIds,
  invalidateRecurringDefinitionMutationCaches,
  refreshAfterRecurringDefinitionConfirmation,
  refreshMountedRecurringDefinitions,
  subscribePendingPostedRecurringDefinitionConfirmations,
} from "@/features/recurring";
import type { TransactionFilters } from "@/models/transaction-filters";
import type {
  TransactionSort,
  TransactionSortDirection,
} from "@/models/transaction-sorting";
import {
  freshTransactionPage,
  getTransactionsSnapshot,
  invalidateTransactionPages,
  setTransactionEditModeAvailable,
  setTransactionEditModeEnabled,
  transactionEntryWillOpenEvent,
  transactionPageKey,
  type TransactionPageSnapshot,
  useTransactionEditModeView,
} from "@/store";

import {
  activeEditModeRecords,
  editModeCategoryTargetRecords,
  formatEditModeSkipReasons,
  predictEditMode,
  summarizeEditModeSkips,
} from "./edit-mode-prediction";
import { isMaterializedExpectedRecurringTransaction } from "./format";
import {
  type AmountSavePageRefresh,
  TransactionAmountConflictError,
  transactionAmountUpdateBody,
} from "./transaction-amount-update";
import type { EditDockUpdate } from "./transaction-edit-dock";
import {
  defaultTransactionPage,
  readLiveSearchParams,
  readTransactionAnchorDateFromSearchParams,
  readTransactionPageFromSearchParams,
  transactionListKey,
  transactionOffsetFromPage,
  transactionPageFromOffset,
} from "./transaction-page-position";
import { useTransactionDateJump } from "./use-transaction-date-jump";
import { useTransactionDetail } from "./use-transaction-detail";
import {
  invalidateAccountRegistersForTransaction,
  publishTransactionConflictWinner,
  refreshLedgerLookups,
  refreshTransactionPageAfterEditModeSave,
  refreshTransactionPageAfterSave,
  refreshTransactionPagePreservingSnapshot,
  useTransactionsResource,
} from "./use-transactions-resource";

interface Notice {
  readonly id: number;
  readonly kind: "success" | "warning";
  readonly message: string;
}

export type TransactionAmountDisplayMode = "native" | "usd";

/** Selected row IDs and the range anchor, which is the last toggled row. */
interface TransactionSelection {
  readonly anchor?: number;
  readonly ids: ReadonlySet<number>;
}

const emptySelection: TransactionSelection = { ids: new Set() };

// Keeps only rows of the editable result; the anchor goes with an empty selection.
const pruneSelection = (
  selection: TransactionSelection,
  selectable: ReadonlyMap<number, Transaction>,
): TransactionSelection => {
  const ids = Array.from(selection.ids).filter((id) => selectable.has(id));
  const anchor =
    selection.anchor !== undefined && selectable.has(selection.anchor)
      ? selection.anchor
      : undefined;
  if (ids.length === selection.ids.size && anchor === selection.anchor)
    return selection;
  return ids.length ? { anchor, ids: new Set(ids) } : emptySelection;
};

interface UseTransactionBrowserPageOptions {
  readonly detailKey: string;
  readonly ready: boolean;
  readonly memberName?: string;
  readonly memberScope?: string;
  readonly filterError?: string;
  readonly filters: TransactionFilters;
  readonly searchParams: URLSearchParams;
  readonly setSearchParams: SetURLSearchParams;
}

export const useTransactionBrowserPage = ({
  detailKey,
  ready,
  memberName,
  memberScope,
  filterError,
  filters,

  searchParams,
  setSearchParams,
}: UseTransactionBrowserPageOptions) => {
  const { enabled: editMode, pendingAmountSave } = useTransactionEditModeView();
  const location = useLocation();
  const listKey = transactionListKey(searchParams);
  // An event can reach the old toolbar before the router commits a new location.
  const canChangeList = useCallback(
    () =>
      ready &&
      location.pathname === window.location.pathname &&
      listKey === transactionListKey(readLiveSearchParams()),
    [ready, location.pathname, listKey],
  );
  const navigationType = useNavigationType();
  const previousLocationKeyRef = useRef(location.key);
  const historyNavigationRef = useRef(false);
  const editModeCleanupPendingRef = useRef(false);
  const [notice, setNotice] = useState<Notice | undefined>();
  const [amountDisplayMode, setAmountDisplayMode] =
    useState<TransactionAmountDisplayMode>("native");
  const [selection, setSelection] =
    useState<TransactionSelection>(emptySelection);
  const clearTransactionSelection = useCallback(() => {
    setSelection(emptySelection);
  }, []);
  const pendingProjectionConfirmationIds = useSyncExternalStore(
    subscribePendingPostedRecurringDefinitionConfirmations,
    getPendingPostedRecurringDefinitionConfirmationIds,
    getPendingPostedRecurringDefinitionConfirmationIds,
  );
  const confirmingProjectionDefinitionId = pendingProjectionConfirmationIds
    .values()
    .next().value;
  const { page, pageSize, sort, sortDirection } =
    readTransactionPageFromSearchParams(searchParams);
  const anchorDate = readTransactionAnchorDateFromSearchParams(searchParams);
  const unanchoredParams: TransactionPageParams = useMemo(
    () => ({
      filters,
      memberName,
      memberScope,
      includeExpectedByDefault: true,
      limit: pageSize,
      offset: transactionOffsetFromPage(page, pageSize),
      sort,
      sortDirection,
    }),
    [filters, memberName, memberScope, page, pageSize, sort, sortDirection],
  );
  const {
    cancelDateJump,
    dateJumpAnchor,
    dateJumpError,
    dateJumpLoading,
    dateJumpValue,
    jumpToAdjacentDate,
    jumpToDate,
    jumpToToday,
    setDateJumpValue,
  } = useTransactionDateJump({
    anchorDate,
    blocked: !ready || Boolean(filterError) || editMode,
    canChangeList,
    locationKey: listKey,
    onJumpRejected: () => {
      retryPage();
    },
    page,
    pageSize,
    params: unanchoredParams,

    setSearchParams,
  });
  const dateJumpEnabled = sort === "initiated_date" && sortDirection === "desc";
  useEffect(() => {
    if (!dateJumpEnabled) {
      cancelDateJump();
    }
  }, [cancelDateJump, dateJumpEnabled]);
  const params = useMemo(
    () => ({
      ...unanchoredParams,
      anchorDate,
      filterError,
    }),
    [anchorDate, filterError, unanchoredParams],
  );
  const {
    lookups,
    page: pageResource,
    anchor,
    retryPage,
    revalidatePage,
  } = useTransactionsResource(params, !ready);
  const errorMessage =
    lookups.errorMessage ??
    (pageResource.snapshot ? undefined : pageResource.errorMessage);
  const displayedSnapshot =
    filterError || errorMessage ? undefined : pageResource.displayedSnapshot;
  const displayedPageParams = displayedSnapshot?.params ?? params;
  const displayedPage =
    anchorDate && pageResource.snapshot
      ? transactionPageFromOffset(pageResource.snapshot.offset, pageSize)
      : page;
  const displayedAnchor = useMemo(
    () =>
      dateJumpAnchor?.page === page && displayedPage !== page
        ? { ...dateJumpAnchor, page: displayedPage }
        : dateJumpAnchor,
    [dateJumpAnchor, displayedPage, page],
  );
  const transactions = displayedSnapshot?.transactions;
  const totalCount = displayedSnapshot?.totalCount;
  // Historical anchor cleanup changes the cache key but not the effective page.
  const selectionPage =
    editMode && displayedSnapshot
      ? transactionPageKey({
          ...displayedSnapshot.params,
          anchorDate: undefined,
          offset: displayedSnapshot.offset,
        })
      : undefined;
  const [previousSelectionPage, setPreviousSelectionPage] =
    useState(selectionPage);
  const requestKey = transactionPageKey(params);
  // Edit writes only to a result read after Edit reached this request, whatever navigation led here: a result cached
  // earlier is reread first, and a failed reread keeps the page read-only.
  const editRequestKey = editMode && ready ? requestKey : undefined;
  const [editVisit, setEditVisit] = useState<{
    readonly key?: string;
    readonly snapshot?: TransactionPageSnapshot;
  }>({});
  if (editVisit.key !== editRequestKey) {
    setEditVisit({ key: editRequestKey, snapshot: pageResource.snapshot });
  }
  const editVisitSnapshot =
    editVisit.key === editRequestKey
      ? editVisit.snapshot
      : pageResource.snapshot;
  useEffect(() => {
    if (editRequestKey) revalidatePage();
  }, [editRequestKey, revalidatePage]);
  // The editable result is the live request's server result read after Edit reached it, with no local patch, pending
  // reread or failure since. Only its active rows are selectable or written; every event rechecks it.
  const editablePage =
    editMode &&
    displayedSnapshot === pageResource.freshSnapshot &&
    displayedSnapshot !== editVisitSnapshot
      ? displayedSnapshot
      : undefined;
  const isCurrentResult = useCallback(
    () =>
      Boolean(
        editablePage &&
        canChangeList() &&
        freshTransactionPage(requestKey) === editablePage,
      ),
    [canChangeList, editablePage, requestKey],
  );
  const selectableTransactions = useMemo(
    () =>
      new Map(
        (editablePage?.transactions ?? [])
          .filter((row) => row.lifecycle_status === "active")
          .map((row) => [row.transaction_id, row]),
      ),
    [editablePage],
  );
  // Between editable results the selection stays visible, but nothing can be selected or written.
  const selectedTransactions = useMemo(() => {
    const rows = new Map(
      (transactions ?? []).map((row) => [row.transaction_id, row]),
    );
    return Array.from(selection.ids).flatMap((id) => {
      const row = rows.get(id);
      return row ? [row] : [];
    });
  }, [selection.ids, transactions]);
  // A list change clears the selection; each editable result of the same list prunes it and its anchor.
  if (selectionPage !== previousSelectionPage) {
    setPreviousSelectionPage(selectionPage);
    if (selection !== emptySelection) setSelection(emptySelection);
  } else if (editablePage) {
    const pruned = pruneSelection(selection, selectableTransactions);
    if (pruned !== selection) setSelection(pruned);
  }
  // Projected lists echo every explicit offset, even beyond the last row.
  // A corrected offset means the server now treats this anchor as historical.
  const historical =
    anchorDate &&
    pageResource.snapshot &&
    pageResource.snapshot.offset !== params.offset
      ? true
      : anchor?.historical;
  const pagingDisabledReason =
    !anchorDate || historical !== undefined
      ? undefined
      : anchor?.error
        ? "Could not load the accounting date for paging"
        : "Loading the accounting date for paging";
  const loading =
    Boolean(anchorDate && !filterError && !anchor) ||
    pageResource.loading ||
    dateJumpLoading ||
    lookups.loading ||
    (Boolean(transactions) && !lookups.snapshot);
  const refreshErrorMessage = pageResource.snapshot
    ? (pageResource.errorMessage ?? anchor?.error)
    : undefined;

  const showNotice = useCallback(
    (message: string, kind: Notice["kind"] = "success") => {
      setNotice((current) => ({
        id: (current?.id ?? 0) + 1,
        kind,
        message,
      }));
    },
    [],
  );

  const dismissNotice = useCallback(() => {
    setNotice(undefined);
  }, []);
  // Opening transaction entry from anywhere, the page header included, clears a stale notice.
  useEffect(() => {
    window.addEventListener(transactionEntryWillOpenEvent, dismissNotice);
    return () => {
      window.removeEventListener(transactionEntryWillOpenEvent, dismissNotice);
    };
  }, [dismissNotice]);

  const toggleAmountDisplayMode = () => {
    setAmountDisplayMode((current) =>
      current === "native" ? "usd" : "native",
    );
  };

  const detail = useTransactionDetail({
    detailKey,
    lookupsLoaded: Boolean(lookups.snapshot || lookups.errorMessage),
    searchParams,
    setSearchParams,
    transactions,
  });
  const { closeTransactionDetail, selectedTransactionId } = detail;

  useLayoutEffect(() => {
    setTransactionEditModeAvailable(ready || editMode);
  }, [ready, editMode]);
  useLayoutEffect(() => () => setTransactionEditModeAvailable(false), []);

  useLayoutEffect(() => {
    const locationChanged = previousLocationKeyRef.current !== location.key;
    const historyNavigation =
      locationChanged && navigationType === NavigationType.Pop;
    historyNavigationRef.current = historyNavigation;
    previousLocationKeyRef.current = location.key;
    const editModeCleanup =
      locationChanged && editModeCleanupPendingRef.current;
    if (locationChanged) {
      editModeCleanupPendingRef.current = false;
    }
    if (
      locationChanged &&
      navigationType !== NavigationType.Push &&
      editMode &&
      !editModeCleanup
    ) {
      setTransactionEditModeEnabled(false);
    }
  }, [editMode, location.key, navigationType]);

  useLayoutEffect(() => {
    if (
      !editMode ||
      historyNavigationRef.current ||
      !historical ||
      !pageResource.snapshot ||
      selectedTransactionId ||
      !canChangeList()
    )
      return;
    const next = readLiveSearchParams();
    next.delete("anchor_date");
    next.set("page", String(displayedPage));
    editModeCleanupPendingRef.current = true;
    setSearchParams(next, { replace: true });
  }, [
    historical,
    canChangeList,
    displayedPage,
    editMode,
    pageResource.snapshot,
    selectedTransactionId,
    setSearchParams,
  ]);

  useEffect(() => {
    if (editMode && selectedTransactionId && !historyNavigationRef.current) {
      editModeCleanupPendingRef.current = true;
      closeTransactionDetail();
    }
  }, [editMode, closeTransactionDetail, selectedTransactionId]);

  const toggleTransactionSelection = useCallback(
    (id: number) => {
      if (!isCurrentResult() || !selectableTransactions.has(id)) return;
      setSelection((current) => {
        const ids = new Set(current.ids);
        if (!ids.delete(id)) ids.add(id);
        return ids.size ? { anchor: id, ids } : emptySelection;
      });
    },
    [isCurrentResult, selectableTransactions],
  );
  const selectPageTransactions = useCallback(() => {
    if (!isCurrentResult() || !selectableTransactions.size) return;
    setSelection((current) => ({
      anchor: current.anchor,
      ids: new Set(selectableTransactions.keys()),
    }));
  }, [isCurrentResult, selectableTransactions]);
  // Selects the selectable rows between the anchor and the target; without an anchor the fallback row starts the range.
  const extendTransactionSelection = useCallback(
    (id: number, fallbackAnchor?: number) => {
      if (!isCurrentResult()) return;
      const rows = Array.from(selectableTransactions.keys());
      setSelection((current) => {
        const anchor = [current.anchor, fallbackAnchor].find(
          (candidate) =>
            candidate !== undefined && selectableTransactions.has(candidate),
        );
        // Walking onto a row that cannot be selected keeps where the range started.
        if (!selectableTransactions.has(id))
          return anchor === current.anchor ? current : { ...current, anchor };
        if (anchor === undefined) return { anchor: id, ids: new Set([id]) };
        const from = rows.indexOf(anchor);
        const to = rows.indexOf(id);
        return {
          anchor,
          ids: new Set(rows.slice(Math.min(from, to), Math.max(from, to) + 1)),
        };
      });
    },
    [isCurrentResult, selectableTransactions],
  );
  const togglePageTransactionSelection = useCallback(() => {
    if (selection.ids.size === selectableTransactions.size)
      clearTransactionSelection();
    else selectPageTransactions();
  }, [
    clearTransactionSelection,
    selectPageTransactions,
    selectableTransactions,
    selection.ids,
  ]);

  const deleteTransactionFromRow = useCallback(
    async (transaction: Transaction) => {
      const result = await deleteTransactionById(transaction.transaction_id);
      if (result.error) {
        throw new Error(apiErrorMessage(result.error));
      }

      if (detail.selectedTransactionId === transaction.transaction_id) {
        detail.closeTransactionDetail({ suppressFetch: true });
      }
      await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        transaction,
        [],
        { pageRefreshMode: "blocking" },
      );
      showNotice("Transaction deleted.");
    },
    [detail, displayedPageParams, showNotice],
  );

  const deleteSelectedTransaction = useCallback(
    async (transaction: Transaction) => {
      const result = await deleteTransactionById(transaction.transaction_id);
      if (result.error) {
        throw new Error(apiErrorMessage(result.error));
      }

      invalidateAccountRegistersForTransaction(transaction);
      detail.closeTransactionDetail({ suppressFetch: true });
      showNotice("Transaction deleted.");
      await refreshTransactionPageAfterSave(
        params,
        transaction.transaction_id,
        undefined,
        [transaction],
        { pageRefreshMode: "blocking" },
      );
    },
    [detail, params, showNotice],
  );

  const changeTransactionLifecycle = useCallback(
    async (transaction: Transaction, action: "cancel" | "restore") => {
      const result =
        action === "cancel"
          ? await cancelTransactionById(transaction.transaction_id)
          : await restoreTransactionById(transaction.transaction_id);
      if (!result.data) {
        throw new Error(apiErrorMessage(result.error));
      }
      await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        result.data,
        [transaction],
        { pageRefreshMode: "blocking" },
      );
      await detail.refreshSelectedTransactionDetail(
        transaction.transaction_id,
        result.data,
      );
      showNotice(
        action === "cancel"
          ? "Transaction cancelled."
          : "Transaction restored.",
      );
    },
    [detail, displayedPageParams, showNotice],
  );

  const postTransaction = useCallback(
    async (transaction: Transaction, postedDate?: string) => {
      const recordIds = transaction.records
        .filter(
          (record) => !record.tombstoned_at && record.settlement === "pending",
        )
        .map((record) => record.record_id);
      if (recordIds.length === 0) {
        throw new Error("This transaction has no pending balance records.");
      }

      const result = await updateJournalRecordsSettlement(recordIds, "posted", {
        postedDate,
      });
      if (result.error) {
        throw new Error(apiErrorMessage(result.error));
      }
      await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        transaction,
        [transaction],
        { pageRefreshMode: "blocking" },
      );
      await detail.refreshSelectedTransactionDetail(transaction.transaction_id);
      showNotice("Transaction posted.");
    },
    [detail, displayedPageParams, showNotice],
  );

  const confirmExpectedTransactionFromRow = useCallback(
    async (transaction: Transaction, actualDate: string) => {
      if (!isMaterializedExpectedRecurringTransaction(transaction)) {
        throw new Error(
          "This transaction is not a materialized expected transaction.",
        );
      }

      const result = await confirmExpectedTransactionById({
        actual_date: actualDate,
        transaction_id: transaction.transaction_id,
      });
      if (result.error) {
        throw new Error(
          apiErrorMessage(
            result.error,
            "Expected transaction could not be confirmed.",
          ),
        );
      }

      try {
        await refreshTransactionPageAfterSave(
          displayedPageParams,
          transaction.transaction_id,
          transaction,
          [],
          { pageRefreshMode: "blocking-preserving" },
        );
      } catch {
        invalidateTransactionPages();
        showNotice(
          "Expected transaction confirmed, but transactions could not be refreshed.",
          "warning",
        );
        return;
      }
      await detail.refreshSelectedTransactionDetail(transaction.transaction_id);
      showNotice("Expected transaction confirmed.");
    },
    [detail, displayedPageParams, showNotice],
  );

  const loadRecurringDefinitionForProjection = useCallback(
    async (transaction: Transaction): Promise<RecurringDefinition> => {
      const definitionId = transaction.recurring_definition_id;
      if (definitionId == null) {
        throw new Error("This transaction is not a recurring projection.");
      }
      const result = await getRecurringDefinition({
        path: { recurring_definition_id: definitionId },
      });
      if (!result.data) {
        throw new Error(
          apiErrorMessage(
            result.error,
            "Recurring definition could not be loaded.",
          ),
        );
      }
      return result.data;
    },
    [],
  );

  const confirmNextRecurringProjection = useCallback(
    async (
      transaction: Transaction,
      origin: "detail" | "row" = "detail",
    ): Promise<number> => {
      const definitionId = transaction.recurring_definition_id;
      if (
        definitionId == null ||
        transaction.recurring_projection_is_next !== true
      ) {
        throw new Error(
          "This transaction is not the next recurring projection.",
        );
      }

      const confirmation = confirmNextRecurringDefinitionPosted(definitionId);
      try {
        const result = await confirmation.result;
        if (!result.data) {
          throw new Error(
            apiErrorMessage(
              result.error,
              "Next occurrence could not be confirmed.",
            ),
          );
        }

        const confirmedTransactionId = result.data.transaction_id;
        let refreshedTransactions: readonly Transaction[];
        try {
          [, refreshedTransactions] = await Promise.all([
            refreshAfterRecurringDefinitionConfirmation(
              refreshMountedRecurringDefinitions,
            ),
            refreshTransactionPagePreservingSnapshot(displayedPageParams),
          ]);
        } catch {
          invalidateTransactionPages();
          detail.refreshSelectedProjectedTransactionDetail(
            transaction.transaction_id,
            definitionId,
            [],
            {
              autoFocusOnTransactionChange: origin === "detail",
              onlyIfSourceSelected: true,
            },
          );
          showNotice(
            "Next occurrence confirmed, but transactions could not be refreshed.",
            "warning",
          );
          return confirmedTransactionId;
        }
        detail.refreshSelectedProjectedTransactionDetail(
          transaction.transaction_id,
          definitionId,
          refreshedTransactions,
          {
            autoFocusOnTransactionChange: origin === "detail",
            onlyIfSourceSelected: true,
          },
        );
        showNotice("Next occurrence confirmed.");
        return confirmedTransactionId;
      } catch (error) {
        if (
          origin === "detail" &&
          !detail.isTransactionDetailSelected(transaction.transaction_id)
        ) {
          showNotice(
            error instanceof Error ? error.message : "The API request failed.",
            "warning",
          );
        }
        throw error;
      } finally {
        confirmation.release();
      }
    },
    [detail, displayedPageParams, showNotice],
  );

  const deferRecurringProjection = useCallback(
    async (
      transaction: Transaction,
      request: RecurringDefinitionDeferRequest,
    ) => {
      const definitionId = transaction.recurring_definition_id;
      if (
        definitionId == null ||
        transaction.recurring_projection_is_next !== true
      ) {
        throw new Error(
          "This transaction is not the next recurring projection.",
        );
      }
      const result = await deferRecurringDefinition({
        body: request,
        path: { recurring_definition_id: definitionId },
      });
      if (!result.data) {
        throw new Error(
          apiErrorMessage(result.error, "Projection could not be deferred."),
        );
      }

      invalidateRecurringDefinitionMutationCaches();
      let refreshedTransactions: readonly Transaction[];
      try {
        [, refreshedTransactions] = await Promise.all([
          refreshMountedRecurringDefinitions(),
          refreshTransactionPagePreservingSnapshot(displayedPageParams),
        ]);
      } catch {
        invalidateTransactionPages();
        detail.refreshSelectedProjectedTransactionDetail(
          transaction.transaction_id,
          definitionId,
          [],
        );
        showNotice(
          "Next occurrence deferred, but transactions could not be refreshed.",
          "warning",
        );
        return undefined;
      }
      detail.refreshSelectedProjectedTransactionDetail(
        transaction.transaction_id,
        definitionId,
        refreshedTransactions,
      );
      showNotice("Next occurrence deferred.");
      return refreshedTransactions.find(
        (candidate) =>
          candidate.recurring_definition_id === definitionId &&
          candidate.recurring_projection_is_next === true,
      )?.transaction_id;
    },
    [detail, displayedPageParams, showNotice],
  );

  const dismissExpectedTransactionFromRow = useCallback(
    async (transaction: Transaction) => {
      if (!isMaterializedExpectedRecurringTransaction(transaction)) {
        throw new Error(
          "This transaction is not a materialized expected transaction.",
        );
      }

      const result = await dismissExpectedTransactionById({
        transaction_id: transaction.transaction_id,
      });
      if (result.error) {
        throw new Error(
          apiErrorMessage(
            result.error,
            "Expected transaction could not be dismissed.",
          ),
        );
      }

      if (detail.selectedTransactionId === transaction.transaction_id) {
        detail.closeTransactionDetail();
      }
      await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        transaction,
        [],
        { pageRefreshMode: "blocking" },
      );
      showNotice("Expected transaction dismissed.");
    },
    [detail, displayedPageParams, showNotice],
  );

  const updateTransactionAmount = useCallback(
    async (
      transaction: Transaction,
      amount: string,
      onPageRefresh?: AmountSavePageRefresh,
    ) => {
      const result = await replaceLedgerTransaction(
        transaction.transaction_id,
        transaction.etag,
        transactionAmountUpdateBody(transaction, amount),
      );
      if (!result.data) {
        if (result.response?.status === 412) {
          const refreshed = await fetchTransactionById(
            transaction.transaction_id,
          );
          if (refreshed.data) {
            const published = publishTransactionConflictWinner(
              displayedPageParams,
              refreshed.data,
              transaction,
            );
            if (published) {
              await detail.refreshSelectedTransactionDetail(
                transaction.transaction_id,
                refreshed.data,
              );
            }
            throw new TransactionAmountConflictError(
              "This transaction changed elsewhere. The latest version is shown; review the amount and save again.",
              refreshed.data,
            );
          }
          throw new TransactionAmountConflictError(
            `This transaction changed elsewhere, but the latest version could not be loaded. Your amount is preserved; refresh and try again. ${apiErrorMessage(refreshed.error)}`,
          );
        }
        throw new Error(apiErrorMessage(result.error));
      }

      const rowRemainsVisible = await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        result.data,
        [transaction],
        { onPageRefresh },
      );
      await detail.refreshSelectedTransactionDetail(
        transaction.transaction_id,
        result.data,
      );
      return rowRemainsVisible;
    },
    [detail, displayedPageParams],
  );

  const discardTransactionAmountConflict = useCallback(
    async (transaction: Transaction, onPageRefresh?: AmountSavePageRefresh) => {
      await refreshTransactionPageAfterSave(
        displayedPageParams,
        transaction.transaction_id,
        transaction,
        [],
        { onPageRefresh },
      );
    },
    [displayedPageParams],
  );

  const requireCurrentSelection = useCallback(
    (rows: readonly Transaction[]) => {
      if (!isCurrentResult() || !rows.length || rows !== selectedTransactions) {
        throw new Error("The transaction selection is no longer current.");
      }
    },
    [isCurrentResult, selectedTransactions],
  );

  // Settlement targets owned and party records and shows no prediction, so it reads current account types first.
  const settlementAccountsById = useCallback(async () => {
    await refreshLedgerLookups();
    if (!isCurrentResult())
      throw new Error("The transaction selection is no longer current.");
    return new Map(
      (getTransactionsSnapshot().lookups?.accounts ?? []).map((account) => [
        account.account_id,
        account,
      ]),
    );
  }, [isCurrentResult]);

  const updateTransactionsEditReferences = useCallback(
    async (transactions: readonly Transaction[], update: EditDockUpdate) => {
      requireCurrentSelection(transactions);
      if (update.kind === "account") {
        const result = await replaceTransactionAccount(
          transactions.map((transaction) => transaction.transaction_id),
          update.sourceAccountId,
          update.replacementAccountId,
        );
        if (!result.data) {
          throw new Error(apiErrorMessage(result.error));
        }

        const pageRefresh = await refreshTransactionPageAfterEditModeSave(
          displayedPageParams,
          transactions,
          [update.replacementAccountId],
        );
        if (!pageRefresh.refreshed) {
          showNotice(
            `${result.data.updated_transaction_count} transaction${result.data.updated_transaction_count === 1 ? "" : "s"} updated · ${result.data.updated_record_count} record${result.data.updated_record_count === 1 ? "" : "s"} replaced`,
          );
          return;
        }
        const visibleTransactions = pageRefresh.transactions ?? [];
        const visibleIds = new Set(
          visibleTransactions.map((transaction) => transaction.transaction_id),
        );
        const noLongerVisibleCount = transactions.filter(
          (transaction) => !visibleIds.has(transaction.transaction_id),
        ).length;
        showNotice(
          `${result.data.updated_transaction_count} transaction${result.data.updated_transaction_count === 1 ? "" : "s"} updated · ${result.data.updated_record_count} record${result.data.updated_record_count === 1 ? "" : "s"} replaced${noLongerVisibleCount > 0 ? ` · ${noLongerVisibleCount} no longer match this view` : ""}`,
        );
        return;
      }

      // The dock predicted skips from the same lookups, so the write targets exactly what it showed.
      const accountsById = new Map(
        (lookups.snapshot?.accounts ?? []).map((account) => [
          account.account_id,
          account,
        ]),
      );
      const skipSummary = summarizeEditModeSkips(
        transactions,
        update.kind,
        accountsById,
      );
      const targets = (accounts: ReadonlyMap<number, Account>) => {
        const qualifying = transactions.filter(
          (transaction) =>
            !predictEditMode(transaction, update.kind, accounts).skip,
        );
        const ids = qualifying.flatMap((transaction) =>
          (update.kind === "category"
            ? editModeCategoryTargetRecords(transaction, accounts)
            : activeEditModeRecords(transaction)
          ).map((record) => record.record_id),
        );
        return { ids, qualifying };
      };
      const { ids: recordIds, qualifying: qualifyingTransactions } =
        targets(accountsById);
      // Category targets follow account types, so current types must still pick the predicted records.
      if (update.kind === "category") {
        await refreshLedgerLookups();
        if (!isCurrentResult())
          throw new Error("The transaction selection is no longer current.");
        const current = targets(
          new Map(
            (getTransactionsSnapshot().lookups?.accounts ?? []).map(
              (account) => [account.account_id, account],
            ),
          ),
        ).ids;
        if (current.join(",") !== recordIds.join(","))
          throw new Error(
            "Accounts changed elsewhere; review the update again.",
          );
      }

      if (recordIds.length > 0) {
        const result =
          update.kind === "category"
            ? await updateJournalRecordsCategory(recordIds, update.categoryId)
            : update.kind === "tags"
              ? await updateJournalRecordsTagsOperation(
                  recordIds,
                  update.operation,
                  update.tagIds,
                )
              : await updateJournalRecordsMember(recordIds, update.memberId);
        if (result.error) {
          throw new Error(apiErrorMessage(result.error));
        }
      }

      let noLongerVisibleCount = 0;
      if (qualifyingTransactions.length > 0) {
        const pageRefresh = await refreshTransactionPageAfterEditModeSave(
          displayedPageParams,
          qualifyingTransactions,
        );
        const visibleTransactions = pageRefresh.transactions ?? [];
        const visibleIds = new Set(
          visibleTransactions.map((transaction) => transaction.transaction_id),
        );
        noLongerVisibleCount = qualifyingTransactions.filter(
          (transaction) => !visibleIds.has(transaction.transaction_id),
        ).length;
      }

      showNotice(
        `${qualifyingTransactions.length} updated · ${skipSummary.count} require full edit${
          skipSummary.count > 0
            ? `: ${formatEditModeSkipReasons(skipSummary)}`
            : ""
        }${noLongerVisibleCount > 0 ? ` · ${noLongerVisibleCount} no longer match this view` : ""}`,
        qualifyingTransactions.length === 0 && skipSummary.count > 0
          ? "warning"
          : "success",
      );
    },
    [
      displayedPageParams,
      isCurrentResult,
      lookups.snapshot?.accounts,
      requireCurrentSelection,
      showNotice,
    ],
  );

  const updateTransactionsEditRecordState = useCallback(
    async (
      selected: readonly Transaction[],
      update:
        | {
            readonly kind: "reconciliation";
            readonly value: "reconciled" | "unreconciled";
          }
        | { readonly kind: "settlement"; readonly value: "pending" | "posted" },
    ) => {
      requireCurrentSelection(selected);
      const accountsById =
        update.kind === "settlement"
          ? await settlementAccountsById()
          : undefined;
      const recordIds = selected.flatMap((transaction) =>
        transaction.records
          .filter((record) => {
            if (update.kind === "reconciliation") {
              return true;
            }
            const accountType = accountsById?.get(
              record.account_id,
            )?.account_type;
            return accountType === "owned" || accountType === "party";
          })
          .map((record) => record.record_id),
      );
      if (recordIds.length === 0) {
        throw new Error("The selection has no applicable records.");
      }
      const result =
        update.kind === "settlement"
          ? await updateJournalRecordsSettlement(recordIds, update.value)
          : await updateJournalRecordsReconciliation(recordIds, update.value);
      if (result.error) {
        throw new Error(apiErrorMessage(result.error));
      }

      const updatedTransactions = await Promise.all(
        selected.map(async (transaction) => {
          const refreshed = await fetchTransactionById(
            transaction.transaction_id,
          );
          if (!refreshed.data) {
            throw new Error(apiErrorMessage(refreshed.error));
          }
          return refreshed.data;
        }),
      );
      await refreshTransactionPageAfterEditModeSave(
        displayedPageParams,
        updatedTransactions,
      );
      showNotice(
        `${recordIds.length} record${recordIds.length === 1 ? "" : "s"} updated.`,
      );
    },
    [
      displayedPageParams,
      settlementAccountsById,
      requireCurrentSelection,
      showNotice,
    ],
  );

  const setPage = useCallback(
    (nextPage: number) => {
      if (pagingDisabledReason || !canChangeList()) return;
      const next = readLiveSearchParams();
      if (historical) next.delete("anchor_date");
      clearTransactionSelection();
      next.set("page", String(nextPage));
      next.set("pageSize", String(pageSize));
      // Commit the requested page before another click reads the footer.
      setSearchParams(next, { flushSync: true });
    },
    [
      historical,
      canChangeList,
      clearTransactionSelection,
      pageSize,
      pagingDisabledReason,
      setSearchParams,
    ],
  );

  const setPageSize = useCallback(
    (nextPageSize: number) => {
      if (!canChangeList()) return;
      cancelDateJump();
      clearTransactionSelection();
      setSearchParams((current) => {
        const next = new URLSearchParams(current);
        next.delete("anchor_date");
        next.set("page", String(defaultTransactionPage));
        next.set("pageSize", String(nextPageSize));
        return next;
      });
    },
    [cancelDateJump, canChangeList, clearTransactionSelection, setSearchParams],
  );

  const setSort = useCallback(
    (nextSort: TransactionSort) => {
      if (!canChangeList() || nextSort === sort) {
        return;
      }
      cancelDateJump();
      clearTransactionSelection();
      const current = readLiveSearchParams();
      const next = new URLSearchParams(current);
      next.delete("anchor_date");
      next.set("page", String(defaultTransactionPage));
      next.set("sort", nextSort);
      next.set("sortDir", sortDirection);
      if (current.has(detailKey)) {
        const background = new URLSearchParams(next);
        background.delete(detailKey);
        setSearchParams(background, { replace: true });
      }
      setSearchParams(next);
    },
    [
      cancelDateJump,
      clearTransactionSelection,
      canChangeList,
      detailKey,
      setSearchParams,
      sort,
      sortDirection,
    ],
  );

  const setSortDirection = useCallback(
    (nextSortDirection: TransactionSortDirection) => {
      if (!canChangeList() || nextSortDirection === sortDirection) {
        return;
      }
      cancelDateJump();
      clearTransactionSelection();
      const current = readLiveSearchParams();
      const next = new URLSearchParams(current);
      next.delete("anchor_date");
      next.set("page", String(defaultTransactionPage));
      next.set("sort", sort);
      next.set("sortDir", nextSortDirection);
      if (current.has(detailKey)) {
        const background = new URLSearchParams(next);
        background.delete(detailKey);
        setSearchParams(background, { replace: true });
      }
      setSearchParams(next);
    },
    [
      cancelDateJump,
      clearTransactionSelection,
      canChangeList,
      detailKey,
      setSearchParams,
      sort,
      sortDirection,
    ],
  );

  const changeDateJumpValue = useCallback(
    (value: string) => {
      setDateJumpValue(value);
      void jumpToDate(value);
    },
    [jumpToDate, setDateJumpValue],
  );

  return {
    amountDisplayMode,
    editMode,
    canChangeList,
    cancelDateJump,
    changeDateJumpValue,
    changeTransactionLifecycle,
    clearTransactionSelection,
    confirmNextRecurringProjection,
    confirmingProjectionDefinitionId,
    confirmExpectedTransactionFromRow,
    deferRecurringProjection,
    dateJumpAnchor: displayedAnchor,
    dateJumpEnabled,
    dateJumpError,
    dateJumpLoading,
    dateJumpValue,
    deleteSelectedTransaction,
    deleteTransactionFromRow,
    dismissExpectedTransactionFromRow,
    loadRecurringDefinitionForProjection,
    detail,
    dismissNotice,
    errorMessage,
    jumpToNextDate: (trigger: HTMLButtonElement) =>
      jumpToAdjacentDate(1, trigger),
    jumpToCurrentDate: jumpToToday,
    jumpToPreviousDate: (trigger: HTMLButtonElement) =>
      jumpToAdjacentDate(-1, trigger),
    loading,
    lookups,
    notice,
    page: displayedPage,
    pagingDisabledReason,
    pageSize,
    params,
    pendingAmountSave,
    postTransaction,
    refreshErrorMessage,
    retryPageLoad:
      !lookups.errorMessage &&
      (!memberScope ||
        (anchor?.error && pageResource.snapshot && !pageResource.errorMessage))
        ? retryPage
        : undefined,
    pageStale: pageResource.stale,
    extendTransactionSelection,
    selectPageTransactions,
    selectedTransactionIds: selection.ids,
    selectedTransactions,
    selectableTransactions,
    selectionAnchorId: selection.anchor,
    amountEditPage: editablePage ? selectionPage : undefined,
    setPage,
    setPageSize,
    setSort,
    setSortDirection,
    setEditMode: (enabled: boolean) => {
      if (!enabled || canChangeList()) setTransactionEditModeEnabled(enabled);
    },
    showNotice,
    sort,
    sortDirection,
    totalCount,
    toggleAmountDisplayMode,
    togglePageTransactionSelection,
    toggleTransactionSelection,
    transactions,
    discardTransactionAmountConflict,
    updateTransactionAmount,
    updateTransactionsEditReferences,
    updateTransactionsEditRecordState,
  };
};
