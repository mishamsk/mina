# github.com/mishamsk/mina/internal/tools/plaidrepair

## Purpose

- Makes Plaid Sandbox ask for a new sign-in on the connection of the scratch Mina, for the [manual Sandbox check](../../../docs/PLAID-TESTING.md#manual-sandbox-check) through `just plaid-sandbox-repair`.

## Implicit Contracts

- It takes the config file of the scratch Mina, reads the provider configuration beside it through Mina's own store, changes nothing in it, and makes one call for the first Sandbox connection there.
- It prints one fixed sentence. Errors stay unsaid, because their text can hold a token or Plaid's raw answer.

## Boundaries

- Owns: the one Sandbox call and its outcome.
- Does not own: the scratch server or the check for the keys (`Justfile`), or the format of the provider configuration (`internal/providers/bankfeeds/plaid`).
