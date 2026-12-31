# frontend/src/utils

## Purpose

- Owns shared formatting, date-value, chart-layout and link helpers.

## Implicit Contracts

- Treat date-only values as local civil dates; do not parse them as UTC instants or they can display on the wrong calendar day. A formatter reads and writes a date in one zone, UTC or the local one, which keeps the day.
- Preserve `C::` custom-currency codes as their display marker. For other currencies, use the locale's narrow symbol when available and fall back to the normalized code.
- `isInAppPath` is the one test for whether a stored link opens in place through the router: a `/` path that the browser resolves to the same host, so `//host`, `/\host` and their tab- or newline-split forms, which the pages service rejects, stay ordinary links.

## Boundaries

- Owns: shared value transformation, display formatting, chart layout arithmetic and in-app link classification.
- Does not own: browser persistence, React state, API access, or route behavior.
