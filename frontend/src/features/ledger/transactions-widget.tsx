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
import {
  isMissingScope,
  type MissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { ResolvedScope, WidgetProps } from "@/models/page-definition";
import {
  addRequiredTransactionFilterMembership,
  normalizeTransactionFilters,
} from "@/models/transaction-filters";

import { AmountText } from "./amount-text";
import { useEntryRows } from "./entry-launch-context";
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
import { previewDestination, ReportPreview } from "./report-preview";
import { scopeEntity } from "./scope-title";
import { TransactionsBrowserWidget } from "./transactions-browser-widget";
import { useTransactionPreviewResource } from "./use-transaction-preview-resource";
import {
  refreshLedgerLookups,
  useLedgerLookupsResource,
} from "./use-transactions-resource";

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
  resolved,
  widgetId,
}: WidgetProps<TransactionsPreviewWidgetConfig> & {
  readonly resolved?: ResolvedScope | MissingScope;
}) => {
  const { filter, limit } = config;
  const missing = isMissingScope(resolved);
  const scope = missing ? undefined : resolved;
  const lookups = useLedgerLookupsResource(!missing);
  const entity = scopeEntity(scope, lookups.snapshot);
  const ready = !missing && (!scope || Boolean(entity));
  const preview = useTransactionPreviewResource(config, scope, ready);
  const transactions =
    ready && lookups.snapshot ? preview.transactions : undefined;
  useEntryRows(transactions);
  const maps = useMemo(
    () => buildLookupMaps(lookups.snapshot),
    [lookups.snapshot],
  );
  const configured = normalizeTransactionFilters({ filterText: filter });
  const filters =
    scope && entity
      ? addRequiredTransactionFilterMembership(
          configured,
          scope.entity_kind,
          entity.name,
          false,
          scope.scope_kind === "group",
        )
      : configured;

  return (
    <WidgetFrame
      title="Recent activity"
      className="@container flex min-w-0 flex-col gap-3"
      data-testid="entity-overview-transactions"
      data-transaction-detail-restore-target
      data-widget-restore-target={!transactions?.length ? "" : undefined}
      tabIndex={-1}
      trailing={
        ready ? (
          <Link
            to={previewDestination(filters)}
            className="font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase underline-offset-4 hover:underline"
          >
            View all
          </Link>
        ) : undefined
      }
    >
      {ready && (scope || filter !== undefined) ? (
        <p
          className="min-w-0 text-xs break-words text-[var(--frame-muted)]"
          data-testid="transactions-preview-scope"
        >
          Newest {limit}
          {scope ? (
            <>
              {" "}
              for {scope.entity_kind}
              {scope.scope_kind === "group" ? " group" : ""}{" "}
              <code className="font-mono wrap-anywhere whitespace-pre-wrap text-[var(--frame-foreground)]">
                {entity?.name}
              </code>
            </>
          ) : null}
          {filter === undefined ? null : (
            <>
              {" "}
              matching{" "}
              <code className="font-mono wrap-anywhere whitespace-pre-wrap text-[var(--frame-foreground)]">
                {filter}
              </code>
            </>
          )}
        </p>
      ) : null}
      {missing ? (
        <MissingScopeNotice scope={resolved} />
      ) : (
        <>
          {lookups.errorMessage ? (
            <ErrorState
              message="Ledger lookups could not be loaded."
              details={lookups.errorMessage}
              onRetry={() => void refreshLedgerLookups()}
            />
          ) : null}
          {preview.errorMessage ? (
            <ErrorState
              message="Recent activity could not be loaded."
              details={preview.errorMessage}
              onRetry={preview.retry}
            />
          ) : null}
          {scope && lookups.snapshot && !entity && !lookups.errorMessage ? (
            <p
              className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
              role="status"
            >
              {scope.entity_kind[0]!.toUpperCase() + scope.entity_kind.slice(1)}{" "}
              not found. It may have been deleted.
            </p>
          ) : !transactions || !lookups.snapshot ? (
            lookups.errorMessage || preview.errorMessage ? null : (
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
                        : scope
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
                  lookups={lookups.snapshot}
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
        </>
      )}
    </WidgetFrame>
  );
};

/** A bound widget without its entity never renders unscoped rows. */
export const TransactionsWidget = ({
  config,
  ...props
}: WidgetProps<TransactionsWidgetConfig>) => {
  const resolved = useBoundScope(props.scope);
  if (config.form === "browse") return null;
  if (config.form === "full") {
    const memberId =
      resolved &&
      !isMissingScope(resolved) &&
      resolved.entity_kind === "member" &&
      resolved.scope_kind === "leaf"
        ? resolved.id
        : undefined;
    return props.scope && memberId === undefined ? null : (
      <TransactionsBrowserWidget
        config={config}
        memberId={memberId}
        pageId={props.pageId}
        widgetId={props.widgetId}
      />
    );
  }
  return !props.scope || resolved ? (
    <TransactionsPreview config={config} resolved={resolved} {...props} />
  ) : null;
};
