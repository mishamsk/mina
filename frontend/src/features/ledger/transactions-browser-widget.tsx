import { Plus } from "pixelarticons/react";
import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
} from "react";
import { createPortal } from "react-dom";
import { useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type JournalRecord,
  type Transaction,
} from "@/api";
import { MobileTableControls } from "@/components/mobile-table-controls";
import { Toast, toastDurationMs } from "@/components/toast";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { PageHeaderSlotsContext } from "@/features/app-shell";
import { PrimaryWidgetContext, useWidgetUrl } from "@/features/widget-url";
import type {
  TransactionsFullConfig,
  WidgetProps,
} from "@/models/page-definition";
import {
  addTransactionFilterMembership,
  emptyTransactionFilters,
  transactionFilterRows,
  type TransactionFilters,
} from "@/models/transaction-filters";
import { openTransactionEntryLaunch, openTransactionEntryPanel } from "@/store";

import {
  captureTransactionEntryLaunchContext,
  registerTransactionEntryAnchorDate,
} from "./entry-launch-context";
import { TransactionBrowser } from "./transaction-browser";
import { TransactionBrowserToolbar } from "./transaction-browser-toolbar";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import {
  hasActiveTransactionFilterChips,
  TransactionFilterControls,
} from "./transaction-filter-controls";
import {
  defaultTransactionPage,
  prefillTransactionListUrl,
  readLiveSearchParams,
  transactionListUrl,
} from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useTransactionBrowserPage } from "./use-transaction-browser-page";

/**
 * The `transactions` kind's full form: the paged browser with filters, sort,
 * date jump, Edit mode, inline amounts and detail. As the page's primary
 * widget it renders New transaction and its toolbar into the route's header
 * slots when offered, otherwise inline in its own block.
 */
