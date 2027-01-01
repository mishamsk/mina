# github.com/mishamsk/mina/internal/services/bankfeeds

## Purpose

- Owns the [provider contract](../../../docs/import-semantics.md#provider-contract) for bank feeds and the use cases over the one provider runtime supplies.

## Implicit Contracts

- Everything in a `Status` may reach a client: a provider puts no credential, access token, or id its source gave out into it.
- A provider reports a missing key or unreadable configuration as its state; neither stops Mina from starting.
- Refresh, disconnect, sign-ins, and loads need a ready provider; setting a mapping and listing the loading operation also accept demo. Every other state is refused with a conflict that carries the reason.
- A provider answers those calls with service errors in Mina's words, so the service passes them on unread.
- The address of a sign-in leaves the service once, from its start; a status and a check never hold it.
- A one-shot session refuses sign-ins, because a sign-in lives in the memory of the process that started it.
- Status, sign-ins, and mappings name things by handle. The source's account ids are only in `Feeds`, which goes to loads alone, and inside a line's raw payload, which no service reads.
- Whether a mapping waits is decided on each read against the accounts as they are, and stored nowhere. A waiting mapping keeps its place: setting it again confirms it.
- A load needs no caller but the operation's run: it reports its detail again after each connection, so a run that is still going or that failed shows what it had done.
- `Load` refuses nothing itself: the operation asks `RequireLoading` before a run starts. The demo seed calls `Load` directly, because nobody can start a load in demo.
- A load proposes match links after its last connection, so what several banks say about one transfer meets in one run.
- A connection that its source cannot read is skipped and reported; only the end of the load itself or a failure of Mina's own ends the run.
- A connection's read is applied by one batch inside the database transaction that runtime supplies, and the batch stores the reading position with the lines it covers. The service writes to the journal only through the transaction service's bank-line methods.
- A known line is followed whatever the mapping says by then; only a new line needs a mapped account and its first day. A line that the bank took back is not known any more.
- A read from the start asks for the changes since the stored position before it asks for the history. What the bank changes between the two calls is settled by the next load, because the position kept is the one the changes ended at.
- Only a complete history can say that a line was left out, and any read that lists the line takes that back; possible duplicates rest on it.
- The mapping digest covers a mapping that waits for confirmation too, although no new line has a place under it.
- Last loads and the period the bank returned live in the service's memory and join the provider's status on each read.
- A balance is compared on each status read. A refresh alone never lifts the mark of a skipped load, because the bank's figure is then newer than Mina's lines.
- Disconnect deletes the connection's reading position after the provider has let the connection go; a position that stays behind is never used.
- Host settings come from the startup settings snapshot, so a provider's answer and the settings read never disagree.

## Boundaries

- Owns: provider-neutral status, sign-in, connection, mapping, balance, and comparison types and the use cases over them.
- Does not own: which records are one event (`matchlinks`), anything specific to one source (concrete providers), the stored document (`providerconfig`), REST DTOs, or provider selection (runtime).
