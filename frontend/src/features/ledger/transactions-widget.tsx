import { useMemo } from "react";
import { Link } from "react-router";

import type {
  TransactionsPreviewWidgetConfig,
  TransactionsWidgetConfig,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useFilterVariable } from "@/features/page-names";
import {
  isMissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import type { ResolvedScope, WidgetProps } from "@/models/page-definition";
import {
  filterReadsNames,
  namedFilterVariable,
  normalizeTransactionFilters,
} from "@/models/transaction-filters";

import { BrowseTransactionsWidget } from "./browse-transactions-widget";
import { buildLookupMaps } from "./format";
import {
  previewDestination,
  ReportPreview,
  TransactionsCaption,
  useReadOnlyTransactions,
} from "./report-preview";
import { TransactionTableSkeleton } from "./transaction-browser";
import { TransactionSummaryLine } from "./transaction-summary-line";
import { TransactionsBrowserWidget } from "./transactions-browser-widget";

const RecentSkeleton = ({ limit }: { readonly limit: number }) => (
  <Card aria-label="Loading recent activity">
    <CardContent>
      {Array.from({ length: limit }, (_, index) => (
        <div key={index} className="py-1">
          <Skeleton className="h-14" />
        </div>
      ))}
    </CardContent>
  </Card>
);

const TransactionsPreview = ({
  config,
  pageRead,
  resolved,
  widgetId,
}: WidgetProps<TransactionsPreviewWidgetConfig> & {
  readonly resolved?: ResolvedScope;
}) => {
  const { limit } = config;
  // A list that names a filter variable reads that variable's expression.
  const filter =
    useFilterVariable(pageRead, namedFilterVariable(config.filter))
      ?.expression ?? config.filter;
  const {
    ready,
    transactions,
    lookups,
    caption,
    failure,
    notice,
    resource: preview,
    destination: filters,
  } = useReadOnlyTransactions(
    pageRead,
    resolved,
    normalizeTransactionFilters({ filterText: filter }),
    { limit },
  );
  const maps = useMemo(() => buildLookupMaps(lookups), [lookups]);
  return (
    <WidgetFrame
      title="Recent activity"
      className="@container flex min-w-0 flex-col gap-3"
      data-testid="entity-overview-transactions"
      data-transaction-detail-restore-target
      data-widget-restore-target={!transactions?.length ? "" : undefined}
      tabIndex={-1}
      trailing={
        ready && !filterReadsNames(filter) ? (
          <Link
            to={previewDestination(filters)}
            className="font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase underline-offset-4 hover:underline"
          >
            View all
          </Link>
        ) : undefined
      }
    >
      {caption ? <TransactionsCaption {...caption} /> : null}
      {notice}
      {preview.filterError ? <p role="alert">{preview.filterError}</p> : null}
      {preview.errorMessage ? (
        <ErrorState
          message={failure ?? "Recent activity could not be loaded."}
          details={preview.errorMessage}
          onRetry={preview.retry}
        />
      ) : null}
      {!transactions &&
      !notice &&
      !preview.errorMessage &&
      !preview.filterError ? (
        config.style === "table" ? (
          <TransactionTableSkeleton rows={limit} />
        ) : (
          <RecentSkeleton limit={limit} />
        )
      ) : null}
      {transactions?.length === 0 ? (
        <Card>
          <CardContent>
            <p className="text-muted-foreground">
              {filter !== undefined
                ? "No transactions match this filter."
                : resolved
                  ? "No activity in this scope yet."
                  : "No activity yet."}
            </p>
          </CardContent>
        </Card>
      ) : null}
      {config.style === "table" ? (
        ready && lookups ? (
          <ReportPreview
            filters={filters}
            widgetId={widgetId}
            lookups={lookups}
            transactions={transactions}
          />
        ) : null
      ) : transactions?.length ? (
        <Card>
          <CardContent>
            <ul>
              {transactions.map((transaction) => (
                <li key={transaction.transaction_id}>
                  <TransactionSummaryLine
                    data-testid="overview-recent-activity-link"
                    maps={maps}
                    to={`/transactions?transaction=${transaction.transaction_id}`}
                    transaction={transaction}
                  />
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      ) : null}
    </WidgetFrame>
  );
};

/** A bound widget without its entity never renders unscoped rows. */
export const TransactionsWidget = ({
  config,
  ...props
}: WidgetProps<TransactionsWidgetConfig>) => {
  const resolved = useBoundScope(props.scope);
  if (isMissingScope(resolved)) return <MissingScopeNotice scope={resolved} />;
  if (props.scope && !resolved) return null;
  // A paged table's rows, selection and pending work belong to one entity.
  const entity = JSON.stringify(resolved);
  if (config.form === "browse")
    return (
      <BrowseTransactionsWidget
        key={entity}
        config={config}
        resolved={resolved}
        {...props}
      />
    );
  if (config.form === "full")
    return (
      <TransactionsBrowserWidget
        key={entity}
        config={config}
        resolved={resolved}
        {...props}
      />
    );
  return <TransactionsPreview config={config} resolved={resolved} {...props} />;
};
