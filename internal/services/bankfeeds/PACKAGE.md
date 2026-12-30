# github.com/mishamsk/mina/internal/services/bankfeeds

## Purpose

- Owns the [provider contract](../../../docs/import-semantics.md#provider-contract) for bank feeds and the use cases over the one provider runtime supplies.

## Implicit Contracts

- Everything in a `Status` may reach a client: a provider puts no credential, access token, or id its source gave out into it.
- A provider reports a missing key or unreadable configuration as its state; neither stops Mina from starting.
- `Refresh` reaches the provider only when it is ready; every other state is refused with a conflict that carries the reason.
- Host settings come from the startup settings snapshot, so a provider's answer and the settings read never disagree.

## Boundaries

- Owns: provider-neutral status, connection, mapping, and balance types and their reads.
- Does not own: anything specific to one source (concrete providers), the stored document (`providerconfig`), REST DTOs, or provider selection (runtime).
