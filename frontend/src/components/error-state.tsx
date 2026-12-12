import { Reload } from "pixelarticons/react";

import { Button } from "@/components/ui/button";

/** In-place failure: a plain-language message, the machine-readable error expandable beneath it, and Retry. */
export const ErrorState = ({
  details,
  detailsLabel = "API error",
  message,
  onRetry,
}: {
  readonly details: string;
  readonly detailsLabel?: string;
  readonly message: string;
  readonly onRetry: () => void;
}) => (
  <div className="border-destructive bg-card border-2 p-4" role="alert">
    <p className="text-destructive font-semibold">{message}</p>
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">
        {detailsLabel}
      </summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {details}
      </pre>
    </details>
    <Button type="button" variant="outline" className="mt-4" onClick={onRetry}>
      <Reload aria-hidden="true" />
      Retry
    </Button>
  </div>
);
