# Import and Match Link Semantics

This document is the provider-neutral ground truth for bank feeds: connections and mapping, how bank lines become and stay transactions, match links, and review. [Accounting semantics](accounting-semantics.md) owns records, settlement, and lifecycle; [recurring transaction semantics](recurring-transactions-semantics.md) owns catch-up and confirmation; [settings architecture](settings-architecture.md) owns where each piece of state lives; [Plaid](plaid.md) owns the one provider; [`api/openapi.yaml`](../api/openapi.yaml) owns the transport contract.

## Principles

- Mina follows what the bank says and only proposes what it infers.
- A load changes bank facts only: amounts, dates, status, and bank details. It never changes a category, tag, memo, member, or counterparty.
- Two records merge only when a person or an agent approves a match link.
- Nothing is staged: an imported line is an ordinary active transaction at once, and review makes it right.
- No rule depends on knowing whether a person touched a record.

## Terms

- **Provider:** a bank-feed implementation behind the [provider contract](#provider-contract); `plaid` is the only one.
- **Connection:** one sign-in at one bank through a provider. Clients name it by a handle Mina mints and saves with it; the handle stays through repairs, and a bank connected again as new gets a new one. The provider's connection ids never leave Mina, and no connection or mapping operation returns the provider's account ids.
- **Bank account:** an account the bank shares through a connection. Clients name it by a handle Mina mints and saves with it.
- **Bank line:** a journal record that has an import-detail row, whatever its `source`. It carries the provider's id of a bank transaction in `external_system` and `external_id` until the bank takes the line back. A record with an outside id and no import details is not a bank line.
- **Import details:** what the bank last said about a bank line, written only by the import: description, merchant, the bank's category, pending or posted, the bank's times, its last amount and currency, the provider's last complete transaction object with its account and transaction ids, the bank-deleted mark, and when a complete history last left the line out. They never hold connection ids or credentials.
- **Plain import:** an active transaction with exactly two active records, one bank line and one `system:suspense` record.
- **Load:** one run of a provider's loading operation.
- **Reading position:** the provider's opaque marker of how far one connection's changes were read.

## Where State Lives

- The accounting database holds data: the id on the record, import details, match links, the source and reconciliation marks, and each connection's [reading position](#reading-position).
- [Provider configuration](settings-architecture.md#provider-configuration) holds what a person chose and what reaches the bank: connections, their credentials, and the mapping.
- [Provider state](settings-architecture.md#configuration-data-and-runtime-state) holds what a running Mina observed: health, consent expiry, last load, last error, the period the bank returned, bank balances, and sign-ins in progress.
- A load never writes provider configuration.

## Connections

- A sign-in to connect or repair lives in provider state: a handle, the provider's address for the sign-in page, and when it expires. A restart forgets it.
- Starting and checking a sign-in need the long-running server. A one-shot local session answers that a sign-in needs the running server; every other operation also works one-shot.
- A check asks the provider once and answers pending, connected, repaired, looks like an existing connection, exited, or expired. Mina runs no timer and no background polling for sign-ins.
- A result that looks like an existing connection is accepted only on an explicit yes; a no exchanges nothing.
- A finished sign-in is saved to provider configuration before the bank and its accounts are read. Failed reads keep the connection and are tried again.
- Repair runs the sign-in on an existing connection and never creates one. Afterwards Mina reads the account list again; a newly shared account starts undecided.
- Disconnect removes the connection at the provider, then from provider configuration. Imported transactions stay.
- A connection is healthy or needs repair. One that needs repair is skipped by loads; the others keep loading.
- Refresh re-reads health and balances without loading.

## Mapping

- Each bank account is mapped to one Mina account with a first day, marked do not import, or undecided. Nothing is imported for an account until it is mapped.
- A bank account maps only to an active `owned` or `party` account. One bank account feeds one Mina account, and a Mina account is fed by one bank account at a time.
- The mapping stores the Mina account's id and creation time, plus its name for display. When that account is missing or its creation time differs, the mapping waits for confirmation and nothing loads for that bank account.
- A mapping without a first day takes the suggested day, and the answer shows it. The suggested day is the day after the account's newest posted bank line; with none, the day after its newest posted record; for an account without posted records, two years before today.
- A new line whose bank day is before the first day is not imported. A known line is followed whatever its day.
- A mapping can be set to undecided or do not import at any time. What the bank account imported stays, and its Mina account is free for another bank account of any connection.
- Mapping a bank account to a Mina account that another bank account feeds unlinks that other one: it becomes undecided, and the answer names it.
- Moving a mapping to another Mina account affects only lines imported afterwards. Earlier lines stay where they are and are still followed there.
- After any change to a mapping or a first day, the next load reads that connection [from the start](#reading-position).
- When another connection of the same bank is in provider configuration, the mapping of a new connection's account is suggested from the account there with the same name, type, and last digits. A suggestion is never applied without a person.
- The account's own `external_system` and `external_id` are the household's fields; import neither reads nor writes them.

## Loading

- A run does, in order: [recurring catch-up](recurring-transactions-semantics.md#schedule); then for each connection its health, its account list with balances, and its changes, applied; then the [matcher](#proposals).
- For one connection, the load takes the mapping and first days as they are when it starts, reads every page outside any database transaction, and applies everything in one database transaction, which also stores the new reading position with that mapping's digest.
- When the bank's data changes while pages are read, the read starts again from the position it began with.
- A provider that says its history is not ready yet applies nothing for that connection; the next run tries again.
- A connection that needs repair, is unreachable, or is rate limited is skipped for the run and reported; other connections load.
- A line that cannot be booked, such as one in a currency its single-currency account does not take, is named in the run and left out; the rest load. A later read from the start brings it once the cause is fixed. A new line that moves no money is passed over and not named.
- Inside one batch the order is: [replacements the bank names](#replacements-the-bank-names), then changes, then deletions, then new lines.
- A run started while another is going is recorded as skipped.
- The schedule is host config and empty by default; a manual start works in every app profile, and a one-shot session never starts the schedule.

### Reading Position

- The reading position is data. The accounting database keeps one for each provider and connection handle: the provider's opaque position and a digest of the mapping it was read under. Nothing else of the provider is stored with it.
- The digest covers, for each mapped bank account, the provider's account id, the Mina account's id and creation time, and the first day. Names and order do not count.
- A position is written only by the database transaction that applies the lines it covers, so it never runs ahead of the books or behind them. None is written before the bank's history has been read completely; until then every load reads from the start.
- A load reads the changes since the stored position when its digest equals the current mapping's. It reads from the start when the digests differ, when the connection has no position, and when the start asks for it.
- A read from the start reads the history the provider has and, when a position is stored, also the changes since it. Both are applied as one batch in which reported changes and removals win over the history's listing, and the stored position becomes the one the changes read ended at. When either read fails, nothing is applied and the position stays.
- A restart and a restored database each continue from the position that database holds. When the mapping differs from the one stored with it, the load follows the current mapping; Mina cannot tell which side is outdated. After a restore a person checks each bank account's destination and first day before the next load, because a restored database can lack a stretch that a later first day skips.
- When the provider does not accept a position, the load reads from the start in the same run, applies the history alone, replaces the position, and says so in the run's detail.
- Disconnect deletes the connection's position. A position whose connection is not in provider configuration is never used.
- A run's detail says for each connection whether it was read from the start, and why.

## Bank Lines

- A new line becomes one `ACTIVE` transaction: the bank record on the mapped account and one `system:suspense` record for the opposite amount in the same currency.
- The bank record has source `IMPORTED`, carries the provider's id, and gets the import details. The suspense record is a placeholder Mina adds: it has source `MANUAL` and is edited, split, or removed like any ordinary record.
- Both records start `UNRECONCILED`.
- The amount uses the journal sign convention: money entering the account is positive.
- The initiated date is the day the bank says the line was authorized, else the bank's day for the line.
- A pending line sets the bank record's pending time; a posted line sets its posted time and keeps a pending time it had. A pending time later than the posted time is dropped. Exact bank times are kept; a bank day without a time is stored as a manual settlement on that civil date is.
- A provider id belongs to one bank line at a time, counting tombstoned ones. The import sets it; only a named replacement, the bank's deletion or an approved match link moves or frees it. Generic transaction writes cannot change it on an existing record.
- Categorizing replaces or splits the suspense side through ordinary transaction editing. To divide a bank line, split the other side.

## Bank Changes

- For a known line in the books, the import compares each bank fact with the one stored in import details and applies only what the bank changed. A value a person edited stays until the bank next changes that fact.
- Changed dates, status, and details always apply. The provider's transaction object is replaced whole, also when only a field Mina does not name changed.
- A changed amount is set on the bank record. Then:
  - when the transaction's other active records are exactly one record in that currency that is not a bank line, that record takes the opposite amount and reconciliation is left as it is;
  - otherwise the transaction's `system:suspense` record in that currency is set so the currency balances, created when absent and removed at zero, and the bank record returns to `UNRECONCILED`.
- A transaction with `system:exchange` records cannot take a suspense record. A changed bank amount leaves its amounts as they are and returns the bank record to `UNRECONCILED`, once for each bank change.
- A changed amount is valued as in a transaction replacement.
- Reconciling a bank line marks every active record of its transaction `RECONCILED`. Only an amount change that could not simply be followed reopens it.

## Deletions

- A bank line is deleted only when the provider explicitly reports its id as removed, or changes its amount to zero.
- A missing line is not a deleted line: after a read from the start, a known line the bank no longer lists stays untouched.
- A removal of a line in the books tombstones its transaction, sets the bank-deleted mark and frees the line's id, whatever work the transaction carries. The mark is set only then.
- When the transaction holds another bank line, as an approved transfer does, only the removed record is tombstoned; the suspense rule of [bank changes](#bank-changes) rebalances the transaction and the remaining line returns to `UNRECONCILED`.
- A bank line whose transaction a person deleted or cancelled stays as it is. Removals, changes, and relistings do not touch it.
- A load never brings a deleted line back. A line the bank took back is no longer known: the same id listed again, or a later line that names it, is a new line like any other. The work it carried returns only through an approved [possible duplicate](#proposals).
- An approved match link makes one record of two, so a merged entry is deleted with its bank line.

## Replacements the Bank Names

- A new id that names a known line as the one it replaces, as a posted line names its pending one, is the same record: the record takes the new id and the new bank facts, and everything else on it stays.
- This holds when deletion and replacement arrive in different pages of one load, and whatever the first day.
- When the named line was deleted or cancelled by a person, only its id moves to the new id, so the replacement is not imported as new.
- A new id that names an unknown line, or names nothing, is a new line like any other. The import infers no replacement; a pair that looks like one is at most a [possible duplicate](#proposals).

## Match Links

- A match link joins two journal records and has a kind, a state, an exact flag, and its basis. A record may be in any number of proposed links.
- Kinds: a bank line and a balance record of an **expected bill**; a bank line and a **typed entry**; the two halves of a **transfer**; a **possible duplicate**.
- States: proposed, approved, rejected. An approved link also names the record it absorbed.
- A pair has at most one link per kind, whichever way round it is given.
- Match links are separate from refund and reimbursement record links, whose two records both live on.
- Nothing in a match link comes from a provider, and the matcher reads only records and import details.

### Proposals

- The matcher runs at the end of every load and on a find-links request; both run recurring catch-up first.
- Every candidate pair shares one currency and, except for a transfer, one Mina account.
- **Expected bill:** an active bank line and a balance record of an `EXPECTED` transaction, with the bank day within five days of the expected transaction's initiated date.
- **Typed entry:** an active bank line and a balance record of an `ACTIVE` transaction that is not a bank line, with the bank day within five days of that transaction's initiated date. A confirmed recurring transaction is a typed entry.
- For both, the amounts have the same sign and are equal or close; close means the difference is at most 25% of the larger amount.
- **Transfer:** the bank lines of two plain imports on two different Mina accounts, with equal opposite amounts and bank days within three days. The bank's own category of a line never proposes a transfer.
- **Possible duplicate:** an earlier bank line and an active one with the same bank amount and currency and bank days within five days. The earlier line was imported first and is a bank-deleted line that carried work, or a line in the books whose import details say that a complete history left it out. Two lines the bank lists side by side are never proposed.
- **Left out:** a read of the bank's complete history marks each line in the books that it does not list, on the Mina accounts it feeds and with a bank day inside the period it returned. Any read that lists the line clears the mark.
- Carried work is, anywhere on the line's transaction, a category, a tag, a memo, a member, a counterparty other than `system:suspense`, or an approved match link.
- A record that an approved link absorbed, and a bank line a person deleted or cancelled, are never proposed.
- An entry that carries an outside id of its own is never proposed, and a link to it by hand is refused, because the bank line's id would replace it.
- A bank line whose transaction holds another bank line is linked neither with an entry, nor as the later line of a possible duplicate, nor as the incoming half of a transfer, because an approval deletes that transaction.
- A link is exact when the amounts are equal and each record is the other's only candidate of that kind over everything waiting.
- A person or agent may link two records by hand. The link is created as proposed under the same structural rules, without the day and amount windows. By hand, a bank-deleted earlier line need not have carried work, and only the outgoing half of a transfer must be a plain import: the incoming half may carry work, which approval discards. The halves of a transfer still need opposite amounts in one currency.
- A rejected pair is proposed again only by hand, also when its expected bill is confirmed and so becomes a typed entry. A proposed link whose records no longer qualify is removed by the next matcher run.
- The windows and the close-amount bound are starting values pinned by tests.

### Approval

- Approval happens in one database transaction. It checks the pair again against everything current and removes every other proposed link on either record.
- A link shows what approving would discard: anything on the absorbed import beyond a plain import.
- **Expected bill:** the expected transaction is confirmed as the [recurring rules](recurring-transactions-semantics.md#expected-transactions-and-future-projections) say for a bank line. The linked record takes the bank line's id, import details, and settlement; the bank line's own transaction is tombstoned.
- **Typed entry:** the entry's record takes the bank line's id, import details, and settlement, the entry's transaction takes the bank's initiated date, and the bank line's own transaction is tombstoned. Category, tags, memo, member, counterparty, source, and recurring reference stay.
- For both, the [amount rule](#bank-changes) applies to the surviving transaction with the bank's amount. The surviving transaction is reconciled, unless it still holds a suspense record or, as an exchange, could not take the bank's amount; then its bank record is `UNRECONCILED`.
- **Transfer:** the outgoing line's transaction survives. Its suspense record becomes the incoming bank line, taking the other account and that line's id, import details, source, and settlement; the incoming line's own transaction is tombstoned. Both lines stay separate bank records, and approval reconciles neither. When the amounts differ, the difference stays on `system:suspense` and the transaction stays unreconciled.
- **Possible duplicate:** the earlier record keeps its work and takes the current line's id and import details, restored first when the bank had deleted it. The restored record itself always comes back, without its member and tags when one of them was deleted meanwhile; any other record of its transaction whose category, tag, member or account was deleted meanwhile does not, and `system:suspense` takes its amount. A line the bank deleted has no id to retire, so only its import details move. The retired id and its import details move to the current line's own record, which is tombstoned. While the link stands, no later message about the retired id changes the books.
- A request naming one link approves any kind. A request naming several approves only exact expected-bill and typed-entry links whose bank line is posted and a plain import that carries no work; it skips the others. Every answer lists what merged and what was skipped, with the reason.
- After approval the bank id lives on the surviving record, so later bank changes and deletions apply there.

### Rejecting and Splitting Apart

- Reject marks a proposed link rejected and is remembered.
- Split apart undoes an approved link without guessing and marks it rejected.
- Rejecting a rejected link, and splitting apart a link that is not approved, change nothing.
- The absorbed import is restored as a plain import with its bank id, the bank's current facts, and `UNRECONCILED`. The other record keeps everything it has now, including its amount, and a confirmed bill stays confirmed; both then count.
- A transfer splits into two plain imports, and a suspense difference goes with it.
- For a possible duplicate each record gets its own id and import details back, and a line the bank had deleted is deleted again.
- Split apart is refused when it cannot be done cleanly, as after the merged entry was deleted or either record took part in a later approval.

## Recurring Transactions

- Catch-up runs before any proposal, so every due or missed bill exists as an expected transaction first.
- A dismissed expected transaction is never proposed.
- A recurring transfer between two fed accounts takes one link per side: an expected-bill link confirms it, and the second bank line links to the confirmed transaction's other record as a typed entry.
- A link never changes a definition, its schedule, or its anchor.

## Review

- The review list is the transaction list filtered by [`bank_line:unreconciled and lifecycle:active`](transaction-filter-dsl.md#value-vocabularies); there is no second list operation.
- On request the transaction list adds a category suggestion to each plain import. It is the counterparty account and category of the active transaction with the latest initiated date that holds a reconciled bank line of the same merchant, or of the same bank description when the new line has no merchant. It is given only when that transaction's other active records are exactly one `flow` record, and it names the transaction it is based on and that transaction's day.
- A suggestion is computed on read, stored nowhere, and never applied without a person or an agent.
- Accepting a suggestion replaces the suspense record's account with the suggested account and category, then reconciles the bank line.
- Bulk account replacement accepts `system:suspense` as the account to replace. A `flow` replacement requires a category. An `owned` or `party` replacement takes the bank line's settlement, so every selected transaction must then hold exactly one bank line.
- Transaction, record, and match link reads expose a bank line's import details, read-only, with the provider's transaction object as `raw_payload`; answers to writes leave that object out. [Page SQL](report-pages.md) can read it too.
- Transaction search also matches a bank line's merchant and description.
- The bank's balance is provider state: the latest current balance of each bank account and when Mina read it, with no history. It is compared with the Mina account's posted balance and its balance including pending records, in the same currency only, and reads as matches when it equals either, as differs by its distance from the posted balance, or as not compared. It is not compared when the bank gave no figure, and from a load that skipped the connection until one that does not. Mina never corrects from it.

## Provider Contract

- A provider implements a service-owned contract and holds everything specific to its source; the import rules, match links, and loading know no provider.
- The contract covers: list connections with their bank accounts; start and check a sign-in; set a mapping; disconnect; refresh health and balances; read a connection's changes; supply its loading operation.
- A read takes the position to read from, or none, and returns added and changed lines (id, bank account, amount and currency, days and times, description, merchant, the bank's category, pending or posted, the id the line replaces, and the source's complete transaction object), removed ids, the next position, the period the bank returned, and whether the bank's history is complete.
- A provider keeps no reading position; the import service stores the next one with the lines it applied.
- A provider turns its source's errors into needs repair, bank unavailable, try later, position not accepted, or not configured; raw errors and error bodies never pass through.
- The provider supplies its loading operation; runtime registers it and attaches the schedule from host config. There is no provider registry and no provider access to the scheduler.

## Operations

Every capability is a REST operation with its own CLI and MCP decision; resources of a provider sit under an address that names it.

- Provider status and connections: whether the provider is configured and why not, its host settings, sign-ins in progress, and for each connection its bank, health, consent expiry, and bank accounts with mapping, first day, last load, last error, the period the bank returned, and the bank's balance.
- Start a sign-in to connect or repair; check a sign-in; accept or decline one that looks like an existing connection.
- Set a bank account's mapping; read the suggested first day for a Mina account; refresh; disconnect.
- Loading: status, start with an optional read from the start, and run detail, through the shared operations API.
- Match links: list by state, kind, account, or transaction; find links; link two records by hand; approve; reject; split apart.
- The temporary sign-in address is the one sensitive value an operation returns, to the client that asked. Credentials and the provider's connection ids are never returned, and its account ids only inside a bank line's transaction object.
- Sign-in, mapping, refresh, and disconnect operations are audited with their metadata only, never their request or response bodies; handles travel in request bodies, never in addresses.

## Demo Mode

- Only a process started in demo seeds made-up connections in provider state and their imported lines. The lines come through these rules from loads whose runs Status lists.
- Demo lines have no provider transaction object.
- Demo never reads provider credentials or provider configuration and never contacts a provider.
- Mapping works in demo. Starting a sign-in, refresh, and loading answer that they are unavailable in demo.
