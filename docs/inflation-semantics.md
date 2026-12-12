# Inflation Semantics

This document is the semantic ground truth for the household's CPI index choice. [`docs/household-flow-reporting.md`](household-flow-reporting.md) owns how flow reports use it, and [`api/openapi.yaml`](../api/openapi.yaml) owns the transport contract.

## Source and Geography

- The only source is BLS CPI-U, all items, not seasonally adjusted, from the BLS Public Data API; its identifier is `bls-cpi-u`.
- An area's series is `CUUR` + area code + `SA0`, for example `CUURS49BSA0`.
- The area catalog is built into Mina: the U.S. city average, the four census regions, then the published metro areas, each with its BLS area code, a label, and a kind (`national`, `region`, `metro`). Entries are never removed.
- The household chooses an area explicitly. Mina never derives it from an address and never substitutes another area's data.
- The catalog says nothing about coverage; which months an area has an index is read from stored observations.

## Household Choice

- The choice is the `inflation-index` household config section, replaced through the generic household config operations; see [household config sections](settings-architecture.md#household-config-sections).
- The value is exactly `{}` or exactly `{"source": "bls-cpi-u", "area": "<catalog code>"}`.
- One field without the other, any other field, an unknown source, or an area outside the catalog is rejected.
- `{}` is the default and means no index is chosen: reports stay nominal and an adjusted request is refused.
- There is no automatic or national-by-default value. A later source adds a `source` value and never changes what a stored value means.
- Replacing the value validates against the catalog and commits; it never loads data.
