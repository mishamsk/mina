import { ArrowLeft } from "pixelarticons/react";
import { Link } from "react-router";

import { ErrorState } from "@/components/error-state";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import type { PageResource } from "@/features/page-definitions";
import { WidgetHost } from "@/features/widget-host";

/** A catalogued or custom page's widgets once its definition loads; never a default in its place. */
export const StoredPageWidgets = ({
  resource,
}: {
  readonly resource: PageResource;
}) => {
  switch (resource.status) {
    case "loading":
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
        <WidgetHost
          definition={resource.definition}
          notices={resource.notices}
        />
      );
  }
};
