import {
  checkProviderSignIn,
  decideProviderSignIn,
  disconnectProvider,
  getProviderSuggestedFirstDay,
  type ProviderMappingRequest,
  refreshProvider,
  setProviderMapping,
  startProviderSignIn,
} from "@/api";

const path = { provider_id: "plaid" } as const;

/** The provider's operations as the tab calls them. */
export const plaid = {
  checkSignIn: (handle: string) =>
    checkProviderSignIn({ path, body: { handle } }),
  decideSignIn: (handle: string, accept: boolean) =>
    decideProviderSignIn({ path, body: { accept, handle } }),
  disconnect: (connectionHandle: string) =>
    disconnectProvider({
      path,
      body: { connection_handle: connectionHandle },
    }),
  refresh: () => refreshProvider({ path }),
  setMapping: (body: ProviderMappingRequest) =>
    setProviderMapping({ path, body }),
  startSignIn: (connectionHandle?: string) =>
    startProviderSignIn({
      path,
      body: { connection_handle: connectionHandle },
    }),
  suggestedFirstDay: (accountId: number) =>
    getProviderSuggestedFirstDay({ path, query: { account_id: accountId } }),
};
