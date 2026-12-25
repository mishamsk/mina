import { useContext, useState } from "react";
import { useNavigate, useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type Transaction,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { ControlsTargetContext } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import {
  addRequiredTransactionFilterMembership,
  transactionFilterRows,
  type TransactionFilters,
} from "@/models/transaction-filters";
import type { LedgerLookupsSnapshot } from "@/store";

import { TransactionBrowser } from "./transaction-browser";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import { writeTransactionFiltersToSearchParams } from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useTransactionDetail } from "./use-transaction-detail";
import type { TransactionListActions } from "./use-transaction-list-url";

export const previewDestination = (filters: TransactionFilters) =>
  `/transactions?${writeTransactionFiltersToSearchParams(new URLSearchParams(), filters)}`;

/** Only a paged table with a toolbar can accept a chip in place. */
export const useTransactionChips = (
  destination: TransactionFilters,
  warn: (message: string) => void,
  list?: {
    filters: TransactionFilters;
    actions: TransactionListActions;
    refusesMember?: boolean;
  },
) => {
  const target = useContext(ControlsTargetContext);
  const local = target && list;
  const navigate = useNavigate();

  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();
  const activate = async (
    kind: "category" | "member" | "tag",
    id: number,
  ): Promise<void> => {
    if (list && !list.actions.canChange()) return;
    if (!local) cancelEntityFilterRequests();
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
      warn(
        apiErrorMessage(
          error,
          `The ${kind} could not be loaded for filtering.`,
        ),
      );
      return;
    }
    if (local) return local.actions.addEntity(kind, value);
    void navigate(
      previewDestination(
        addRequiredTransactionFilterMembership(destination, kind, value),
      ),
    );
  };

  const enabled = !local || transactionFilterRows(local.filters) !== undefined;
  return {
    onClearFilterChips: () => {
      cancelEntityFilterRequests();
      list?.actions.clear();
    },
    chips: {
      onFilterCategory: enabled
        ? (id: number) => void activate("category", id)
        : undefined,
      onFilterMember:
        enabled && !local?.refusesMember
          ? (id: number) => void activate("member", id)
          : undefined,
      onFilterTag: enabled
        ? (id: number) => void activate("tag", id)
        : undefined,
    },
  };
};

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
  const [filterNotice, setFilterNotice] = useState<string>();
  const { chips } = useTransactionChips(filters, setFilterNotice);
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const detail = useTransactionDetail({
    detailKey,
    lookupsLoaded: true,
    searchParams,
    setSearchParams,
    transactions,
  });

  return (
    <>
      {transactions.length > 0 ? (
        <TransactionBrowser
          amountDisplayMode="native"
          {...chips}
          onOpenTransaction={detail.openTransactionDetail}
          lookups={lookups}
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
          {...chips}
          onClose={detail.closeTransactionDetail}
          onRestoreFocus={detail.restoreDetailFocus}
          transaction={detail.transaction}
          transactionId={detail.selectedTransactionId}
        />
      ) : null}
    </>
  );
};
