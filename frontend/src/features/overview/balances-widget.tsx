import { useId, useMemo } from "react";
import { Link } from "react-router";

import { ErrorState } from "@/components/error-state";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  AccountDisplayLabel,
  AmountText,
  ApproximateBaseAmount,
  sumDecimalStrings,
} from "@/features/ledger";
import type { BalanceRow as BalanceSnapshotRow } from "@/store";

import { UnconvertedNote } from "./unconverted-note";
import { retryBalances, useBalancesResource } from "./use-balances-resource";

interface BalanceGroup {
  readonly accountType: "owned" | "party";
  readonly root: string;
  readonly rows: readonly AccountBalanceRow[];
  readonly subtotalBase: string;
  readonly unconvertedCount: number;
}

interface AccountBalanceRow {
  readonly account: BalanceSnapshotRow["account"];
  readonly balances: readonly BalanceSnapshotRow["balance"][];
}

const displayedBalanceAmount = (
  balance: BalanceSnapshotRow["balance"],
): string => balance.remaining_credit ?? balance.current_balance;

const isZeroAmount = (amount: string): boolean => Number(amount) === 0;

const groupedBalances = (
  rows: readonly BalanceSnapshotRow[],
): readonly BalanceGroup[] => {
  const groups = new Map<string, BalanceSnapshotRow[]>();
  for (const row of rows) {
    const root = row.account.fqn.split(":")[0] ?? row.account.fqn;
    const key = `${row.account.account_type}:${root}`;
    groups.set(key, [...(groups.get(key) ?? []), row]);
  }

  return [...groups.entries()]
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([key, groupRows]) => {
      const [accountType, ...rootParts] = key.split(":");
      const root = rootParts.join(":");
      const rowsByAccountId = new Map<number, AccountBalanceRow>();
      for (const row of groupRows) {
        if (isZeroAmount(displayedBalanceAmount(row.balance))) {
          continue;
        }
        const existing = rowsByAccountId.get(row.account.account_id);
        rowsByAccountId.set(row.account.account_id, {
          account: row.account,
          balances: [...(existing?.balances ?? []), row.balance],
        });
      }
      const rows = [...rowsByAccountId.values()].sort(
        (left, right) =>
          Number(right.account.is_featured) -
            Number(left.account.is_featured) ||
          left.account.fqn.localeCompare(right.account.fqn),
      );

      return {
        accountType: accountType as "owned" | "party",
        root,
        rows,
        subtotalBase: sumDecimalStrings(
          groupRows.map((row) => row.balance.current_balance_base),
        ),
        unconvertedCount: groupRows.reduce(
          (count, row) => count + row.balance.unconverted_count,
          0,
        ),
      };
    })
    .filter(
      (group) =>
        group.rows.length > 0 ||
        !isZeroAmount(group.subtotalBase) ||
        group.unconvertedCount > 0,
    );
};

const partyBalanceLabel = (amount: string): string => {
  if (amount.startsWith("-")) {
    return "Owed by household";
  }
  return /^0(?:\.0+)?$/.test(amount) ? "Settled" : "Owed to household";
};

