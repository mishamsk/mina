import { useCallback, useMemo } from "react";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type JournalRecord,
  type Transaction,
  type TransactionsFullWidgetConfig,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetToolbar } from "@/features/app-shell";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import {
  addTransactionFilterMembership,
  emptyTransactionFilters,
  transactionFilterRows,
  type TransactionFilters,
  withoutTransactionFilterMembership,
} from "@/models/transaction-filters";
import { openTransactionEntryLaunch, openTransactionEntryPanel } from "@/store";

import {
  captureTransactionEntryLaunchContext,
  useEntryRows,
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
  pushTransactionList,
  readLiveSearchParams,
  readTransactionFiltersFromSearchParams,
  writeTransactionFiltersToSearchParams,
} from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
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
  widgetId,
}: Pick<WidgetProps<TransactionsFullWidgetConfig>, "config" | "widgetId"> & {
  /** The Member the widget's binding resolves to; omitted for an unbound browser. */
  readonly memberId?: number;
}) => {
  const {
    memberLookup,
    memberName,
    memberScope,
    ready,
    searchParams,
    setSearchParams,
  } = useTransactionListUrl(config, memberId);
  const bound = memberId !== undefined;
  /** The filters the controls show and edit; the bound Member is never one of them. */
  const readFilters = useCallback(
    (params: URLSearchParams) => {
      const read = readTransactionFiltersFromSearchParams(params);
      return bound ? withoutTransactionFilterMembership(read, "member") : read;
    },
    [bound],
  );
  const filters = useMemo(
    () => readFilters(searchParams),
    [readFilters, searchParams],
  );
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
  const filterRowsEditable =
    ready && transactionFilterRows(filters) !== undefined;
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const browser = useTransactionBrowserPage({
    detailKey,
    ready,
    memberName,
    memberScope,
    filterError,
    filters: requestFilters,
    searchParams,
    setSearchParams,
  });
  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();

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

  const setSearchFilter = useCallback(
    (normalizedSearch: string) => {
      browser.cancelDateJump();
      const current = readLiveSearchParams();
      const next = writeTransactionFiltersToSearchParams(current, {
        ...readFilters(current),
        search: normalizedSearch,
      });
      pushTransactionList(next, setSearchParams);
    },
    [browser, readFilters, setSearchParams],
  );

  const setTransactionFilters = useCallback(
    (nextFilters: TransactionFilters) => {
      if (!browser.canChangeList()) return;
      browser.cancelDateJump();
      setSearchParams(
        writeTransactionFiltersToSearchParams(
          readLiveSearchParams(),
          nextFilters,
        ),
      );
    },
    [browser, setSearchParams],
  );
  const setTransactionClassFilters = useCallback(
    (classes: TransactionFilters["classes"]) => {
      setTransactionFilters({
        ...readFilters(readLiveSearchParams()),
        classes,
      });
    },
    [readFilters, setTransactionFilters],
  );
  const clearFilterChips = useCallback(() => {
    cancelEntityFilterRequests();
    const currentFilters = readFilters(readLiveSearchParams());
    setTransactionFilters({
      ...emptyTransactionFilters,
      classes: currentFilters.classes,
      search: currentFilters.search,
    });
  }, [cancelEntityFilterRequests, readFilters, setTransactionFilters]);
  const addEntityFilter = useCallback(
    async (kind: "category" | "member" | "tag", id: number) => {
      if (!browser.canChangeList()) return;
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
      const nextFilters = addTransactionFilterMembership(
        readFilters(current),
        kind,
        value,
      );
      setSearchParams(
        writeTransactionFiltersToSearchParams(current, nextFilters),
      );
    },
    [
      beginEntityFilterRequest,
      browser,
      completeEntityFilterRequest,
      readFilters,
      setSearchParams,
    ],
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
          onChange={setTransactionFilters}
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
        amountEditPage={browser.amountEditPage}
        ready={ready}
        amountDisplayMode={browser.amountDisplayMode}
        confirmingProjectionDefinitionId={
          browser.confirmingProjectionDefinitionId
        }
        editMode={browser.editMode}
        dateJumpAnchor={browser.dateJumpAnchor}
        errorMessage={browser.errorMessage}
        filterError={filterError}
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
        onConfirmExpectedTransaction={browser.confirmExpectedTransactionFromRow}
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
          filterRowsEditable && !bound
            ? (id) => {
                void addEntityFilter("member", id);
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
        onNewTransaction={bound ? undefined : openEntryPanel}
        onDeleteTransaction={browser.deleteTransactionFromRow}
        onDiscardTransactionAmountConflict={
          browser.discardTransactionAmountConflict
        }
        onDismissExpectedTransaction={browser.dismissExpectedTransactionFromRow}
        onLoadRecurringDefinitionForProjection={
          browser.loadRecurringDefinitionForProjection
        }
        onDuplicateTransaction={duplicateTransaction}
        onEditTransaction={editTransaction}
        onNextPage={() => {
          void browser.setPage(browser.page + 1);
        }}
        onOpenTransaction={(transaction, opener) => {
          browser.detail.openTransactionDetail(transaction, opener, {
            autoFocusOnTransactionChange: true,
          });
        }}
        onPageSizeChange={browser.setPageSize}
        onPreviousPage={() => {
          void browser.setPage(
            Math.max(defaultTransactionPage, browser.page - 1),
          );
        }}
        onRetryRefresh={browser.retryPageLoad}
        onPostTransaction={browser.postTransaction}
        onRecoverTransactionAmountConflict={recoverTransactionAmountConflict}
        onSetEditMode={browser.setEditMode}
        onSplitTransaction={splitTransaction}
        onExtendSelection={browser.extendTransactionSelection}
        onSelectPage={browser.selectPageTransactions}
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
        pagingDisabledReason={browser.pagingDisabledReason}
        pageStale={browser.pageStale}
        pageSize={browser.pageSize}
        refreshErrorMessage={browser.refreshErrorMessage}
        selectableTransactions={browser.selectableTransactions}
        selectedTransactionIds={browser.selectedTransactionIds}
        selectedTransactions={browser.selectedTransactions}
        selectionAnchorId={browser.selectionAnchorId}
        totalCount={browser.totalCount}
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
    </WidgetFrame>
  );
};
