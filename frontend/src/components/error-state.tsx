/** In-place read failure: a plain-language message with the machine-readable error expandable beneath it. */
export const ErrorState = ({
  details,
  message,
}: {
  readonly details: string;
  readonly message: string;
}) => (
  <div className="border-destructive bg-card border-2 p-4" role="alert">
    <p className="text-destructive font-semibold">{message}</p>
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">API error</summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {details}
      </pre>
    </details>
  </div>
);
