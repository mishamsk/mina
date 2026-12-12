# github.com/mishamsk/mina/internal/providers/inflation/bls

## Purpose

- Implements the `inflationloading` provider with the BLS Public Data API v2.

## Implicit Contracts

- Requests are one-series JSON `POST`s to `<base URL>/timeseries/data/`, so the registration key travels in the body, never in a URL that an HTTP error could echo; it is sent only when configured.
- `YearsPerRequest` is 10 without a key and 20 with one; callers must split longer windows because BLS truncates silently.
- A successful answer must be complete: exactly the requested series, rows only inside the requested years, and every requested year either with rows or with the "No Data Available for Series … Year: Y" notice. Any other notice, including the one BLS adds when it truncates a range, a missing or extra series, or an unanswered year fails the request as malformed.
- Only `M01`–`M12` rows with a published value become observations; `M13`, `S01`–`S03`, and `-` are skipped, and any other period, year, or value fails the request as malformed.
- The HTTP outcome decides whether a load may retry: transport failures, 408, and 5xx map to `ErrProviderUnavailable` or `ErrProviderTimeout`; 429 to `ErrQuotaExhausted`; 401 and 403 to `ErrProviderAuth`; other 4xx and a 2xx non-success BLS status to `ErrProviderRejected`; a 2xx body that is not JSON or has no status to `ErrMalformedProviderResponse`.
- A BLS error body only refines that: a reached request threshold is `ErrQuotaExhausted` under any HTTP status, and a key message turns a permanent rejection into `ErrProviderAuth`; it never makes a retryable outcome permanent otherwise. The key is redacted from BLS messages.

## Boundaries

- Owns BLS HTTP I/O, response parsing, and provider-specific error translation.
- Does not own key loading, window planning, retries, or observation persistence.
