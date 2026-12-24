import { Reload } from "pixelarticons/react";
import { useMemo } from "react";

import type { Account, AccountBalance } from "@/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  AccountDisplayLabel,
  AmountText,
  ApproximateUsdAmount,
  FqnPath,
  sumDecimalStrings,
} from "@/features/ledger";
import { WidgetFrame } from "@/features/widget-frame";

import {
  refreshUnfilteredAccounts,
  useUnfilteredAccountsResource,
} from "./use-accounts-resource";

const matchesPrefix = (account: Account, prefix: string): boolean =>
  account.fqn === prefix || account.fqn.startsWith(`${prefix}:`);

const GroupPageError = ({
  action,
  message,
}: {
  readonly action?: () => void;
  readonly message: string;
}) => (
  <div
    className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
    role="alert"
  >
    <p className="text-destructive font-semibold">{message}</p>
    {action ? (
      <Button type="button" variant="outline" className="mt-4" onClick={action}>
        <Reload aria-hidden="true" />
        Retry
      </Button>
    ) : null}
  </div>
);

export const GroupSubtotalsSkeleton = () => (
  <Card aria-hidden="true">
    <CardHeader className="grid-cols-[1fr_auto]">
      <div className="space-y-2">
        <Skeleton className="h-5 w-64 max-w-full" />
        <Skeleton className="h-4 w-36 max-w-full" />
      </div>
      <Skeleton className="h-7 w-32 justify-self-end" />
    </CardHeader>
    <CardContent>
      <div className="grid gap-2">
        {Array.from({ length: 3 }).map((_, index) => (
          <Skeleton key={index} className="h-9" />
        ))}
      </div>
    </CardContent>
  </Card>
);

const UnconvertedNote = ({ count }: { readonly count: number }) =>
  count > 0 ? (
    <span className="text-muted-foreground text-xs">{count} unconverted</span>
  ) : null;

const GroupSubtotals = ({
  accountType,
  balances,
  balanceAccounts,
  prefix,
}: {
  readonly accountType: "owned" | "party";
  readonly balances: readonly AccountBalance[];
  readonly balanceAccounts: readonly Account[];
  readonly prefix: string;
}) => {
  const balancesByAccountId = useMemo(() => {
    const grouped = new Map<number, AccountBalance[]>();
    for (const balance of balances) {
      grouped.set(balance.account_id, [
        ...(grouped.get(balance.account_id) ?? []),
        balance,
      ]);
    }
    return grouped;
  }, [balances]);

  const rows = balanceAccounts.flatMap((account) =>
    (balancesByAccountId.get(account.account_id) ?? []).map((balance) => ({
      account,
      balance,
    })),
  );
  const subtotalUsd = sumDecimalStrings(
    rows.map((row) => row.balance.current_balance_usd),
  );
  const unconvertedCount = rows.reduce(
    (count, row) => count + row.balance.unconverted_count,
    0,
  );

  return (
    <Card data-testid="account-group-subtotals">
      <CardHeader className="grid-cols-[1fr_auto]">
        <div className="min-w-0">
          <CardTitle className="font-heading text-base font-bold normal-case">
            <FqnPath value={prefix} />
          </CardTitle>
          <p className="text-muted-foreground text-xs">
            {accountType === "owned" ? "Owned funds" : "Party balances"} ·{" "}
            {balanceAccounts.length} account
            {balanceAccounts.length === 1 ? "" : "s"}
          </p>
        </div>
        <div className="justify-self-end text-right">
          <ApproximateUsdAmount
            amountUsd={subtotalUsd}
            className="font-semibold"
          />
          <div>
            <UnconvertedNote count={unconvertedCount} />
          </div>
        </div>
      </CardHeader>
      <CardContent>
        {rows.length > 0 ? (
          <ul className="divide-y divide-[var(--hairline)]">
            {rows.map((row) => (
              <li
                key={`${row.account.account_id}:${row.balance.currency}`}
                className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 py-2"
                data-testid="account-group-balance-row"
              >
                <AccountDisplayLabel
                  account={row.account}
                  to={`/accounts/${row.account.account_id}`}
                />
                <AmountText
                  amount={{
                    amount: row.balance.current_balance,
                    currency: row.balance.currency,
                  }}
                  chip
                  className="justify-end"
                  positiveSign={false}
                  tone="neutral"
                />
              </li>
            ))}
          </ul>
        ) : (
          <p className="font-body text-muted-foreground text-sm">
            No balance accounts in this group have balances yet.
          </p>
        )}
      </CardContent>
    </Card>
  );
};

export const AccountGroupSummary = ({
  prefix,
}: {
  readonly prefix: string;
}) => {
  const accountsResource = useUnfilteredAccountsResource();
  const matchingAccounts = useMemo(
    () =>
      accountsResource.snapshot?.accounts
        .filter((account) => matchesPrefix(account, prefix))
        .sort((left, right) => left.fqn.localeCompare(right.fqn)) ?? [],
    [accountsResource.snapshot?.accounts, prefix],
  );
  const ownedAccounts = matchingAccounts.filter(
    (account) => account.account_type === "owned",
  );
  const partyAccounts = matchingAccounts.filter(
    (account) => account.account_type === "party",
  );
  const accountIds = new Set(
    matchingAccounts.map((account) => account.account_id),
  );
  const matchingBalances =
    accountsResource.snapshot?.balances.filter((balance) =>
      accountIds.has(balance.account_id),
    ) ?? [];

  return (
    <WidgetFrame
      title={prefix}
      heading={
        <FqnPath
          value={prefix}
          ancestorClassName="text-[var(--frame-muted)]"
          className="normal-case"
          leafClassName="text-[var(--frame-foreground)]"
        />
      }
      className="flex min-w-0 flex-col gap-6"
    >
      {accountsResource.loading && !accountsResource.snapshot ? (
        <GroupSubtotalsSkeleton />
      ) : null}
      {accountsResource.errorMessage ? (
        <GroupPageError
          message="Account group data could not be loaded."
          action={() => {
            void refreshUnfilteredAccounts();
          }}
        />
      ) : null}
      {ownedAccounts.length > 0 || partyAccounts.length > 0 ? (
        <div
          className="roomy-shell:-m-1 roomy-shell:max-h-[calc(40svh-1rem)] roomy-shell:shrink-0 roomy-shell:overflow-auto roomy-shell:p-1 grid auto-rows-max gap-6"
          data-testid="account-group-subtotals-scroll"
        >
          {ownedAccounts.length > 0 ? (
            <GroupSubtotals
              accountType="owned"
              balances={matchingBalances}
              balanceAccounts={ownedAccounts}
              prefix={prefix}
            />
          ) : null}
          {partyAccounts.length > 0 ? (
            <GroupSubtotals
              accountType="party"
              balances={matchingBalances}
              balanceAccounts={partyAccounts}
              prefix={prefix}
            />
          ) : null}
        </div>
      ) : null}
    </WidgetFrame>
  );
};
