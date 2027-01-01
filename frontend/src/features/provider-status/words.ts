import type {
  ConnectionLoadSkipReason,
  ProviderBankAccount,
  ProviderConnectionHealth,
} from "@/api";

export const connectionHealthWords: Record<ProviderConnectionHealth, string> = {
  healthy: "Healthy",
  needs_repair: "Needs repair",
  not_checked: "Not checked yet",
};

/** Why a load skipped a connection, as the rest of a sentence. */
export const loadSkipWords: Record<ConnectionLoadSkipReason, string> = {
  bank_unavailable: "the bank or Plaid could not be reached",
  history_not_ready: "Plaid has not read the bank yet",
  needs_repair: "the bank asks for a new sign-in",
  not_configured: "Plaid did not accept its keys",
  try_later: "Plaid asks to try later",
};

/** The bank's name for an account with its last digits. */
export const bankAccountTitle = ({
  last_digits,
  name,
}: Pick<ProviderBankAccount, "last_digits" | "name">): string =>
  last_digits ? `${name} ••${last_digits}` : name;
