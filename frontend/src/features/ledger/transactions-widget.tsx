import { useMemo } from "react";
import { Link } from "react-router";

import type {
  Transaction,
  TransactionsPreviewWidgetConfig,
  TransactionsWidgetConfig,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { Tooltip } from "@/components/tooltip";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useFilterVariable } from "@/features/page-names";
import {
  isMissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type {
  PageRead,
  ResolvedScope,
  WidgetProps,
} from "@/models/page-definition";
import {
  filterReadsNames,
  namedFilterVariable,
  normalizeTransactionFilters,
} from "@/models/transaction-filters";

import { AmountText } from "./amount-text";
import { BrowseTransactionsWidget } from "./browse-transactions-widget";
import {
  buildLookupMaps,
  displayStatusLabel,
  formatInitiatedDateParts,
  lineDisplayAmounts,
  lineMemo,
  lineStatus,
  transactionAccountFqnContext,
  transactionClassLabel,
  transactionHasMoreParts,
} from "./format";
import { ClassIcon, isOverdue, RecentStatus } from "./line-icons";
import { MorePartsIndicator, transactionPartsLabel } from "./mixed-sentinel";
import {
  previewDestination,
  ReportPreview,
  TransactionsCaption,
  useReadOnlyTransactions,
} from "./report-preview";
import { TransactionTableSkeleton } from "./transaction-browser";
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

const recentActivityTooltipLabel = (
  transaction: Transaction,
  accountFqnContext: string,
  memo: string | undefined,
  displayStatus: ReturnType<typeof lineStatus>,
): string =>
  [
    `Class ${transactionClassLabel(transaction.transaction_class)}`,
    displayStatus ? `Status ${displayStatusLabel(displayStatus)}` : undefined,
    isOverdue(displayStatus, transaction.initiated_date)
      ? "Overdue expected transaction"
      : undefined,
    `Description ${transaction.display_title}`,
    accountFqnContext,
    memo ? `Memo ${memo}` : undefined,
    transactionHasMoreParts(transaction)
      ? `All parts ${transactionPartsLabel(transaction)}`
      : undefined,
  ]
    .filter((part): part is string => Boolean(part))
    .join(". ");

const RecentActivityLine = ({
  accountFqnContext,
  transaction,
}: {
  readonly accountFqnContext: string;
  readonly transaction: Transaction;
}) => {
  const memo = lineMemo(transaction);
  const dateParts = formatInitiatedDateParts(transaction.initiated_date);
  const displayStatus = lineStatus(transaction);
  const amounts = lineDisplayAmounts(transaction);
  const hasMoreParts = transactionHasMoreParts(transaction);
  const amountDeemphasized = displayStatus !== undefined;
  const lineInactive = displayStatus === "cancelled";

  return (
    <li>
      <Tooltip
        asChild
        label={recentActivityTooltipLabel(
          transaction,
          accountFqnContext,
          memo,
          displayStatus,
        )}
      >
        <Link
          to={`/transactions?transaction=${transaction.transaction_id}`}
          data-testid="overview-recent-activity-link"
          className={cn(
            "grid min-h-16 grid-cols-[1.5rem_3rem_3.25rem_minmax(0,1fr)] items-center gap-x-1 gap-y-2 border-t border-[var(--hairline)] px-1 py-3 first:border-t-0 @lg:grid-cols-[1.75rem_4rem_3.25rem_minmax(0,1fr)_auto] @lg:gap-3",
            "hover:bg-muted focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2",
            lineInactive && "text-muted-foreground line-through",
          )}
        >
          <ClassIcon
            focusable={false}
            transactionClass={transaction.transaction_class}
          />
          <span className="font-mono text-xs">
            <span className="block font-semibold">{dateParts.day}</span>
            <span className="text-muted-foreground block">
              {dateParts.year}
            </span>
          </span>
          <span className="flex items-center gap-1">
            {displayStatus ? (
              <RecentStatus
                date={transaction.initiated_date}
                status={displayStatus}
              />
            ) : null}
          </span>
          <span className="col-span-full row-start-2 flex min-w-0 items-baseline gap-2 @lg:col-auto @lg:row-auto @lg:block">
            <span className="block truncate font-mono text-sm font-semibold">
              {transaction.display_title}
            </span>
            {memo ? (
              <Tooltip focusable={false} label={memo} className="block min-w-0">
                <span className="text-muted-foreground block truncate text-xs">
                  {memo}
                </span>
              </Tooltip>
            ) : null}
          </span>
          <span className="col-start-4 row-start-1 flex min-w-0 justify-end gap-1 @lg:col-auto @lg:row-auto @lg:max-w-56">
            <span className="flex min-w-0 flex-wrap justify-end gap-1 empty:hidden">
              {amounts.map((amount, index) => (
                <AmountText
                  key={`${amount.currency}:${amount.amount}:${index}`}
                  amount={amount}
                  chip
                  wrap
                  className={cn(
                    "max-w-full min-w-0",
                    amountDeemphasized && "text-muted-foreground bg-card",
                  )}
                  positiveSign={
                    transaction.transaction_class !== "transfer" &&
                    transaction.transaction_class !== "currency_exchange"
                  }
                  tone="neutral"
                />
              ))}
            </span>
            {hasMoreParts ? (
              <MorePartsIndicator transaction={transaction} />
            ) : null}
          </span>
        </Link>
      </Tooltip>
    </li>
  );
};

const TransactionsPreview = ({
  config,
  pageRead,
  resolved,
  widgetId,
}: WidgetProps<TransactionsPreviewWidgetConfig> & {
  readonly resolved?: ResolvedScope;
}) => {
  const { filter, limit } = config;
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
      {!transactions || !lookups ? (
        notice ||
        preview.errorMessage ||
        preview.filterError ? null : config.style === "table" ? (
          <TransactionTableSkeleton rows={limit} />
        ) : (
          <RecentSkeleton limit={limit} />
        )
      ) : (
        <>
          {!transactions.length ? (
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
            <ReportPreview
              filters={filters}
              widgetId={widgetId}
              lookups={lookups}
              transactions={transactions}
            />
          ) : transactions.length ? (
            <Card>
              <CardContent>
                <ul>
                  {transactions.map((transaction) => (
                    <RecentActivityLine
                      key={transaction.transaction_id}
                      accountFqnContext={transactionAccountFqnContext(
                        transaction,
                        maps,
                        { includeDisplayTitle: false },
                      )}
                      transaction={transaction}
                    />
                  ))}
                </ul>
              </CardContent>
            </Card>
          ) : null}
        </>
      )}
    </WidgetFrame>
  );
};

/** A list that names a filter variable holds that variable's expression where its own would be. */
const useWrittenFilter = (
  config: TransactionsWidgetConfig,
  pageRead: PageRead,
): TransactionsWidgetConfig => {
  const expression = useFilterVariable(
    pageRead,
    namedFilterVariable(config.filter),
  )?.expression;
  return useMemo(
    () =>
      expression === undefined ? config : { ...config, filter: expression },
    [config, expression],
  );
};

/** A bound widget without its entity never renders unscoped rows. */
export const TransactionsWidget = ({
  config: written,
  ...props
}: WidgetProps<TransactionsWidgetConfig>) => {
  const config = useWrittenFilter(written, props.pageRead);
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
