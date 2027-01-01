import { type ComponentType, type RefObject } from "react";

import { type ProviderId } from "@/api";
import { PlaidSettingsTab } from "@/features/plaid";

interface ProviderTab {
  readonly Content: ComponentType<{
    readonly pageTitleRef: RefObject<HTMLHeadingElement | null>;
  }>;
  readonly label: string;
}

/** Every provider owns one tab: a provider id without an entry fails the type check. */
export const providerTabs: Record<ProviderId, ProviderTab> = {
  plaid: { Content: PlaidSettingsTab, label: "Plaid" },
};
