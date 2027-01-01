import { Link } from "react-router";

import type { ProviderBankAccount, ProviderConnection } from "@/api";
import { AmountText } from "@/features/ledger";
import {
  BalanceComparison,
  bankAccountTitle,
  connectionHealthWords,
  useProviderStatus,
} from "@/features/provider-status";
import { formatInstantDateTime } from "@/utils/date";

const BankFeedState = ({
  bankAccount,
  connection,
}: {
  readonly bankAccount: ProviderBankAccount;
  readonly connection: ProviderConnection;
}) => {
  if (connection.health !== "healthy") {
    return (
      <p
        className={
          connection.health === "needs_repair"
            ? "font-semibold text-[var(--color-class-adjustment-ink)]"
            : "text-muted-foreground"
        }
      >
        {connectionHealthWords[connection.health]}
      </p>
    );
  }
  const { balance } = bankAccount;
  return (
    <dl className="grid grid-cols-[minmax(0,1fr)_minmax(0,max-content)] gap-1 sm:gap-x-3 sm:gap-y-2">
      <dt className="text-muted-foreground">Last load</dt>
      <dd className="text-right">
        {connection.last_load
          ? formatInstantDateTime(connection.last_load.finished_at)
          : "Not since Mina started"}
      </dd>
      {balance ? (
        <>
          <dt className="text-muted-foreground">Bank’s balance</dt>
          <dd className="text-right">
            <AmountText amount={balance} positiveSign={false} tone="neutral" />
            <span className="text-muted-foreground block text-xs">
              {formatInstantDateTime(balance.read_at)}
            </span>
          </dd>
        </>
      ) : null}
      <dd className="col-span-2 text-right font-semibold">
        <BalanceComparison bankAccount={bankAccount} />
      </dd>
    </dl>
  );
};

/** The state of the bank account that feeds an account; nothing when none does. */
export const BankFeed = ({ accountId }: { readonly accountId: number }) => {
  const status = useProviderStatus();
  for (const connection of status?.connections ?? []) {
    const bankAccount = connection.bank_accounts.find(
      ({ mapping }) =>
        mapping.account_id === accountId && mapping.waiting_reason === null,
    );
    if (!bankAccount) continue;
    return (
      <div
        className="border-2 border-[var(--border-ink)] bg-[var(--band)] p-1 sm:p-3"
        data-testid="account-bank-feed"
      >
        <p className="font-heading text-xs font-semibold uppercase">
          Bank feed
        </p>
        <div className="mt-1 space-y-1 font-mono text-xs sm:mt-3 sm:space-y-2 sm:text-sm">
          <Link
            className="focus-visible:outline-ring block underline underline-offset-4 focus-visible:outline-2 focus-visible:outline-offset-2"
            to="/settings?tab=plaid"
          >
            {bankAccountTitle({
              last_digits: bankAccount.last_digits,
              name: connection.bank_name,
            })}
          </Link>
          <BankFeedState bankAccount={bankAccount} connection={connection} />
        </div>
      </div>
    );
  }
  return null;
};
