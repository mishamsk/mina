import { useCallback, useMemo } from "react";
import { type SetURLSearchParams, useNavigate } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getTag,
  type JournalRecord,
  type Transaction,
} from "@/api";
import { MobileTableControls } from "@/components/mobile-table-controls";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import type { TransactionsFullConfig } from "@/models/page-definition";
import {
  addRequiredTransactionFilterMembership,
  addTransactionFilterMembership,
  emptyTransactionFilters,
  transactionFilterRows,
  type TransactionFilters,
  withoutTransactionFilterMembership,
} from "@/models/transaction-filters";
import { openTransactionEntryLaunch } from "@/store";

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
  readLiveSearchParams,
  readTransactionFiltersFromSearchParams,
  writeTransactionFiltersToSearchParams,
} from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useTransactionBrowserPage } from "./use-transaction-browser-page";
import { useTransactionListUrl } from "./use-transaction-list-url";

const withMemberScope = (
  memberName: string,
  filters: TransactionFilters,
): TransactionFilters =>
  addRequiredTransactionFilterMembership(
    withoutTransactionFilterMembership(filters, "member"),
    "member",
    memberName,
  );

const withoutMemberScope = (filters: TransactionFilters): TransactionFilters =>
  withoutTransactionFilterMembership(filters, "member");

export const MemberTransactions = ({
  config,
  memberName,
}: {
  readonly config: TransactionsFullConfig;
  readonly memberName: string;
}) => {
  const [searchParams, setSearchParams] = useTransactionListUrl(config);
  const urlFilters = useMemo(
    () => readTransactionFiltersFromSearchParams(searchParams),
    [searchParams],
  );
  // Never mount an editable list if the expression cannot be scoped to this member.
  if (urlFilters.filterText !== undefined && !urlFilters.expression) {
    return (
      <div role="alert" className="bg-card border-destructive border-2 p-4">
        <p>This filter could not be applied to the member’s transactions.</p>
        <Button
          className="mt-4"
          variant="outline"
          type="button"
          onClick={() =>
            setSearchParams(
              writeTransactionFiltersToSearchParams(searchParams, {
                classes: urlFilters.classes,
                search: urlFilters.search,
              }),
            )
          }
        >
          Clear filter
        </Button>
      </div>
    );
  }
  return (
    <MemberBrowser
      memberName={memberName}
      searchParams={searchParams}
      setSearchParams={setSearchParams}
      urlFilters={urlFilters}
    />
  );
};

const MemberBrowser = ({
  memberName,
  searchParams,
  setSearchParams,
  urlFilters,
}: {
  readonly memberName: string;
  readonly searchParams: URLSearchParams;
  readonly setSearchParams: SetURLSearchParams;
  readonly urlFilters: TransactionFilters;
}) => {
  const navigate = useNavigate();
  const readScopedFiltersFromSearchParams = useCallback(
    (current: URLSearchParams) =>
      withMemberScope(
        memberName,
        readTransactionFiltersFromSearchParams(current),
      ),
    [memberName],
  );
  const pageFilters = useMemo(
    () => withoutMemberScope(urlFilters),
    [urlFilters],
  );
  const filterRowsEditable = transactionFilterRows(pageFilters) !== undefined;
  const filters = useMemo(
    () => withMemberScope(memberName, pageFilters),
    [memberName, pageFilters],
  );
  const browser = useTransactionBrowserPage({
    filters,
    readFiltersFromSearchParams: readScopedFiltersFromSearchParams,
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
        next.delete("transaction");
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
    [browser, setSearchParams],
  );

  const setTransactionFilters = useCallback(
    (nextFilters: TransactionFilters) => {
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
    <div className="roomy-shell:h-full flex h-auto min-h-0 flex-col gap-6">
      <MobileTableControls>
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
          selectableCount={browser.selectableTransactionCount}
          selectedCount={browser.selectedTransactionIds.size}
          sort={browser.sort}
          sortDirection={browser.sortDirection}
        />
      </MobileTableControls>
      <div
        className="min-h-0 flex-1"
        data-transaction-detail-restore-target
        tabIndex={-1}
      >
        <TransactionBrowser
          amountDisplayMode={browser.amountDisplayMode}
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
          onDuplicateTransaction={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "duplicate" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onEditTransaction={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "edit" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onNextPage={() => {
            browser.setPage(browser.page + 1);
          }}
          onOpenTransaction={browser.detail.openTransactionDetail}
          onPageSizeChange={browser.setPageSize}
          onPreviousPage={() => {
            browser.setPage(Math.max(defaultTransactionPage, browser.page - 1));
          }}
          onPostTransaction={browser.postTransaction}
          onRecoverTransactionAmountConflict={recoverTransactionAmountConflict}
          onSetEditMode={browser.setEditMode}
          onSplitTransaction={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "split" },
              captureTransactionEntryLaunchContext(),
            );
          }}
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
          errorMessage={browser.detail.errorMessage}
          loading={browser.detail.loading}
          lookups={browser.lookups.snapshot}
          onChangeLifecycle={browser.changeTransactionLifecycle}
          onClose={browser.detail.closeTransactionDetail}
          onConfirmExpected={browser.confirmExpectedTransactionFromRow}
          onDeferProjection={browser.deferRecurringProjection}
          onDelete={browser.deleteSelectedTransaction}
          onDismissExpected={browser.dismissExpectedTransactionFromRow}
          onDuplicate={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "duplicate" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          onEdit={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "edit" },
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
          onSplit={(transaction) => {
            openTransactionEntryLaunch(
              { transaction, type: "split" },
              captureTransactionEntryLaunchContext(),
            );
          }}
          transaction={browser.detail.transaction}
          transactionId={browser.detail.selectedTransactionId}
        />
      ) : null}
    </div>
  );
};
