# github.com/mishamsk/mina/internal/services/householdconfig

## Purpose

- Owns mutable household config sections defined by accounting features.

## Implicit Contracts

- Each registered section's default is inserted at startup, before requests, only when its row is absent; it means the behavior Mina had before the section existed, in the section's current format. Default-code changes never reinterpret existing rows; changes to stored values belong in migrations.
- Definitions validate their complete payload, including rejecting unsupported fields, and replacements store the normalized value. Full validation reports a stored value only when the current validator rejects it, never because its bytes differ from the normalized output.
- Section names are lowercase kebab-case; `SectionNamePattern` is shared with the store-owned row-shape check.
- Operation snapshots detach JSON bytes and capture all registered sections in one database read.
- Rows of unregistered sections are kept for future registrations and never served: discovery omits them, reads and replacements answer not found, and startup and validation leave them untouched.

## Boundaries

- Owns section identity, definition registry checks, validation dispatch, and guarded use cases; store owns SQL and runtime owns registration.
- Does not own operational host configuration, provider implementations, HTTP mapping, or feature-specific payload semantics. See [settings ownership](../../../docs/settings-architecture.md).
