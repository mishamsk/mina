import { create } from "zustand";
import { devtools } from "zustand/middleware";

import type { ProviderResponse } from "@/api";

import { createSelectors } from "./selectors";

interface ProviderStatusState {
  readonly status: ProviderResponse | undefined;
}

const initialProviderStatusState: ProviderStatusState = { status: undefined };

const providerStatusStore = create<ProviderStatusState>()(
  devtools(() => initialProviderStatusState, { name: "ProviderStatusStore" }),
);

export const useProviderStatusStore = createSelectors(providerStatusStore);

export const setProviderStatus = (status: ProviderResponse): void => {
  useProviderStatusStore.setState({ status }, false, "ProviderStatusStore/set");
};
