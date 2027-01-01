import {
  Check,
  Close,
  Link,
  Pencil,
  Unlink,
  WarningDiamond,
} from "pixelarticons/react";
import { type ReactNode, useId } from "react";

import type { ProviderBankAccount, ProviderConnection } from "@/api";
import { ActionButton, ActionFailure } from "@/components/action-button";
import { type RowAction, RowActions } from "@/components/row-actions";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import {
  AccountDisplayLabel,
  AmountText,
  FqnPath,
  useLedgerLookupsResource,
} from "@/features/ledger";
import {
  BalanceComparison,
  bankAccountTitle,
  connectionHealthWords,
  loadSkipWords,
} from "@/features/provider-status";
import { cn } from "@/lib/utils";
import {
  formatInstantDateTime,
  formatLocalCivilDate,
  timestampDateValue,
} from "@/utils/date";

import type { PlaidActions } from "./use-plaid-actions";
import {
  connectionErrorWords,
  repairReasonWords,
  waitingReasonWords,
} from "./words";

const healthBadgeClassName: Record<ProviderConnection["health"], string> = {
  healthy: "bg-[var(--color-class-income-bright)] text-foreground",
  needs_repair:
    "bg-[var(--color-class-adjustment-bright)] text-foreground [&>svg]:size-4!",
  not_checked: "bg-[var(--band)] text-foreground",
};

const Fact = ({
  children,
  label,
}: {
  readonly children: ReactNode;
  readonly label: string;
}) => (
  <div className="border-l-2 border-[var(--hairline)] pl-3">
    <dt className="text-muted-foreground font-heading text-xs uppercase">
      {label}
    </dt>
    <dd className="mt-1 font-mono text-sm">{children}</dd>
  </div>
);

const consentText = (connection: ProviderConnection): string => {
  if (connection.consent_expires_at) {
    return formatLocalCivilDate(
      timestampDateValue(connection.consent_expires_at),
    );
  }
  return connection.health === "healthy" ? "No end" : "Not known";
};

const ConnectionFacts = ({
  connection,
}: {
  readonly connection: ProviderConnection;
}) => {
  const { last_error: error, last_load: load, period } = connection;
  return (
    <dl className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <Fact label="Last load">
        {load
          ? formatInstantDateTime(load.finished_at)
          : "Not since Mina started"}
        {load?.skip_reason ? (
          <span className="text-muted-foreground block text-xs">
            Skipped: {loadSkipWords[load.skip_reason]}
          </span>
        ) : null}
      </Fact>
      <Fact label="Days the bank returned">
        {period
          ? `${formatLocalCivilDate(period.from)} – ${formatLocalCivilDate(period.through)}`
          : "Not read from the start yet"}
      </Fact>
      <Fact label="Consent ends">
        <span
          className={cn(
            connection.consent_expiring &&
              "font-semibold text-[var(--color-class-adjustment-ink)]",
          )}
        >
          {consentText(connection)}
        </span>
      </Fact>
      <Fact label="Last error">
        {error ? (
          <>
            {connectionErrorWords[error.kind]}
            <span className="text-muted-foreground block text-xs">
              {formatInstantDateTime(error.occurred_at)}
            </span>
          </>
        ) : (
          "None"
        )}
      </Fact>
    </dl>
  );
};

/** What a person can do with a bank account; the block that owns them runs them. */
export interface BankAccountHandlers {
  readonly onIgnore: (
    bankAccount: ProviderBankAccount,
    opener: HTMLElement,
  ) => void;
  readonly onMap: (
    bankAccount: ProviderBankAccount,
    opener: HTMLElement,
  ) => void;
  readonly onUnlink: (bankAccount: ProviderBankAccount) => void;
}