const BalancesSkeleton = () => (
  <div className="grid gap-4 @4xl:grid-cols-2" aria-label="Loading balances">
    {Array.from({ length: 2 }).map((_, groupIndex) => (
      <Card key={groupIndex} className="@container/balance">
        <CardHeader className="grid-cols-1 @sm/balance:grid-cols-[minmax(0,1fr)_auto]">
          <div className="min-w-0">
            <Skeleton className="h-5 w-28" />
            <Skeleton className="mt-2 h-3 w-20" />
          </div>
          <div className="justify-self-end">
            <Skeleton className="h-5 w-28" />
            <Skeleton className="mt-2 h-3 w-16 justify-self-end" />
          </div>
        </CardHeader>
        <CardContent>
          <ul>
            {Array.from({ length: 3 }).map((_, rowIndex) => (
              <li
                key={rowIndex}
                className="grid min-h-16 grid-cols-1 items-center gap-3 border-t border-[var(--hairline)] py-3 first:border-t-0 @sm/balance:grid-cols-[minmax(0,1fr)_auto]"
              >
                <div className="min-w-0">
                  <Skeleton className="h-5 w-40 max-w-full" />
                </div>
                <div className="flex min-w-0 flex-col items-end gap-1">
                  <Skeleton className="h-4 w-20" />
                  <Skeleton className="h-7 w-28" />
                </div>
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>
    ))}
  </div>
);

const BalanceRow = ({ row }: { readonly row: AccountBalanceRow }) => (
  <li
    data-testid="overview-balance-row"
    className="grid min-h-16 grid-cols-1 items-center gap-3 border-t border-[var(--hairline)] py-3 first:border-t-0 @sm/balance:grid-cols-[minmax(0,1fr)_auto]"
  >
    <div className="flex min-w-0 flex-wrap items-center gap-2">
      <AccountDisplayLabel
        account={row.account}
        to={`/accounts/${row.account.account_id}`}
      />
      {row.account.is_featured ? (
        <Badge variant="secondary" className="text-[10px]">
          Featured
        </Badge>
      ) : null}
    </div>
    <div className="flex min-w-0 flex-col items-end gap-2">
      {row.balances.map((balance) => (
        <div
          key={balance.currency}
          className="flex max-w-full min-w-0 flex-col items-end gap-1"
        >
          <p className="text-muted-foreground font-mono text-xs">
            {balance.currency}
            {balance.remaining_credit !== undefined ? (
              <>
                <span aria-hidden="true"> · </span>
                Remaining credit
              </>
            ) : row.account.account_type === "party" ? (
              <>
                <span aria-hidden="true"> · </span>
                {partyBalanceLabel(balance.current_balance)}
              </>
            ) : null}
          </p>
          <AmountText
            amount={{
              amount: displayedBalanceAmount(balance),
              currency: balance.currency,
            }}
            chip
            wrap
            positiveSign={false}
            tone="neutral"
          />
        </div>
      ))}
    </div>
  </li>
);

const BalanceGroups = ({
  groups,
}: {
  readonly groups: readonly BalanceGroup[];
}) => {
  if (groups.length === 0) {
    return (
      <Card>
        <CardContent>
          <p className="text-muted-foreground">
            No active balance accounts yet.
          </p>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="grid gap-4 @4xl:grid-cols-2">
      {groups.map((group) => (
        <Card
          key={`${group.accountType}:${group.root}`}
          className="@container/balance"
          data-testid="overview-balance-group"
        >
          <CardHeader className="grid-cols-1 @sm/balance:grid-cols-[minmax(0,1fr)_auto]">
            <div className="min-w-0">
              <CardTitle className="font-heading text-base font-bold wrap-anywhere uppercase">
                <Link
                  to={`/accounts/group?prefix=${encodeURIComponent(group.root)}`}
                  className="focus-visible:outline-ring hover:underline focus-visible:outline-2 focus-visible:outline-offset-2"
                >
                  {group.root}
                </Link>
              </CardTitle>
              <p className="text-muted-foreground text-xs">
                {group.accountType === "owned"
                  ? "Owned funds"
                  : "Party balances"}{" "}
                · {group.rows.length} account
                {group.rows.length === 1 ? "" : "s"}
              </p>
            </div>
            <div className="justify-self-end text-right">
              <ApproximateBaseAmount
                amountBase={group.subtotalBase}
                className="font-semibold"
              />
              {group.accountType === "party" ? (
                <p className="text-muted-foreground text-xs">
                  {group.unconvertedCount > 0
                    ? "Direction unavailable"
                    : partyBalanceLabel(group.subtotalBase)}
                </p>
              ) : null}
              <div>
                <UnconvertedNote count={group.unconvertedCount} />
              </div>
            </div>
          </CardHeader>
          <CardContent>
            <ul>
              {group.rows.map((row) => (
                <BalanceRow key={row.account.account_id} row={row} />
              ))}
            </ul>
          </CardContent>
        </Card>
      ))}
    </div>
  );
};

/** The `balances` kind: owned and party balances grouped by account type and FQN root. */
export const BalancesWidget = () => {
  const titleId = useId();
  const balances = useBalancesResource();
  const snapshot = balances.snapshot;
  const groups = useMemo(
    () => groupedBalances(snapshot?.balanceRows ?? []),
    [snapshot?.balanceRows],
  );

  return (
    <section
      className="@container flex min-w-0 flex-col gap-3"
      aria-labelledby={titleId}
    >
      <h2
        id={titleId}
        className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase"
      >
        Balances
      </h2>
      {balances.errorMessage ? (
        <ErrorState
          message="Balances could not be loaded."
          details={balances.errorMessage}
          onRetry={() => void retryBalances()}
        />
      ) : null}
      {snapshot ? (
        <BalanceGroups groups={groups} />
      ) : balances.errorMessage ? null : (
        <BalancesSkeleton />
      )}
    </section>
  );
};
