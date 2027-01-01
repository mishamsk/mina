import { Reload } from "pixelarticons/react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** The API error behind a plain-language message, closed until someone asks for it. */
export const ErrorDetails = ({
  className,
  details,
}: {
  readonly className?: string;
  readonly details: string;
}) => (
  <details className={cn("text-muted-foreground text-sm", className)}>
    <summary className="text-foreground cursor-pointer">API error</summary>
    <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
      {details}
    </pre>
  </details>
);

/** In-place read failure: a plain-language message, the API error expandable beneath it, and Retry. */
export const ErrorState = ({
  details,
  message,
  onRetry,
  pending = false,
}: {
  readonly details: string;
  readonly message: string;
  readonly pending?: boolean;
  readonly onRetry: () => void;
}) => (
  <div className="border-destructive bg-card border-2 p-4" role="alert">
    <p className="text-destructive font-semibold">{message}</p>
    <ErrorDetails className="mt-3" details={details} />
    <Button
      type="button"
      variant="outline"
      className="mt-4"
      disabled={pending}
      onClick={onRetry}
    >
      <Reload aria-hidden="true" />
      Retry
    </Button>
  </div>
);
