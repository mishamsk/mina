# github.com/mishamsk/mina/internal/providers/inflation/bls

## Purpose

- Implements the `inflationloading` provider with the BLS Public Data API v2.

## Implicit Contracts

- Requests are one-series JSON `POST`s to `<base URL>/timeseries/data/`, so the registration key travels in the body, never in a URL that an HTTP error could echo; it is sent only when configured.
- The request limits, the complete-answer rules, and which periods are observations follow [inflation semantics](../../../../docs/inflation-semantics.md#bls-provider); any answer outside them fails the request with `ErrMalformedProviderResponse`. Every field is matched by its exact BLS shape — years `[0-9]{4}`, monthly periods `M01`–`M12`, values as plain ASCII decimals or `-`, series ids and notices compared exactly, JSON strings only — never by Go's lenient number parsing.
- The HTTP outcome decides whether a load may retry: transport failures, 408, and 5xx map to `ErrProviderUnavailable` or `ErrProviderTimeout`; 429 to `ErrQuotaExhausted`; 401 and 403 to `ErrProviderAuth`; other 4xx and a 2xx non-success BLS status to `ErrProviderRejected`; a 2xx body that is not JSON or has no status to `ErrMalformedProviderResponse`.
- A BLS error body only refines that: a reached request threshold is `ErrQuotaExhausted` under any HTTP status, and a key message turns a permanent rejection into `ErrProviderAuth`; it never makes a retryable outcome permanent otherwise. The key is redacted from BLS messages.

## Boundaries

- Owns BLS HTTP I/O, response parsing, and provider-specific error translation.
- Does not own key loading, window planning, retries, or observation persistence.
