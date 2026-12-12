import { refreshHouseholdFlowWidgets } from "@/features/entity-overviews";
import { refreshTransactionPreviews } from "@/features/ledger";

import { refreshBalances } from "./use-balances-resource";
import { refreshMonthPulses } from "./use-month-pulse-resource";

/**
 * Mutation refresh fan-out for Overview's blocks: each reloads only what it
 * has already loaded, so background mutations never bootstrap a block.
 */
export const refreshOverview = async (): Promise<void> => {
  await Promise.all([
    refreshHouseholdFlowWidgets(),
    refreshBalances(),
    refreshMonthPulses(),
    refreshTransactionPreviews(),
  ]);
};
