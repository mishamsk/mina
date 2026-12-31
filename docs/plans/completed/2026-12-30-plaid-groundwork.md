# Plan: Plaid groundwork: provider configuration, provider state and Settings tabs (mina#sa8k)

## Goal

Mina learns that Plaid exists without yet connecting a bank. It reads the two Plaid keys and the Sandbox or Production setting, reads a provider configuration file that is already there, reports the provider and its connections through REST, the CLI and MCP, refreshes their health and bank balances through the real Plaid SDK, and shows Settings as tabs with a Plaid tab. Without the keys Mina behaves as it does today, and no test needs keys or the network.

- `[plaid] environment` and the two environment-only keys.
- The provider-configuration contract with declare and load, and its filesystem store.
- The Plaid provider: status, connections read from provider configuration, and refresh into provider state held in memory.
- Two REST operations under an address that names the provider, exposed on the CLI and MCP.
- Settings tabs: Mina, then Plaid, which shows status only.
- The Plaid test seam: a scripted bank, a guard that fails a test on any Plaid request it did not set up, and cleared keys.
- One launched-process script and one Docker check.

## Evidence

- The committed design is `docs/plaid.md`, `docs/import-semantics.md`, `docs/PLAID-TESTING.md`, `docs/settings-architecture.md#provider-configuration`, and the Settings parts of `docs/webui-design.md` and `docs/frontend-architecture.md`.
- `internal/appconfig`: `[inflation]` is the pattern for a TOML table with `env` tags, `secrets.go` holds the environment-only accessors, and `manifest.go` requires group and field metadata for every TOML field, so a `[plaid]` table appears in the settings read.
- `cfg.ConfigFilePath` is the resolved config-file location and may be empty.
- `internal/runtime`: `Dependencies.InflationHTTPClient` with `inflationProvider` is the pattern for an HTTP seam. Runtime has no notion of demo when it composes: `serve --demo` composes as usual and then seeds.
- `internal/apptest`: `NewResult` clears secrets around composition, puts the config-file location in a directory made for the test, and gives BLS a transport that fails the test (`bls.go`).
- `internal/httpapi/api_audit.go` records request and response JSON for every operation that is not a GET. Only `previewSQLWidget` records neither, through a comparison inside the middleware.
- The API's error codes are a closed list; `conflict` is the one that carries a refusal with its reason.
- `docker/compose.yaml` passes a fixed list of variables to the `mina` service and binds the config directory.
- `scripts/docker-service-test.sh` hands Compose the caller's environment apart from the variables it sets itself, and on any failure prints the whole container inspection, environment included.
- `cmd/mina/cli_smoke_test.go` gives scripts `mcpcall` and `mcplist`.
- `frontend/src/pages/status-page.tsx` holds the only tab strip, with a URL-owned `tab` and inline class strings. `frontend/src/features/settings` renders the settings read as one view.
- `just ui-evidence` serves `--demo` only. The browser tests seed one template with `--demo`, then give each test an ordinary `serve` on a copy of it with every `MINA_*` variable cleared, so a browser test sees Plaid as not configured.
- `github.com/plaid/plaid-go` is not in `go.mod`.

## Behavior

Host configuration:

- `MINA_PLAID_CLIENT_ID` and `MINA_PLAID_SECRET` are read from the environment only, beside the other secret accessors. An empty value is a missing key. Their values never reach a settings read, a response, a log line, an error, or an audit entry.
- `[plaid] environment` (`MINA_PLAID_ENVIRONMENT`) is `sandbox`, the default, or `production`. Any other value fails startup validation as other invalid settings do. Its metadata sits in a new Plaid settings group, which the settings read and the Mina tab gain.

Provider status:

- Not configured: a key is missing. Status names each missing key by its variable name. Provider configuration is not read, Plaid is not called, and nothing else in Mina differs from today.
- Ready: both keys are present, and provider configuration is absent, which means no connections, or readable.
- Provider configuration unreadable: both keys are present, and the file cannot be read, is not the declared document, or carries a version this binary does not know. Status gives a reason that holds nothing from the file, and the file stays as it is.
- Demo: a runtime option, set only by `serve --demo`. Plaid is then composed without keys and without a store, and reports demo with no connections.
- Neither the keys nor provider configuration can stop Mina from starting.

