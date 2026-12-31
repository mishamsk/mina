# Plan: Bank import through REST, the CLI and MCP: connect, load, and match links (mina#w2a8)

## Goal

A household connects a bank through Plaid, maps its accounts, loads its lines into the books, follows what the bank later changes, and settles what is left: match links to approve and bank lines to categorize. Every capability works from REST, the CLI and MCP. In the web UI only Status changes: it lists the loading operation, starts a load, and shows its run. No test needs keys or the network.

- One migration: import details, match links, and reading positions.
- Provider configuration is written: connect, mapping, repair, and disconnect.
- Loading on demand and on a schedule, following the bank's changes, deletions, and replacements, with its module on Status.
- Review tools on the transaction list, and match links of four kinds with their matcher.
- Recorded Sandbox answers with `just plaid-record`, and operating notes in the README.

## Evidence

- The design is on `main`: `docs/import-semantics.md`, `docs/plaid.md`, `docs/PLAID-TESTING.md`, `docs/settings-architecture.md#provider-configuration`, and the bank parts of `docs/webui-design.md`, `docs/frontend-architecture.md`, `docs/transaction-filter-dsl.md`, and `docs/recurring-transactions-semantics.md`. This plan restates none of it: each task names the sections it makes true, the scenario groups that prove it, and the sentences it edits.
- The branch `plaid-bank-import` starts from the head of the groundwork pull request (mina#sa8k). What that built:
  - Host settings: `MINA_PLAID_CLIENT_ID`, `MINA_PLAID_SECRET`, and `[plaid] environment` in a `plaid` settings group. The provider's read returns that group's fields whatever the provider's state, so a new `[plaid]` setting appears there and in the settings read with no further wiring.
  - `internal/services/providerconfig`: a `Store` with `Read`, and a strict, versioned `Load`. `internal/providers/providerconfig/file` is its one store. Nothing writes.
  - `internal/services/bankfeeds`: the `Provider` contract with `Status` and `Refresh`, and a `Service` over one provider that reads nothing of Mina's accounts. In a status a connection has its handle, a bank account has none, and a mapping shows the Mina account's id and the first day.
  - `internal/providers/bankfeeds/plaid`, on `github.com/plaid/plaid-go/v52`: built once in `internal/runtime/app.go` from the keys, the environment, the store, the clock, and `Dependencies.PlaidHTTPClient`. It reads provider configuration once when it is built, keeps only the connections of the running environment and client id, and never changes that list. What a refresh observed lives in memory by connection handle, and each call of a refresh has its own five-second limit. `NewDemo` is a provider with no connections.
  - Its document holds a household id and, on each connection, a digest of the client id.
  - `getProvider` and `refreshProvider` under `/api/providers/{provider_id}`, on the CLI as `providers get plaid` and `providers refresh plaid`, and in MCP as `providers_get` and `providers_refresh`.
  - `apiAuditMetadataOnly` in `internal/httpapi/api_audit.go`, the list of operations audited with metadata only.
  - `runtime.Options.Demo`, set by `serve --demo` and by `apptest.WithDemo`.
  - Harness, in `internal/apptest`: every client clears the two keys and fails on a Plaid request unless its test installs `FakePlaid`. `WithPlaidKeys`, `WithPlaidConnections` over `PreparedPlaidConnection`, and `WithPlaidConfiguration` prepare a client; `WithConfigDirectory` lets a second client share a config directory; `Client.PlaidConfiguration` returns the file's bytes. Every client has a config-file location.
  - `FakePlaid` answers `/item/get` and `/accounts/get`. An answer is keyed by the endpoint and the access token of the request and stays until the test replaces it. `PlaidError` and `PlaidNoAnswer` script failures, and `Requests` lists what was sent.
  - Settings tabs with a status-only Plaid tab, and `just ui-evidence <port> <mode>` with the modes `demo`, `no-keys`, and `made-up-keys`, the last two on empty books.
  - `cmd/mina/testdata/script/mina_plaid.txt`, the launched-process script, with a prepared file as literal JSON. The Plaid check in `scripts/docker-service-test.sh` sets its three Plaid variables to made-up values, places a prepared file, and finds it listed and unchanged after the container is recreated.
- `internal/store/migrations` ends at `00022_create_page.sql`. `imported_record_metadata` from `00012` holds a raw payload column, and its store in `internal/store/imported_metadata.go` has no caller in a service, an operation, or a test, so no database holds a row in it.
- `internal/apptest/testdata/migrations` holds archives through `v00021` and the rule for producing the next one.
- `internal/services/transactions`: a replacement keeps an existing record's source and outside id; a delete tombstones the transaction with the record links of its records, and nothing undoes it. Bulk reconciliation changes only the records it is given, and bulk account replacement refuses a system account and changes only the account.
- `internal/store/transactions.go` refuses to remove a record whose source is `IMPORTED` or that has an import-detail row. Database validation requires a settlement date on an active record of an owned or party account and none on a flow or system record.
- `internal/services/accounts/search.go` leaves system accounts out of the bulk source and replacement pickers.
- `internal/services/operationruns` lists five operations from one function, each with a typed status, start, and run. `internal/runtime/app.go` registers each with the runner and attaches a schedule only when one applies. `internal/background/runner.go` starts a run from an operation id alone, records it, and executes it later.
- `api/client-surfaces.yaml` gives each start a `run_wait`, so a local CLI session waits for the run it started.
- `frontend/src/features/status/operation-modules.tsx` maps every generated operation id to a module and every run to a concrete type, so a new operation id fails the type check until its module exists. The Status page refreshes when a run is started and does not watch it.
- A browser test runs an ordinary `serve` with every `MINA_*` variable cleared, so it has no keys.
- `internal/services/recurring` has `CatchUp` and `ConfirmExpected`, which takes a date and a settlement.
- `newDemoService` in `internal/runtime/app.go` shows how several services run in one database transaction under the leases.
- Startup validation skips an in-memory database; `internal/apptest/runtime/household_config_test.go` shows a test-owned database file closed and reopened with full validation.
- `internal/apptest` clears the Plaid keys around every client and fails a test on a Plaid request it did not set up.
- `just --dotenv-path <file> <recipe>` loads that file into the recipe's environment with none of its values on a command line.

## Decisions

Each one settles a detail the design leaves open, or takes out a rule that cannot apply in the target state of Constraints. The task named writes it into the owning document.

- **A bank account has a handle.** A client must name a bank account to map it, and Plaid's account id never leaves Mina. Mina mints the handle when it first saves a bank account and keeps it while Plaid's id for the account stays the same; an account that returns under a new id is a new bank account. The handle is a required field of the provider-configuration document. Task 2 writes this into `docs/plaid.md#provider-configuration` and the terms of `docs/import-semantics.md`.
- **The provider-configuration document loses two fields.** One set of keys serves one household, so every sign-in sends Plaid one fixed `client_user_id` and the household id goes. The host does not change its client id, so the client-id digest and the filter on it go. A connection still records its environment, and connections of the other environment stay in the file and are left out of status, refresh, and loads, because Sandbox and Production share one host. Nothing has written the file yet, so no file needs converting.
- **Connect saves what the finished sign-in carried**: the bank and its accounts go into provider configuration with the token. The reads after it only add health, consent, and balances, and any refresh or load repeats them, so nothing is left to resume. A repair is finished once the account list was read and saved. Tasks 2 and 7 write this into `docs/plaid.md`.
- **The write check is the one guard for a new token.** Connect asks whether provider configuration can be written before anything is created at Plaid. A save that still fails is reported as it is: Plaid holds a connection that Mina does not, and Plaid's dashboard shows it. Nothing is retried and nothing is removed at Plaid.
- **Services get a mapping snapshot** that clients never see: Plaid's account ids with each Mina account's id, creation time, and first day. A load compares it again just before its database transaction and discards the read when it changed, as `docs/import-semantics.md#loading` says. Nothing locks a mapping change against that moment: a change that lands in it is caught by the digest at the next load, which reads from the start.
- **Unlinking is setting a mapping back to undecided, and mapping to an account that is already fed moves the feed.** A mapped bank account can be set to undecided or do not import at any time; what it imported stays, and its Mina account is free for another bank account of any connection. Mapping a bank account to a Mina account that another bank account feeds unlinks that other one, which becomes undecided, and the answer names it. That makes a suggested mapping usable after a bank is connected again as new, where the suggested account is still fed by the old connection. Task 3 writes both into `docs/import-semantics.md#mapping`.
- **One migration, and it reshapes import details in place.** `imported_record_metadata` becomes the import details of `docs/import-semantics.md#terms`, and its unused store goes with the old shape.
- **A bank line is found through its import details.** The import looks for a known line among bank lines only, so what an ordinary record carries as its outside id never concerns it. The collision rule of `docs/import-semantics.md#bank-lines` goes, the transaction service gains no check of outside ids, and database validation checks only that no two bank lines share a provider id.
- **The import notes when a complete history leaves a line out.** A possible duplicate after a bank is connected again depends on it, and the matcher reads only records and import details. Import details gain one fact: when a read from the start with a complete history last left the line out. Such a read sets it for a bank line on a Mina account that one of the read connection's bank accounts feeds, whose bank day lies inside the period the read returned and whose id the read did not list. A read that lists the id clears it. Task 1 adds the column; Task 9 adds the rule and writes it into the terms and proposals of `docs/import-semantics.md`.
- **Import and match links write through the transaction service.** They get capabilities no REST operation has: set and move a provider id, tombstone one bank record, and two restores. A bank relisting restores only a bank-deleted line. Split apart restores a plain import with the bank's current facts. There is no general undo, no second SQL path for transactions, and no second validation.
- **One batch is one database transaction**, composed in `internal/runtime` the way `newDemoService` composes: a connection's lines with its reading position, and an approval with everything it merges.
- **The loading operation is there when Plaid is.** Its typed API and its Status module always exist. Runtime registers it when the provider is ready or in demo, and attaches the schedule only when `[plaid] load_schedule_utc` is set and the profile runs schedules. Without the keys, or with provider configuration that cannot be read, it is absent from the operation list, a direct start is refused with the reason, and its status and run reads answer not found. In demo it is listed and its start answers that it is unavailable in demo. Task 4 aligns the wording of `docs/plaid.md#loading-operation`.
- **A start hands its read-from-the-start flag to the run it starts**, and the run's detail is kept with the run.
- **Accepting a category suggestion is two existing operations**: bulk account replacement of `system:suspense`, then reconciliation. There is no accept operation. When the second fails, the line stays on the review list with its category until it is reconciled.
- **Bulk replacement of `system:suspense` by an owned or party account gives the record the bank record's settlement**, since such a record needs one. The category requirement applies only to a `flow` replacement of `system:suspense`. Task 8 writes this into `docs/import-semantics.md#review`.
- **An entry that carries an outside id of its own is never merged.** It is not a candidate for a link, and a link to it made by hand is refused with the reason. Task 9 writes that one sentence into `docs/import-semantics.md#proposals`.
- **The service decides what the provider cannot see.** Whether a mapping waits for confirmation and how the bank's balance compares with Mina's are computed on each status read, because only a service can read Mina's accounts. The suggested first day is a read of its own for a Mina account, because it depends on the account the person picks.
- **CLI and MCP expose every new operation.** Those that reach Plaid are marked as reaching outside Mina, and disconnect as destructive. A local CLI session waits for the load it started.
- **Only the import scenario runs on both recorded and scripted answers.** It is written once, with assertions that hold for any bank data. The other five recorded scenarios (connect, repair, needs repair, disconnect, updates) run on their recordings only, and keep scripted tests of their own that check more, such as exact requests, the stored file, and a restart.
- **A run's detail for a connection has no screenshot and no browser test.** Nothing gives a launched process a connection without Plaid. App-tests cover what the detail holds, and the pull request names it as the state `just ui-evidence` cannot show.

## Keys, Recordings and People

What needs keys:

- Tasks 1 to 10 need no Plaid keys. Task 11 needs Sandbox keys.
- If the keys are not there when Task 11 is reached, the implementer writes its code, reports to the PR owner, and stops: no recording is written by hand, and the pull request is not opened as complete without the recordings unless the PR owner says so.

How the keys travel:

- They live in a file outside the repository that the PR owner names, holding `MINA_PLAID_CLIENT_ID` and `MINA_PLAID_SECRET` and nothing else.
- They enter a process only as `just --dotenv-path <keys file> <recipe>`, pass from that recipe's environment into the SDK's memory, and go nowhere else.
- Never done: opening, copying, or sourcing the file; echoing or listing the environment; putting a key into an argument of any command, a test flag, a file, a log line, a trace, a recording, or a message.
- One recipe reaches Plaid with the keys: `just plaid-record`. It sets the Sandbox environment itself and uses an HTTP client that refuses every other host, redirects included. `just plaid-sign-in` has no keys and opens only the address in the file it is given.
- The code that lets the test harness reach Plaid and read the keys is compiled only under a build tag that only `just plaid-record` sets. `just test` cannot record, and the harness guard stays as it is.

What record mode shows:

- Everything record mode writes, to the terminal, to a log, or to a recording, passes the scrubber first, which holds every live value of the run in memory. A failure names the scenario and the step, never a value, a request, an answer, or Plaid's error text.
- A recording holds no header. Replay compares requests after the same normalization the scrubber applies.
- A transaction recording starts from a prepared connection. In record mode the Sandbox preparation puts the live one there; on replay the harness puts one that carries the recording's placeholders. The preparation's own calls are never recorded.
- A new recording is written as a candidate in a private temporary directory outside the repository. There, in this order: it is scrubbed; the recorder searches it in process for every key, token, address, and id the run used, also in their encoded forms; it replays offline in a fresh process with no keys and a set clock, with its scenario passing. Only then does it replace the tracked file, and only then is it read as a diff. Nobody searches for a live value from a command line.

How the sign-in address travels:

- Two recordings need Plaid's Sandbox sign-in page: a finished connection and a finished repair. Transaction recordings need no browser.
- The address goes from Plaid into the recorder's memory and from there into a file that only its owner can read, in the private temporary directory. Record mode prints that file's path and waits until the file is gone, at most the thirty minutes the address lives.
- `just plaid-sign-in <address file>` completes the page. This helper reads the address itself, opens it in a fresh private browser context that keeps no history, trace, video, or network log, signs in with Plaid's public test login (`user_good` with `pass_good`), deletes the file, and prints one fixed outcome. When it fails it prints the step it reached, never the page's address or the browser's own error.
- Never done: printing the address; passing it to a command or to an agent's tool, where only the file's path may go; opening it in a browser that an agent drives step by step; reading the page's address, markup, or network traffic.
- While building the helper the implementer may look at pictures of the page that the helper saves in the private directory. They are deleted with it.
- If the helper cannot complete Plaid's page, the repository owner opens the address from the file himself in a private window while record mode waits. Hand-written answers in place of a recording need the PR owner's word.

## Size

Rough counts of hand-written lines, tests included and generated code and recordings left out.

- Task 1: 800. Task 2: 3,100. Task 3: 1,600. Task 4: 3,600. Task 5: 4,350. Task 6: 1,550. Task 7: 1,250. Task 8: 2,050. Task 9: 6,000. Task 10: 250. Task 11: 2,200.
- About 26,750 in all. One implementer carries it as a sequence of sessions on one branch. Every task ends green and committed, so a session can end after any task and the next one starts from this plan and the branch.

## What `main` Offers After This Pull Request

This pull request is complete by itself. Nothing in it may assume that a later one exists: no operation, field, or screen is left half-built for one, and no document or project state promises one.

- Offered: existing books migrate; a household with keys connects, maps, loads on demand and on a schedule, repairs, disconnects, reads the review list with suggestions, and settles match links, all through REST, the CLI and MCP; Status lists the loading operation, starts a load, and shows its run; imported lines appear on the transaction screens as ordinary transactions with a `system:suspense` side.
- Not offered: the Plaid tab beyond status, mapping or sign-in in the browser, bank details in transaction detail, a bank line filter control, `system:suspense` in Account Replace, a Review page, and bank data in demo, where Plaid reports demo with no connections.
- Without the keys nothing changes but the settings read and the provider read, which gain the load schedule.

## Constraints

- The target state is one household, one person and the agents acting for that person, one database, and one process on one host, with Plaid as the only provider, the owner's own keys, and Sandbox first and Production later on that host. What happens there: restarts and upgrades; new, changed, and deleted lines and pending lines that post; a bank asking for a new sign-in; a bank connected again as new; entries typed, categorized, edited, and deleted; rate limits and an unreachable bank; rarely, a backup put back.
- Build and test only what can happen there. Nothing guards against a second provider, a second tool writing provider ids, a second user, a second database on the same provider configuration, another household's file, or a changed client id. Where one cheap rule keeps the books safe, it gets one test and no permutations.
- The design documents own behavior. A detail one leaves open is the implementer's to settle, and a rule that comes of it is written in the owning document in the same commit. Each task's document edits land in that task's commit, so the documents and the code tell one story. Where the code cannot follow the design's meaning, stop and report to the PR owner with the evidence and a proposed adjustment.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md`, and `docs/plans/completed/` do not change.
- One migration. Later tasks reshape it in place until the pull request merges; nothing else changes the schema.
- The accounting database never holds a Plaid account id, a Plaid Item id, a token, or a raw answer. A load never writes provider configuration.
- What may be seen, by kind of value:
  - The two keys and Plaid's tokens stay in memory, and the access token also in provider configuration. They reach no response, log line, audit entry, recording, or screenshot.
  - Plaid's ids of Items, institutions, and accounts stay in memory and in provider configuration. They reach no response, log line, audit entry, or the accounting database.
  - The bank's id of a line is the record's `external_id`. It shows wherever a record's outside id shows, and an ordinary edit of an imported transaction is audited like any edit.
  - The sign-in address lives in provider state and is returned once, to the caller that started the sign-in. The status lists a sign-in in progress without it.
  - Plaid's raw errors, request ids, and bodies reach no response, log line, provider state, or audit entry.
  - Handles travel in request bodies, never in addresses.
- The real SDK and the real adapter run in every test. Only the HTTP client is replaced, and there is no stand-in provider above the adapter. A failure is a scripted Plaid answer.
- Tests stay inside the four classes of `docs/TESTING.md`, with fixed handles, ids, and times. No test code under `internal/tools/**`.
- No test, script, or recipe contacts Plaid or needs keys, except the recipes that Keys, Recordings and People names, which never run in tests, pre-commit, or CI.
- Never print the environment or any `MINA_*` value, never open `.env` or `.envrc` files, and never use a deployed Mina or real household data.
- Mina is local, household scale, and one process: no retries beyond those the design names, no backoff, no caching layer, and no handling or test for a failure that cannot realistically happen there. One place validates each thing. Nothing polls for a sign-in; the browser that started a load may watch that one run until it ends.
- Services import neither `os`, `net/http`, nor the SDK. Provider packages are constructed only in `internal/runtime`. The import rules, match links, and loading name no provider. New packages fall under the existing depguard rules.
- Prefer what the Plaid SDK and Mina's dependencies already provide. Package and recipe names in this plan are suggestions; the boundaries are not.
- The Status module follows `docs/frontend-architecture.md`, `docs/webui-design.md#status-and-settings`, and `docs/webui-theme-arcade-cabinet.md`. No other screen changes.
- Screenshots are public: made-up keys only, with the config-file location and the database path cropped or covered.
- Rebase the branch onto `main` once the groundwork pull request has merged there, before opening this one; if it has not merged by then, ask the PR owner.

## Success Criteria

- [ ] On scripted answers, through REST: a bank is connected, its accounts are mapped, a load imports their lines, later loads follow changes, deletions, and replacements, a needed repair is made, a mapped account is unlinked and linked again, and a disconnect removes the connection and keeps the transactions.
- [ ] A restart keeps connections, mappings, and reading positions, and forgets health, balances, last loads, sign-ins, and runs.
- [ ] Match links of all four kinds are proposed, approved, rejected, split apart, and made by hand, and full database validation passes after each scenario.
- [ ] The review list, category suggestions, and the bank's balance compared with Mina's read as `docs/import-semantics.md#review` says.
- [ ] Every scripted and recorded scenario group of `docs/PLAID-TESTING.md`, as the tasks edit it, has its tests, and so do its audit-log, migration, and launched-process classes.
- [ ] `docs/import-semantics.md`, `docs/plaid.md`, and `docs/PLAID-TESTING.md` carry every edit the tasks name, and neither they nor the code hold a rule for a case outside the target state.
- [ ] Without the keys nothing contacts Plaid, provider configuration is neither read nor written, the operation list is the one before this pull request, and every earlier test passes unchanged apart from the settings read and the provider read gaining the load schedule.
- [ ] The tracked recordings passed the gates in the order given above and replay offline in `just test`.
- [ ] `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated server, client, and frontend code agree; `just openapi-check` and `just frontend-openapi-check` pass.
- [ ] Every touched package has current package docs through the `write-package-docs` skill, and exported Go APIs that cross packages are documented in code.
- [ ] `PROJECT_STATE.md` and the README describe bank import as Task 10 says.
- [ ] `just pre-commit`, `just test`, `just test-integration`, `just test-frontend-e2e`, and `just test-docker` pass on the final commit, and `just prose-fmt` leaves no change.
- [ ] The pull request is open and ready for review with a conventional-commit title, the validation that ran, and `UI impact: yes` with the screenshots of Task 4 and the state that `just ui-evidence` cannot show.
- [ ] The pull request is recorded on mina#w2a8, which stays open; whoever started the implementer closes it after the pull request merges.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: The database holds import details, match links, and reading positions

Makes true: the database parts of `docs/import-semantics.md#where-state-lives`, the import details of `#terms`, the link fields of `#match-links`, and the first bullet of `#reading-position`.

- Add the migration with the next free number: import details reshaped from `imported_record_metadata`, without a raw answer and with the bank's last amount and currency, the bank-deleted mark, and the time a complete history last left the line out; match links with two records, kind, state, exact flag, basis, and the absorbed record, at most one for a pair and kind whichever way round; one reading position for each provider and connection handle, holding the opaque position and the mapping digest.
- Remove the store of the old table. Stores for the new tables arrive with the task that first uses them.
- Update the schema artifact with `just accounting-schema`, the pinned hash in `internal/store/db_validation.go`, and database validation for the new tables: no two bank lines share a provider id, tombstoned ones counted; a link's records exist; an approved link names the record it absorbed.
- Produce `v00022` as `internal/apptest/testdata/migrations/README.md` says, from `main`, holding data.

- [x] A migration app-test opens the archive: its transactions read as before, and full validation passes.
- [x] `just accounting-schema-check`, `just pre-commit`, and `just test` pass.
- [x] Commit as `feat(store): add import details, match links and reading positions`.

### Task 2: A bank is connected and disconnected, and provider configuration is written

Makes true: `docs/import-semantics.md#connections` apart from repair, `docs/plaid.md#connecting-a-bank` and `#connection-budget`, the write rules of `docs/settings-architecture.md#provider-configuration`, and the sign-in and disconnect lines of `docs/import-semantics.md#operations`.

- The provider-configuration contract gains save, with one implementation: the whole file replaced through a temporary file beside it and a rename, readable and writable by its owner only. It also answers whether it can be written, which connect asks before anything is created at Plaid.
- The document changes as Decisions says: the bank-account handle arrives, and the household id, the client-id digest, and the filter on that digest go. A bank account without its handle makes the file unreadable, as a connection without its handle does. Prepared files in the tests, in the launched-process script, and in the Docker check change with it, and `PlaidClientIDDigest` and `PlaidTestHouseholdID` leave the harness.
- The provider keeps the whole loaded document in memory, connections of the other environment included, and a save writes all of it. Its connection list now changes while Mina runs, so it is read and changed under the provider's own lock.
- Sign-ins live in provider state. Add starting one to connect, checking one, and accepting or declining one that looks like an existing connection, with the order of `docs/plaid.md#connecting-a-bank`. Only the start returns the address. A sign-in is completed once, and a check after a finished one answers connected and exchanges nothing. A one-shot session answers that a sign-in needs the running server.
- Add disconnect, which also deletes the connection's reading position.
- These operations sit under `/api/providers/{provider id}` with handles in request bodies, are exposed in `api/client-surfaces.yaml`, and join the list audited with metadata only. Starting a sign-in and disconnect answer that they are unavailable in demo.
- Harness: the scripted bank answers `/link/token/create`, `/link/token/get`, `/item/public_token/exchange`, and `/item/remove`. The first three carry no access token, so their answers are keyed by what the request does carry. One client option leaves a client without a config-file location.
- Document edits:
  - `docs/plaid.md#provider-configuration`: every sign-in sends one fixed `client_user_id`, and the document holds no household id; a connection holds no digest of the client id; a bank account holds its handle; "A connection made in another environment is kept and ignored."
  - `docs/plaid.md#connecting-a-bank`: the link token carries the fixed `client_user_id`; connect saves the bank and the accounts the finished sign-in carried; the sentence on a failed save becomes the rule of Decisions.
  - `docs/import-semantics.md#terms`: a bank account is named by a handle Mina mints.
  - `docs/PLAID-TESTING.md`, Sign-in group: remove "two checks at once" and "a token that cannot be saved".

- [x] App-tests for the **Sign-in** group of `docs/PLAID-TESTING.md` as edited: every scenario it lists.
- [x] In that group: on a client without a config-file location, provider configuration that cannot be written is found before any exchange request; after the reads that follow an exchange fail, the connection is listed with its accounts, and a refresh then gives its health.
- [x] App-tests for save: the file's mode is owner-only, and a connection made for the other environment is still in the file after a save.
- [x] App-tests for disconnect: Plaid confirms; Plaid answers that the Item does not exist; Plaid gives another error, and the connection stays in the file and in the status.
- [x] An app-test reads the audit log after a finished sign-in and a disconnect and finds no token, sign-in address, handle, or Plaid id in it.
- [x] The launched-process script also shows a one-shot session answering that a sign-in needs the running server.
- [x] `just pre-commit`, `just test`, `just test-integration`, `just test-frontend-e2e`, and `just test-docker` pass; the frontend run because the status read the Plaid tab renders gains fields, and the Docker run because its prepared file changes.
- [x] Commit as `feat(plaid): connect and disconnect a bank`.

### Task 3: Bank accounts are mapped to Mina accounts, unlinked, and mapped again

Makes true: `docs/import-semantics.md#mapping`.

- Add the set-mapping operation: mapped with a first day, do not import, or undecided, at any time, named by the connection's and the bank account's handles in the request body, audited with metadata only, and exposed in `api/client-surfaces.yaml`. It works one-shot. Setting a mapping again confirms one that waits.
- Unlinking and the moved feed follow Decisions: the answer to a mapping that takes over a fed Mina account names the bank account it unlinked.
- The status read gains, for each bank account, its handle, the mapped account's display name, whether the mapping waits for confirmation and why, and for an undecided account the Mina account that another connection of the same bank suggests.
- Add the read of the suggested first day for a Mina account, with what it is based on. Its first branch, the account's newest posted bank line, has nothing to read until Task 5 and is proven in Task 7.
- Add the mapping snapshot of Decisions.
- Document edits:
  - `docs/import-semantics.md#mapping`: add unlinking and the moved feed; remove "A copy of the same database passes this check."
  - `docs/import-semantics.md#operations`: name the read of the suggested first day.
  - `docs/PLAID-TESTING.md`, Provider configuration group: the last scenario becomes "a mapping whose Mina account is gone".

- [x] App-tests: each rule of the section that refuses a mapping, and each that accepts one; a mapped bank account unlinked, and another one mapped to the Mina account it fed; a mapping to a Mina account that is still fed, which unlinks the other bank account and names it; a mapping whose Mina account is gone, waiting with its reason until the bank account is mapped again; the suggested first day for an account with posted records and for one without; a suggestion from another connection of the same bank, not applied until asked.
- [x] App-tests: a second client on the same database and config directory reads the same mappings; a one-shot session sets a mapping and the file holds it.
- [x] The audit-log test of Task 2 gains a mapping change and a refused one, and finds no handle, Plaid id, or mapping in the log.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(plaid): map bank accounts to Mina accounts`.

### Task 4: The loading operation reads each connection and reports, on demand and on a schedule

Makes true: the run order, the skipping rules, and the schedule of `docs/import-semantics.md#loading`; the read and loading lines of `#provider-contract`; the loading line of `#operations`; `docs/plaid.md#reading-changes`, `#errors`, and `#loading-operation`; the load schedule in `docs/plaid.md#configuration`; the loading module of `docs/webui-design.md#status-and-settings`.

- The provider reads a connection's changes from a position, as `docs/plaid.md#reading-changes` says, and turns Plaid's errors into the contract's kinds. A page of 500 lines can take longer than a refresh call's five seconds, so a read's calls get a limit of their own.
- Add `plaid-transaction-loading` with its typed status, start, and run, registered as Decisions says. The start takes the read-from-the-start flag, and a start during a run is recorded as skipped.
- A run does recurring catch-up, then for each connection its health, its account list with balances, and the read of its changes outside any database transaction. Nothing is applied and no position is stored until Task 5 adds that step.
- The run's detail has its whole shape now: for each connection whether it was read from the start and why, what was added, changed, deleted, and left out with the reason, or why it was skipped, and how many links were proposed.
- Add `[plaid] load_schedule_utc` with its metadata and startup validation. Pass `MINA_PLAID_LOAD_SCHEDULE_UTC` in `docker/compose.yaml`, set it in `scripts/docker-service-test.sh` beside the other Plaid variables, and update `docker/PACKAGE.md`.
- Provider state and the status read gain the last load, its error, and the period the bank returned.
- Expose the three operations in `api/client-surfaces.yaml`, the start with `run_wait`.
- Frontend: the operation's module in the Status registry, with its run detail and a Run now that offers reading from the start. The browser that started a load watches that run until it ends and then refreshes what is mounted. Update the package docs of `frontend/src/features/status`.
- Harness: the scripted bank answers `/transactions/sync` with pages, positions, and Plaid's errors, each page keyed by the position its request carries.
- Document edits:
  - `docs/plaid.md#loading-operation`: the wording of Decisions on when the operation is registered.
  - `docs/PLAID-TESTING.md`: the Trouble group says that each of its scenarios runs beside a connection that loads, and the Reading group loses "one connection failing while another loads".

- [x] App-tests for registration: without the keys the operation list is the one before this pull request and a direct start is refused with the reason; with the keys the operation is listed as manual; with a schedule it is listed as scheduled, and with the fake clock a run starts; a one-shot session starts a load and schedules none; in demo it is listed and its start answers unavailable.
- [x] App-tests on connections whose accounts are undecided, from the **Reading** group: several pages; data changing while pages are read; history not ready yet. The whole **Trouble** group, each scenario with a second connection that is still read.
- [x] The launched-process script shows the loading operation as scheduled with a schedule and as manual without one, and a manual start with no connection ending as succeeded through the CLI.
- [x] Screenshots at 1440x900 from `just ui-evidence` in its `made-up-keys` mode, where Plaid is ready with no connection and the books are empty: Status with the loading operation and its Run now offering a read from the start; the detail of a finished run that had no connection to read.
- [x] `just pre-commit`, `just test`, `just test-integration`, `just test-frontend-e2e`, and `just test-docker` pass.
- [x] Commit as `feat(plaid): run the loading operation on demand and on a schedule`.

### Task 5: A load keeps the books equal to what the bank says

Makes true: `docs/import-semantics.md#bank-lines`, `#bank-changes`, `#deletions`, and `#replacements-the-bank-names`; the batch and snapshot rules of `#loading`; of `#reading-position`, when a position is written, read, and refused.

- The import service applies a connection's read as one batch in one database transaction that also stores the new reading position with its digest: replacements the bank names, then changes, then deletions, then new lines. It compares the mapping snapshot again just before that transaction and discards the read when it changed.
- A read from the start applies the history alone in this task; Task 6 adds the changes since a stored position.
- The transaction service gains the capabilities of Decisions. The import finds a known line among bank lines only.
- Reconciling a bank line marks every active record of its transaction reconciled, through bulk reconciliation and through a replacement.
- A transaction read shows a bank line's import details, read-only.
- The recorded import scenarios are written here as Decisions says: a first import for two accounts, a repeat load that changes nothing, a load after a restart that sends the stored position, and a read from the start that changes nothing.
- Harness: a scripted answer can run a step of the test before it is given, which is how a mapping changes while a load reads.
- Document edits:
  - `docs/import-semantics.md#bank-lines`: "Every provider id belongs to exactly one bank line, counting tombstoned ones", and the sentence on a collision goes.
  - `docs/PLAID-TESTING.md`, Reading position group: remove "a connection with no position, where a deletion made before the read stays in the books", and the last scenario becomes "a mapping changed while a load is reading".

- [x] App-tests: the recorded import scenarios on scripted answers, with a credit account, pending and posted lines, and a line before the first day; a one-shot load.
- [x] App-tests from the **Reading** group: a line that cannot be booked. The Trouble scenarios of Task 4 now also find the other connection's lines in the books.
- [x] App-tests for the **Bank changes** group apart from the approved transfer, the **Deletions** group apart from the merged entry and the approved transfer, and the whole **Replacements** group, where pending to posted is proven with the same amount in one load and with a tip across two.
- [x] App-tests from the **Reading position** group: no position written until the history is complete; a position Plaid does not accept, kept, then replaced by a start that reads from the start; a mapping changed while a load is reading, which discards that read.
- [x] App-tests: reconciling the bank record alone, through bulk reconciliation and through a replacement, reconciles every active record of its transaction; a disconnect after a load keeps the imported transactions and deletes the reading position.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(plaid): import bank lines and follow bank changes`.

### Task 6: Reading positions hold through restarts, a restored backup, and mapping changes

Makes true: the rest of `docs/import-semantics.md#reading-position`.

- A read from the start reads the history and, when a position is stored, the changes since it, and applies both as one batch in which reported changes and removals win. When either read fails, nothing is applied and the position stays.
- Document edits:
  - `docs/import-semantics.md#reading-position`: "A restart and a restored database each continue from the position that database holds", without the copy of a database.
  - `docs/PLAID-TESTING.md`, Reading position group: remove "a copy of the database that loads without moving the original's position" and "that mismatch from each side, a restored database and a restored provider configuration, with two valid accounts and different first days".

- [x] App-tests for the rest of the **Reading position** group as edited: a restart that continues from the stored position and applies a deletion made meanwhile; a restored older database, as a reopened earlier copy, which loads what changed since its own position; a mapping that differs from the one the position was read under; a history that arrives in two parts across a restart; a pending bill line the bank no longer lists; a first day moved earlier; an account mapped after earlier loads.
- [x] `just pre-commit` and `just test` pass.
- [x] Commit as `feat(plaid): read from the start after a restore and after mapping changes`.

### Task 7: A connection is repaired, and a bank connected again gets its suggestions

Makes true: `docs/plaid.md#health-and-repair`, and the repair lines of `docs/import-semantics.md#connections`.

- Starting a sign-in takes an existing connection for repair. A finished one exchanges nothing and reads the account list again: a newly shared account and an account under a new id start undecided with a new handle and a suggestion, and one no longer shared keeps its mapping and its lines.
- A check answers repaired only once the account list was read and saved.
- Document edit, `docs/plaid.md#health-and-repair`: a repair is finished once the account list was read and saved.

- [x] App-tests for the **Repair** group.
- [x] App-tests from **Connecting again as new**: the suggested mapping, applied while the old connection's account still feeds the Mina account, which unlinks that one; the suggested first day after the account's newest posted bank line.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(plaid): repair a bank connection`.

### Task 8: The review list, category suggestions, and the bank's balance

Makes true: `docs/import-semantics.md#review`, and `bank_line` in `docs/transaction-filter-dsl.md`.

- Add the `bank_line` filter field.
- On request the transaction list adds a category suggestion to each plain import.
- Bulk account replacement accepts `system:suspense` on plain imports, with the category and settlement rules of Decisions. Account search stays as it is, so no picker of the web UI offers `system:suspense`.
- The status read compares each mapped bank account's balance with the Mina account's posted balance and its balance with pending records.
- Document edit, `docs/import-semantics.md#review`: an owned or party replacement of `system:suspense` takes the bank record's settlement, and the category is required only for a `flow` replacement.

- [x] App-tests for the **Review and balance** group.
- [x] App-tests: the review filter lists unreconciled bank lines and leaves out reconciled ones; accepting a suggestion through the two operations takes a line off the list; a line categorized and not reconciled stays on it until it is reconciled.
- [x] App-tests for the bulk replacement: `system:suspense` refused on a transaction that is not a plain import; a `flow` replacement of it refused without a category; an owned replacement of it leaving a record with the bank record's settlement, and full validation passing.
- [x] An app-test in which a connection's balance read succeeds and its read of changes fails: its accounts read as not compared, while another connection's still compare.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(review): list unreconciled bank lines with category suggestions`.

### Task 9: Match links are proposed, approved, rejected, and split apart

Makes true: `docs/import-semantics.md#match-links` and `#recurring-transactions`, the match-link line of `#operations`, and the expected-bill line of `docs/recurring-transactions-semantics.md`.

- The import notes what a complete history left out, as Decisions says.
- The matcher runs at the end of every load and on a find-links request, after recurring catch-up, and reads only records and import details. A run's detail carries how many links were proposed, and the Status module shows it.
- Add the operations: list by state, kind, or account, paged with its total like the other lists and with what approving would discard; find links; link two records by hand; approve, for one link and for several as `#approval` says; reject; split apart. Expose them in `api/client-surfaces.yaml`.
- An approval is one database transaction with the revision checks of `#approval`. An expected-bill approval confirms through the recurring service inside it.
- An entry that carries an outside id of its own is never a candidate, and a link to it made by hand is refused, as Decisions says.
- Document edits:
  - `docs/import-semantics.md#terms` and `#proposals`: import details hold when a complete history last left the line out, and that fact is what the second kind of earlier line in a possible duplicate rests on.
  - `docs/import-semantics.md#proposals`: one sentence on an entry that carries an outside id of its own.
  - `docs/PLAID-TESTING.md`, Match links group: remove "two such look-alikes, both proposed and neither exact, then one approved, split apart, and the other approved, through a reload".

- [x] App-tests for the **Match links** group as edited: every scenario it lists. Each runs on a test-owned database file that is closed and reopened with full validation at its end.
- [x] App-tests left by earlier tasks, validated the same way: an amount changed on an approved transfer; the deletion of an entry merged with its bank line and of one half of an approved transfer; from **Connecting again as new**, the leftover pending line and the first day moved back, which also prove what a complete history left out.
- [x] An app-test for an entry with an outside id of its own: no link is proposed, and a link by hand is refused with the reason.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(matchlinks): propose, approve, reject and split apart match links`.

### Task 10: Operating notes and project state

- README: under the Docker deployment, how the keys and the schedule are set, that `provider-plaid.json` lives in the config directory and is backed up with it and not with the database, what losing it or restoring an older copy means, the connection budget, and that a restored database needs its mappings and first days checked before the next load. Link to `docs/plaid.md` for the rest.
- `PROJECT_STATE.md`, in its existing form: replace the statement about imported-record storage, and the sentence that nothing connects a bank or imports bank data yet, with what bank import delivers through REST, the CLI, MCP, and Status.

- [x] `just prose-fmt` leaves no change.
- [x] Commit as `docs(plaid): add operating notes for bank import`.

### Task 11: Recorded Sandbox answers replay in the tests

Makes true: `docs/PLAID-TESTING.md#recorded-answers` and `#capturing-recordings`. Needs Sandbox keys. Keys, Recordings and People owns how keys, addresses, and candidates are handled; nothing here loosens it.

- The harness gains a second source at the same seam: a replay that uses every recorded answer once, in order, and fails on a request that differs from the recorded one.
- `just plaid-record` runs the recorded scenarios in record mode against Sandbox under its build tag, with the Sandbox preparation kept apart from product code and from the recordings.
- `just plaid-sign-in` is the helper for the two sign-in pages.
- Capture the scenarios the document lists, read each as a diff after its gates, and commit them as readable JSON with their notes.
- Correct every scripted answer that a recording shows to differ from what Plaid sends.
- Document edit, `docs/PLAID-TESTING.md#capturing-recordings`: name the helper, say that a transaction recording replays from a prepared connection, and give the gates their order.

- [x] The recorded scenarios pass on replay in `just test`, with no keys and no network.
- [x] `just pre-commit`, `just test`, and `just test-integration` pass.
- [x] Commit as `test(plaid): replay recorded Sandbox answers`.
