import { useCallback, useContext, useEffect, useRef } from "react";
import { useSearchParams } from "react-router";

import {
  type JournalRecord,
  type Transaction,
  type TransactionsFullWidgetConfig,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetToolbar } from "@/features/app-shell";
import { usePageNames, useVariableFailure } from "@/features/page-names";
import { NamesControlsContext, WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls, useWidgetUrl } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { ResolvedScope, WidgetProps } from "@/models/page-definition";
import { filterReadsNames } from "@/models/transaction-filters";
import { openTransactionEntryLaunch, openTransactionEntryPanel } from "@/store";

import {
  captureTransactionEntryLaunchContext,
  useEntryRows,
} from "./entry-launch-context";
import {
  TransactionsCaption,
  useBoundEntity,
  useDescribedFilters,
  useEmptyTransactions,
  useTransactionChips,
} from "./report-preview";
import { TransactionBrowser } from "./transaction-browser";
import {
  TransactionBrowserToolbar,
  TransactionEditControls,
  transactionToolbarProps,
} from "./transaction-browser-toolbar";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import { useTransactionBrowserPage } from "./use-transaction-browser-page";
import { useTransactionListUrl } from "./use-transaction-list-url";

/** In Edit mode a browser that does not fill takes a screen's height too, so its rows scroll and its dock stays by them. */
const editHeightClassName =
  "roomy-shell:h-[calc(100svh-2.5rem)] roomy-shell:flex-none roomy-shell:in-data-[widget-fill]:flex-1";

/**
 * The `transactions` kind's full form: the paged browser with filters, sort,
 * date jump, Edit mode, inline amounts and detail, on the bare Transactions
 * list parameters. A bound one joins its entity outside its filter in every
 * request and offers no New transaction in its empty state.
 */
export const TransactionsBrowserWidget = ({
  config,
  pageRead,
  resolved,
  widgetId,
}: WidgetProps<TransactionsFullWidgetConfig> & {
  readonly resolved?: ResolvedScope;
}) => {
  const controls = useWidgetControls(pageRead, widgetId, resolved);
  const list = useTransactionListUrl(config, controls);
  const { filters, operations, position } = list;
  const bound = useBoundEntity(resolved, filters);
  const ready = list.ready && bound.ready;
  const filterBar = useContext(NamesControlsContext);
  const [, setSearchParams] = useSearchParams();
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const browser = useTransactionBrowserPage({
    controls,
    detailKey,
    ready,
    filters,
    pageRead,
    position,
    scope: resolved,
    setSearchParams,
  });
  const failure = useVariableFailure(
    pageRead,
    browser.errorMessage ?? browser.refreshErrorMessage,
  );
  const actions = operations(browser);
  const { inputs } = usePageNames(pageRead);
  const selection = JSON.stringify(
    filterReadsNames(filters.filterText) ? inputs : [],
  );
  const previousSelection = useRef(selection);
  useEffect(() => {
    if (previousSelection.current === selection) return;
    previousSelection.current = selection;
    actions.resetPage();
  });
  const describedFilters = useDescribedFilters(list.intended, browser.rowsKept);
  const { chips, onClearFilterChips, onClearFilters } = useTransactionChips(
    bound.destination,
    (message) => browser.showNotice(message, "warning"),
    { filters, actions },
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

  const empty = useEmptyTransactions({
    filters: describedFilters,
    onClearFilters: browser.editMode ? undefined : onClearFilters,
    onNewTransaction: openEntryPanel,
    scoped: Boolean(resolved),
  });

  useEntryRows(bound.ready ? browser.transactions : undefined);
  if (!bound.ready && bound.notice)
    return (
      <WidgetFrame
        title="Transactions"
        className="flex flex-col gap-3"
        data-widget-restore-target
        tabIndex={-1}
      >
        {bound.notice}
      </WidgetFrame>
    );

  const editControls = {
    amountSavePending: browser.pendingAmountSave,
    editMode: browser.editMode,
    onClearSelection: browser.clearTransactionSelection,
    onSelectPage: browser.selectPageTransactions,
    onSetEditMode: browser.setEditMode,
    ready,
    selectableCount: browser.selectableTransactions.size,
    selectedCount: browser.selectedTransactionIds.size,
  };
  const toolbar = (
    <TransactionBrowserToolbar
      {...transactionToolbarProps(
        { ...list, ready },
        actions,
        browser.lookups.snapshot,
      )}
      amountDisplayMode={browser.amountDisplayMode}
      dateJumpEnabled={browser.dateJumpEnabled}
      filterError={browser.filterError}
      dateJumpError={browser.dateJumpError}
      dateJumpLoading={browser.dateJumpLoading}
      dateJumpValue={browser.dateJumpValue}
      editControls={editControls}
      onDateJumpToday={browser.jumpToCurrentDate}
      idPrefix={widgetId}
      onClearFilterChips={onClearFilterChips}
      onDateJumpNext={browser.jumpToNextDate}
      onDateJumpPrevious={browser.jumpToPreviousDate}
      onDateJumpValueChange={browser.changeDateJumpValue}
      onToggleAmountDisplayMode={browser.toggleAmountDisplayMode}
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
      className={cn(
        "flex min-h-0 min-w-0 flex-1 flex-col gap-3",
        browser.editMode && editHeightClassName,
      )}
      data-transaction-detail-restore-target
      tabIndex={-1}
    >
      {filterBar ? (
        <>
          <TransactionsCaption entity={bound.entity} lookups={bound.lookups} />
          <WidgetToolbar>{toolbar}</WidgetToolbar>
        </>
      ) : (
        <TransactionsCaption
          edit={<TransactionEditControls {...editControls} />}
          entity={bound.entity}
          filters={describedFilters}
          lookups={bound.lookups}
          onReset={
            list.differs && !browser.editMode ? actions.reset : undefined
          }
        />
      )}
      <TransactionBrowser
        editor={{
          amountEditPage: browser.amountEditPage,
          definitionActions: browser.rowDefinitionActions,
          editMode: browser.editMode,
          onConfirmNextRecurringProjection:
            browser.confirmNextRecurringProjection,
          onConfirmExpectedTransaction:
            browser.confirmExpectedTransactionFromRow,
          onDeferRecurringProjection: browser.deferRecurringProjection,
          onChangeTransactionLifecycle: browser.changeTransactionLifecycle,
          onClearSelection: browser.clearTransactionSelection,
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
        empty={empty}
        ready={ready}
        amountDisplayMode={browser.amountDisplayMode}
        dateJumpAnchor={browser.dateJumpAnchor}
        failure={failure}
        errorMessage={browser.errorMessage}
        filterError={browser.filterError}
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
          definitionActions={browser.detailDefinitionActions}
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
