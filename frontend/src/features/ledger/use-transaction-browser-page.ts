import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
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
  updateJournalRecordsCategory,
  updateJournalRecordsMember,
  updateJournalRecordsReconciliation,
  updateJournalRecordsSettlement,
  updateJournalRecordsTagsOperation,
} from "@/api";
import { usePageNames } from "@/features/page-names";
import {
  confirmNextDefinition,
  deferDefinition,
  refreshAfterRecurringDefinitionConfirmation,
  refreshAfterRecurringDefinitionMutation,
  useConfirmingDefinitionIds,
} from "@/features/recurring";
import type { WidgetControls } from "@/features/widget-url";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import type { TransactionFilters } from "@/models/transaction-filters";
import {
  getTransactionEditModeSnapshot,
  getTransactionsSnapshot,
  setTransactionEditModeAvailable,
  setTransactionEditModeEnabled,
  transactionEntryWillOpenEvent,
  type TransactionListSnapshot,
  useReadAfterTransactionWrites,
  useTransactionEditModeView,
  type WidgetResource,
} from "@/store";
import { refreshListResource } from "@/store/widgets";

import { bankLines, isSuspenseAccount } from "./bank-line";
import {
  activeEditModeRecords,
  editModeCategoryTargetRecords,
  formatEditModeSkipReasons,
  predictEditMode,
  summarizeEditModeSkips,
} from "./edit-mode-prediction";
import {
  buildLookupMaps,
  isMaterializedExpectedRecurringTransaction,
} from "./format";
import {
  type AmountSavePageRefresh,
  TransactionAmountConflictError,
  transactionAmountUpdateBody,
} from "./transaction-amount-update";
import type { EditDockUpdate } from "./transaction-edit-dock";
import {
  readTransactionAnchorDateFromSearchParams,
  type readTransactionPageFromSearchParams,
  transactionListKey,
  transactionPageFromOffset,
} from "./transaction-page-position";
import { useTransactionDateJump } from "./use-transaction-date-jump";
import {
  transactionEntrySavedEvent,
  useTransactionDetail,
} from "./use-transaction-detail";
import {
  transactionListRequest,
  transactionListResource,
  useTransactionListResource,
} from "./use-transaction-list-resource";
import {
  refreshAfterTransactionWrite,
  refreshLedgerLookups,
  useLedgerLookupsResource,
  useTransactionAnchor,
} from "./use-transactions-resource";

const normalizedTimestampSortKey = (value: string): string => {
  const utc = /^(.*?)(?:\.(\d+))?Z$/.exec(value);
  return utc ? `${utc[1]}.${(utc[2] ?? "").padEnd(9, "0")}Z` : value;
};

interface Patch {
  readonly key: string;
  readonly before: number;
  readonly row: Transaction;
}

const newer = (row: Transaction, than: Transaction) =>
  normalizedTimestampSortKey(row.updated_at) >
  normalizedTimestampSortKey(than.updated_at);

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

const countRemoved = (
  rows: readonly Transaction[],
  result: readonly Transaction[] | undefined,
) => {
  if (!result) return 0;
  const visible = new Set(result.map((row) => row.transaction_id));
  return rows.filter((row) => !visible.has(row.transaction_id)).length;
};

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

/** Writes that pick records by account type read the types first, and a failed read refuses the write. */
const readCurrentAccounts = async () => {
  await refreshLedgerLookups();
  const { lookupErrorMessage, lookups } = getTransactionsSnapshot();
  if (lookupErrorMessage)
    throw new Error(
      `Accounts could not be refreshed, so nothing was updated. ${lookupErrorMessage}`,
    );
  return new Map(
    (lookups?.accounts ?? []).map((account) => [account.account_id, account]),
  );
};

interface UseTransactionBrowserPageOptions {
  readonly controls: WidgetControls;
  readonly detailKey: string;
  readonly ready: boolean;
  readonly filters: TransactionFilters;
  readonly pageRead: PageRead;
  readonly position: ReturnType<typeof readTransactionPageFromSearchParams>;
  readonly scope?: ResolvedScope;
  readonly setSearchParams: SetURLSearchParams;
  readonly suggestCategories?: boolean;
}

