# github.com/mishamsk/mina/internal/services/providerconfig

## Purpose

- Owns the contract behind [provider configuration](../../../docs/settings-architecture.md#provider-configuration): one versioned document that one provider keeps on the host.

## Implicit Contracts

- The stored bytes are a JSON object with the `version` and the provider's `document`. The version check and the strict reading, which refuses any field the document type does not declare, live here only; a provider and a store repeat neither.
- An unreadable configuration is an ordinary answer for the provider to report, not a failure to pass up. Its error text reaches clients, so a store's error must not quote stored bytes, and decoding errors are replaced because they do.

- A save replaces the whole document. The provider therefore writes back everything it loaded, including what it does not use now.
- A store's write error may name its place and never quotes the bytes it was given.

## Boundaries

- Owns: the document envelope, its version check, loading and saving, and the store contract.
- Does not own: what a document means (the provider), where it is stored (`internal/providers/providerconfig`), or which provider gets which store (runtime).
