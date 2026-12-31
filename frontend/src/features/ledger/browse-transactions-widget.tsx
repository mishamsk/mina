import { useContext, useLayoutEffect, useState } from "react";

import type { TransactionsBrowseWidgetConfig } from "@/api";
import { WidgetToolbar } from "@/features/app-shell";
import { usePageNames } from "@/features/page-names";
import { usePeriodWindow } from "@/features/period-control";
import { NamesControlsContext, WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { ResolvedScope, WidgetProps } from "@/models/page-definition";
import {
  filterReadsNames,
  type InitiatedRange,
} from "@/models/transaction-filters";

import {
  TransactionsCaption,
  useDescribedFilters,
  useEmptyTransactions,
  useReadOnlyTable,
  useReadOnlyTransactions,
} from "./report-preview";
import { TransactionBrowser } from "./transaction-browser";
import {
  TransactionBrowserToolbar,
  transactionToolbarProps,
} from "./transaction-browser-toolbar";
import type { TransactionAmountDisplayMode } from "./use-transaction-browser-page";
import { useTransactionListUrl } from "./use-transaction-list-url";

/** The resolved anchor is the first day of the final month or year. */
const initiatedRange = (
  window: NonNullable<ReturnType<typeof usePeriodWindow>["window"]>,
): InitiatedRange => {
  const months = window.grain === "year" ? 12 : 1;
  const date = new Date(window.anchor_date);
  const end = date.getUTCMonth() + months;
  date.setUTCMonth(end, 0);
  const to = date.toISOString().slice(0, 10);
  date.setUTCMonth(date.getUTCMonth() + 1 - window.period_count * months, 1);
  return { from: date.toISOString().slice(0, 10), to };
};

export const BrowseTransactionsWidget = ({
  config,
  resolved,
  pageRead,
  widgetId,
}: WidgetProps<TransactionsBrowseWidgetConfig> & {
  readonly resolved?: ResolvedScope;
}) => {
  const controls = useWidgetControls(pageRead, widgetId, resolved);
  const list = useTransactionListUrl(config, controls);
  const filterBar = useContext(NamesControlsContext);
  const { filters, position } = list;
  const actions = list.operations();
  const binding = usePeriodWindow(pageRead);
  const { period, window, waiting } = binding;
  const range = window && initiatedRange(window);
  const { inputs } = usePageNames(pageRead);
  const selection = waiting
    ? undefined
    : JSON.stringify([
        window,
        filterReadsNames(filters.filterText) ? inputs : [],
      ]);
  const [previous, setPrevious] = useState({ period, selection });
  // Rewiring starts a session. Only a change between resolved selections resets paging.
  const resetting =
    previous.period === period &&
    previous.selection !== undefined &&
    selection !== undefined &&
    previous.selection !== selection &&
    position.page !== 1;
  if (
    !resetting &&
    (previous.period !== period || previous.selection !== selection)
  )
    setPrevious({ period, selection });
  useLayoutEffect(() => {
    if (resetting) actions.resetPage();
  }, [actions, resetting]);
  const enabled = list.ready && !waiting && !resetting;
  const {
    caption,
    destination,
    failure,
    lookups,
    notice,
    ready,
    resource,
    transactions,
  } = useReadOnlyTransactions(
    pageRead,
    resolved,
    filters,
    position,
    enabled,
    range,
  );
  const describedFilters = useDescribedFilters(
    list.intended,
    Boolean(transactions) && !resource.matching,
  );
  const errorMessage = waiting ? binding.errorMessage : resource.errorMessage;
  const { table, panel, onClearFilterChips, onClearFilters } = useReadOnlyTable(
    widgetId,
    transactions,
    lookups,
    destination,
    { filters, actions, range },
  );
  const empty = useEmptyTransactions({
    filters: describedFilters,
    onClearFilters,
    scoped: Boolean(resolved ?? range),
  });
  const [amountDisplayMode, setAmountDisplayMode] =
    useState<TransactionAmountDisplayMode>("native");
  return (
    <WidgetFrame
      title="Transactions"
      className="flex min-h-0 min-w-0 flex-1 flex-col gap-3"
      data-transaction-detail-restore-target
      data-widget-restore-target={!ready && notice ? "" : undefined}
      tabIndex={-1}
    >
      {caption ? (
        <TransactionsCaption
          {...caption}
          filters={filterBar ? undefined : describedFilters}
          onReset={!filterBar && list.differs ? actions.reset : undefined}
        />
      ) : null}
      {notice}
      {ready ? (
        <WidgetToolbar>
          <TransactionBrowserToolbar
            {...transactionToolbarProps(list, actions, lookups)}
            idPrefix={widgetId}
            amountDisplayMode={amountDisplayMode}
            onToggleAmountDisplayMode={() =>
              setAmountDisplayMode((mode) =>
                mode === "native" ? "usd" : "native",
              )
            }
            onClearFilterChips={onClearFilterChips}
          />
        </WidgetToolbar>
      ) : null}
      {!notice || (ready && lookups) ? (
        <TransactionBrowser
          {...table}
          empty={empty}
          amountDisplayMode={amountDisplayMode}
          ready={enabled && ready}
          loading={
            !errorMessage &&
            (!enabled || !ready || !lookups || resource.loading)
          }
          filterError={waiting ? undefined : resource.filterError}
          failure={failure}
          errorMessage={!transactions ? errorMessage : undefined}
          refreshErrorMessage={transactions ? errorMessage : undefined}
          onRetryRefresh={waiting ? binding.retry : resource.retry}
          paging={{
            widgetId,
            page: position.page,
            pageSize: position.pageSize,
            totalCount: resource.snapshot?.totalCount,
            onPageChange: actions.onPageChange,
            onPageSizeChange: actions.onPageSizeChange,
          }}
        />
      ) : null}
      {ready && lookups && !waiting ? panel : null}
    </WidgetFrame>
  );
};
