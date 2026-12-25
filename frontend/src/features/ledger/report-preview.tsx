import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type Transaction,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { useWidgetUrl } from "@/features/widget-url";
import {
  addRequiredTransactionFilterMembership,
  type TransactionFilters,
} from "@/models/transaction-filters";
import type { LedgerLookupsSnapshot } from "@/store";

import { TransactionBrowser } from "./transaction-browser";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import { writeTransactionFiltersToSearchParams } from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useTransactionDetail } from "./use-transaction-detail";

const noop = () => undefined;
const noopAsync = () => Promise.resolve();

export const previewDestination = (filters: TransactionFilters) =>
  `/transactions?${writeTransactionFiltersToSearchParams(new URLSearchParams(), filters)}`;

/** The table style owns read-only detail under this widget's transaction key. */
export const ReportPreview = ({
  filters,
  lookups,
  transactions,
  widgetId,
}: {
  readonly filters: TransactionFilters;
  readonly lookups: LedgerLookupsSnapshot;
  readonly transactions: readonly Transaction[];
  readonly widgetId: string;
}) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [filterNotice, setFilterNotice] = useState<string>();
  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const detail = useTransactionDetail({
    detailKey,
    lookupsLoaded: true,
    searchParams,
    setSearchParams,
    transactions,
  });
  const addPreviewFilter = async (
    kind: "category" | "member" | "tag",
    id: number,
  ): Promise<void> => {
    cancelEntityFilterRequests();
    const controller = beginEntityFilterRequest();
    let error: unknown;
    let value: string | undefined;
    if (kind === "category") {
      const response = await getCategory({
        path: { category_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.fqn;
    } else if (kind === "tag") {
      const response = await getTag({
        path: { tag_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.fqn;
    } else {
      const response = await getMember({
        path: { member_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.name;
    }
    if (!completeEntityFilterRequest(controller)) {
      return;
    }
    if (!value) {
      setFilterNotice(
        apiErrorMessage(
          error,
          `The ${kind} could not be loaded for filtering.`,
        ),
      );
      return;
    }
    void navigate(
      previewDestination(
        addRequiredTransactionFilterMembership(filters, kind, value),
      ),
    );
  };

  return (
    <>
      {transactions.length > 0 ? (
        <TransactionBrowser
          amountDisplayMode="native"
          preview
          editMode={false}
          errorMessage={undefined}
          hasNextPage={false}
          loading={false}
          lookups={lookups}
          onConfirmExpectedTransaction={noopAsync}
          onChangeTransactionLifecycle={noopAsync}
          onClearSelection={noop}
          onFilterCategory={(categoryId) => {
            void addPreviewFilter("category", categoryId);
          }}
          onFilterMember={(memberId) => {
            void addPreviewFilter("member", memberId);
          }}
          onFilterTag={(tagId) => {
            void addPreviewFilter("tag", tagId);
          }}
          onDeleteTransaction={noopAsync}
          onDismissExpectedTransaction={noopAsync}
          onNextPage={noop}
          onOpenTransaction={detail.openTransactionDetail}
          onPageSizeChange={noop}
          onPreviousPage={noop}
          onRetryRefresh={noop}
          onPostTransaction={noopAsync}
          onSetEditMode={noop}
          onExtendSelection={noop}
          onSelectPage={noop}
          onTogglePageSelection={noop}
          onToggleSelection={noop}
          onUpdateTransactionAmount={() => Promise.resolve(false)}
          onUpdateTransactionsEditRecordState={noopAsync}
          page={1}
          pageSize={transactions.length}
          refreshErrorMessage={undefined}
          selectableTransactions={new Map()}
          selectedTransactionIds={new Set()}
          selectedTransactions={[]}
          totalCount={transactions.length}
          transactions={transactions}
        />
      ) : null}
      <Toast
        key={filterNotice ?? "empty"}
        className="text-[var(--color-class-adjustment-ink)]"
        durationMs={toastDurationMs}
        message={filterNotice}
        onDismiss={() => {
          setFilterNotice(undefined);
        }}
      />
      {detail.selectedTransactionId ? (
        <TransactionDetailPanel
          readOnly
          errorMessage={detail.errorMessage}
          loading={detail.loading}
          lookups={lookups}
          onChangeLifecycle={noopAsync}
          onClose={detail.closeTransactionDetail}
          onDelete={noopAsync}
          onFilterCategory={(categoryId) => {
            void addPreviewFilter("category", categoryId);
          }}
          onFilterMember={(memberId) => {
            void addPreviewFilter("member", memberId);
          }}
          onFilterTag={(tagId) => {
            void addPreviewFilter("tag", tagId);
          }}
          onPost={noopAsync}
          onRestoreFocus={detail.restoreDetailFocus}
          transaction={detail.transaction}
          transactionId={detail.selectedTransactionId}
        />
      ) : null}
    </>
  );
};
