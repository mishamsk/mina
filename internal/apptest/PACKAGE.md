# github.com/mishamsk/mina/internal/apptest

## Purpose

- Provides reusable in-process app-boundary test clients, scenarios, and deterministic side-effect fakes.

## Implicit Contracts

- Offline key rotation runs through the runtime entry point on test-owned files. Fixture setup encrypts unchanged migration archives before startup. The harness captures generated secrets privately and checks migration state before startup can change it.
- Migration fixture clients upgrade an extracted archived database under a deterministic non-UTC DuckDB timezone and complete full database validation before exposing REST behavior.
- New clients inject a canonical fake clock unless the caller supplies an explicit clock; client time controls are the app-test source of current time and deadline progression.
- `FakeClock` deadline waits block without real-time polling, wake when fake time reaches their deadline, and release on runtime cancellation.
- `FakeExchangeRateProvider` preserves rows added with `Add`, including repeated currency/date keys, while `Set` remains convenient unique-key configuration.
- Asynchronous helpers pass only on observable REST state or controlled fake events; typed helpers cover every concrete background-operation run, and their real-time watchdog fails harness hangs and cancels condition polling without waiting on an uncooperative probe.
- `RunConcurrentRequests` releases app-boundary requests only after every request reaches the shared HTTP barrier and returns results in caller order; it aligns request entry, not database transactions.
- `WithTransactionGate` clients run on a dedicated two-connection in-memory DuckDB; `RunOverlappingRequests` marks the held request's context, holds only that request's transactions that ran a statement not starting with `SELECT` (a `WITH` read counts), releases them once the competing request returns or the test ends, and ignores every other writer; DuckDB reports no conflict between an `UPDATE ... RETURNING` and a plain `UPDATE` of one row, so held and competing mutations must write the shared row the same way.
- Accounting schema helpers provide process-unique names without wall time, randomness, or UUIDs so repeated test runs can safely share one DuckDB process.
- An in-memory accounting schema on a shared process database survives `Close`, so its test can reopen it, and is dropped by the cleanup of the test that created the client.
- Clients configured with `WithDuckDBTimeZone` own one DuckDB session whose timezone is set before database startup.
- Complete-replacement helpers send the transaction ETag so scenarios exercise the public concurrency contract; `ReplaceTransactionRetainingRecords` retains identities by position, while `ReplaceTransactionWithNewRecords` intentionally omits them.
- Every client routes BLS requests to a transport that fails the test unless `WithFakeBLS` installs a fake; `FakeBLS` answers like BLS for the requested years, records each request body, scripts per-request failures in order, and replays recorded answers from `testdata/bls`.
- Every client routes Plaid requests to a transport that fails the test unless `WithFakePlaid` installs a scripted bank or `WithPlaidSource` a recorded one. `FakePlaid` answers each endpoint by the access, link, or public token its request carries, keeps an answer until it is replaced, records each request, and fails the test on a request it has no answer for. Answers to a read of changes are also keyed by the position the request carries; several for one position are given in turn and the last one stays. `ChangeAnswers` keeps what those reads returned, so a test can compare the books with it instead of with its own script.
- A recorded Plaid scenario is one function that runs against its recording in `ReplayPlaid` and against Sandbox in `LivePlaid`, so it may check only what holds for any bank data. A replay gives each recorded answer once, in order, and fails the test on a request that differs and on an answer left unused.
- Record mode is compiled only under the `plaidrecord` build tag and runs in three processes: one that prints and never receives a live answer, one that talks to Sandbox and leaves a scrubbed candidate in a private directory, and one without keys that replays the candidate before it replaces the tracked file. Mina keeps its made-up keys throughout; the recorder's transport puts the real ones on the wire.
- `PlaidAnswer.Held` keeps Plaid's answer back until the test releases it, so a test can act while a load is reading.
- `WithBLSRegistrationKey`, `WithDatabaseEncryptionKey`, and `WithPlaidKeys` set their environment secrets only while the client is composed; every client first clears all of them.
- A client's config directory belongs to the test. A prepared Plaid provider configuration is written there before composition; `WithConfigDirectory` lets a later client read the same files, as a restart does, and `WithoutConfigFileLocation` leaves a client without such a directory.
- Household config fixtures inject feature definitions through runtime composition; `HouseholdConfigFixture` selects the validator generation and section name a reopened database meets.

## Boundaries

- Owns: reusable test composition, shared REST-level behavior assertions, and test-owned fixture lifecycle.
- Does not own: production app behavior or persistence behavior.

## Testing Notes

- Unreadable page and damaged database fixtures change a closed, test-owned encrypted database before startup or offline validation. Writes through REST cannot produce these states.
- Produce and persist minimal immutable schema-version archives from state reachable through the source version's REST API by following the [migration-fixture workflow](testdata/migrations/README.md); omit schema-only placeholder tables without REST behavior because they cannot contain production data. Migration tests consume archives through `NewFromMigrationFixture` and assert only through REST.
