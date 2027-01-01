import type { ProviderBankAccount } from "@/api";
import { AmountText } from "@/features/ledger";

/** How the bank's balance compares with the balance of the Mina account it feeds; nothing when it feeds none. */
export const BalanceComparison = ({
  bankAccount: { balance, balance_comparison: comparison },
}: {
  readonly bankAccount: ProviderBankAccount;
}) => {
  if (!comparison) return null;
  if (comparison.state === "matches") {
    return <span className="text-[var(--color-money-in)]">Matches</span>;
  }
  if (!balance || !comparison.difference) {
    return <span className="text-muted-foreground">Not compared</span>;
  }
  return (
    <span className="inline-flex flex-wrap items-baseline justify-end gap-x-1 text-[var(--color-class-adjustment-ink)]">
      Differs by
      <AmountText
        amount={{ amount: comparison.difference, currency: balance.currency }}
        positiveSign={false}
        tone="neutral"
      />
    </span>
  );
};
