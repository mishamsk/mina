import { PageHelp } from "@/components/page-help";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const RecurringPage = () => (
  <StoredPage
    resource={usePageDefinition("recurring", "recurring")}
    layout="fixed"
    reserveToolbar
    fallbackTitle="Recurring"
    titleId="recurring-title"
    eyebrow="Ledger"
    help={
      <PageHelp label="Recurring help">
        Manage recurring transaction definitions. Expected transactions appear
        inline in Transactions.
      </PageHelp>
    }
    skeleton={<ReferenceDrilldownSkeleton />}
  />
);