/** A button keeps its id from state to state, so that focus stays when an action changes the state. */
const bankAccountActions = (
  bankAccount: ProviderBankAccount,
  { onIgnore, onMap, onUnlink }: BankAccountHandlers,
  disabled: boolean,
): readonly RowAction[] => {
  const map = (label: string, icon: ReactNode): RowAction => ({
    disabled,
    icon,
    id: "map",
    label,
    onSelect: (opener) => onMap(bankAccount, opener),
  });
  switch (bankAccount.mapping.state) {
    case "undecided":
      return [
        map("Map", <Link aria-hidden="true" />),
        {
          disabled,
          icon: <Close aria-hidden="true" />,
          id: "stop",
          label: "Do not import",
          onSelect: (opener) => onIgnore(bankAccount, opener),
        },
      ];
    case "do_not_import":
      return [map("Map", <Link aria-hidden="true" />)];
    case "mapped":
      return [
        bankAccount.mapping.waiting_reason
          ? map("Confirm", <Check aria-hidden="true" />)
          : map("Change", <Pencil aria-hidden="true" />),
        {
          disabled,
          icon: <Unlink aria-hidden="true" />,
          id: "stop",
          label: "Unlink",
          onSelect: () => onUnlink(bankAccount),
        },
      ];
  }
};

const MinaAccount = ({
  bankAccount: { mapping },
}: {
  readonly bankAccount: ProviderBankAccount;
}) => {
  const { snapshot } = useLedgerLookupsResource();
  if (mapping.state === "undecided") {
    return <span className="text-muted-foreground">Undecided</span>;
  }
  if (mapping.state === "do_not_import") {
    return <span>Do not import</span>;
  }
  const fqn = mapping.account_name ?? "";
  if (!mapping.waiting_reason) {
    const account = snapshot?.accounts.find(
      ({ account_id: id }) => id === mapping.account_id,
    );
    return (
      <AccountDisplayLabel
        account={account ?? { display_label: fqn, fqn }}
        to={`/accounts/${mapping.account_id}`}
      />
    );
  }
  // A waiting mapping remembers the name of an account that is not there to label it.
  return (
    <span className="grid gap-1">
      <FqnPath value={fqn} />
      <span className="font-sans text-xs text-[var(--color-class-adjustment-ink)]">
        {waitingReasonWords[mapping.waiting_reason]}
      </span>
    </span>
  );
};

/** Mina's side of the comparison: the posted balance, unless the bank's figure is the one with pending records. */
const MinaBalance = ({
  bankAccount: { balance, balance_comparison: comparison },
}: {
  readonly bankAccount: ProviderBankAccount;
}) => {
  if (!balance || !comparison?.posted_balance) return "—";
  const withPending =
    comparison.state === "matches" &&
    comparison.posted_balance !== balance.amount;
  return (
    <>
      <AmountText
        amount={{
          amount: withPending ? balance.amount : comparison.posted_balance,
          currency: balance.currency,
        }}
        positiveSign={false}
        tone="neutral"
      />
      {withPending ? (
        <span className="text-muted-foreground block text-xs">
          with pending records
        </span>
      ) : null}
    </>
  );
};

const headCellClassName = "px-3 py-2 text-left";
// Below the table's width every row stacks its cells, each under its own label.
const cellClassName =
  "col-span-full px-3 py-1 align-top before:text-muted-foreground before:block before:font-heading before:text-xs before:uppercase before:content-[attr(data-label)] @4xl:py-3 @4xl:before:content-none";

const BankAccountRow = ({
  actions,
  bankAccount,
  connection,
  handlers,
  striped,
}: {
  readonly actions: PlaidActions;
  readonly bankAccount: ProviderBankAccount;
  readonly connection: ProviderConnection;
  readonly handlers: BankAccountHandlers;
  readonly striped: boolean;
}) => (
  <tr
    className={cn(
      "grid grid-cols-[minmax(0,1fr)_auto] border-t border-[var(--hairline)] py-2 @4xl:table-row @4xl:py-0",
      striped ? "bg-[var(--band)]" : "bg-card",
    )}
  >
    <td className="min-w-0 px-3 py-1 align-top font-semibold break-words @4xl:py-3">
      {bankAccountTitle(bankAccount)}
    </td>
    <td className={cn(cellClassName, "order-1")} data-label="Type">
      {bankAccount.subtype ?? bankAccount.type}
    </td>
    <td className={cn(cellClassName, "order-1")} data-label="Mina account">
      <MinaAccount bankAccount={bankAccount} />
    </td>
    <td className={cn(cellClassName, "order-1")} data-label="First day">
      {bankAccount.mapping.first_day
        ? formatLocalCivilDate(bankAccount.mapping.first_day)
        : "—"}
    </td>
    <td
      className={cn(cellClassName, "order-1 @4xl:text-right")}
      data-label="Bank’s balance"
    >
      {bankAccount.balance ? (
        <AmountText
          amount={bankAccount.balance}
          positiveSign={false}
          tone="neutral"
        />
      ) : connection.health === "not_checked" ? (
        "Not checked yet"
      ) : (
        "—"
      )}
    </td>
    <td
      className={cn(cellClassName, "order-1 @4xl:text-right")}
      data-label="Mina’s balance"
    >
      <MinaBalance bankAccount={bankAccount} />
      <span className="block text-xs">
        <BalanceComparison bankAccount={bankAccount} />
      </span>
    </td>
    <td className="px-3 py-1 text-right align-top @4xl:py-3">
      <RowActions
        actions={bankAccountActions(bankAccount, handlers, actions.pending)}
      />
    </td>
  </tr>
);

