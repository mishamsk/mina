import type {
  ProviderConnectionErrorKind,
  ProviderConnectionRepairReason,
  ProviderFirstDayBasis,
  ProviderMappingWaitingReason,
  ProviderSignInState,
} from "@/api";

export const repairReasonWords: Record<ProviderConnectionRepairReason, string> =
  {
    connection_gone:
      "Plaid no longer knows this connection. Disconnect it, then connect the bank again.",
    sign_in_required:
      "The bank asks for a new sign-in. Loads skip this connection until you repair it.",
  };

export const connectionErrorWords: Record<ProviderConnectionErrorKind, string> =
  {
    bank_unavailable: "Plaid could not reach the bank",
    not_configured: "Plaid did not accept its keys",
    try_later: "Plaid asked to try later",
  };

export const waitingReasonWords: Record<ProviderMappingWaitingReason, string> =
  {
    account_gone: "This Mina account is gone. Nothing loads until you confirm.",
    other_account:
      "This Mina account was created again since. Nothing loads until you confirm.",
  };

export const firstDayBasisWords: Record<ProviderFirstDayBasis, string> = {
  newest_bank_line: "the day after this account’s newest posted bank line",
  newest_posted_record: "the day after this account’s newest posted record",
  no_posted_records: "two years back, because this account has no records yet",
};

/** What a check or an answer of a sign-in says. */
export const signInWords: Record<ProviderSignInState, string> = {
  connected: "Bank connected. Map its accounts next.",
  declined: "Nothing was connected.",
  exited: "The sign-in was left unfinished.",
  expired: "The sign-in expired. Start again.",
  looks_like_existing: "This bank looks connected already.",
  pending: "The sign-in is not finished yet.",
  repaired: "Connection repaired.",
};
