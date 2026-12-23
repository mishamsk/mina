import { createContext, useContext, useId, useMemo } from "react";
import { Link } from "react-router";

import type { HouseholdFlowEntityResponse, Member, Transaction } from "@/api";
import { ErrorState } from "@/components/error-state";
import { Tooltip } from "@/components/tooltip";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  isMissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { cn } from "@/lib/utils";
import type {
  ResolvedScope,
  TransactionsPreviewConfig,
  TransactionsWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import { transactionFilterScopeTerm } from "@/models/transaction-filters";

import { AmountText } from "./amount-text";
import {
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
import { MemberTransactions } from "./member-transactions";
import { MorePartsIndicator, transactionPartsLabel } from "./mixed-sentinel";
import { ReportPreview } from "./report-preview";
import { TransactionsBrowserWidget } from "./transactions-browser-widget";
import {
  retryTransactionPreview,
  transactionPreviewParams,
  useTransactionPreviewResource,
} from "./use-transaction-preview-resource";
import { useLedgerLookupsResource } from "./use-transactions-resource";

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

/** The scope's current name from the shared lookups, falling back to its ID, or its group path. */
const useScopeLabel = (scope: ResolvedScope | undefined): string => {
  const lookups = useLedgerLookupsResource(scope?.scope_kind === "leaf");
  if (!scope) return "";
  if (scope.scope_kind === "group") return scope.path;
  const snapshot = lookups.snapshot;
  const id = scope.id;
  const name =
    scope.entity_kind === "account"
      ? snapshot?.accounts.find((account) => account.account_id === id)?.fqn
      : scope.entity_kind === "category"
        ? snapshot?.categories.find((category) => category.category_id === id)
            ?.fqn
        : scope.entity_kind === "tag"
          ? snapshot?.tags.find((tag) => tag.tag_id === id)?.fqn
          : snapshot?.members.find((member) => member.member_id === id)?.name;
  return name ?? `#${id}`;
};

/**
 * The preview form lists the newest lines compactly, linking into Transactions. A resolved scope narrows the
 * configured filter, and View all carries both.
 */
const TransactionsPreview = ({
  config,
  pageId,
  resolved,
  widgetId,
}: WidgetProps<TransactionsPreviewConfig> & {
  readonly resolved?: ResolvedScope;
}) => {
  const { filter, limit } = config;
  const titleId = useId();
  const params = transactionPreviewParams(config, resolved);
  const preview = useTransactionPreviewResource(params, pageId, widgetId);
  const scopeLabel = useScopeLabel(resolved);
  const scopeTerm = resolved && transactionFilterScopeTerm(resolved);
  const viewAllFilter =
    scopeTerm === undefined || filter === undefined
      ? (scopeTerm ?? filter)
      : `${scopeTerm} and (${filter})`;
  const snapshot = preview.snapshot;
  const accountsById = useMemo(
    () =>
      new Map(
        snapshot?.accounts.map((account) => [account.account_id, account]) ??
          [],
      ),
    [snapshot?.accounts],
  );

  return (
    <section
      className="@container flex min-w-0 flex-col gap-3"
      aria-labelledby={titleId}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2
          id={titleId}
          className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase"
        >
          Recent activity
        </h2>
        <Link
          to={
            viewAllFilter === undefined
              ? "/transactions"
              : `/transactions?${new URLSearchParams({ filter: viewAllFilter }).toString()}`
          }
          className="font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase underline-offset-4 hover:underline"
        >
          View all
        </Link>
      </div>
      {resolved || filter !== undefined ? (
        <p
          className="min-w-0 text-xs break-words text-[var(--frame-muted)]"
          data-testid="transactions-preview-scope"
        >
          Newest {limit}
          {resolved ? (
            <>
              {" "}
              for {resolved.entity_kind}
              {resolved.scope_kind === "group" ? " group" : ""}{" "}
              <code className="font-mono wrap-anywhere whitespace-pre-wrap text-[var(--frame-foreground)]">
                {scopeLabel}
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
      {preview.errorMessage ? (
        <ErrorState
          message="Recent activity could not be loaded."
          details={preview.errorMessage}
          onRetry={() => void retryTransactionPreview(params)}
        />
      ) : null}
      {snapshot ? (
        <Card>
          <CardContent>
            {snapshot.transactions.length > 0 ? (
              <ul>
                {snapshot.transactions.map((transaction) => (
                  <RecentActivityLine
                    key={transaction.transaction_id}
                    accountFqnContext={transactionAccountFqnContext(
                      transaction,
                      { accountsById },
                      { includeDisplayTitle: false },
                    )}
                    transaction={transaction}
                  />
                ))}
              </ul>
            ) : (
              <p className="text-muted-foreground">
                {filter !== undefined
                  ? "No transactions match this filter."
                  : resolved
                    ? "No activity in this scope yet."
                    : "No activity yet."}
              </p>
            )}
          </CardContent>
        </Card>
      ) : preview.errorMessage ? null : (
        <RecentSkeleton limit={limit} />
      )}
    </section>
  );
};

export const MemberScopeContext = createContext<Member | undefined>(undefined);
export const ReportPreviewContext = createContext<
  HouseholdFlowEntityResponse | undefined
>(undefined);

/** A preview whose URL input is missing keeps its heading and shows only the notice naming that input. */
const MissingScopePreview = ({
  scope,
}: {
  readonly scope: Parameters<typeof MissingScopeNotice>[0]["scope"];
}) => {
  const titleId = useId();
  return (
    <section className="flex min-w-0 flex-col gap-3" aria-labelledby={titleId}>
      <h2
        id={titleId}
        className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase"
      >
        Recent activity
      </h2>
      <MissingScopeNotice scope={scope} />
    </section>
  );
};

/**
 * The `transactions` kind; mounts only the configured form and its data. A preview whose binding resolves to an
 * entity, fixed or from the page address, its own or the page scope it inherits, loads its own narrowed rows; one
 * missing its URL input shows a notice instead. Other `shell` widgets read the route's member or report. A bound
 * widget without its entity never renders unscoped rows.
 */
export const TransactionsWidget = ({
  config,
  ...props
}: WidgetProps<TransactionsWidgetConfig>) => {
  const member = useContext(MemberScopeContext);
  const report = useContext(ReportPreviewContext);
  const resolved = useBoundScope(props.scope);
  const inherited = props.scope?.source === "shell";
  if (config.form === "full") {
    if (!inherited)
      return <TransactionsBrowserWidget config={config} {...props} />;
    return member ? (
      <MemberTransactions
        widgetId={props.widgetId}
        config={config}
        member={member}
      />
    ) : null;
  }
  if (isMissingScope(resolved)) return <MissingScopePreview scope={resolved} />;
  if (!props.scope || resolved)
    return (
      <TransactionsPreview config={config} resolved={resolved} {...props} />
    );
  return inherited && report ? (
    <ReportPreview
      report={report}
      limit={config.limit}
      widgetId={props.widgetId}
    />
  ) : null;
};
