import { getProvider, type ProviderResponse } from "@/api";
import { setProviderStatus, useProviderStatusStore } from "@/store";

const plaid = { provider_id: "plaid" } as const;

let startedReads = 0;
let publishedRead = 0;

/** Reads the provider's status into memory for every reader, unless a later read has answered first. */
export const refreshProviderStatus = async () => {
  const read = ++startedReads;
  const result = await getProvider({ path: plaid });
  if (result.data && read > publishedRead) {
    publishedRead = read;
    setProviderStatus(result.data);
  }
  return result;
};

/** The last status read, or undefined until the shell's first read answers. */
export const useProviderStatus = (): ProviderResponse | undefined =>
  useProviderStatusStore((state) => state.status);

/** Whether a connection needs repair, a mapping waits for confirmation, or a consent is about to expire. */
export const providerNeedsAttention = (
  status: ProviderResponse | undefined,
): boolean =>
  status?.connections.some(
    (connection) =>
      connection.health === "needs_repair" ||
      connection.consent_expiring ||
      connection.bank_accounts.some(
        (bankAccount) => bankAccount.mapping.waiting_reason !== null,
      ),
  ) ?? false;
