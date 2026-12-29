# github.com/mishamsk/mina/internal/services/householdconfig

## Purpose

- Owns mutable household config sections defined by accounting features.

## Implicit Contracts

- Sections with feature-owned writes allow discovery and reads but reject generic replacement.

- Each registered section's default is inserted at startup, before requests, only when its row is absent; [household config sections](../../../docs/settings-architecture.md#household-config-sections) own what a default means and when stored values need a migration.
- Definitions validate their complete payload, including rejecting unsupported fields, and replacements store the normalized value. Full validation reports a stored value only when the current validator rejects it, never because its bytes differ from the normalized output. The shell service separately warns about destinations that cannot open in structurally valid values.
- Section names are lowercase kebab-case; `SectionNamePattern` is shared with the store-owned row-shape check.
- Discovery and full validation read every stored section in one repository read. Validation supplies absent defaults in memory for cross-section checks.
- Rows of unregistered sections are kept for future registrations and never served: discovery omits them, reads and replacements answer not found, and startup and validation leave them untouched.

## Boundaries

- Owns section identity, definition registry checks, validation dispatch, and guarded use cases; store owns SQL and runtime owns registration.
- Does not own operational host configuration, provider implementations, HTTP mapping, or feature-specific payload semantics. See [settings ownership](../../../docs/settings-architecture.md).
