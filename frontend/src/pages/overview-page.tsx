import { usePageDefinition } from "@/features/page-definitions";

import { StoredPage } from "./page-shell";

export const OverviewPage = () => (
  <StoredPage
    pageId="overview"
    resource={usePageDefinition({ page_id: "overview" })}
    reserveEyebrow
    fallbackTitle="Overview"
    titleId="overview-title"
  />
);
