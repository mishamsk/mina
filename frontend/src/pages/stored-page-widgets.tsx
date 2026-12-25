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
import { hasTransactionListParams } from "@/features/ledger";
import {
  type PageResource,
  usePageDefinition,
} from "@/features/page-definitions";
import { WidgetHost } from "@/features/widget-host";
import { WidgetDefaultsPendingContext } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { PageRead } from "@/models/page-definition";
import { leavesPageInstance } from "@/store";

/**
 * A full Transactions browser fills a bare location from its configuration, so there it waits for this visit's
 * definition read rather than a cached earlier one. Explicit list parameters render at once.
 */
export const useBrowserPageDefinition = (
  pageId: "transactions" | "member",
  params: URLSearchParams,
) => {
  const location = useLocation();
  // Opening or dismissing detail and entry stays within the same bare visit.
  const bare = !hasTransactionListParams(params);
  const [visit, setVisit] = useState(bare ? location : undefined);
  const navigation = useNavigationType();
  const reselected =
    location !== visit &&
    ((navigation === NavigationType.Push && !location.search) ||
      (visit !== undefined && leavesPageInstance(visit, location)));
  if (bare !== Boolean(visit) || reselected)
    setVisit(bare ? location : undefined);
  return usePageDefinition({ page_id: pageId }, visit?.key);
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
      return (
        <ErrorState
          message="This page could not be loaded."
          details={resource.message}
          onRetry={resource.retry}
        />
      );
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
          <WidgetHost
            pageRead={pageRead}
            definition={resource.definition}
            notices={resource.notices}
            shellScope={shellScope}
          />
        </WidgetDefaultsPendingContext>
      );
  }
};
