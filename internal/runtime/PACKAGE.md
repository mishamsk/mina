# github.com/mishamsk/mina/internal/runtime

## Purpose

- Composes Mina's concrete application dependencies and owns its process-local lifecycle policy.

## Implicit Contracts

- Offline key rotation resolves credentials and wires the [rotation service](../services/keyrotation/PACKAGE.md) to DuckDB and the local file provider. It bypasses app startup, configuration discovery, migrations and version-bound validation.
- Both REST trees share the same pages service and SQL slot. The serving pool has three connections so a report leaves two for ordinary traffic.
- An `App` owns its `AppDB` and background runner; `Close` cancels and joins runner work and bounded pending audit inserts before closing the database.
- One app-local lease gives reference and reusable-definition mutations exclusive access. Reference-dependent writes and shell reads and writes hold shared access. Exchange-rate writers, recurring-state writers and the shell each have a separate exclusive lease.
- Lock order is the reference lease, then an owner-specific writer lease, then the database transaction; the generic lease combinator preserves that order and propagates exact lease ownership through context.
- Demo seeding holds every app lease through its single `AppDB` commit and main-cache invalidation; transaction-scoped services reuse those leases and safely re-enter them through the propagated context.
- Long-running apps alone load online authentication, expose embedded MCP at `/mcp`, and can start automatic operations. One-shot apps skip startup validation and automatic operations; migration apps validate after migration without authentication or operations.
- Embedded MCP dispatches to the trusted REST handler, then receives MCP-specific API-key protection; it must not be built from the root composed handler.
- Every app submits the initial dense exchange-rate cache rebuild as unrecorded, best-effort runner work. Exchange-rate loads rebuild that cache and backfill missing transaction `amount_usd` after every non-canceled attempt.
- Built-in Frankfurter-file startup gives the initial cache read 15 minutes and retains the ordinary two-minute allowance to load safe progress afterward; API-only, injected, manual, and scheduled loads keep the ordinary short deadline.
- Runtime resolves the accounting location, encryption key, and connection limit before delegating database open, migration, and read-only inspection mechanics to `store`.
- Startup opens the database once, read-write. `Options.BeforeMigrate` sees whether the file existed, whether the schema exists and whether migrations are pending on that handle; returning an error closes the database without migrating it or starting the app.
- Offline validation attaches read-only and does not recover a write-ahead log; a database left by an unclean exit validates after its next normal start.
- Runtime wires the shared reference lease for selected and entity flow reports. Each report reads aggregates, household config and the inflation index in one DuckDB transaction.
- Runtime registers the production household config definitions, currently `inflation-index`, `navigation`, `default-page` and `page-roles`, ahead of any test-supplied ones, and initializes their missing introduction values after migration and before serving requests; it does not change existing household config values or operational appconfig precedence.
- Runtime connects recurring's reference resolver and read-only transaction projector after both services are constructed.
- Runtime connects the account service's bulk-search seam to transaction-owned common-source and affected-currency facts after both services are constructed.
- Runtime composes portable API audit persistence into trusted and externally protected REST trees so protection rejections are captured; audit insert failures do not change the determined REST outcome.
- Runtime registers API audit-log compaction for manual execution in every app and schedules it only under long-running automatic-operation policy; compaction uses the shared runtime clock and configured retention.
- Runtime constructs the BLS provider from the `[inflation.bls]` base URL and the registration-key accessor and registers inflation index loading for manual execution in every app, retrying only provider outages; long-running apps with automatic operations and `[inflation] automatic_loading_enabled` also run it at startup and on its UTC schedule.
- Runtime gives Plaid its keys, its environment, and a store bound to its own provider-configuration file. With `Options.Demo` it reads neither keys nor that file; only `serve --demo` sets it, and demo seeding through REST does not. The seed of such a process records its loads as runs itself, because no background runner has started yet. It tells the bank-feed service about a one-shot session, which cannot hold a sign-in.
- Runtime runs each bank-feed and match-link batch over accounting services bound to one database transaction, under the shared reference lease and the recurring-state lease. A change to a reference or to an expected transaction waits for the batch to end, and no two batches meet on one bank line.
- Runtime registers Plaid bank loading only when the bank-feed service has loading, which without the keys or with unreadable provider configuration it has not. It runs at startup in no app; a schedule needs `[plaid] load_schedule_utc`, a provider that is ready, and automatic operations.
- Runtime registers recurring catch-up for manual execution in every app; long-running apps with automatic operations enabled run it at startup and at the fixed system-owned 00:01 server-local daily policy.
- The system clock installs one cancelable timer for each recurring-operation deadline without periodic wakeups.
- The offline schema command reads the embedded target DDL through a static accessor; constructing an app still follows the normal database lifecycle.
- Runtime resolves one immutable build-metadata record for direct process commands and composed health; development metadata includes linker-supplied source-repository and commit-SHA values that each fall back to `unknown`.
- Startup and offline full validation compose pages and shell without leases. Full startup warns about unusable shell destinations by field without logging authored IDs.

## Boundaries

- Owns: concrete dependency wiring, execution profiles, database lifecycle policy, handler composition, and background-operation lifecycle.
- Does not own: app-config source loading, CLI parsing, SQL, domain decisions, REST DTO mapping, MCP protocol behavior, or web UI serving.
