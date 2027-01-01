# github.com/mishamsk/mina/internal/providers/bankfeeds/plaid

## Purpose

- Implements the bank-feed provider backed by Plaid; [Plaid](../../../../docs/plaid.md) owns its behavior.

## Implicit Contracts

- Provider configuration is read once, at construction, and only with both keys present.
- `client_id_digest` is the lowercase hexadecimal SHA-256 of the client id. Prepared and saved files depend on this form, and changing it hides every saved connection.
- One connection without its handle, access token, or Item id makes the whole document unreadable, so a file is never taken for a shorter one.
- A stored mapping without `account` and `do_not_import` is undecided.
- Connections made for another environment or client id are left out of status; the file keeps them.
- Refresh takes connections one after another and never retries. Health, consent expiry, balances, and last errors live in the provider's memory and are lost with it; a failure leaves what an earlier refresh read in place, and a refresh cut short by its caller records nothing for the connections it has no answer for.
- Only the meaning of a Plaid error is kept. An error's text holds Plaid's raw body, so it is neither returned nor logged.
- The SDK falls back to `PLAID_*` environment variables and Production when a value is missing, so the client is always built with every value.
- `NewDemo` takes neither keys nor a store, so demo cannot read them.

## Boundaries

- Owns: the Plaid document, which of its connections count, every Plaid request, and the meaning of Plaid's errors.
- Does not own: reading the environment or app config (runtime passes the values), the file (`providerconfig`), or provider-neutral types (`internal/services/bankfeeds`).
