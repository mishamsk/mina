import { PageHelp } from "@/components/page-help";
import { usePageDefinition } from "@/features/page-definitions";
import { UrlInputsContext } from "@/features/page-scope";

import { StoredPage } from "./page-shell";

export const OverviewPage = () => {
  const page = usePageDefinition("overview");

  return (
    <UrlInputsContext value>
      <StoredPage
        resource={page}
        layout="document"
        fallbackTitle="Overview"
        titleId="overview-title"
        eyebrow="Household pulse"
        help={
          <PageHelp label="Overview help">
            {page.status === "ready" && page.source === "default"
              ? "Current balance-account standing and the newest ledger activity."
              : "Overview shows the household widgets in your saved layout."}
          </PageHelp>
        }
      />
    </UrlInputsContext>
  );
};
