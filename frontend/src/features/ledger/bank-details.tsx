import type { ImportDetails, Transaction } from "@/api";
import {
  formatInstantDateTime,
  formatInstantTimestamp,
  formatLocalCivilDate,
} from "@/utils/date";

import { AccountDisplayLabel } from "./account-display-label";
import { AmountText } from "./amount-text";
import { bankLines } from "./bank-line";
import { type LookupMaps, settlementStatusLabel } from "./format";

const bankDay = (date: string, at: string | null): string =>
  at ? formatInstantTimestamp(at) : formatLocalCivilDate(date);

const rows = (
  details: ImportDetails,
): readonly (readonly [label: string, value: string])[] => {
  const settled = settlementStatusLabel(details.status);
  return [
    ["Description", details.description ?? "—"],
    ["Merchant", details.merchant_name ?? "—"],
    ["Category", details.bank_category ?? "—"],
    ["State", settled],
    ...(details.authorized_date
      ? ([
          [
            "Authorized",
            bankDay(details.authorized_date, details.authorized_at),
          ],
        ] as const)
      : []),
    [
      details.status === "posted" ? "Posted" : "Bank day",
      bankDay(details.bank_date, details.bank_date_at),
    ],
    ...(details.bank_deleted_at
      ? ([
          ["Taken back", formatInstantDateTime(details.bank_deleted_at)],
        ] as const)
      : []),
  ];
};

/** What the bank last said about each bank line of a transaction, read-only. */
export const BankDetails = ({
  maps,
  transaction,
}: {
  readonly maps: LookupMaps;
  readonly transaction: Transaction;
}) => (
  <section
    aria-labelledby="transaction-detail-bank"
    className="space-y-3"
    data-testid="transaction-bank-details"
  >
    <h3
      id="transaction-detail-bank"
      className="font-heading text-sm font-semibold uppercase"
    >
      Bank details
    </h3>
    {bankLines(transaction).map((record, _, lines) => {
      const details = record.import_details;
      const account =
        lines.length > 1 ? maps.accountsById.get(record.account_id) : undefined;
      return (
        <dl
          key={record.record_id}
          className="grid gap-x-3 gap-y-1 border-2 border-[var(--border-ink)] p-3 text-sm sm:grid-cols-[max-content_minmax(0,1fr)]"
        >
          {account ? (
            <div className="contents">
              <dt className="text-muted-foreground">Account</dt>
              <dd className="min-w-0">
                <AccountDisplayLabel account={account} />
              </dd>
            </div>
          ) : null}
          {rows(details).map(([label, value]) => (
            <div key={label} className="contents">
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="min-w-0 wrap-anywhere">{value}</dd>
            </div>
          ))}
          {details.amount !== record.amount ||
          details.currency !== record.currency ? (
            <div className="contents">
              <dt className="text-muted-foreground">Bank amount</dt>
              <dd>
                <AmountText amount={details} tone="neutral" />
              </dd>
            </div>
          ) : null}
        </dl>
      );
    })}
  </section>
);
