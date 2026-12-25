import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router";

import {
  type JournalRecord,
  type Transaction,
  type TransactionsFullWidgetConfig,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetToolbar } from "@/features/app-shell";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls, useWidgetUrl } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import { openTransactionEntryLaunch, openTransactionEntryPanel } from "@/store";

import {
  captureTransactionEntryLaunchContext,
  useEntryRows,
} from "./entry-launch-context";
import { useTransactionChips } from "./report-preview";
import { TransactionBrowser } from "./transaction-browser";
import { TransactionBrowserToolbar } from "./transaction-browser-toolbar";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import {
  hasActiveTransactionFilterChips,
  TransactionFilterControls,
} from "./transaction-filter-controls";
import { useTransactionBrowserPage } from "./use-transaction-browser-page";
import {
  useTransactionListUrl,
  withMemberScope,
} from "./use-transaction-list-url";

const memberDimension = ["member"] as const;

/**
 * The `transactions` kind's full form: the paged browser with filters, sort,
 * date jump, Edit mode, inline amounts and detail, on the bare Transactions
 * list parameters. One bound to a Member reads it by ID, requires it in every
 * request, and offers no member filter and no New transaction in its empty state.
 */
export const TransactionsBrowserWidget = ({
  config,
  memberId,
  pageId,
  widgetId,
}: Pick<
  WidgetProps<TransactionsFullWidgetConfig>,
  "config" | "widgetId" | "pageId"
> & {
  /** The Member the widget's binding resolves to; omitted for an unbound browser. */
  readonly memberId?: number;
}) => {
  const controls = useWidgetControls(pageId, widgetId);
  const {
    memberLookup,
    memberName,
    memberScope,
    ready,
    filters,
    operations,
    position,
    bare,
  } = useTransactionListUrl(config, controls, memberId);
  const [, setSearchParams] = useSearchParams();
  const bound = memberId !== undefined;
  const requestFilters = useMemo(
    () =>
      memberId === undefined ? filters : withMemberScope(memberId, filters),
    [filters, memberId],
  );
  // The Member term cannot join an expression that does not parse.
  const filterError =
    bound && filters.filterText !== undefined && !filters.expression
      ? "This filter could not be applied to the member’s transactions."
      : undefined;
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const browser = useTransactionBrowserPage({
    detailKey,
    ready,
    memberName,
    memberScope,
    filterError,
    filters: requestFilters,
    position,
    searchParams: controls.params,
    setSearchParams,
  });
  const actions = operations(browser);
  const { chips, onClearFilterChips } = useTransactionChips(
    requestFilters,
    (message) => browser.showNotice(message, "warning"),
    { filters, actions, refusesMember: bound },
  );

  const openEntryPanel = useCallback((opener: HTMLElement) => {
    openTransactionEntryPanel(
      opener,
      undefined,
      captureTransactionEntryLaunchContext(),
    );
  }, []);

  const editTransaction = useCallback(
    (transaction: Transaction, opener: HTMLElement) => {
      openTransactionEntryLaunch(
        opener,
        { transaction, type: "edit" },
        captureTransactionEntryLaunchContext(),
      );
    },
    [],
  );

  const duplicateTransaction = useCallback(
    (transaction: Transaction, opener: HTMLElement) => {
      openTransactionEntryLaunch(
        opener,
        { transaction, type: "duplicate" },
        captureTransactionEntryLaunchContext(),
      );
    },
    [],
  );

  const recoverTransactionAmountConflict = (
    transaction: Transaction,
    records: readonly [JournalRecord, JournalRecord],
    amount: string,
    opener: HTMLElement,
  ) => {
    openTransactionEntryLaunch(
      opener,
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
  };

  const splitTransaction = useCallback(
    (transaction: Transaction, opener: HTMLElement) => {
      openTransactionEntryLaunch(
        opener,
        { transaction, type: "split" },
        captureTransactionEntryLaunchContext(),
      );
    },
    [],
  );

  const memberUnavailable =
    memberLookup.notFound || memberLookup.errorMessage !== undefined;
  useEntryRows(memberUnavailable ? undefined : browser.transactions);
  if (memberUnavailable)
    return (
      <WidgetFrame
        title="Transactions"
        className="flex flex-col gap-3"
        data-widget-restore-target
        tabIndex={-1}
      >
        {memberLookup.errorMessage === undefined ? (
          <p
            className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
            role="status"
          >
            Member not found. It may have been deleted, or the URL may point to
            an unknown id.
          </p>
        ) : (
          <ErrorState
            message="Member could not be loaded."
            details={memberLookup.errorMessage}
            pending={!memberLookup.answered}
            onRetry={memberLookup.retry}
          />
        )}
      </WidgetFrame>
    );

  const toolbar = (
    <TransactionBrowserToolbar
      ready={ready}
      amountDisplayMode={browser.amountDisplayMode}
      amountSavePending={browser.pendingAmountSave}
      editMode={browser.editMode}
      dateJumpEnabled={browser.dateJumpEnabled}
      filterError={filterError}
      dateJumpError={browser.dateJumpError}
      dateJumpLoading={browser.dateJumpLoading}
      dateJumpValue={browser.dateJumpValue}
      onDateJumpToday={browser.jumpToCurrentDate}
      filterControls={
        <TransactionFilterControls
          filters={filters}
          hiddenDimensions={bound ? memberDimension : undefined}
          lookups={browser.lookups.snapshot}
          onChange={actions.onChange}
        />
      }
      hasActiveFilterChips={hasActiveTransactionFilterChips(filters)}
      filters={filters}
      idPrefix={widgetId}
      bare={bare}
      onClearFilterChips={onClearFilterChips}
      onClearSelection={browser.clearTransactionSelection}
      onDateJumpNext={browser.jumpToNextDate}
      onDateJumpPrevious={browser.jumpToPreviousDate}
      onDateJumpValueChange={browser.changeDateJumpValue}
      onSelectPage={browser.selectPageTransactions}
      onSearchChange={actions.onSearchChange}
      onSetEditMode={browser.setEditMode}
      onSortChange={actions.onSortChange}
      onSortDirectionChange={actions.onSortDirectionChange}
      onToggleAmountDisplayMode={browser.toggleAmountDisplayMode}
      onTransactionClassesChange={actions.onTransactionClassesChange}
      selectableCount={browser.selectableTransactions.size}
      selectedCount={browser.selectedTransactionIds.size}
      sort={browser.sort}
      sortDirection={browser.sortDirection}
    />
  );
  return (
    <WidgetFrame
      title="Transactions"
      add={{
        hint: "New transaction · n (outside text fields and overlays)",
        label: "New transaction",
        onAdd: openEntryPanel,
      }}
      className="flex min-h-0 min-w-0 flex-1 flex-col gap-3"
      data-transaction-detail-restore-target
      tabIndex={-1}
    >
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      <TransactionBrowser
        editor={{
          amountEditPage: browser.amountEditPage,
          confirmingProjectionDefinitionId:
            browser.confirmingProjectionDefinitionId,
          editMode: browser.editMode,
          onConfirmNextRecurringProjection:
            browser.confirmNextRecurringProjection,
          onConfirmExpectedTransaction:
            browser.confirmExpectedTransactionFromRow,
          onDeferRecurringProjection: browser.deferRecurringProjection,
          onChangeTransactionLifecycle: browser.changeTransactionLifecycle,
          onClearSelection: browser.clearTransactionSelection,
          onNewTransaction: bound ? undefined : openEntryPanel,
          onDeleteTransaction: browser.deleteTransactionFromRow,
          onDiscardTransactionAmountConflict:
            browser.discardTransactionAmountConflict,
          onDismissExpectedTransaction:
            browser.dismissExpectedTransactionFromRow,
          onLoadRecurringDefinitionForProjection:
            browser.loadRecurringDefinitionForProjection,
          onDuplicateTransaction: duplicateTransaction,
          onEditTransaction: editTransaction,
          onPostTransaction: browser.postTransaction,
          onRecoverTransactionAmountConflict: recoverTransactionAmountConflict,
          onSetEditMode: browser.setEditMode,
          onSplitTransaction: splitTransaction,
          onExtendSelection: browser.extendTransactionSelection,
          onSelectPage: browser.selectPageTransactions,
          onTogglePageSelection: browser.togglePageTransactionSelection,
          onToggleSelection: browser.toggleTransactionSelection,
          onUpdateTransactionAmount: browser.updateTransactionAmount,
          onUpdateTransactionsEditReferences:
            browser.updateTransactionsEditReferences,
          onUpdateTransactionsEditRecordState:
            browser.updateTransactionsEditRecordState,
          selectableTransactions: browser.selectableTransactions,
          selectedTransactionIds: browser.selectedTransactionIds,
          selectedTransactions: browser.selectedTransactions,
          selectionAnchorId: browser.selectionAnchorId,
        }}
        ready={ready}
        amountDisplayMode={browser.amountDisplayMode}
        dateJumpAnchor={browser.dateJumpAnchor}
        errorMessage={browser.errorMessage}
        filterError={filterError}
        loading={browser.loading}
        lookups={browser.lookups.snapshot}
        {...chips}
        onOpenTransaction={(transaction, opener) => {
          browser.detail.openTransactionDetail(transaction, opener, {
            autoFocusOnTransactionChange: true,
          });
        }}
        onRetryRefresh={browser.retryPageLoad}
        paging={{
          widgetId,
          page: browser.page,
          pageSize: browser.pageSize,
          pagingDisabledReason: browser.pagingDisabledReason,
          totalCount: browser.totalCount,
          onPageChange: actions.onPageChange,
          onPageSizeChange: actions.onPageSizeChange,
        }}
        pageStale={browser.pageStale}
        refreshErrorMessage={browser.refreshErrorMessage}
        transactions={browser.transactions}
      />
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
          {...chips}
          onRestoreFocus={browser.detail.restoreDetailFocus}
          transaction={browser.detail.transaction}
          transactionId={browser.detail.selectedTransactionId}
        />
      ) : null}
    </WidgetFrame>
  );
};
