import type { ImportDetails, JournalRecord, Transaction } from "@/api";

import type { LookupMaps } from "./format";

const suspenseAccountFqn = "system:suspense";

type BankLine = JournalRecord & { readonly import_details: ImportDetails };

/** The records of a transaction that the bank reported. */
export const bankLines = (transaction: Transaction): readonly BankLine[] =>
  transaction.records.filter(
    (record): record is BankLine => record.import_details !== undefined,
  );

/** What the bank calls a record it reported. */
export const bankLineName = ({
  import_details: details,
}: JournalRecord): string | undefined =>
  details?.merchant_name ?? details?.description ?? undefined;

export const isSuspenseAccount = (
  accountId: number,
  maps: Pick<LookupMaps, "accountsById">,
): boolean => maps.accountsById.get(accountId)?.fqn === suspenseAccountFqn;

/** How the review list settles a transaction: by its suggested category, or as it is once it is categorized. */
export const bankLineAction = (
  transaction: Transaction,
  maps: LookupMaps,
): "accept" | "confirm" | undefined => {
  if (transaction.lifecycle_status !== "active") return undefined;
  if (
    transaction.category_suggestion &&
    transaction.records.some((record) =>
      isSuspenseAccount(record.account_id, maps),
    )
  )
    return "accept";
  const waits = bankLines(transaction).some(
    (record) => record.reconciliation_status === "unreconciled",
  );
  // An account the lookups do not hold yet may be the suspense one.
  const categorized = transaction.records.every(
    (record) =>
      maps.accountsById.has(record.account_id) &&
      !isSuspenseAccount(record.account_id, maps),
  );
  return waits && categorized ? "confirm" : undefined;
};
