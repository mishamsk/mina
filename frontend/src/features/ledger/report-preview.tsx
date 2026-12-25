import { useCallback, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type Transaction,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import { useFlowRead } from "@/features/entity-overviews";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import type { ResolvedScope } from "@/models/page-definition";
import {
  addRequiredTransactionFilterMembership,
  emptyTransactionFilters,
  type TransactionFilters,
  withTransactionFilterEntityScope,
} from "@/models/transaction-filters";

import { useEntryRows } from "./entry-launch-context";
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
 * A `table` preview: the newest lines of its Category or Tag overview, read through the shared overview snapshot,
 * with read-only detail in place. Its detail key is scoped by widget, so only the page's primary owns the bare
 * `transaction` parameter.
 */
export const ReportPreview = ({
  entity,
  limit,
  widgetId,
}: {
  readonly entity: ResolvedScope;
  readonly limit: number;
  readonly widgetId: string;
}) => {
  const overview = useFlowRead({ entity, query: {} });
  const snapshot = overview.snapshot;
  const transactions = useMemo(
    () => snapshot?.transactions?.slice(0, limit),
    [snapshot?.transactions, limit],
  );
  useEntryRows(transactions);
  const scope = snapshot?.scope;
  const filters = scope
    ? withTransactionFilterEntityScope(
        emptyTransactionFilters,
        scope.entity_kind,
        scope.fqn,
        scope.scope_kind === "group",
      )
    : emptyTransactionFilters;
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
    <WidgetFrame
      title="Recent transactions"
      variant="table"
      description="Newest matching active transactions through today"
      trailing={
        scope ? (
          <Button asChild variant="outline">
            <Link to={`/transactions?${transactionsParams.toString()}`}>
              Transactions
            </Link>
          </Button>
        ) : undefined
      }
      className="flex flex-col gap-3"
      data-transaction-detail-restore-target
      data-widget-restore-target={
        snapshot || !overview.errorMessage ? undefined : ""
      }
      data-testid="entity-overview-transactions"
      tabIndex={-1}
    >
      {overview.notFound ? (
        <p
          className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
          role="status"
        >
          {overview.errorMessage}
        </p>
      ) : overview.errorMessage ? (
        <ErrorState
          message="Recent transactions could not be loaded."
          details={overview.errorMessage}
          onRetry={() => void overview.retry()}
        />
      ) : null}
      {snapshot || !overview.errorMessage ? (
        <TransactionBrowser
          amountDisplayMode="native"
          preview
          editMode={false}
          errorMessage={undefined}
          hasNextPage={false}
          loading={!snapshot}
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
          totalCount={transactions?.length ?? 0}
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
    </WidgetFrame>
  );
};
