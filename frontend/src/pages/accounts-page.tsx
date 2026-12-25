import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const AccountsPage = () => (
  <StoredPage
    pageId="accounts"
    resource={usePageDefinition({ page_id: "accounts" }, "accounts")}
    reserveToolbar
    fallbackTitle="Accounts"
    titleId="accounts-title"
    reserveEyebrow
    skeleton={<ReferenceDrilldownSkeleton />}
  />
);
