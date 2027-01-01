# github.com/mishamsk/mina/internal/services/demo

## Purpose

- Seeds a date-anchored deterministic demo accounting fixture through service use cases, and in a process started in demo also two made-up banks.

## Implicit Contracts

- The anchor defaults to the runtime clock's local civil date. A positive requested history window defaults to, and is capped at, the six-month fixture; shorter windows retain only its suffix.
- Recurring definitions and their materialized history begin within the selected window, but definitions remain open-ended and can next fall after it.
- The seed chooses the national CPI area and stores deterministic synthetic observations through the inflation write boundary for the twelve months before the anchor month, with one interpolated month and the anchor month carried, so adjusted reports work offline. A later live load upserts real values over the months BLS returns and leaves the other synthetic months in place.
- Seeding is an empty-schema initializer: it neither clears nor merges existing fixture data, so conflicting pre-existing records fail the seed.
- The injected atomic boundary holds reference, exchange-rate, and recurring-state coordination through the entire transaction-scoped seed, commit, and main-cache invalidation, and propagates its lease context into every service call.

- The banks come after the fixture's commit, because a load opens its own transactions and leases. Their books are what two loads and the decisions between them left; only what the banks say is written by hand.
- A bank line's day and amount decide which entries of the fixture it can match, so a change to the fixture's checking or Sapphire records can change the demo match links.

## Boundaries

- Owns: demo fixture shape, date anchoring, and service-call ordering.
- Does not own: persistence, transaction lifecycle ownership, runtime composition, transport mapping, or the demo provider (`internal/providers/bankfeeds/plaid`).
