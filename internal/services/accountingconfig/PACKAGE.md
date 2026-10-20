# github.com/mishamsk/mina/internal/services/accountingconfig

## Purpose

- Owns portable, mutable configuration sections defined by accounting features.

## Implicit Contracts

- Each registered section's introduction default is persisted at startup, before requests; later default-code changes cannot reinterpret existing rows. Existing-data backfills for new sections belong in migrations.
- Definitions normalize and validate their complete payload, including rejecting unsupported fields, before any replacement reaches the store.
- Operation snapshots detach JSON bytes and capture all registered sections in one database read transaction.
- Unknown persisted sections are preserved for future registrations; discovery and mutation expose only currently registered sections.

## Boundaries

- Owns section identity, definition registry checks, validation dispatch, and guarded use cases; store owns SQL and runtime owns registration.
- Does not own operational host configuration, provider implementations, HTTP mapping, or feature-specific payload semantics. See [settings ownership](../../../docs/settings-architecture.md).
