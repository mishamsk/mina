import { create } from "zustand";

import type { ProviderResponse } from "@/api";

import { createSelectors } from "./selectors";

interface ProviderStatusState {
  readonly status: ProviderResponse | undefined;
}

// Without `devtools`, unlike the other stores: the status carries sign-in handles, which stay in memory.
const providerStatusStore = create<ProviderStatusState>()(() => ({
  status: undefined,
}));

export const useProviderStatusStore = createSelectors(providerStatusStore);

export const setProviderStatus = (status: ProviderResponse): void => {
  useProviderStatusStore.setState({ status });
};
