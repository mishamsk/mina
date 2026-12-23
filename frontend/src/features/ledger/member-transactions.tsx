import { useCallback, useMemo } from "react";
import { useNavigate } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getTag,
  type JournalRecord,
  type Member,
  type Transaction,
} from "@/api";
import { MobileTableControls } from "@/components/mobile-table-controls";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import type { TransactionsFullConfig } from "@/models/page-definition";
import {
  addTransactionFilterMembership,
  emptyTransactionFilters,
  transactionFilterRows,
  type TransactionFilters,
  withoutTransactionFilterMembership,
} from "@/models/transaction-filters";
import { openTransactionEntryLaunch, openTransactionEntryPanel } from "@/store";

import { captureTransactionEntryLaunchContext } from "./entry-launch-context";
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

const withoutMemberScope = (filters: TransactionFilters): TransactionFilters =>
  withoutTransactionFilterMembership(filters, "member");

export const MemberTransactions = ({
  config,
  widgetId,
  member,
}: {
  readonly widgetId: string;
  readonly config: TransactionsFullConfig;
  readonly member: Member;
}) => {
  const memberId = member.member_id;
  const { searchParams, setSearchParams, ready, memberName, memberScope } =
    useTransactionListUrl(config, member);
  const urlFilters = useMemo(
    () => readTransactionFiltersFromSearchParams(searchParams),
    [searchParams],
  );
  const filterError =
    urlFilters.filterText !== undefined && !urlFilters.expression
      ? "This filter could not be applied to the member’s transactions."
      : undefined;
  const navigate = useNavigate();
  const pageFilters = useMemo(
    () => withoutMemberScope(urlFilters),
    [urlFilters],
  );
  const filterRowsEditable =
    ready && transactionFilterRows(pageFilters) !== undefined;
  const filters = useMemo(
    () => withMemberScope(memberId, urlFilters),
    [memberId, urlFilters],
  );
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const browser = useTransactionBrowserPage({
    detailKey,
    ready,
    memberName,
    memberScope,
    filterError,
    filters,
    searchParams,
    setSearchParams,
  });
  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();

  const addEntityFilter = useCallback(
    async (kind: "category" | "member" | "tag", id: number) => {
      if (!browser.canChangeList()) return;
      browser.cancelDateJump();
      if (kind === "member") {
        const current = readLiveSearchParams();
        browser.detail.closeTransactionDetail();
        const nextFilters = withoutMemberScope(
          readTransactionFiltersFromSearchParams(current),
        );
        const next = writeTransactionFiltersToSearchParams(
          current,
          nextFilters,
        );
        next.delete(detailKey);
        next.set("pageSize", String(browser.pageSize));
        void navigate({
          pathname: `/members/${id}`,
          search: next.toString() ? `?${next.toString()}` : "",
        });
        return;
      }

      const controller = beginEntityFilterRequest();
      const response =
        kind === "category"
          ? await getCategory({
              path: { category_id: id },
              signal: controller.signal,
            })
          : await getTag({
              path: { tag_id: id },
              signal: controller.signal,
            });
      if (!completeEntityFilterRequest(controller)) {
        return;
      }
      const fqn = response.data?.fqn;
      if (!fqn) {
        browser.showNotice(
          apiErrorMessage(
            response.error,
            `The ${kind} could not be loaded for filtering.`,
          ),
          "warning",
        );
        return;
      }

      const current = readLiveSearchParams();
      const currentFilters = withoutMemberScope(
        readTransactionFiltersFromSearchParams(current),
      );
      const nextFilters = addTransactionFilterMembership(
        currentFilters,
        kind,
        fqn,
      );
      const next = writeTransactionFiltersToSearchParams(current, nextFilters);
      setSearchParams(next);
    },
    [
      beginEntityFilterRequest,
      browser,
      completeEntityFilterRequest,
      detailKey,
      navigate,
      setSearchParams,
    ],
  );

  const setSearchFilter = useCallback(
    (normalizedSearch: string) => {
      browser.cancelDateJump();
      const current = readLiveSearchParams();
      const nextFilters = withoutMemberScope(
        readTransactionFiltersFromSearchParams(current),
      );
      const next = writeTransactionFiltersToSearchParams(current, {
        ...nextFilters,
        search: normalizedSearch,
      });
      next.set("pageSize", String(browser.pageSize));
      pushTransactionList(next, setSearchParams);
    },
    [browser, setSearchParams],
  );

  const setTransactionFilters = useCallback(
    (nextFilters: TransactionFilters) => {
      if (!browser.canChangeList()) return;
      browser.cancelDateJump();
      const current = readLiveSearchParams();
      const next = writeTransactionFiltersToSearchParams(current, nextFilters);
      next.set("pageSize", String(browser.pageSize));
      setSearchParams(next);
    },
    [browser, setSearchParams],
  );

  const setTransactionClassFilters = useCallback(
    (classes: TransactionFilters["classes"]) => {
      const currentFilters = withoutMemberScope(
        readTransactionFiltersFromSearchParams(readLiveSearchParams()),
      );
      setTransactionFilters({
        ...currentFilters,
        classes,
      });
    },
    [setTransactionFilters],
  );
  const clearFilterChips = useCallback(() => {
    cancelEntityFilterRequests();
    const currentFilters = readTransactionFiltersFromSearchParams(
      readLiveSearchParams(),
    );
    setTransactionFilters({
      ...emptyTransactionFilters,
      classes: currentFilters.classes,
      search: currentFilters.search,
    });
  }, [cancelEntityFilterRequests, setTransactionFilters]);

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

  return (
    <WidgetFrame
      title="Transactions"
      add={{
        hint: "New transaction · n (outside text fields and overlays)",
        label: "New transaction",
        onAdd: () => {
          openTransactionEntryPanel(
            undefined,
            captureTransactionEntryLaunchContext(),
          );
          browser.dismissNotice();
        },
      }}
      className="flex min-h-0 flex-1 flex-col gap-6"
    >
      <MobileTableControls>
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
              filters={pageFilters}
              hiddenDimensions={["member"]}
              lookups={browser.lookups.snapshot}
              onChange={setTransactionFilters}
            />
          }
          hasActiveFilterChips={hasActiveTransactionFilterChips(pageFilters)}
          filters={pageFilters}
          idPrefix="reference-transactions"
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
      </MobileTableControls>
      <div
        className="min-h-0 flex-1"
        data-transaction-detail-restore-target
        data-widget-restore-target
        tabIndex={-1}
      >
        <TransactionBrowser
          amountEditPage={browser.amountEditPage}
          ready={ready}
          amountDisplayMode={browser.amountDisplayMode}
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
          onDuplicateTransaction={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "duplicate" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onEditTransaction={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "edit" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onNextPage={() => {
            void browser.setPage(browser.page + 1);
          }}
          onOpenTransaction={browser.detail.openTransactionDetail}
          onPageSizeChange={browser.setPageSize}
          onPreviousPage={() => {
            void browser.setPage(
              Math.max(defaultTransactionPage, browser.page - 1),
            );
          }}
          onPostTransaction={browser.postTransaction}
          onRecoverTransactionAmountConflict={recoverTransactionAmountConflict}
          onSetEditMode={browser.setEditMode}
          onSplitTransaction={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "split" },
              captureTransactionEntryLaunchContext(),
            );
          }}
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
          onRetryRefresh={browser.retryPageLoad}
          refreshErrorMessage={browser.refreshErrorMessage}
          selectableTransactions={browser.selectableTransactions}
          selectedTransactionIds={browser.selectedTransactionIds}
          selectedTransactions={browser.selectedTransactions}
          selectionAnchorId={browser.selectionAnchorId}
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
          errorMessage={browser.detail.errorMessage}
          loading={browser.detail.loading}
          lookups={browser.lookups.snapshot}
          onChangeLifecycle={browser.changeTransactionLifecycle}
          onClose={browser.detail.closeTransactionDetail}
          onConfirmExpected={browser.confirmExpectedTransactionFromRow}
          onDeferProjection={browser.deferRecurringProjection}
          onDelete={browser.deleteSelectedTransaction}
          onDismissExpected={browser.dismissExpectedTransactionFromRow}
          onDuplicate={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "duplicate" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onEdit={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "edit" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onPost={browser.postTransaction}
          onFilterCategory={
            filterRowsEditable
              ? (categoryId) => {
                  void addEntityFilter("category", categoryId);
                }
              : undefined
          }
          onRestoreFocus={browser.detail.restoreDetailFocus}
          onSplit={(transaction, opener) => {
            openTransactionEntryLaunch(
              { opener, transaction, type: "split" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          transaction={browser.detail.transaction}
          transactionId={browser.detail.selectedTransactionId}
        />
      ) : null}
    </WidgetFrame>
  );
};
