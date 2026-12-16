import { useEffect, useRef, useState } from "react";

import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  checkInitialization,
  submitInitialization,
} from "@/store/authentication";

const currencyRequired = "Base currency is required.";

const countryRequired = "Inflation country is required.";

export const SetupScreen = ({
  checkError,
}: {
  readonly checkError: string | undefined;
}) => {
  const [currency, setCurrency] = useState("USD");
  const [country, setCountry] = useState("US");
  const form = useRef<HTMLFormElement>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string>();
  const [currencyMissing, setCurrencyMissing] = useState(false);
  const [countryMissing, setCountryMissing] = useState(false);

  const currencyRejection = error?.startsWith("base_currency ")
    ? error
    : undefined;
  const countryRejection = error?.startsWith("inflation_country ")
    ? error
    : undefined;
  const currencyError = currencyMissing ? currencyRequired : currencyRejection;
  const countryError = countryMissing ? countryRequired : countryRejection;
  useEffect(() => {
    if (currencyRejection || countryRejection)
      form.current
        ?.querySelector<HTMLInputElement>('input[aria-invalid="true"]')
        ?.focus();
  }, [currencyRejection, countryRejection]);
  const generalError =
    checkError ?? (currencyRejection || countryRejection ? undefined : error);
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
            {generalError ? (
              <p className="text-destructive text-sm" role="alert">
                {generalError}
              </p>
            ) : null}
            {checkError ? (
              <Button autoFocus onClick={() => void checkInitialization()}>
                Retry
              </Button>
            ) : (
              <form
                ref={form}
                noValidate
                className="grid gap-4"
                onSubmit={(event) => {
                  event.preventDefault();
                  if (submitting) return;
                  const missingCurrency = !currency.trim();
                  const missingCountry = !country.trim();
                  if (missingCurrency || missingCountry) {
                    setCurrencyMissing(missingCurrency);
                    setCountryMissing(missingCountry);
                    const firstMissing = event.currentTarget.elements.namedItem(
                      missingCurrency ? "setup-currency" : "setup-country",
                    );
                    if (firstMissing instanceof HTMLInputElement)
                      firstMissing.focus();
                    return;
                  }
                  setSubmitting(true);
                  setError(undefined);
                  void submitInitialization(
                    currency.toUpperCase(),
                    country.toUpperCase(),
                  ).then((message) => {
                    setError(message);
                    setSubmitting(false);
                  });
                }}
              >
                <p className="text-sm">
                  These choices are permanent. You may need to enter conversions
                  manually for foreign amounts. Real amounts require a matching
                  price index.
                </p>
                <div className="grid grid-cols-2 gap-4">
                  <div className="grid content-start gap-2 text-sm font-semibold">
                    <label htmlFor="setup-currency">Base currency</label>
                    <input
                      id="setup-currency"
                      className="bg-card h-10 w-full border-2 border-[var(--border-ink)] px-3 font-mono"
                      autoFocus
                      required
                      maxLength={3}
                      aria-invalid={Boolean(currencyError)}
                      aria-describedby={
                        currencyError ? "setup-currency-error" : undefined
                      }
                      value={currency}
                      onBlur={() => setCurrencyMissing(!currency.trim())}
                      onChange={(event) => {
                        setCurrency(event.target.value);
                        if (event.target.value.trim())
                          setCurrencyMissing(false);
                        if (currencyRejection) setError(undefined);
                      }}
                      readOnly={submitting}
                    />
                    <span
                      id="setup-currency-error"
                      role="alert"
                      aria-hidden={!currencyError}
                      className="text-destructive text-sm font-normal aria-hidden:invisible"
                    >
                      {currencyError ?? currencyRequired}
                    </span>
                  </div>
                  <div className="grid content-start gap-2 text-sm font-semibold">
                    <label htmlFor="setup-country">Inflation country</label>
                    <input
                      id="setup-country"
                      className="bg-card h-10 w-full border-2 border-[var(--border-ink)] px-3 font-mono"
                      required
                      maxLength={2}
                      aria-invalid={Boolean(countryError)}
                      aria-describedby={
                        countryError ? "setup-country-error" : undefined
                      }
                      value={country}
                      onBlur={() => setCountryMissing(!country.trim())}
                      onChange={(event) => {
                        setCountry(event.target.value);
                        if (event.target.value.trim()) setCountryMissing(false);
                        if (countryRejection) setError(undefined);
                      }}
                      readOnly={submitting}
                    />
                    <span
                      id="setup-country-error"
                      role="alert"
                      aria-hidden={!countryError}
                      className="text-destructive text-sm font-normal aria-hidden:invisible"
                    >
                      {countryError ?? countryRequired}
                    </span>
                  </div>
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
