import { Link } from "react-router";

import { Button } from "@/components/ui/button";
import { pageHeaderProps } from "@/features/app-shell";
import { FlowReportSkeleton } from "@/features/entity-overviews";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import type { ResolvedScope } from "@/models/page-definition";

import { PageShell, StoredPage } from "./page-shell";

/** A Category or Tag report route: its page definition bound to the address's entity, or the invalid-address message. */
export const EntityOverviewPage = ({
  backHref,
  entity,
  entityKindLabel,
  pageId,
}: {
  readonly backHref: string;
  /** The entity the address names, or undefined when it is invalid. */
  readonly entity: ResolvedScope | undefined;
  readonly entityKindLabel: "Category" | "Tag";
  readonly pageId: string;
}) => {
  const page = usePageDefinition(pageId);
  const titleId = "entity-overview-title";

  if (!entity) {
    return (
      <PageShell
        {...pageHeaderProps(page)}
        reserveEyebrow={page.status === "loading"}
        title={entityKindLabel}
        titleId={titleId}
      >
        <div className="bg-card border-2 border-[var(--border-ink)] p-6 shadow-[var(--shadow-pixel)]">
          <h2 className="font-heading font-semibold uppercase">
            Invalid {entityKindLabel.toLowerCase()}
          </h2>
          <Button asChild className="mt-4" variant="outline">
            <Link to={backHref}>
              Back to {entityKindLabel === "Category" ? "categories" : "tags"}
            </Link>
          </Button>
        </div>
      </PageShell>
    );
  }

  return (
    <StoredPage
      key={entity.scope_kind === "leaf" ? entity.id : entity.path}
      entity={entity}
      fallbackTitle={entityKindLabel}
      reserveEyebrow
      resource={page}
      skeleton={
        <>
          <FlowReportSkeleton selected />
          <ReferenceDrilldownSkeleton />
        </>
      }
      titleId={titleId}
    />
  );
};