/** One bank connection: its state, its actions, and its bank accounts with what each one feeds. */
export const ConnectionBlock = ({
  actions,
  connection,
  handlers,
  onDisconnect,
  onRepair,
  unavailable,
}: {
  readonly actions: PlaidActions;
  readonly connection: ProviderConnection;
  readonly handlers: BankAccountHandlers;
  readonly onDisconnect: (opener: HTMLElement) => void;
  readonly onRepair: () => void;
  readonly unavailable: string | undefined;
}) => {
  const headingId = useId();
  return (
    <Card
      aria-labelledby={headingId}
      className="@container relative"
      data-testid="plaid-connection"
      role="region"
    >
      <CardHeader className="flex flex-wrap items-center gap-3">
        <h2
          className="font-heading text-base leading-snug font-semibold break-words"
          id={headingId}
        >
          {connection.bank_name}
        </h2>
        <Badge className={healthBadgeClassName[connection.health]}>
          {connection.health === "needs_repair" ? (
            <WarningDiamond aria-hidden="true" />
          ) : null}
          {connectionHealthWords[connection.health]}
        </Badge>
        <div className="ml-auto flex flex-wrap gap-3">
          {connection.repair_reason === "connection_gone" ? null : (
            <ActionButton
              pending={actions.pending}
              unavailable={unavailable}
              onClick={onRepair}
            >
              Repair
            </ActionButton>
          )}
          <ActionButton
            pending={actions.pending}
            unavailable={unavailable}
            onClick={onDisconnect}
          >
            Disconnect
          </ActionButton>
        </div>
      </CardHeader>
      <CardContent className="grid gap-4">
        {connection.repair_reason ? (
          <p className="font-sans text-sm">
            {repairReasonWords[connection.repair_reason]}
          </p>
        ) : null}
        <ActionFailure message={actions.failureAt(connection.handle)} />
        <ConnectionFacts connection={connection} />
      </CardContent>
      <table className="-mb-(--card-spacing) block w-full border-t-2 border-[var(--border-ink)] font-mono text-sm @4xl:table @4xl:table-fixed">
        <thead className="font-heading sr-only bg-[var(--color-class-transfer-bright)] text-xs uppercase @4xl:not-sr-only @4xl:table-header-group">
          <tr>
            <th className={cn(headCellClassName, "w-[20%]")}>Bank account</th>
            <th className={cn(headCellClassName, "w-[10%]")}>Type</th>
            <th className={cn(headCellClassName, "w-[21%]")}>Mina account</th>
            <th className={cn(headCellClassName, "w-[12%]")}>First day</th>
            <th className={cn(headCellClassName, "w-[13%] text-right")}>
              Bank’s balance
            </th>
            <th className={cn(headCellClassName, "text-right")}>
              Mina’s balance
            </th>
            <th className="w-24">
              <span className="sr-only">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody className="block @4xl:table-row-group">
          {connection.bank_accounts.map((bankAccount, index) => (
            <BankAccountRow
              key={bankAccount.handle}
              actions={actions}
              bankAccount={bankAccount}
              connection={connection}
              handlers={handlers}
              striped={index % 2 === 1}
            />
          ))}
        </tbody>
      </table>
    </Card>
  );
};
