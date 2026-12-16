import { Reload } from "pixelarticons/react";

import { Button } from "@/components/ui/button";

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
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">API error</summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {details}
      </pre>
    </details>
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