export const useTransactionBrowserPage = ({
  controls,
  detailKey,
  ready,
  filters,
  pageRead,
  position,
  scope,
  setSearchParams,
  suggestCategories,
}: UseTransactionBrowserPageOptions) => {
  const { currentParams, params: searchParams, setParamsInPlace } = controls;
  const { enabled: editMode, pendingAmountSave } = useTransactionEditModeView();
  const location = useLocation();
  const listKey = transactionListKey(searchParams);
  // An event can reach the old toolbar before the router commits a new location.
  const canChangeList = useCallback(
    () =>
      ready &&
      location.pathname === window.location.pathname &&
      listKey === transactionListKey(currentParams()),
    [currentParams, ready, location.pathname, listKey],
  );
  const navigationType = useNavigationType();
  const ownLocation = JSON.stringify([listKey, searchParams.get(detailKey)]);
  const previousLocationKeyRef = useRef(ownLocation);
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
  const { page, pageSize, sort, sortDirection } = position;
  const anchorDate = readTransactionAnchorDateFromSearchParams(searchParams);
  const request = transactionListRequest(
    filters,
    scope,
    position,
    usePageNames(pageRead),
    undefined,
    anchorDate,
    suggestCategories,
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
    blocked: !ready || !request || editMode,
    canChangeList,
    controls,
    locationKey: listKey,
    page,
    pageSize,
    params: request,
  });
  const dateJumpEnabled = sort === "initiated_date" && sortDirection === "desc";
  useEffect(() => {
    if (!dateJumpEnabled) {
      cancelDateJump();
    }
  }, [cancelDateJump, dateJumpEnabled]);
  const lookups = useLedgerLookupsResource();
  const maps = useMemo(
    () => buildLookupMaps(lookups.snapshot),
    [lookups.snapshot],
  );
  const { anchor, retryAnchor } = useTransactionAnchor(
    ready ? request?.anchorDate : undefined,
  );
  const landing =
    ready &&
    dateJumpAnchor?.page === page &&
    dateJumpAnchor.date === request?.anchorDate
      ? dateJumpAnchor
      : undefined;
  const pageResource = useTransactionListResource(request, ready, undefined, {
    pending: !ready,
    forceOnMount: editMode || landing?.before !== undefined,
  });
  const { key, matching, snapshot, resource, whenSettled } = pageResource;
  const mountedKey = ready && request ? key : undefined;
  const previousKey = useRef<string | undefined>(undefined);
  const editKey = editMode ? mountedKey : undefined;
  // An Edit visit needs a generation newer than everything already held or pending.
  const [visit, setVisit] = useState<{
    key?: string;
    before: number;
    generation?: number;
  }>({ before: 0 });
  if (visit.key !== editKey)
    setVisit({ key: editKey, before: resource.generation });
  else if (editKey && !visit.generation && resource.generation > visit.before)
    setVisit({
      ...visit,
      generation: transactionListResource(editKey).generation,
    });
  useLayoutEffect(() => {
    // A changed request already started its Edit read on mount.
    if (editKey && previousKey.current === editKey)
      void refreshListResource("transactionList", editKey);
    previousKey.current = mountedKey;
  }, [editKey, mountedKey]);
  const afterRefresh = useCallback(
    (refresh: Promise<void>) => {
      // The refresh starts this key synchronously. Other widgets own their errors.
      void refresh.catch(() => undefined);
      return new Promise<TransactionListSnapshot | null | undefined>(
        (resolve) =>
          whenSettled(
            () => {
              const entry = transactionListResource(key);
              resolve(entry.errorMessage ? null : entry.snapshot);
            },
            () => resolve(undefined),
          ),
      );
    },
    [key, whenSettled],
  );
  const currentPage = matching ? snapshot : undefined;
  const displayedPage =
    anchorDate && currentPage
      ? transactionPageFromOffset(currentPage.offset, pageSize)
      : page;
  const displayedAnchor =
    landing && currentPage && currentPage.generation > (landing.before ?? 0)
      ? landing
      : undefined;

  const displayedSnapshot =
    !request || lookups.errorMessage ? undefined : snapshot;
  const errorMessage =
    lookups.errorMessage ??
    (displayedSnapshot ? undefined : pageResource.errorMessage);

  // A patch belongs only to this editor until a later read replaces its result.
  const [patches, setPatches] = useState<readonly Patch[]>([]);
  const activePatches = patches.filter(
    (patch) =>
      patch.key === key &&
      currentPage &&
      currentPage.generation <= patch.before,
  );
  if (activePatches.length !== patches.length) setPatches(activePatches);
  const transactions = useMemo(() => {
    if (!displayedSnapshot || !patches.length)
      return displayedSnapshot?.transactions;
    const rows = [...displayedSnapshot.transactions];
    for (const { row } of patches) {
      const index = rows.findIndex(
        (t) => t.transaction_id === row.transaction_id,
      );
      const held = rows[index];
      if (!held) rows.push(row);
      else if (newer(row, held)) rows[index] = row;
    }
    return rows;
  }, [displayedSnapshot, patches]);
  const patch = useCallback(
    (row: Transaction) => {
      const entry = transactionListResource(key);
      if (!entry.snapshot) return false;
      const held = entry.snapshot.transactions.find(
        (t) => t.transaction_id === row.transaction_id,
      );
      if (held && !newer(row, held)) return false;
      setPatches((current) => [
        ...current,
        { key, before: entry.generation, row },
      ]);
      return true;
    },
    [key],
  );
  useEffect(() => {
    const onEntrySaved = (event: Event) => {
      const row = (event as CustomEvent<Transaction>).detail;
      if (
        matching &&
        transactions?.some((t) => t.transaction_id === row.transaction_id)
      )
        patch(row);
    };
    window.addEventListener(transactionEntrySavedEvent, onEntrySaved);
    return () =>
      window.removeEventListener(transactionEntrySavedEvent, onEntrySaved);
  }, [matching, patch, transactions]);

  const totalCount = displayedSnapshot?.totalCount;
  // Projected lists echo every explicit offset, even beyond the last row.
  // A corrected offset means the server now treats this anchor as historical.
  const historical =
    anchorDate && currentPage && currentPage.offset !== request?.offset
      ? true
      : anchor?.historical;
  // Historical anchors only locate a page. A projected list belongs to its date.
  const selectionPage =
    editMode && displayedSnapshot
      ? JSON.stringify([
          displayedSnapshot.listKey,
          historical === false ? anchorDate : null,
        ])
      : undefined;
  const [previousSelectionPage, setPreviousSelectionPage] =
    useState(selectionPage);
  const [dockRead, setDockRead] = useState<number>();
  const afterDockWrite = useCallback(
    (
      rows: readonly Transaction[],
      additionalAccountIds?: readonly number[],
    ) => {
      const refresh = refreshAfterTransactionWrite(rows, [], {
        additionalAccountIds,
      });
      setDockRead(transactionListResource(key).generation);
      return afterRefresh(refresh);
    },
    [afterRefresh, key],
  );
  const writable = useCallback(
    (entry: WidgetResource<TransactionListSnapshot>) =>
      visit.generation !== undefined &&
      matching &&
      displayedSnapshot &&
      !patches.length &&
      entry.snapshot?.transactions === displayedSnapshot.transactions &&
      displayedSnapshot.generation >= visit.generation &&
      !entry.errorMessage &&
      (!entry.loading || entry.generation === dockRead),
    [visit.generation, matching, displayedSnapshot, patches, dockRead],
  );
  const editablePage = writable(resource) ? displayedSnapshot : undefined;
  const isCurrentResult = useCallback(
    () =>
      getTransactionEditModeSnapshot().enabled &&
      canChangeList() &&
      writable(transactionListResource(key)),
    [canChangeList, key, writable],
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
    const displayedRows = new Map(
      (transactions ?? []).map((row) => [row.transaction_id, row]),
    );
    return Array.from(selection.ids).flatMap((id) => {
      const row = displayedRows.get(id);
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
  const pagingDisabledReason =
    !anchorDate || historical !== undefined
      ? undefined
      : anchor?.error
        ? "Could not load the accounting date for paging"
        : "Loading the accounting date for paging";
  const loading =
    Boolean(anchorDate && request && !anchor) ||
    (pageResource.loading && (!matching || !displayedSnapshot)) ||
    dateJumpLoading ||
    (Boolean(transactions) && !lookups.snapshot);
  const refreshErrorMessage = displayedSnapshot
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
    generation: displayedSnapshot?.generation,
    lookupsLoaded: Boolean(lookups.snapshot || lookups.errorMessage),
    searchParams,
    setSearchParams,
    transactions,
  });
  const { closeTransactionDetail, selectedTransactionId } = detail;
  const confirmingIds = useConfirmingDefinitionIds();
  const rowsReadAfterWrites = useReadAfterTransactionWrites(
    displayedSnapshot?.generation,
  );
  const detailReadAfterWrites = useReadAfterTransactionWrites(
    detail.projectionGeneration,
  );

  useLayoutEffect(() => {
    setTransactionEditModeAvailable(ready || editMode);
  }, [ready, editMode]);
  useLayoutEffect(() => () => setTransactionEditModeAvailable(false), []);

  useLayoutEffect(() => {
    const locationChanged = previousLocationKeyRef.current !== ownLocation;
    const historyNavigation =
      locationChanged && navigationType === NavigationType.Pop;
    historyNavigationRef.current = historyNavigation;
    previousLocationKeyRef.current = ownLocation;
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
  }, [editMode, ownLocation, navigationType]);

  useLayoutEffect(() => {
    if (
      !editMode ||
      historyNavigationRef.current ||
      !historical ||
      !currentPage ||
      selectedTransactionId ||
      !canChangeList()
    )
      return;
    const next = currentParams();
    next.delete("anchor_date");
    next.set("page", String(displayedPage));
    editModeCleanupPendingRef.current = true;
    setParamsInPlace(next);
  }, [
    historical,
    canChangeList,
    displayedPage,
    editMode,
    currentPage,
    currentParams,
    selectedTransactionId,
    setParamsInPlace,
  ]);

  useEffect(() => {
    if (editMode && selectedTransactionId && !historyNavigationRef.current) {
      editModeCleanupPendingRef.current = searchParams.has(detailKey);
      closeTransactionDetail();
    }
  }, [
    editMode,
    closeTransactionDetail,
    detailKey,
    searchParams,
    selectedTransactionId,
  ]);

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
    if (!isCurrentResult()) return;
    if (selection.ids.size === selectableTransactions.size)
      clearTransactionSelection();
    else selectPageTransactions();
  }, [
    clearTransactionSelection,
    isCurrentResult,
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
      await afterRefresh(refreshAfterTransactionWrite([transaction]));
      showNotice("Transaction deleted.");
    },
    [afterRefresh, detail, showNotice],
  );

  const deleteSelectedTransaction = useCallback(
    async (transaction: Transaction) => {
      const result = await deleteTransactionById(transaction.transaction_id);
      if (result.error) {
        throw new Error(apiErrorMessage(result.error));
      }

      detail.closeTransactionDetail({ suppressFetch: true });
      showNotice("Transaction deleted.");
      await afterRefresh(refreshAfterTransactionWrite([transaction]));
    },
    [afterRefresh, detail, showNotice],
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
      await afterRefresh(
        refreshAfterTransactionWrite([result.data], [transaction]),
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
    [afterRefresh, detail, showNotice],
  );

  const settleBankLine = useCallback(
    async (transaction: Transaction, action: "accept" | "confirm") => {
      const suggestion =
        action === "accept" ? transaction.category_suggestion : undefined;
      const suspense = transaction.records.find((record) =>
        isSuspenseAccount(record.account_id, maps),
      );
      if (suggestion && suspense) {
        const replaced = await replaceTransactionAccount(
          [transaction.transaction_id],
          suspense.account_id,
          suggestion.account_id,
          suggestion.category_id,
        );
        if (!replaced.data) throw new Error(apiErrorMessage(replaced.error));
      }
      const confirmed = await updateJournalRecordsReconciliation(
        bankLines(transaction).map((record) => record.record_id),
        "reconciled",
      );
      // An accepted category stays even when the line could not be confirmed.
      await afterRefresh(
        refreshAfterTransactionWrite([transaction], [], {
          additionalAccountIds: suggestion && [suggestion.account_id],
        }),
      );
      await detail.refreshSelectedTransactionDetail(transaction.transaction_id);
      if (!confirmed.data) throw new Error(apiErrorMessage(confirmed.error));
      showNotice(
        action === "accept" ? "Suggestion accepted." : "Bank line confirmed.",
      );
    },
    [afterRefresh, detail, maps, showNotice],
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
      await afterRefresh(refreshAfterTransactionWrite([transaction]));
      await detail.refreshSelectedTransactionDetail(transaction.transaction_id);
      showNotice("Transaction posted.");
    },
    [afterRefresh, detail, showNotice],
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

      if (
        (await afterRefresh(refreshAfterTransactionWrite([transaction]))) ===
        null
      ) {
        showNotice(
          "Expected transaction confirmed, but transactions could not be refreshed.",
          "warning",
        );
        return;
      }
      await detail.refreshSelectedTransactionDetail(transaction.transaction_id);
      showNotice("Expected transaction confirmed.");
    },
    [afterRefresh, detail, showNotice],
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

      try {
        const result = await confirmNextDefinition(definitionId);
        if (!result.data) {
          throw new Error(
            apiErrorMessage(
              result.error,
              "Next occurrence could not be confirmed.",
            ),
          );
        }

        const confirmedTransactionId = result.data.transaction_id;
        const refreshed = await afterRefresh(
          refreshAfterRecurringDefinitionConfirmation(),
        );
        detail.refreshSelectedProjectedTransactionDetail(
          transaction.transaction_id,
          definitionId,
          refreshed?.transactions ?? [],
          {
            autoFocusOnTransactionChange: origin === "detail",
            onlyIfSourceSelected: true,
          },
        );
        if (refreshed === null)
          showNotice(
            "Next occurrence confirmed, but transactions could not be refreshed.",
            "warning",
          );
        else showNotice("Next occurrence confirmed.");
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
      }
    },
    [afterRefresh, detail, showNotice],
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
      const result = await deferDefinition(definitionId, request);
      if (!result.data) {
        throw new Error(
          apiErrorMessage(result.error, "Projection could not be deferred."),
        );
      }

      const refreshed = await afterRefresh(
        refreshAfterRecurringDefinitionMutation(),
      );
      const refreshedTransactions = refreshed?.transactions ?? [];
      detail.refreshSelectedProjectedTransactionDetail(
        transaction.transaction_id,
        definitionId,
        refreshedTransactions,
      );
      if (refreshed === null)
        showNotice(
          "Next occurrence deferred, but transactions could not be refreshed.",
          "warning",
        );
      else showNotice("Next occurrence deferred.");
      return refreshedTransactions.find(
        (candidate) =>
          candidate.recurring_definition_id === definitionId &&
          candidate.recurring_projection_is_next === true,
      )?.transaction_id;
    },
    [afterRefresh, detail, showNotice],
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
      await afterRefresh(refreshAfterTransactionWrite([transaction]));
      showNotice("Expected transaction dismissed.");
    },
    [afterRefresh, detail, showNotice],
  );

  const refreshAmount = useCallback(
    (
      transaction: Transaction,
      previous: readonly Transaction[],
      onPageRefresh?: AmountSavePageRefresh,
    ) => {
      return afterRefresh(
        refreshAfterTransactionWrite([transaction], previous),
      ).then((result) => {
        onPageRefresh?.(
          result?.transactions.some(
            (t) => t.transaction_id === transaction.transaction_id,
          ) ?? false,
        );
      });
    },
    [afterRefresh],
  );

  const updateTransactionAmount = useCallback(
    async (
      transaction: Transaction,
      amount: string,
      onPageRefresh?: AmountSavePageRefresh,
    ) => {
      if (!isCurrentResult())
        throw new Error("The transaction list is no longer current.");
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
            const published = patch(refreshed.data);
            void refreshAmount(refreshed.data, [transaction]);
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

      patch(result.data);
      void refreshAmount(result.data, [transaction], onPageRefresh);
      await detail.refreshSelectedTransactionDetail(
        transaction.transaction_id,
        result.data,
      );
    },
    [detail, isCurrentResult, patch, refreshAmount],
  );

  const discardTransactionAmountConflict = useCallback(
    async (transaction: Transaction, onPageRefresh?: AmountSavePageRefresh) => {
      await refreshAmount(transaction, [], onPageRefresh);
    },
    [refreshAmount],
  );

  const selectionRef = useRef(selectedTransactions);
  useLayoutEffect(() => {
    selectionRef.current = selectedTransactions;
  }, [selectedTransactions]);
  const requireCurrentSelection = useCallback(
    (rows: readonly Transaction[]) => {
      if (!isCurrentResult() || !rows.length || rows !== selectionRef.current) {
        throw new Error("The transaction selection is no longer current.");
      }
    },
    [isCurrentResult],
  );

  const updateTransactionsEditReferences = useCallback(
    async (update: EditDockUpdate) => {
      const transactions = selectedTransactions;
      requireCurrentSelection(transactions);
      if (update.kind === "account") {
        const result = await replaceTransactionAccount(
          transactions.map((transaction) => transaction.transaction_id),
          update.sourceAccountId,
          update.replacementAccountId,
          update.categoryId,
        );
        if (!result.data) {
          throw new Error(apiErrorMessage(result.error));
        }

        const visibleTransactions = (
          await afterDockWrite(transactions, [update.replacementAccountId])
        )?.transactions;
        const noLongerVisibleCount = countRemoved(
          transactions,
          visibleTransactions,
        );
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
        const current = targets(await readCurrentAccounts()).ids;
        requireCurrentSelection(transactions);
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
        const visibleTransactions = (
          await afterDockWrite(qualifyingTransactions)
        )?.transactions;
        noLongerVisibleCount = countRemoved(
          qualifyingTransactions,
          visibleTransactions,
        );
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
      afterDockWrite,
      lookups.snapshot?.accounts,
      requireCurrentSelection,
      selectedTransactions,
      showNotice,
    ],
  );

  const updateTransactionsEditRecordState = useCallback(
    async (
      update:
        | {
            readonly kind: "reconciliation";
            readonly value: "reconciled" | "unreconciled";
          }
        | { readonly kind: "settlement"; readonly value: "pending" | "posted" },
    ) => {
      const selected = selectedTransactions;
      requireCurrentSelection(selected);
      const accountsById =
        update.kind === "settlement" ? await readCurrentAccounts() : undefined;
      if (accountsById) requireCurrentSelection(selected);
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

      await afterDockWrite(selected);
      showNotice(
        `${recordIds.length} record${recordIds.length === 1 ? "" : "s"} updated.`,
      );
    },
    [afterDockWrite, requireCurrentSelection, selectedTransactions, showNotice],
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
    confirmExpectedTransactionFromRow,
    deferRecurringProjection,
    dateJumpAnchor: displayedAnchor,
    dateJumpEnabled,
    dateJumpError,
    dateJumpLoading,
    dateJumpValue,
    deleteSelectedTransaction,
    deleteTransactionFromRow,
    detailDefinitionActions: {
      confirmingIds,
      readAfterWrites: detailReadAfterWrites,
    },
    dismissExpectedTransactionFromRow,
    loadRecurringDefinitionForProjection,
    detail,
    dismissNotice,
    errorMessage,
    filterError: pageResource.filterError,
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
    pendingAmountSave,
    postTransaction,
    settleBankLine,
    refreshErrorMessage,
    retryPageLoad: lookups.errorMessage
      ? () => void refreshLedgerLookups()
      : pageResource.errorMessage
        ? pageResource.retry
        : retryAnchor,
    /** The rows on screen answer an earlier request than the one that loads. */
    rowsKept: Boolean(displayedSnapshot) && !matching,
    pageStale: pageResource.loading && matching,
    rowDefinitionActions: {
      confirmingIds,
      readAfterWrites: rowsReadAfterWrites,
    },
    extendTransactionSelection,
    selectPageTransactions,
    selectedTransactionIds: selection.ids,
    selectedTransactions,
    selectableTransactions,
    selectionAnchorId: selection.anchor,
    amountEditPage: editablePage ? selectionPage : undefined,
    historical,
    setEditMode: (enabled: boolean) => {
      if (!enabled || canChangeList()) setTransactionEditModeEnabled(enabled);
    },
    showNotice,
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
