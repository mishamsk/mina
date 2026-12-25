import { useState } from "react";

import type { TransactionsBrowseWidgetConfig } from "@/api";
import { WidgetToolbar } from "@/features/app-shell";
import type { MissingScope } from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { ResolvedScope, WidgetProps } from "@/models/page-definition";

import { useReadOnlyTable, useReadOnlyTransactions } from "./report-preview";
import { TransactionBrowser } from "./transaction-browser";
import {
  TransactionBrowserToolbar,
  transactionToolbarProps,
} from "./transaction-browser-toolbar";
import type { TransactionAmountDisplayMode } from "./use-transaction-browser-page";
import { useTransactionListUrl } from "./use-transaction-list-url";

export const BrowseTransactionsWidget = ({
  config,
  resolved,
  pageRead,
  widgetId,
}: WidgetProps<TransactionsBrowseWidgetConfig> & {
  readonly resolved?: ResolvedScope | MissingScope;
}) => {
  const controls = useWidgetControls(pageRead, widgetId, resolved);
  const list = useTransactionListUrl(config, controls);
  const { filters, position } = list;
  const actions = list.operations();
  const {
    caption,
    destination,
    lookups,
    notice,
    ready,
    resource,
    transactions,
  } = useReadOnlyTransactions(resolved, filters, position, list.ready);
  const { table, panel, onClearFilterChips } = useReadOnlyTable(
    widgetId,
    transactions,
    lookups,
    destination,
    { filters, actions },
  );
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
      {caption}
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
          amountDisplayMode={amountDisplayMode}
          ready={list.ready && ready}
          loading={!list.ready || !lookups || resource.loading}
          filterError={resource.filterError}
          errorMessage={!transactions ? resource.errorMessage : undefined}
          refreshErrorMessage={transactions ? resource.errorMessage : undefined}
          onRetryRefresh={resource.retry}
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
      {ready && lookups ? panel : null}
    </WidgetFrame>
  );
};