Provider configuration:

- The file is `provider-plaid.json` in the directory of the resolved config-file location, whether or not a config file exists there. A host without that location has no provider configuration.
- Services own the contract. A provider declares its id and the one document version it knows, and loads. A load answers absent, the document, or unreadable with a reason, and the version check lives once, with the contract. The provider layer implements it on the filesystem, and runtime gives the provider a store bound to its own file.
- The contract is shaped so that save is one more method with one implementation, and no caller of load changes.
- The file carries its version and the whole Plaid document of `docs/plaid.md#provider-configuration`: the household id, and for each connection the handle, access token, Item id, institution id and name, environment, client-id digest, and bank accounts with Plaid's account id, name, last digits, type, subtype, and mapping.
- Reading is strict: a field the document does not declare, or a connection without its handle, access token, or Item id, makes the whole file unreadable. A file that is only partly understood is never taken for an empty one.
- A connection counts only when its environment is the running one and its digest is the running client id's. Any other is kept in the file and left out of status and refresh.
- It is read once, when the app is composed. Nothing in this pull request writes, creates, renames, or removes it.

Status and connections, the read operation:

- It answers the state with its reason, whether each key is set, the provider's host settings as the settings read represents them and from the same startup snapshot, and the connections.
- A connection shows its handle, the bank's name, health as not checked yet, healthy, or needs repair with why, the consent expiry and whether it falls within 30 days of Mina's clock, the last error with its time, and its bank accounts.
- A bank account shows the bank's name for it, last digits, type, subtype, its mapping as stored (undecided, do not import, or the Mina account id with the first day), and the bank's balance with its currency and the time Mina read it.
- It never returns a key, the access token, Plaid's Item, institution, or account ids, the household id, or the digest.

Refresh:

- For each connection that counts, refresh calls `/item/get`. A healthy connection is then asked `/accounts/get`; one that needs repair is not.
- An Item error that asks for a new sign-in, whether Plaid reports it inside the Item or as the call's error, means needs repair. So does an Item that Plaid no longer knows. The two reasons are kept apart, because a repair cannot bring back an Item that is gone.
- Each Plaid call has its own short timeout inside the request's deadline, so one call without an answer leaves time for the connections after it.
- The consent expiry is `consent_expiration_time`.
- A bank account's balance is `balances.current`, matched by Plaid's account id to the accounts provider configuration holds; accounts it does not hold are ignored. The balance is kept in Mina's sign convention, so what is owed on credit and loan accounts is negative. There is no figure when Plaid gives none or only an unofficial currency code.
- An institution error is bank unavailable. Keys that Plaid rejects are not configured. A rate limit, a Plaid outage, no answer, and every other error are try later. The error is kept as that connection's last error with its time and cleared by its next successful refresh; the other connections are still refreshed, and nothing is retried.
- Health, consent expiry, balances, and last errors live in memory only. A restart or a new one-shot session starts at not checked yet.
- Refresh answers with the status after it ran, so a one-shot session sees the result.
- Refresh is refused with `conflict` and a reason, and without a Plaid call, when Plaid is not ready or in demo. In demo the reason is that it is unavailable in demo.
- The SDK gets the keys, the environment, and the API version explicitly, and its HTTP client from `runtime.Dependencies`.
- Plaid's raw errors, request ids, and bodies never reach a response, a log line, provider state, or the audit log.

Operations:

- The read and refresh sit under `/api/providers/{provider id}`, where the id is a closed list whose only value is `plaid`. Runtime hands the service its provider; nothing registers itself.
- Both are exposed on the CLI and MCP through `api/client-surfaces.yaml`, with no hand-written command. Refresh is marked as reaching outside Mina.
- Refresh is audited with its metadata only: no request or response body at any status.

Settings tabs:

- Settings has a URL-owned `tab`: Mina first and the default, then Plaid. An unknown value shows Mina, and switching keeps every other parameter of the address.
- The Mina tab is today's settings view, unchanged.
- The Plaid tab shows the provider's host settings, read-only with the same source indicators as the Mina tab, above one of: configured; why provider configuration cannot be read; or that Plaid is not contacted in demo.
- Without both keys the tab shows no settings, only which key is missing and that keys are set in the environment of the Mina process.
- It has no actions and no connection blocks. Its status lives in memory for the open tab and is never written to IndexedDB, `localStorage`, or `sessionStorage`.

