import { PageHelp } from "@/components/page-help";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const AccountsPage = () => (
  <StoredPage
    resource={usePageDefinition("accounts", "accounts")}
    layout="fixed"
    reserveToolbar
    fallbackTitle="Accounts"
    titleId="accounts-title"
    eyebrow="Chart of accounts"
    help={
      <PageHelp label="Accounts help">
        Hierarchical account paths, types, currencies, balances, and hidden
        state.
      </PageHelp>
    }
    skeleton={<ReferenceDrilldownSkeleton />}
  />
);
