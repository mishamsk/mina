import { useState } from "react";

import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  checkInitialization,
  submitInitialization,
} from "@/store/authentication";

export const SetupScreen = ({
  checkError,
}: {
  readonly checkError: string | undefined;
}) => {
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string>();

  return (
    <main className="text-foreground min-h-svh bg-[var(--ground)] px-5 py-10 sm:grid sm:place-items-center sm:px-8">
      <section
        className="mx-auto w-full max-w-md"
        aria-labelledby="setup-title"
      >
        <Card className="gap-0 py-0">
          <h1
            id="setup-title"
            className="border-b-2 border-[var(--border-ink)] bg-[var(--color-class-transfer-bright)] px-4 py-2 font-mono text-xs font-bold uppercase"
          >
            Set up Mina
          </h1>
          <CardContent className="flex flex-col gap-4 py-5">
            {checkError || error ? (
              <p className="text-destructive text-sm" role="alert">
                {checkError ?? error}
              </p>
            ) : null}
            {checkError ? (
              <Button autoFocus onClick={() => void checkInitialization()}>
                Retry
              </Button>
            ) : (
              <form
                onSubmit={(event) => {
                  event.preventDefault();
                  if (submitting) return;
                  setSubmitting(true);
                  setError(undefined);
                  void submitInitialization().then((message) => {
                    setError(message);
                    setSubmitting(false);
                  });
                }}
              >
                <Tooltip
                  label="Initializing household..."
                  disabled={!submitting}
                  focusable={submitting}
                  className="w-full"
                >
                  <Button
                    autoFocus
                    type="submit"
                    disabled={submitting}
                    className="h-10 w-full"
                  >
                    Initialize household
                  </Button>
                </Tooltip>
              </form>
            )}
          </CardContent>
        </Card>
      </section>
    </main>
  );
};