## Decisions

- Refresh is built here, for REST, the CLI and MCP only. It is the one capability that calls Plaid without connecting a bank, so it is what makes the SDK wiring, the seam, the guard, and provider state provable in this pull request.
- Save arrives with its first caller, connect. Nothing here would call it, and its proof is a restart after a connect.
- Demo is a runtime option because demo must never read the keys or provider configuration, and today runtime cannot tell a demo process from another.
- A path parameter with one allowed value, not a Plaid-only address: the provider contract is service-owned and knows no provider, every later provider operation fits under the same address with handles in request bodies, and the generated id list keys the frontend's tab registry.
- Provider configuration is read only with both keys present. Without them nothing can be done with a connection, and Mina must behave as it does today.
- Status and refresh leave out connections made for another environment or client id, because the design says they are kept and ignored.
- A bank account has no identifier in responses here. The design gives it only Plaid's account id, which never leaves Mina.

## Left for the Next Pull Request

- Save, with the owner-only mode, the temporary file and rename, the check that provider configuration can be written, and its restart test.
- Connect, checking a sign-in, and accepting or declining one that looks like an existing connection; minting the household id and handles.
- Mapping, the suggested first day, and the mapping that waits for confirmation.
- Repair and disconnect.
- Import, bank changes, deletions, replacements, and the reading position.
- The loading operation, its Status module, and `[plaid] load_schedule_utc`.
- The migration, match links, and the Review page.
- The bank balance compared with Mina's, last load, and the period the bank returned.
- On the Plaid tab: connection blocks, every action including Refresh, and the sign-in flow. The Settings attention mark and bank feed state on account pages.
- Demo connections and the browser journey over them.
- Recorded Sandbox answers and their capture recipe.
- The audit-log test for sign-in, mapping, and disconnect.
- The launched-process assertions for a sign-in in a one-shot session and for the load schedule.
- Operating notes for Plaid in the README.

## Constraints

- No migration and no write to provider configuration. Nothing of a provider is written to the accounting database; a refresh leaves only its metadata audit entry there.
- Nothing from the list above is built here. Refresh does not grow toward repair, loading, or re-reading a connection's account list.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md`, and `docs/plans/completed/` do not change. The design documents listed under Evidence do not change either: where the code cannot follow one, stop and report it to the PR owner with the evidence and a proposed adjustment.
- The real SDK and the real adapter run in every test. Only the HTTP client is replaced; there is no stand-in provider above the adapter, and no failure is injected except as a scripted Plaid answer.
- No test, script, or recipe contacts Plaid, needs real keys, or passes on a Plaid variable from the caller's environment. Keys in tests, scripts, and screenshots are made up.
- Never print the environment or any `MINA_*` value, never open `.env` or `.envrc` files, and never use a deployed Mina or real household data.
- Mina is local, household scale, and one process: no retries, no backoff, no caching layer, and no handling or test for a failure that cannot realistically happen there. One place validates each thing.
- Tests stay inside the four classes of `docs/TESTING.md`. App-test fixtures use fixed handles, ids, and times.
- Services import neither `os`, `net/http`, nor the SDK. Provider packages are constructed only in `internal/runtime`, and new packages fall under the existing depguard rules.
- Prefer what the Plaid SDK and Mina's dependencies already provide. Package names in this plan are suggestions; the boundaries are not.
- The branch sits on the design commit. Rebase it onto `main` once the design pull request has merged there, before opening this pull request; if it has not merged by then, ask the PR owner.

## Success Criteria

