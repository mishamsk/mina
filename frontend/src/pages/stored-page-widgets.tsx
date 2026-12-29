import { ArrowLeft } from "pixelarticons/react";
import { type ReactNode, useState } from "react";
import {
  Link,
  NavigationType,
  useLocation,
  useNavigationType,
} from "react-router";

import type { PageScope } from "@/api";
import { ErrorState } from "@/components/error-state";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  type PageResource,
  usePageDefinition,
} from "@/features/page-definitions";
import { pageUrlInputs } from "@/features/page-scope";
import { addressOwner, WidgetHost } from "@/features/widget-host";
import { WidgetDefaultsPendingContext } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { PageRead } from "@/models/page-definition";
import { leavesPageInstance, pageReadKey, usePagesStore } from "@/store";

/** The first read serves both the mount and its opening visit before we know the address owner. */
export const useBrowserPageDefinition = (pageRead: PageRead) => {
  const definition = usePagesStore(
    (state) => state.records[pageReadKey(pageRead)]?.record?.definition,
  );
  const owner = definition && addressOwner(definition);
  const inputs = definition ? pageUrlInputs(definition) : [];
  const location = useLocation();
  const params = new URLSearchParams(location.search);
  const bare =
    owner?.wait === "visit" && !owner.params.some((key) => params.has(key));
  const wait = owner?.wait === "mount" || bare;
  const [visit, setVisit] = useState(!owner || wait ? location : undefined);
  const navigation = useNavigationType();
  // Opening or dismissing detail and entry stays within the same bare visit.
  const reselected =
    bare &&
    location !== visit &&
    ((navigation === NavigationType.Push &&
      [...params.keys()].every((key) => inputs.includes(key))) ||
      (visit !== undefined && leavesPageInstance(visit, location)));
  if (owner && (wait !== Boolean(visit) || reselected))
    setVisit(wait ? location : undefined);
  return usePageDefinition(pageRead, visit?.key);
};

/**
 * The roomy screen-height frame of a page with a `fill` widget. Wrapped titles, notices and controls may need more than
 * the viewport, so it scrolls when too little is left.
 */
export const screenPageClassName = cn(
  fixedPageClassName,
  "roomy-shell:overflow-y-auto",
);

/**
 * A catalogued or custom page's widgets once its definition loads; never a default in its place. A route may supply its
 * own loading skeleton and the effective shell scope.
 */
export const StoredPageWidgets = ({
  pageRead,
  resource,
  shellScope,
  skeleton,
}: {
  readonly pageRead: PageRead;
  readonly resource: PageResource;
  readonly shellScope?: PageScope;
  readonly skeleton?: ReactNode;
}) => {
  const error = "message" in resource && resource.message && (
    <ErrorState
      message={
        resource.status === "ready"
          ? "This page could not be refreshed."
          : "This page could not be loaded."
      }
      details={resource.message}
      onRetry={resource.retry}
    />
  );
  switch (resource.status) {
    case "loading":
      if (skeleton) return skeleton;
      return (
        <div className="flex flex-col gap-6" aria-label="Loading page">
          <Skeleton className="h-72" />
          <Skeleton className="h-48" />
        </div>
      );
    case "error":
      return error;
    case "missing":
      return (
        <Card>
          <CardContent className="flex flex-col items-start gap-4">
            <p>This page no longer exists.</p>
            <Button asChild variant="outline">
              <Link to="/overview">
                <ArrowLeft aria-hidden="true" />
                Back to Overview
              </Link>
            </Button>
          </CardContent>
        </Card>
      );
    case "ready":
      return (
        <WidgetDefaultsPendingContext value={resource.pendingFreshRead}>
          {error}
          <WidgetHost
            pageRead={pageRead}
            definition={resource.definition}
            notices={resource.notices}
            shellScope={shellScope}
            source={resource.source}
          />
        </WidgetDefaultsPendingContext>
      );
  }
};
