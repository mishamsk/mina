import { Reload } from "pixelarticons/react";
import { Link } from "react-router";

import type { EntityOverviewRequest } from "@/api";
import { PageHelp } from "@/components/page-help";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { PageHeader } from "@/features/app-shell";
import {
  EntityFlowContext,
  useEntityOverview,
} from "@/features/entity-overviews";
import { FqnPath, ReportPreviewContext } from "@/features/ledger";
import { ReferenceDrilldownNotFound } from "@/features/reference";
import { WidgetHost } from "@/features/widget-host";
import type { PageDefinition } from "@/models/page-definition";

interface EntityOverviewPageProps {
  readonly definition: PageDefinition;
  readonly backHref: string;
  readonly entityKindLabel: "Category" | "Tag";
  readonly request?: EntityOverviewRequest;
}

const OverviewSkeleton = () => (
  <div className="space-y-6" aria-label="Loading entity overview">
    <Skeleton className="h-20 w-full" />
    <Skeleton className="h-[26rem] w-full" />
    <Skeleton className="h-64 w-full" />
  </div>
);

export const EntityOverviewPage = ({
  definition,
  backHref,
  entityKindLabel,
  request,
}: EntityOverviewPageProps) => {
  const flow = definition.widgets.find(
    (widget) => widget.kind === "flow_report",
  );
  const {
    errorMessage,
    loading,
    notFound,
    report,
    retry,
    setFlowReportDataset,
  } = useEntityOverview(request, flow?.config);

  const entityKindPluralLabel =
    entityKindLabel === "Category" ? "categories" : "tags";

  return (
    <section className="space-y-6 pb-8" aria-labelledby="entity-overview-title">
      <PageHeader
        title={
          report ? (
            <FqnPath
              value={report.scope.fqn}
              ancestorClassName="text-[var(--frame-muted)]"
              className="text-2xl"
              leafClassName="text-[var(--frame-foreground)]"
            />
          ) : (
            entityKindLabel
          )
        }
        titleId="entity-overview-title"
        titleClassName="normal-case"
        eyebrow={`${entityKindLabel} overview`}
        help={
          <PageHelp label={`${entityKindLabel} overview help`}>
            {`This overview summarizes flow activity across the selected report range and recent transactions for the selected ${entityKindLabel.toLowerCase()} scope.`}
          </PageHelp>
        }
      />
      {!request ? (
        <div className="bg-card border-2 border-[var(--border-ink)] p-6 shadow-[var(--shadow-pixel)]">
          <h2 className="font-heading font-semibold uppercase">
            Invalid {entityKindLabel.toLowerCase()}
          </h2>
          <Button asChild className="mt-4" variant="outline">
            <Link to={backHref}>Back to {entityKindPluralLabel}</Link>
          </Button>
        </div>
      ) : null}
      {loading && !report ? <OverviewSkeleton /> : null}
      {notFound ? (
        <ReferenceDrilldownNotFound
          backHref={backHref}
          backLabel={`Back to ${entityKindPluralLabel}`}
          entityKindLabel={entityKindLabel}
        />
      ) : null}
      {errorMessage && !report ? (
        <div
          className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">
            {entityKindLabel} overview could not be loaded.
          </p>
          <p className="text-muted-foreground mt-2 text-sm">{errorMessage}</p>
          <div className="mt-4 flex gap-3">
            <Button type="button" onClick={retry}>
              <Reload aria-hidden="true" />
              Retry
            </Button>
            <Button asChild variant="outline">
              <Link to={backHref}>Back</Link>
            </Button>
          </div>
        </div>
      ) : null}
      {errorMessage && report ? (
        <div
          className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">
            {entityKindLabel} overview could not be refreshed.
          </p>
          <p className="text-muted-foreground mt-2 text-sm">{errorMessage}</p>
          <Button className="mt-4" type="button" onClick={retry}>
            <Reload aria-hidden="true" />
            Retry
          </Button>
        </div>
      ) : null}

      {report && request ? (
        <EntityFlowContext value={{ request, report, setFlowReportDataset }}>
          <ReportPreviewContext value={report}>
            <WidgetHost definition={definition} />
          </ReportPreviewContext>
        </EntityFlowContext>
      ) : null}
    </section>
  );
};