- [x] With both keys, `mina client` against a server, the REST read, and the MCP tool report Plaid as configured with no connections.
- [x] Without the keys Plaid reports not configured and names them, and every existing test passes unchanged apart from the settings read gaining the Plaid group.
- [x] Under `serve --demo` Plaid reports demo whatever keys or provider configuration exist.
- [x] A prepared provider configuration is listed without any secret or Plaid id, refreshed through the SDK against scripted answers, forgotten by a restart, and byte-identical afterwards.
- [x] Every app-test client fails on a Plaid request its test did not set up.
- [x] Settings shows the Mina and Plaid tabs, and the Plaid tab shows status only.
- [x] `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated server, client, and frontend code agree; `just openapi-check` and `just frontend-openapi-check` pass.
- [x] Every touched package has current package docs through the `write-package-docs` skill, and exported Go APIs that cross packages are documented in code.
- [x] `PROJECT_STATE.md` states, in its existing form, that Settings has tabs and that Mina reports Plaid's configuration status with no bank import yet.
- [x] `just pre-commit`, `just test`, `just test-integration`, `just test-frontend-e2e`, and `just test-docker` pass on the final commit, and `just prose-fmt` leaves no change.
- [x] The pull request is open and ready for review with a conventional-commit title, the validation that ran, and `UI impact: yes` with the screenshots named in Task 4.
- [x] The pull request is recorded on mina#sa8k, which stays open; whoever started the implementer closes it after the pull request merges.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Mina reports Plaid's status and the connections of a prepared provider configuration

Everything in Behavior except Refresh and the Settings tabs. No Plaid SDK yet: this task reads keys, settings, and the file, and answers the read operation.

- Add the key accessors, the `[plaid]` table with its metadata and validation, and the demo option on `runtime.Options`, set by `serve --demo` and by a harness option.
- Add the provider-configuration contract in a service package and its filesystem store under `internal/providers`, which needs a `PACKAGE.md` and a `doc.go` for a new grouping directory.
- Add the service-owned provider contract with a thin service for the read, and the Plaid provider under `internal/providers` with its document types and the rule for connections that count. Record the digest's form in the provider's package doc, because prepared files depend on it.
- Add the read operation to `api/openapi.yaml` and `api/client-surfaces.yaml`, and regenerate with `just openapi` and `just frontend-openapi`.
- Harness: clear both Plaid keys around every client; an option that sets made-up keys for composition only; an option that places a prepared provider configuration in the client's config directory; a way for a second client to share that directory and the database; a helper that reads the file's bytes back.

- [x] App-tests through the generated client: no keys, both named, and the settings read shows the Plaid group with its default; one key, the other named; both keys and no file, configured with no connections; a prepared file, its connections and bank accounts listed with each mapping state, health not checked yet, and none of the forbidden values anywhere in the answer; an unparseable file, an unknown version, and a well-formed file of the known version whose connection lacks its access token, each off with a reason and the file's bytes unchanged; a connection made for the other environment and one made with another client id, both left out; the demo option with keys set and an unparseable file in place, reporting demo; the one-shot profile answering the same read.
- [x] App-tests on the host settings: `[plaid] environment` set in a config file and overridden from the environment through `WithSettingsSources`, with the settings read and the provider status agreeing on its value and source; another value refusing to start through `NewResult`; with both keys set, the settings read holding neither.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass; the last one because the settings read the frontend renders gains a group.
- [x] Commit as `feat(plaid): report provider status and prepared connections`.

### Task 2: Refresh reads health and balances through the real SDK, and tests cannot reach Plaid

Add the current major version of `github.com/plaid/plaid-go` to `go.mod`, kept tidy with `just tidy`, then the adapter, provider state, and the refresh operation as Behavior describes.

- The seam is one HTTP client on `runtime.Dependencies`, as `InflationHTTPClient` is for BLS. The endpoint stays the one the SDK derives from the environment setting, so a test can see which host a request names.
- Harness: a scripted bank that answers `/item/get` and `/accounts/get` in Plaid's wire format, by access token, including Plaid's error bodies and a call that gets no answer, and records the requests it received. It fails the test on any request it has no answer for, naming only the endpoint. Every client without one gets a transport that fails the test on any Plaid request. Build it so that later endpoints and recorded replays join the same seam.
- Replace the `previewSQLWidget` comparison in `internal/httpapi/api_audit.go` with one named list of operations audited with metadata only, holding that operation and refresh.
- Expose refresh in `api/client-surfaces.yaml` and regenerate.

- [x] App-tests on scripted answers: a healthy connection with a consent expiry and balances, including a credit account, an account with no figure, and an account the file does not hold; the consent reported as expiring once the fake clock is within 30 days; needs repair reported inside the Item, as the call's error, and for an Item Plaid no longer knows, each with its reason and no balance request; an institution error, a rate limit, and a call that gets no answer, each kept as the last error while another connection refreshes, then cleared by a successful refresh; rejected keys kept as the last error of the connection they were tried on; refresh refused with `conflict` when a key is missing, when provider configuration is unreadable, and in demo; a one-shot refresh answering the refreshed status.
- [x] An app-test proves that provider state is kept: a read on the same client after a refresh shows the same health, consent expiry, balances, and last errors, with no further Plaid request. A scripted error's message and request id, made distinctive, appear in neither answer.
- [x] An app-test proves the wiring: the recorded requests name the Sandbox host or the Production host as configured, carry the made-up keys and the API version, and send the prepared access token. Its prepared file also holds a connection made for the other environment and one made with another client id, with no answer scripted for either, so a request for one of them fails the test.
- [x] An app-test proves the restart rule: a second client on the same database and config directory reports not checked yet and no balances, and the file's bytes are unchanged.
- [x] An app-test reads the audit log through its API after a refresh and after a refused one, and finds each entry marked as holding neither request nor response JSON.
- [x] `just pre-commit`, `just test`, and `just test-integration` pass.
- [x] Commit as `feat(plaid): refresh connection health and bank balances`.

### Task 3: A launched process and the container report Plaid

- Add one script under `cmd/mina/testdata/script`, without network: with both made-up keys the CLI reports Plaid as configured with no connections; with one key it reports Plaid as off and names the missing one; a one-shot local session lists the connections of a prepared provider configuration, and its output holds no access token; against a served process with both keys, `mcpcall` reads the same status and `mcplist` shows the refresh tool as reaching outside Mina. The prepared file is literal JSON carrying the digest of the made-up client id.
- Pass `MINA_PLAID_CLIENT_ID`, `MINA_PLAID_SECRET`, and `MINA_PLAID_ENVIRONMENT` to the `mina` service in `docker/compose.yaml`, and update `docker/PACKAGE.md`.
- Before its first Compose call, `scripts/docker-service-test.sh` sets all three Plaid variables to made-up values of its own, so nothing from the caller's shell reaches a container.
- Its failure diagnostics print chosen state and health fields of the container in place of the whole inspection. No assertion or message prints a key.
- Add one check to it: with those keys the CLI inside the container reports Plaid as configured, and a provider configuration placed in the config directory is listed and byte-identical after the container is recreated.

- [x] `just pre-commit`, `just test-integration`, and `just test-docker` pass.
- [x] Commit as `test(plaid): cover provider status in a launched process and in Docker`.

### Task 4: Settings has tabs, and the Plaid tab shows the provider's status

Read `docs/frontend-architecture.md`, `docs/webui-design.md#status-and-settings`, and `docs/webui-theme-arcade-cabinet.md` first.

