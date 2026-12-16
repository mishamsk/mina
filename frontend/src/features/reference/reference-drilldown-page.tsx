import { Reload } from "pixelarticons/react";
import { Link } from "react-router";

import {
  compactReferenceTableFrameClassName,
  referenceTableStateClassName,
} from "@/components/reference-table-frame";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

export const ReferenceDrilldownSkeleton = ({
  compact = false,
}: {
  readonly compact?: boolean;
}) => (
  <div
    className={cn(
      referenceTableStateClassName,
      compact && compactReferenceTableFrameClassName,
      "bg-card border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]",
    )}
    aria-hidden="true"
  >
    {Array.from({ length: 6 }).map((_, index) => (
      <div
        key={index}
        className="grid grid-cols-[5fr_10fr_4fr_27fr_13fr_15fr_7fr_14fr_5fr] gap-3 border-b border-[var(--hairline)] p-3 last:border-b-0"
      >
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
        <Skeleton className="h-6" />
      </div>
    ))}
  </div>
);

export const ReferenceDrilldownError = ({
  message,
  onRetry,
  title,
}: {
  readonly message: string;
  readonly onRetry?: () => void;
  readonly title: string;
}) => (
  <div
    className={cn(
      referenceTableStateClassName,
      "border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]",
    )}
    role="alert"
  >
    <p className="text-destructive font-semibold">{title}</p>
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">API error</summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {message}
      </pre>
    </details>
    {onRetry ? (
      <Button
        type="button"
        variant="outline"
        className="mt-4"
        onClick={onRetry}
      >
        <Reload aria-hidden="true" />
        Retry
      </Button>
    ) : null}
  </div>
);

export const ReferenceDrilldownNotFound = ({
  backHref,
  backLabel,
  entityKindLabel,
}: {
  readonly backHref: string;
  readonly backLabel: string;
  readonly entityKindLabel: string;
}) => (
  <div
    className="bg-card border-2 border-[var(--border-ink)] p-8 text-center shadow-[var(--shadow-pixel)]"
    role="status"
  >
    <h2 className="font-heading text-lg font-bold uppercase">
      {entityKindLabel} not found
    </h2>
    <p className="font-body text-muted-foreground mx-auto mt-2 max-w-md text-sm">
      It may have been deleted, or the URL may point to an unknown id.
    </p>
    <Button asChild variant="outline" className="mt-5">
      <Link to={backHref}>{backLabel}</Link>
    </Button>
  </div>
);
