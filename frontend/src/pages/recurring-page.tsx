import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const RecurringPage = () => (
  <StoredPage
    pageId="recurring"
    resource={usePageDefinition({ page_id: "recurring" }, "recurring")}
    reserveToolbar
    fallbackTitle="Recurring"
    titleId="recurring-title"
    reserveEyebrow
    skeleton={<ReferenceDrilldownSkeleton />}
  />
);