- Make the tab strip one shared piece that Status and Settings both use, without copying class strings, and leave Status looking and behaving as it does.
- `features/settings` owns the Mina tab and a tab registry keyed by the generated provider-id list, so a new provider id fails the type check until its tab exists. A new `features/plaid` owns the Plaid tab and calls only the provider's read operation. Wire them within the import rules of `docs/frontend-architecture.md`.
- The Plaid tab reuses the Mina tab's setting row and source indicators, and its loading and retry behavior.
- Give `just ui-evidence` an optional argument with two modes beside demo, both on the same throwaway setup without `--demo` and with every inherited `MINA_*` variable cleared: one without keys, and one with made-up keys set after the clearing. This is the only recipe change.
- Update `PROJECT_STATE.md` and the package docs of `frontend/src/pages`, `frontend/src/features/settings`, and `frontend/src/features/plaid`.

- [x] The browser test in `frontend/tests/e2e/settings-page.spec.ts` also covers the tabs: both show with Mina first; choosing Plaid changes the address and names both missing keys; reloading that address stays on Plaid; the Mina tab still shows the settings groups.
- [x] Screenshots at 1440x900 for the pull request: the Mina tab with the tab strip and the Plaid tab in demo, both from `just ui-evidence`; the Plaid tab naming both missing keys and the Plaid tab configured, from its other two modes. Screenshots are public: crop or cover the config-file location and the database path on the Mina tab.
- [x] `just pre-commit`, `just test`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(webui): add Settings tabs with a Plaid status tab`.
