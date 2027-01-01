import type {
  JournalRecord,
  MatchLink,
  MatchLinkBasis,
  MatchLinkKind,
  MatchLinkSkipReason,
  Transaction,
} from "@/api";
import { formatDecimalAmount } from "@/features/ledger";
import { currencyDisplayMarker } from "@/utils/currency";

export const kindWords: Record<MatchLinkKind, string> = {
  expected_bill: "Pays an expected bill",
  possible_duplicate: "Possible duplicate",
  transfer: "Other half of a transfer",
  typed_entry: "Matches an entry",
};

const basisWords: Record<MatchLinkBasis, string | undefined> = {
  bank_deleted: "The bank took the earlier line back",
  by_hand: "Linked by hand",
  close_amount: undefined,
  equal_amount: undefined,
  left_out: "The bank no longer lists the earlier line",
};

/** Why an approval left a link out, as the rest of a sentence. */
export const skipWords: Record<MatchLinkSkipReason, string> = {
  needs_own_request: "it is approved one at a time",
  no_longer_matches: "its records no longer match",
  not_exact: "it is not exact",
  not_plain_import: "the bank line carries work that would be discarded",
  not_proposed: "it is no longer proposed",
  pending: "the bank line is still pending",
};

/** What stays in the books when an approved link of the kind is split apart. */
export const splitWords: Record<MatchLinkKind, string> = {
  expected_bill:
    "The bill stays confirmed and keeps everything it has now, its amount included. The bank line comes back as its own transaction, and both then count.",
  possible_duplicate:
    "Each record gets its own bank details back. A line the bank had deleted is deleted again.",
  transfer:
    "The transfer becomes two transactions, one for each bank line, which wait for a category again. A difference between the two goes with them.",
  typed_entry:
    "The entry keeps everything it has now, its amount included. The bank line comes back as its own transaction, and both then count.",
};

const findRecord = (
  transaction: Transaction,
  recordId: number,
): JournalRecord | undefined =>
  transaction.records.find((record) => record.record_id === recordId);

const amountWords = ({ amount, currency }: JournalRecord): string =>
  `${formatDecimalAmount(amount.replace("-", ""), currency, { positiveSign: false })} ${currencyDisplayMarker(currency)}`;

const sameSize = (one: JournalRecord, other: JournalRecord): boolean =>
  one.currency === other.currency &&
  one.amount.replace("-", "") === other.amount.replace("-", "");

/** What a proposed pair rests on, beside its kind. */
export const fitWords = (link: MatchLink): readonly string[] => {
  const basis = basisWords[link.basis];
  const notes = basis ? [basis] : [];
  if (link.is_exact) return ["Exact", ...notes];
  const one = findRecord(link.transaction, link.record_id);
  const other = findRecord(link.other_transaction, link.other_record_id);
  if (one && other && !sameSize(one, other))
    return [
      `Amounts differ: ${amountWords(one)} and ${amountWords(other)}`,
      ...notes,
    ];
  return link.basis === "by_hand"
    ? notes
    : ["Another record could match too", ...notes];
};
