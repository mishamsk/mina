# github.com/mishamsk/mina/internal/providers/bankfeeds/plaid

## Purpose

- Implements the bank-feed provider backed by Plaid; [Plaid](../../../../docs/plaid.md) owns its behavior.

## Implicit Contracts

- Provider configuration is read once, at construction, and only with both keys present. After that memory is the source and each save writes all of it, so a file edited under a running Mina is overwritten.
- One connection without its handle, access token, or Item id makes the whole document unreadable, so a file is never taken for a shorter one.
- A stored mapping without `account` and `do_not_import` is undecided.
- One Mina account is fed once among the running environment's connections; a mapping that takes it over clears the other one in the same save.
- A suggestion compares the bank, the account's name, its type, and its last digits, because Plaid gives the same account a new id on every new connection.
- Connections of the other environment are left out of status and of every request; each save keeps them.
- A sign-in that names a connection before it is over repairs that one. Its finished visit carries a public token like any other, which is not exchanged, because the stored access token stays valid.
- Sign-ins are checked and decided one at a time, so a public token is exchanged once. The exchange outlives the request that asked for it, because a lost answer is a connection only Plaid knows.
- A sign-in that failed after its exchange was sent stays over and repeats its error, because trying again could make a second connection.
- Removal at Plaid comes before removal from the file, so a connection that Plaid bills never disappears from Mina.
- A refresh takes one connection and never retries. Health, consent expiry, balances, and last errors live in the provider's memory and are lost with it; a failure leaves what an earlier refresh read in place, and a read of changes that works clears the last error.
- A page of changes has a time limit of its own, because 500 lines can take longer than a refresh call may.
- A read of changes keeps the received bytes of each line and pairs them with the decoded line by array and position, because encoding an SDK transaction again loses fields that Plaid sent.
- A refresh or a read that its caller cuts short records nothing about its connection; a call that reaches its own time limit records a failure.
- Plaid documents no error for a cursor it no longer accepts. `INVALID_FIELD` on a read of changes is taken as that, because Sandbox answers it to every cursor it does not know; no other call sends a field that can grow old.
- Only the meaning of a Plaid error is kept. An error's text holds Plaid's raw body, so it is neither returned nor logged.
- The SDK falls back to `PLAID_*` environment variables and Production when a value is missing, so the client is always built with every value.
- `Demo` is the same provider over a document that only its seed fills and nothing saves. `NewDemo` takes neither keys nor a store, so demo cannot read them.
- A demo load must find its read prepared by `Open`, because the provider has nothing else to answer with.

## Boundaries

- Owns: the Plaid document, which of its connections count, every Plaid request, and the meaning of Plaid's errors.
- Does not own: reading the environment or app config (runtime passes the values), the file (`providerconfig`), or provider-neutral types (`internal/services/bankfeeds`).
