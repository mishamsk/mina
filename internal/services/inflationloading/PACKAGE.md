# github.com/mishamsk/mina/internal/services/inflationloading

## Purpose

- Owns price-index load planning and execution, the provider contract, and the provider error taxonomy.

## Implicit Contracts

- A load reads the household choice once; with no choice it returns success without calling the provider.
- The window is whole years from the earlier of the year before the earliest active accounting date and nine years before the current server-local year, through the current year; it is split into requests no longer than the provider's `YearsPerRequest`.
- Every provider answer of the run is gathered before the single batch write, so any provider error leaves stored observations untouched.
- Providers must wrap outages in `ErrProviderUnavailable` or `ErrProviderTimeout`; runtime retries only those, so a spent quota (`ErrQuotaExhausted`) is not retried.

## Boundaries

- Owns: provider-facing contract, error taxonomy, and load-window planning.
- Does not own: observation validation or persistence (`inflation`), scheduling and retry policy (runtime), concrete providers, or SQL.
