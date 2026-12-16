# github.com/mishamsk/mina/internal/services/demo

## Purpose

- Seeds a date-anchored deterministic demo accounting fixture through service use cases.

## Implicit Contracts

- Fixed demo valuations require USD. Startup validates the demo arguments before creating or initializing a household.

- The anchor defaults to the runtime clock's local civil date. A positive requested history window defaults to, and is capped at, the six-month fixture; shorter windows retain only its suffix.
- Recurring definitions and their materialized history begin within the selected window, but definitions remain open-ended and can next fall after it.
- The seed chooses the national CPI area and stores deterministic synthetic observations through the inflation write boundary for the twelve months before the anchor month, with one interpolated month and the anchor month carried, so adjusted reports work offline for USD/US households. A later live load upserts real values over the months BLS returns and leaves the other synthetic months in place.
- Seeding is an empty-schema initializer: it neither clears nor merges existing fixture data, so conflicting pre-existing records fail the seed.
- The injected atomic boundary holds reference, exchange-rate, and recurring-state coordination through the entire transaction-scoped seed, commit, and main-cache invalidation, and propagates its lease context into every service call.

## Boundaries

- Owns: demo fixture shape, date anchoring, and service-call ordering.
- Does not own: persistence, transaction lifecycle ownership, runtime composition, or transport mapping.
