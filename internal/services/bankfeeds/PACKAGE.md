# github.com/mishamsk/mina/internal/services/bankfeeds

## Purpose

- Owns the [provider contract](../../../docs/import-semantics.md#provider-contract) for bank feeds and the use cases over the one provider runtime supplies.

## Implicit Contracts

- Everything in a `Status` may reach a client: a provider puts no credential, access token, or id its source gave out into it.
- A provider reports a missing key or unreadable configuration as its state; neither stops Mina from starting.
- Everything but a status read reaches the provider only when it is ready; every other state is refused with a conflict that carries the reason.
- A provider answers those calls with service errors in Mina's words, so the service passes them on unread.
- The address of a sign-in leaves the service once, from its start; a status and a check never hold it.
- A one-shot session refuses sign-ins, because a sign-in lives in the memory of the process that started it.
- Status, sign-ins, and mappings name things by handle. Only `Feeds` holds the source's account ids, and it goes to loads alone.
- Whether a mapping waits is decided on each read against the accounts as they are, and stored nowhere. A waiting mapping keeps its place: setting it again confirms it.
- Disconnect deletes the connection's reading position after the provider has let the connection go; a position that stays behind is never used.
- Host settings come from the startup settings snapshot, so a provider's answer and the settings read never disagree.

## Boundaries

- Owns: provider-neutral status, sign-in, connection, mapping, and balance types and the use cases over them.
- Does not own: anything specific to one source (concrete providers), the stored document (`providerconfig`), REST DTOs, or provider selection (runtime).
