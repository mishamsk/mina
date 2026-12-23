import { useCallback, useId, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type HouseholdFlowEntityResponse,
  type Transaction,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import { useWidgetUrl } from "@/features/widget-url";
import {
  addRequiredTransactionFilterMembership,
  emptyTransactionFilters,
  type TransactionFilters,
  withTransactionFilterEntityScope,
} from "@/models/transaction-filters";

import { TransactionBrowser } from "./transaction-browser";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import { writeTransactionFiltersToSearchParams } from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useTransactionDetail } from "./use-transaction-detail";
import {
  refreshLedgerLookups,
  useLedgerLookupsResource,
} from "./use-transactions-resource";

const noop = () => undefined;
const noopAsync = () => Promise.resolve();

/**
 * A Category or Tag report's read-only preview. Its detail overlay key is scoped by widget, so only the page's primary
 * preview owns the bare `transaction` parameter.
 */
export const ReportPreview = ({
  limit,
  report,
  widgetId,
}: {
  readonly limit: number;
  readonly report: HouseholdFlowEntityResponse;
  readonly widgetId: string;
}) => {
  const titleId = useId();
  const transactions = useMemo(
    () => report.transactions.slice(0, limit),
    [report.transactions, limit],
  );
  const filters = withTransactionFilterEntityScope(
    emptyTransactionFilters,
    report.scope.entity_kind,
    report.scope.fqn,
    report.scope.scope_kind === "group",
  );
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const lookups = useLedgerLookupsResource();
  const [filterNotice, setFilterNotice] = useState<string>();
  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();
  const retryLookups = useCallback(() => {
    void refreshLedgerLookups();
  }, []);
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const detail = useTransactionDetail({
    detailKey,
    lookupsLoaded: Boolean(lookups.snapshot || lookups.errorMessage),
    searchParams,
    setSearchParams,
    transactions,
  });
  const selectedTransactions: readonly Transaction[] = [];
  const transactionsParams = writeTransactionFiltersToSearchParams(
    new URLSearchParams(),
    filters,
  );
  const openTransactionsWithFilters = (
    nextFilters: TransactionFilters,
  ): void => {
    const params = writeTransactionFiltersToSearchParams(
      new URLSearchParams(),
      nextFilters,
    );
    void navigate(`/transactions?${params.toString()}`);
  };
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
    openTransactionsWithFilters(
      addRequiredTransactionFilterMembership(filters, kind, value),
    );
  };

  return (
    <section
      aria-labelledby={titleId}
      data-transaction-detail-restore-target
      data-widget-restore-target
      data-testid="entity-overview-transactions"
      tabIndex={-1}
    >
      <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2
            id={titleId}
            className="font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase"
          >
            Recent transactions
          </h2>
          <p className="mt-1 text-xs text-[var(--frame-muted)]">
            Newest matching active transactions through today
          </p>
        </div>
        <Button asChild variant="outline">
          <Link to={`/transactions?${transactionsParams.toString()}`}>
            Transactions
          </Link>
        </Button>
      </div>
      <TransactionBrowser
        amountDisplayMode="native"
        preview
        editMode={false}
        errorMessage={undefined}
        hasNextPage={false}
        loading={false}
        lookups={lookups.snapshot}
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
        onRetryRefresh={retryLookups}
        onPostTransaction={noopAsync}
        onSetEditMode={noop}
        onExtendSelection={noop}
        onSelectPage={noop}
        onTogglePageSelection={noop}
        onToggleSelection={noop}
        onUpdateTransactionAmount={() => Promise.resolve(false)}
        onUpdateTransactionsEditRecordState={noopAsync}
        page={1}
        pageSize={limit}
        refreshErrorMessage={lookups.errorMessage}
        selectableTransactions={new Map()}
        selectedTransactionIds={new Set()}
        selectedTransactions={selectedTransactions}
        totalCount={transactions.length}
        transactions={transactions}
      />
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
          lookups={lookups.snapshot}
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
    </section>
  );
};
