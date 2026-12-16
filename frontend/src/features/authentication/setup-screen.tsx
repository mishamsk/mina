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
  const [currency, setCurrency] = useState("USD");
  const [country, setCountry] = useState("US");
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
                className="grid gap-4"
                onSubmit={(event) => {
                  event.preventDefault();
                  if (submitting) return;
                  setSubmitting(true);
                  setError(undefined);
                  void submitInitialization(currency, country).then(
                    (message) => {
                      setError(message);
                      setSubmitting(false);
                    },
                  );
                }}
              >
                <p className="text-sm">
                  These choices are permanent. You may need to enter conversions
                  manually for foreign amounts. Real amounts require a matching
                  price index.
                </p>
                <div className="grid grid-cols-2 gap-4">
                  <label className="grid gap-2 text-sm font-semibold">
                    Base currency
                    <input
                      className="bg-card h-10 w-full border-2 border-[var(--border-ink)] px-3 font-mono"
                      autoFocus
                      required
                      maxLength={3}
                      value={currency}
                      onChange={(event) =>
                        setCurrency(event.target.value.toUpperCase())
                      }
                      readOnly={submitting}
                    />
                  </label>
                  <label className="grid gap-2 text-sm font-semibold">
                    Inflation country
                    <input
                      className="bg-card h-10 w-full border-2 border-[var(--border-ink)] px-3 font-mono"
                      required
                      maxLength={2}
                      value={country}
                      onChange={(event) =>
                        setCountry(event.target.value.toUpperCase())
                      }
                      readOnly={submitting}
                    />
                  </label>
                </div>
                <Tooltip
                  label="Initializing household..."
                  disabled={!submitting}
                  focusable={submitting}
                  className="w-full"
                >
                  <Button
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
