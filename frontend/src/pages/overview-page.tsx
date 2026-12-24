import { usePageDefinition } from "@/features/page-definitions";
import { UrlInputsContext } from "@/features/page-scope";

import { StoredPage } from "./page-shell";

export const OverviewPage = () => (
  <UrlInputsContext value>
    <StoredPage
      resource={usePageDefinition("overview")}
      reserveEyebrow
      fallbackTitle="Overview"
      titleId="overview-title"
    />
  </UrlInputsContext>
);
