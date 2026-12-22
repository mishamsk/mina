import { ArrowRight } from "pixelarticons/react";
import { Link } from "react-router";

import { PageHelp } from "@/components/page-help";
import { Button } from "@/components/ui/button";
import { PageHeader } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";
import { UrlInputsContext } from "@/features/page-scope";

import { StoredPageWidgets } from "./stored-page-widgets";

export const OverviewPage = () => {
  const page = usePageDefinition("overview");

  return (
    <section className="flex flex-col gap-6" aria-labelledby="overview-title">
      <PageHeader
        title={page.status === "ready" ? page.definition.title : "Overview"}
        titleId="overview-title"
        titleClassName={
          page.status === "ready" && page.source === "override"
            ? "wrap-anywhere normal-case!"
            : undefined
        }
        titleTabIndex={-1}
        eyebrow="Household pulse"
        help={
          <PageHelp label="Overview help">
            {page.status === "ready" && page.source === "default"
              ? "Current balance-account standing and the newest ledger activity."
              : "Overview shows the household widgets in your saved layout."}
          </PageHelp>
        }
        actions={
          <Button asChild variant="outline">
            <Link to="/transactions">
              <ArrowRight aria-hidden="true" />
              View all
            </Link>
          </Button>
        }
      />

      <UrlInputsContext value>
        <StoredPageWidgets resource={page} />
      </UrlInputsContext>
    </section>
  );
};