export const TransactionsBrowserWidget = ({
  config,
  widgetId,
}: WidgetProps<TransactionsFullConfig>) => {
  const [locationSearchParams, setSearchParams] = useSearchParams();
  const { name: paramName } = useWidgetUrl(widgetId);
  const listUrl = useMemo(() => transactionListUrl(paramName), [paramName]);
  // A URL without any list parameter gets the configuration; this render already reads it so the first request is the configured one.
  const searchParams = useMemo(
    () => prefillTransactionListUrl(locationSearchParams, paramName, config),
    [config, locationSearchParams, paramName],
  );
  useEffect(() => {
    const current = readLiveSearchParams();
    const prefilled = prefillTransactionListUrl(current, paramName, config);
    if (prefilled !== current) {
      setSearchParams(prefilled, { replace: true });
    }
  }, [config, locationSearchParams, paramName, setSearchParams]);
  const readFilterText = useCallback(
    (params: URLSearchParams) => listUrl.readFilters(params).filterText,
    [listUrl],
  );
  const offeredHeaderSlots = useContext(PageHeaderSlotsContext);
  // Only the primary widget on a page that offers slots renders into the header; a slot still null waits for its first commit.
  const headerSlots =
    useContext(PrimaryWidgetContext) === widgetId
      ? offeredHeaderSlots
      : undefined;
  const filters = useMemo(
    () => listUrl.readFilters(searchParams),
    [listUrl, searchParams],
  );
  const filterRowsEditable = transactionFilterRows(filters) !== undefined;
  const browser = useTransactionBrowserPage({
    filters,
    listUrl,
    searchParams,
    setSearchParams,
  });
  // Registered before passive effects so a URL-opened entry on first load already sees the anchor.
  useLayoutEffect(
    () =>
      registerTransactionEntryAnchorDate(
        () => listUrl.readPosition(readLiveSearchParams()).anchorDate,
      ),
    [listUrl],
  );
  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();

  const openEntryPanel = useCallback(() => {
    browser.setEditMode(false);
    openTransactionEntryPanel(
      undefined,
      captureTransactionEntryLaunchContext(),
    );
    browser.dismissNotice();
  }, [browser]);

  const editTransaction = useCallback(
    (transaction: Transaction) => {
      openTransactionEntryLaunch(
        { transaction, type: "edit" },
        captureTransactionEntryLaunchContext(),
      );
      browser.dismissNotice();
    },
    [browser],
  );

  const duplicateTransaction = useCallback(
    (transaction: Transaction) => {
      openTransactionEntryLaunch(
        { transaction, type: "duplicate" },
        captureTransactionEntryLaunchContext(),
      );
      browser.dismissNotice();
    },
    [browser],
  );

  const recoverTransactionAmountConflict = (
    transaction: Transaction,
    records: readonly [JournalRecord, JournalRecord],
    amount: string,
  ) => {
    openTransactionEntryLaunch(
      {
        amountConflict: {
          amount,
          recordIds: [records[0].record_id, records[1].record_id],
        },
        transaction,
        type: "edit",
      },
      captureTransactionEntryLaunchContext(),
    );
    browser.dismissNotice();
  };

  const splitTransaction = useCallback(
    (transaction: Transaction, opener?: HTMLElement) => {
      openTransactionEntryLaunch(
        { opener, transaction, type: "split" },
        captureTransactionEntryLaunchContext(),
      );
      browser.dismissNotice();
    },
    [browser],
  );

  const setSearchFilter = useCallback(
    (normalizedSearch: string) => {
      browser.cancelDateJump();
      const current = readLiveSearchParams();
      const next = listUrl.writeFilters(current, {
        ...listUrl.readFilters(current),
        search: normalizedSearch,
      });
      const activeSurfaceParam = current.has("entry")
        ? "entry"
        : current.has("transaction")
          ? "transaction"
          : undefined;
      if (activeSurfaceParam) {
        const background = new URLSearchParams(next);
        background.delete(activeSurfaceParam);
        // Keep these writes synchronous in the same tick so React never renders
        // the overlay-less background state; never await between them.
        setSearchParams(background, { replace: true });
      }
      setSearchParams(next);
    },
    [browser, listUrl, setSearchParams],
  );

  const setTransactionFilters = useCallback(
    (nextFilters: TransactionFilters) => {
      browser.cancelDateJump();
      setSearchParams(
        listUrl.writeFilters(readLiveSearchParams(), nextFilters),
      );
    },
    [browser, listUrl, setSearchParams],
  );
  const setTransactionClassFilters = useCallback(
    (classes: TransactionFilters["classes"]) => {
      const currentFilters = listUrl.readFilters(readLiveSearchParams());
      setTransactionFilters({
        ...currentFilters,
        classes,
      });
    },
    [listUrl, setTransactionFilters],
  );
  const clearFilterChips = useCallback(() => {
    cancelEntityFilterRequests();
    const currentFilters = listUrl.readFilters(readLiveSearchParams());
    setTransactionFilters({
      ...emptyTransactionFilters,
      classes: currentFilters.classes,
      search: currentFilters.search,
    });
  }, [cancelEntityFilterRequests, listUrl, setTransactionFilters]);
  const addEntityFilter = useCallback(
    async (kind: "category" | "member" | "tag", id: number) => {
      const controller = beginEntityFilterRequest();
      let error: unknown;
      let value: string | undefined;
      if (kind === "category") {
        const category = await getCategory({
          path: { category_id: id },
          signal: controller.signal,
        });
        error = category.error;
        value = category.data?.fqn;
      } else if (kind === "tag") {
        const tag = await getTag({
          path: { tag_id: id },
          signal: controller.signal,
        });
        error = tag.error;
        value = tag.data?.fqn;
      } else {
        const member = await getMember({
          path: { member_id: id },
          signal: controller.signal,
        });
        error = member.error;
        value = member.data?.name;
      }
      if (!completeEntityFilterRequest(controller)) {
        return;
      }
      if (!value) {
        browser.showNotice(
          apiErrorMessage(
            error,
            `The ${kind} could not be loaded for filtering.`,
          ),
          "warning",
        );
        return;
      }
      browser.cancelDateJump();
      const current = readLiveSearchParams();
      const currentFilters = listUrl.readFilters(current);
      const nextFilters = addTransactionFilterMembership(
        currentFilters,
        kind,
        value,
      );
      setSearchParams(listUrl.writeFilters(current, nextFilters));
    },
    [
      beginEntityFilterRequest,
      browser,
      completeEntityFilterRequest,
      listUrl,
      setSearchParams,
    ],
  );

  const newTransactionAction = (
    <Tooltip
      asChild
      hoverOnly
      label="New transaction · n (outside text fields and overlays)"
    >
      <Button
        type="button"
        data-entry-modal-restore-target
        onClick={openEntryPanel}
      >
        <Plus aria-hidden="true" />
        New transaction
      </Button>
    </Tooltip>
  );
  const toolbar = (
    <TransactionBrowserToolbar
      amountDisplayMode={browser.amountDisplayMode}
      amountSavePending={browser.pendingAmountSave}
      editMode={browser.editMode}
      dateJumpEnabled={browser.dateJumpEnabled}
      dateJumpLoading={browser.dateJumpLoading}
      dateJumpValue={browser.dateJumpValue}
      onDateJumpToday={browser.jumpToCurrentDate}
      filterControls={
        <TransactionFilterControls
          filters={filters}
          lookups={browser.lookups.snapshot}
          onChange={setTransactionFilters}
          readFilterText={readFilterText}
        />
      }
      hasActiveFilterChips={hasActiveTransactionFilterChips(filters)}
      filters={filters}
      idPrefix="transactions"
      onClearFilterChips={clearFilterChips}
      onClearSelection={browser.clearTransactionSelection}
      onDateJumpNext={browser.jumpToNextDate}
      onDateJumpPrevious={browser.jumpToPreviousDate}
      onDateJumpValueChange={browser.changeDateJumpValue}
      onSelectPage={browser.selectPageTransactions}
      onSearchChange={setSearchFilter}
      onSetEditMode={browser.setEditMode}
      onSortChange={browser.setSort}
      onSortDirectionChange={browser.setSortDirection}
      onToggleAmountDisplayMode={browser.toggleAmountDisplayMode}
      onTransactionClassesChange={setTransactionClassFilters}
      selectableCount={browser.selectableTransactionCount}
      selectedCount={browser.selectedTransactionIds.size}
      sort={browser.sort}
      sortDirection={browser.sortDirection}
    />
  );
  const body = (
    <div className="grid min-h-0 min-w-0 flex-1 gap-6">
      <div className="flex min-h-0 min-w-0 flex-col gap-3">
        <TransactionBrowser
          amountDisplayMode={browser.amountDisplayMode}
          confirmingProjectionDefinitionId={
            browser.confirmingProjectionDefinitionId
          }
          editMode={browser.editMode}
          dateJumpAnchor={browser.dateJumpAnchor}
          errorMessage={browser.errorMessage}
          hasNextPage={
            browser.transactions
              ? browser.totalCount === undefined
                ? browser.transactions.length === browser.pageSize
                : browser.page * browser.pageSize < browser.totalCount
              : false
          }
          loading={browser.loading}
          lookups={browser.lookups.snapshot}
          onConfirmNextRecurringProjection={
            browser.confirmNextRecurringProjection
          }
          onConfirmExpectedTransaction={
            browser.confirmExpectedTransactionFromRow
          }
          onDeferRecurringProjection={browser.deferRecurringProjection}
          onChangeTransactionLifecycle={browser.changeTransactionLifecycle}
          onClearSelection={browser.clearTransactionSelection}
          onFilterCategory={
            filterRowsEditable
              ? (categoryId) => {
                  void addEntityFilter("category", categoryId);
                }
              : undefined
          }
          onFilterMember={
            filterRowsEditable
              ? (memberId) => {
                  void addEntityFilter("member", memberId);
                }
              : undefined
          }
          onFilterTag={
            filterRowsEditable
              ? (tagId) => {
                  void addEntityFilter("tag", tagId);
                }
              : undefined
          }
          onNewTransaction={openEntryPanel}
          onDeleteTransaction={browser.deleteTransactionFromRow}
          onDiscardTransactionAmountConflict={
            browser.discardTransactionAmountConflict
          }
          onDismissExpectedTransaction={
            browser.dismissExpectedTransactionFromRow
          }
          onLoadRecurringDefinitionForProjection={
            browser.loadRecurringDefinitionForProjection
          }
          onDuplicateTransaction={duplicateTransaction}
          onEditTransaction={editTransaction}
          onNextPage={() => {
            browser.setPage(browser.page + 1);
          }}
          onOpenTransaction={(transaction, opener) => {
            browser.detail.openTransactionDetail(transaction, opener, {
              autoFocusOnTransactionChange: true,
            });
          }}
          onPageSizeChange={browser.setPageSize}
          onPreviousPage={() => {
            browser.setPage(Math.max(defaultTransactionPage, browser.page - 1));
          }}
          onRetryRefresh={browser.retryPageLoad}
          onPostTransaction={browser.postTransaction}
          onRecoverTransactionAmountConflict={recoverTransactionAmountConflict}
          onSetEditMode={browser.setEditMode}
          onSplitTransaction={splitTransaction}
          onSelectRange={browser.selectTransactionRange}
          onTogglePageSelection={browser.togglePageTransactionSelection}
          onToggleSelection={browser.toggleTransactionSelection}
          onUpdateTransactionAmount={browser.updateTransactionAmount}
          onUpdateTransactionsEditReferences={
            browser.updateTransactionsEditReferences
          }
          onUpdateTransactionsEditRecordState={
            browser.updateTransactionsEditRecordState
          }
          page={browser.page}
          pageStale={browser.pageStale}
          pageSize={browser.pageSize}
          refreshErrorMessage={browser.refreshErrorMessage}
          selectedTransactionIds={browser.selectedTransactionIds}
          selectedTransactions={browser.selectedTransactions}
          totalCount={browser.totalCount}
          transactions={browser.transactions}
        />
      </div>
      <Toast
        key={browser.notice?.id ?? "empty"}
        className={
          browser.notice?.kind === "warning"
            ? "text-[var(--color-class-adjustment-ink)]"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={browser.notice?.message}
        onDismiss={browser.dismissNotice}
      />
      {!browser.editMode && browser.detail.selectedTransactionId ? (
        <TransactionDetailPanel
          autoFocusOnTransactionChange={
            browser.detail.autoFocusOnTransactionChange
          }
          confirmingProjectionDefinitionId={
            browser.confirmingProjectionDefinitionId
          }
          errorMessage={browser.detail.errorMessage}
          loading={browser.detail.loading}
          lookups={browser.lookups.snapshot}
          onChangeLifecycle={browser.changeTransactionLifecycle}
          onClose={browser.detail.closeTransactionDetail}
          onConfirmNextProjection={browser.confirmNextRecurringProjection}
          onConfirmExpected={browser.confirmExpectedTransactionFromRow}
          onDeferProjection={browser.deferRecurringProjection}
          onDelete={browser.deleteSelectedTransaction}
          onDismissExpected={browser.dismissExpectedTransactionFromRow}
          onDuplicate={duplicateTransaction}
          onEdit={editTransaction}
          onPost={browser.postTransaction}
          onSplit={splitTransaction}
          onFilterCategory={
            filterRowsEditable
              ? (categoryId) => {
                  void addEntityFilter("category", categoryId);
                }
              : undefined
          }
          onRestoreFocus={browser.detail.restoreDetailFocus}
          transaction={browser.detail.transaction}
          transactionId={browser.detail.selectedTransactionId}
        />
      ) : null}
    </div>
  );

  return headerSlots ? (
    <>
      {headerSlots.actions
        ? createPortal(newTransactionAction, headerSlots.actions)
        : null}
      {headerSlots.toolbar ? createPortal(toolbar, headerSlots.toolbar) : null}
      {body}
    </>
  ) : (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <MobileTableControls>{toolbar}</MobileTableControls>
        {newTransactionAction}
      </div>
      {body}
    </div>
  );
};
