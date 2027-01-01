import { Link } from "react-router";

import type { Transaction } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { cn } from "@/lib/utils";

import { AmountText } from "./amount-text";
import {
  displayStatusLabel,
  formatInitiatedDateParts,
  lineDisplayAmounts,
  lineMemo,
  lineStatus,
  type LookupMaps,
  transactionAccountFqnContext,
  transactionClassLabel,
  transactionHasMoreParts,
} from "./format";
import { ClassIcon, isOverdue, RecentStatus } from "./line-icons";
import { MorePartsIndicator, transactionPartsLabel } from "./mixed-sentinel";

const summaryLineLabel = (
  transaction: Transaction,
  maps: LookupMaps,
  memo: string | undefined,
  displayStatus: ReturnType<typeof lineStatus>,
): string =>
  [
    `Class ${transactionClassLabel(transaction.transaction_class)}`,
    displayStatus ? `Status ${displayStatusLabel(displayStatus)}` : undefined,
    isOverdue(displayStatus, transaction.initiated_date)
      ? "Overdue expected transaction"
      : undefined,
    transaction.tombstoned_at ? "Deleted" : undefined,
    `Description ${transaction.display_title}`,
    transactionAccountFqnContext(transaction, maps, {
      includeDisplayTitle: false,
    }),
    memo ? `Memo ${memo}` : undefined,
    transactionHasMoreParts(transaction)
      ? `All parts ${transactionPartsLabel(transaction)}`
      : undefined,
  ]
    .filter((part): part is string => Boolean(part))
    .join(". ");

/** A transaction summary line outside a table, inside a container query parent; a link when it has somewhere to go. */
export const TransactionSummaryLine = ({
  className: ownClassName,
  maps,
  to,
  transaction,
  ...props
}: {
  readonly className?: string;
  readonly "data-testid"?: string;
  readonly maps: LookupMaps;
  readonly to?: string;
  readonly transaction: Transaction;
}) => {
  const memo = lineMemo(transaction);
  const dateParts = formatInitiatedDateParts(transaction.initiated_date);
  const displayStatus = lineStatus(transaction);
  const amounts = lineDisplayAmounts(transaction);
  const hasMoreParts = transactionHasMoreParts(transaction);
  const amountDeemphasized = displayStatus !== undefined;
  const lineInactive =
    displayStatus === "cancelled" || Boolean(transaction.tombstoned_at);
  const className = cn(
    "grid min-h-16 grid-cols-[1.5rem_3rem_3.25rem_minmax(0,1fr)] items-center gap-x-1 gap-y-2 border-t border-[var(--hairline)] px-1 py-3 first:border-t-0 @lg:grid-cols-[1.75rem_4rem_3.25rem_minmax(0,1fr)_auto] @lg:gap-3",
    to &&
      "hover:bg-muted focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2",
    lineInactive && "text-muted-foreground line-through",
    ownClassName,
  );
  const content = (
    <>
      <ClassIcon
        focusable={false}
        transactionClass={transaction.transaction_class}
      />
      <span className="font-mono text-xs">
        <span className="block font-semibold">{dateParts.day}</span>
        <span className="text-muted-foreground block">{dateParts.year}</span>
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
        {hasMoreParts ? <MorePartsIndicator transaction={transaction} /> : null}
      </span>
    </>
  );
  return (
    <Tooltip
      asChild
      label={summaryLineLabel(transaction, maps, memo, displayStatus)}
    >
      {to ? (
        <Link to={to} className={className} {...props}>
          {content}
        </Link>
      ) : (
        <div className={className} {...props}>
          {content}
        </div>
      )}
    </Tooltip>
  );
};
