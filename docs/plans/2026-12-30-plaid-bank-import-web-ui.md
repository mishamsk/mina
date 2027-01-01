# Plan: Bank import in the web UI: demo data, the Plaid tab, and Review (mina#jh48)

## Goal

A person does in the browser what bank import (mina#w2a8) made possible through REST, the CLI and MCP: manage connections and mappings on the Plaid tab, see the feed on account pages, and settle match links and bank lines on a Review page. Demo mode shows all of it on made-up data. No test needs keys or the network. The pull request ends where the repository owner checks Plaid's real Sandbox sign-in by hand.

- Demo connections, bank lines, links, and finished loads.
- The whole Plaid tab, bank feed state on account pages, and the Settings attention mark.
- The Review page with its match links widget, category suggestions, bank details in transaction detail, the bank line filter dimension, `system:suspense` in Account Replace, and the Review count.
- The browser journey of `docs/PLAID-TESTING.md`.
- The recipes and the checklist for the manual Sandbox check.
- The content for the repository owner's approval of the pull request.

## Evidence

- The design is on `main`: `docs/import-semantics.md`, `docs/plaid.md`, `docs/PLAID-TESTING.md`, and the bank parts of `docs/webui-design.md` and `docs/frontend-architecture.md`. This plan restates none of it: each task names the sections it makes true.
- The branch starts from the bank import (mina#w2a8) pull request's branch, `plaid-bank-import`, and is rebased when that branch moves.
- `main` also holds the first part of report pages, and more of that work is landing in the tables this plan adds to: the widget kinds and built-in pages of `internal/services/pages`, and the frontend's widget registry.
- Bank import gives these operations. Where a name here differs from the generated client, the generated client is right.
  - `getProvider`: state and reason, keys, host settings, sign-ins in progress without their addresses, and connections. A connection has its handle, bank name, health with a repair reason, consent expiry with an expiring flag, last error, last load with a skip reason, the period the bank returned, and its bank accounts. A bank account has its handle, name, last digits, type, mapping (state, Mina account id and name, first day, and why it waits), a suggested Mina account, the bank's balance, and its comparison with Mina's.
  - `startProviderSignIn` answers the sign-in and its address once; `checkProviderSignIn` and `decideProviderSignIn` answer the sign-in, whose states are pending, looks like existing with what matched, connected, repaired, declined, exited, and expired. Deciding a sign-in that waits for no answer returns it as it is.
  - `setProviderMapping` takes the two handles and a state. A mapped state without a first day takes the suggested day, and the answer shows it with the bank account that lost the Mina account, if any. `getProviderSuggestedFirstDay` answers the day and what it rests on. `refreshProvider` and `disconnectProvider` answer the status.
  - The loading operation with its status, start with an optional read from the start, and run. Its module on Status is built. `features/report-loads` starts a load, follows that one run, announces its end on the window, and refreshes what shows transactions.
  - `listTransactions` takes `bank_line` in its filter and `suggest_categories`, which adds the suggested account and category and the transaction they rest on to each plain import. A journal record carries read-only `import_details`.
  - `bulkReplaceTransactionAccount` accepts `system:suspense` as the source on transactions that hold exactly one bank line, with a category for a flow replacement. `bulkSetJournalRecordReconciliation` on a bank line reconciles its whole transaction.
  - `listMatchLinks` pages by state, kind, or account, newest first, with a total. A link carries its kind, state, basis, exact flag, both transactions, and what approving would discard. `findMatchLinks`, `createMatchLink`, `rejectMatchLink`, and `splitMatchLink` act on links, and `approveMatchLinks` takes one id or several and answers what merged and what was skipped, with the reason.
- What bank import does not give, and Task 3 adds: no way to list the links of one transaction; a suggestion without the day of the transaction it rests on; and `internal/services/accounts/search.go` still leaves every system account out of the bulk source and replacement pickers.
- Every refusal reaches a client as one sentence in Mina's words.
- In demo the provider reports demo with no connections, the loading operation is listed with a start that answers unavailable, and mapping is the one provider write that answers. A load is one path: recurring catch-up, a read of each connection through the provider, the import, and the matcher.
- `frontend/src/features/plaid` shows the provider's status only. Settings takes its tabs from `providerTabs` in `frontend/src/features/settings/provider-tabs.ts`, keyed by the generated provider id, and a tab's `Content` receives only the page title ref. `frontend/src/features/setting-fields` owns the setting rows and `SettingsRead`, which reads on entry and on Retry only and keeps the result in component state.
- `frontend/src/models/page-routes.ts` maps every generated page role to a route and a title, so a new role fails the type check until both exist.
- `internal/services/pages` holds built-in pages and widget kinds in code, and the full `transactions` widget already takes a `filter`. `internal/services/shell` holds the roles and computes default navigation in code. None needs a migration.
- `internal/services/demo` has one `Seed`, which `serve --demo` and the REST demo-seed operation both call. `newDemoService` in `internal/runtime/app.go` shows how several services run in one database transaction under the leases.
- The browser tests seed one template with `serve --demo` and give each test an ordinary `serve` on a copy of it (`frontend/tests/e2e/backend-lifecycle.ts`), so a browser test has the demo books and no demo connections. `startupGate` in `cmd/mina/main.go` refuses to seed into an existing schema.
- A local run of the browser tests uses Chromium only. WebKit runs in CI.
- `just ui-evidence <port> <mode>` serves demo data in its default `demo` mode; `no-keys` and `made-up-keys` serve empty books.
- `just plaid-record` and `just plaid-sign-in` exist for recordings. What prepares Sandbox for them is test-harness code behind a build tag, so a recipe cannot call it.
- `just --dotenv-path <file> <recipe>` loads that file into the recipe's environment with none of its values on a command line.

## Decisions

Each one settles a detail the design leaves open, or follows what bank import built. Where it changes a rule, the task named writes it into the owning document.

- **Only a demo process has bank demo data, and it comes from loads.** A process started with `serve --demo` has the demo connections, and its seed runs the load code with the demo provider answering the read. The lines, the links, the runs on Status, and each connection's last load and period are what those loads left; nothing of them is written by hand. Mapping works on the demo connections and changes memory only. The REST demo-seed operation of any other process seeds the books as it does today and nothing of a bank. Task 1 writes this into `docs/import-semantics.md#demo-mode`.
- **A mapped bank account offers Change and Unlink.** `docs/webui-design.md` gives actions only to an undecided bank account, so a person could not unlink one in the browser. Unlink applies at once, and its notice says that imported transactions stay. A bank account marked do not import offers Map. The mapping editor says, before it saves, when the chosen Mina account is fed by another bank account and that saving unlinks that one.
- **The first day is pre-filled and not required.** The mapping editor shows the suggested day with what it rests on. Left empty, it sends none, and the editor's notice shows the day the answer carries.
- **A connection shows its last load, its period, and its last error once.** The status gives them for the connection, not for each bank account, so they stand in the block's head and not in the table.
- **A sign-in that waits is drawn from the status.** The status lists sign-ins in progress, so the tab keeps nothing of a sign-in but the address, which it opens once and never shows again.
- **The browser journey runs on its own demo process.** The browser-test lifecycle gains one option that starts a test on a fresh database with `serve --demo`. Every other browser test keeps the copied template, where the books hold the demo bank lines and Plaid is not configured.
- **Review is a built-in page** of a new `review` role at `/review`, with a new `match_links` widget kind above the full `transactions` widget, which gains one configuration flag for category suggestions. The role asks nothing of a page that serves it, as `overview` does. Default navigation gains Review; a household that replaced its navigation keeps its list. Role, page, and widget arrive with their frontend in one task.
- **The match links widget lists links as the operation does, newest first.** `docs/webui-design.md` says earliest bank day first; at a household's handful of links the order is not worth a second sort.
- **A row says what its pair rests on, from the link's exact flag and basis**: `Exact`; how the amounts differ; that another record could match too, when the amounts are equal and the link is not exact; for a possible duplicate, that the bank took the earlier line back or no longer lists it; and that a person linked the two.
- **The Review count is proposed links plus transactions on the review list**, each the total of a read that exists. A transfer whose two halves are unreconciled is one row and counts once. The Settings attention mark and an account page's feed state come from the provider status.
- **Accept is the two operations bank import defined**: bulk account replacement of `system:suspense`, then reconciliation. An error is shown as any other, and a line that is categorized and not reconciled offers Confirm in any case.
- **Link to another record makes a proposed link and then approves it.** A confirmation that is cancelled leaves the link proposed, where Review lists it.
- **The sign-in flow on the Plaid tab has no browser test and no screenshot**: waiting for the return from the bank, and the question about a sign-in that looks like an existing connection. Nothing reaches them without Plaid. The pull request names them as the states `just ui-evidence` cannot show, and the manual Sandbox check covers them.

## Keys and the Manual Check

- No task needs Plaid keys, and the implementer runs nothing with them.
- Task 4 adds two recipes that the repository owner runs for the manual check. They take the keys only from their environment, as `just --dotenv-path <keys file> <recipe>`, from a file outside the repository that holds `MINA_PLAID_CLIENT_ID` and `MINA_PLAID_SECRET` and nothing else.
- Never done: opening, copying, or sourcing that file; echoing or listing the environment; putting a key into an argument of any command, a file, a log line, a trace, or a message.
- Each recipe sets the Sandbox environment itself, and the forced repair uses an HTTP client that refuses every other host, redirects included.
- Only the repository owner does the manual Sandbox check. It exists to see a person's own browser go to Plaid's page and come back, which no test does.

## Size

Rough counts of hand-written lines, tests included and generated code left out.

- Task 1: 1,200. Task 2: 2,700. Task 3: 3,700. Task 4: 350. Task 5: none.
- About 7,950 in all.

## Constraints

- The repository owner's bar, in his words, holds for every task and for every review of them:
  - "focus on what's possible in the target state with plaid and a single user, not in some unknown futures with many users of the same database, many providers": the target state is one household, one person and the agents acting for that person, one database, and one process on one host, with Plaid as the only provider and the owner's own keys. Nothing is built or tested for a second provider, a second user, or another household's file.
  - "stop inventing issues that do not exist": Mina has no live updates and is not a concurrent system. Nothing is built, guarded, or tested for a change made in another tab or session, or for anything a reload fixes. A screen shows what its last read answered, reads again after its own actions and the load it started, and otherwise updates on reload.
  - "stop overengineering everything": no refusal or restriction that only guards precision or tidiness, and a sensible default before an error. Use the plain mechanisms that are there: the operations as they answer, the server's own sentence for an error, and the tables, pickers, notices, and confirmations `main` already has. Add no state, cache, or check beside them.
- The design documents own behavior. A detail one leaves open is the implementer's to settle, and a rule that comes of it is written in the owning document in the same commit. Where the code cannot follow the design's meaning, stop and report to the PR owner with the evidence and a proposed adjustment.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md`, and `docs/plans/completed/` do not change.
- No migration: the schema is the one bank import leaves. If a task seems to need one, stop and report to the PR owner.
- What the browser may hold and show:
  - The sign-in address, sign-in handles, and the provider status stay in memory for the open tab; they are never written to IndexedDB, `localStorage`, or `sessionStorage`.
  - Handles and ids never appear as text.
- Tests stay inside the four classes of `docs/TESTING.md`. Not every state needs a browser test: the one journey of `docs/PLAID-TESTING.md` is the bar.
- No test, script, or recipe contacts Plaid or needs keys, except the two recipes of Task 4, which reach Sandbox only and never run in tests, pre-commit, or CI.
- Never print the environment or any `MINA_*` value, never open `.env` or `.envrc` files, and never use a deployed Mina or real household data.
- Nothing polls for a sign-in. The browser that started a load follows that one run, as `features/report-loads` does for every load.
- Web UI work follows `docs/frontend-architecture.md`, `docs/webui-design.md`, and `docs/webui-theme-arcade-cabinet.md`.
- Demo additions leave existing assertions true. One that pins a demo figure and must change is updated to the new figure, never loosened.
- Screenshots are public: demo data only, with the config-file location and the database path cropped or covered.
- Keep the `match_links` kind, the `review` page, and the `review` role small additions to their tables, so that a rebase over report pages work stays mechanical.
- The pull request is opened against `plaid-bank-import`, and the branch is rebased when that branch moves.

## Success Criteria

- [ ] Under `serve --demo` the Plaid tab shows two connections, Review shows links and bank lines, Status shows the finished loads, mapping works, and nothing reads keys or provider configuration or contacts Plaid.
- [ ] The Plaid tab does what `docs/webui-design.md#status-and-settings` lists for it, and an account that a connection feeds shows its bank feed state.
- [ ] Review settles links and bank lines as `docs/webui-design.md#review` says, and transaction detail shows a bank line's details and links.
- [ ] The browser journey of `docs/PLAID-TESTING.md` passes on the demo process.
- [ ] Without the keys nothing contacts Plaid, and every earlier test passes unchanged apart from default navigation gaining Review.
- [ ] `api/openapi.yaml`, `api/client-surfaces.yaml`, and the generated server, client, and frontend code agree; `just openapi-check` and `just frontend-openapi-check` pass.
- [ ] Every touched package has current package docs through the `write-package-docs` skill, and exported Go APIs that cross packages are documented in code.
- [ ] `PROJECT_STATE.md` describes bank import in the web UI and in demo as Task 4 says.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass on the final commit, `just prose-fmt` leaves no change, and the pull request's checks pass, WebKit included.
- [ ] The pull request is open and ready for review with a conventional-commit title, the validation that ran, `UI impact: yes` with the screenshots of Tasks 2 and 3, the states that `just ui-evidence` cannot show, the `For approval` section of Task 5, and the manual Sandbox check named as the repository owner's remaining step.
- [ ] The pull request is recorded on mina#jh48, which stays open; whoever started the implementer closes it after the pull request merges.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Demo mode shows bank import

Makes true: `docs/import-semantics.md#demo-mode`.

- In demo the provider holds two made-up connections in memory: one healthy with balances and a consent date, one that needs repair, with bank accounts that are mapped, undecided, and marked do not import. Setting a mapping on them changes memory only.
- The seed of a demo process maps those bank accounts to demo accounts and runs the load code, with the demo provider answering the read with a few weeks of made-up lines. A second load, in which the bank takes back a line that carried work, brings the possible duplicate. The connection that needs repair is skipped in each run.
- Between and after the loads the seed does what a person would: it categorizes and reconciles some lines, leaves one categorized and not reconciled, and approves one link.
- What the books hold then: plain imports with and without a suggestion, a pending line, one proposed link of each kind with two exact ones among the expected bills and typed entries and one that is not exact, and one approved link.
- Write into `docs/import-semantics.md#demo-mode` that only a process started in demo seeds them, through loads whose runs Status lists.
- Refresh, loading, starting a sign-in, and disconnect keep answering that they are unavailable in demo.

- [x] App-tests with the demo option: the status lists both connections with their states, last loads, and balances; a mapping change is read back and no provider configuration exists; each unavailable operation answers so, with no Plaid request; the review list, the suggestions, each kind of link, and the finished loads are there; a reopened copy of the seeded database passes full validation.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass, with existing demo assertions kept as Constraints says.
- [x] Commit as `feat(demo): seed bank connections, bank lines and match links`.

### Task 2: The Plaid tab manages connections, and account pages show the feed

Makes true: the Plaid tab lines of `docs/webui-design.md#status-and-settings` apart from its link to Review, bank feed state in `#account-and-group-pages`, the Settings attention mark in the navigation rules, and the in-memory rule of `docs/frontend-architecture.md`.

- `features/plaid` grows from status to the whole tab: the head, connection blocks, the mapping editor, Change and Unlink, the sign-in flow, and the two confirmations the design names, for Connect and Disconnect.
- One read of the provider status, kept in memory, feeds the tab, the account header, and the attention mark. The tab reads it again after each of its actions and when the load it started ends.
- The mapping editor picks a Mina account through the account search context that already offers owned and party accounts, and fills the first day from the suggestion read. Creating an account from the bank's name and type comes from `accounts`, which exports no creation form today.
- Load now and Load from the start call the load start of `features/report-loads`, as Status does.
- Connect and Repair open the new tab in the click itself and point it at the address when the start answers, because a browser blocks a tab opened after a wait. The tab then says to finish at the bank and come back, checks each waiting sign-in once when the browser returns, and offers Check now.
- Every enum of the status is put into words through a map keyed by the generated type, so that a value bank import adds or removes fails the type check.
- Add bank feed state to the account header and the attention mark to the Settings entry.
- Document edits, with their kind for Task 5:
  - `docs/webui-design.md#status-and-settings`, "requires the first day, pre-filled with what the suggestion is based on" becomes "shows the first day, pre-filled with the suggested day and what it rests on; left empty, the suggested day is used". Meaning changed.
  - Same section, added: a mapped bank account offers Change and Unlink, one marked do not import offers Map, Unlink keeps imported transactions, and the mapping editor says when saving moves the feed from another bank account. Meaning changed.
  - Same section, the connection block: last load, the period the bank returned, and last error move from the table of bank accounts to the block's head. Meaning changed, in placement only.
  - `docs/PLAID-TESTING.md`, the browser journey: after the mapping change, unlink a mapped bank account.
- Update the package docs of every touched frontend package.

- [x] `frontend/tests/e2e/backend-lifecycle.ts` starts a test on a fresh database with `serve --demo` when the test asks for it, with the template's anchor date and month limit.
- [x] The first half of the journey of `docs/PLAID-TESTING.md` runs on it: open Settings, switch to the Plaid tab, see both demo connections and their states, change a mapping and confirm its first day, and unlink a mapped bank account.
- [x] Screenshots at 1440x900 from `just ui-evidence`. In its `demo` mode: the Plaid tab with both connections; the mapping editor; an account page with bank feed state; a finished demo load on Status. In its `made-up-keys` mode: the Plaid tab with keys and no connection.
- [x] `just pre-commit`, `just test`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(webui): manage bank connections on the Plaid tab`.

### Task 3: The Review page settles match links and bank lines

Makes true: `docs/webui-design.md#review`, the Bank details block and links of transaction detail, the bank line filter dimension, Account Replace with `system:suspense`, the Review count in navigation, the Plaid tab's link to Review, and `match_links` in `docs/frontend-architecture.md`.

- Backend:
  - The `review` role and built-in page, Review in default navigation, the `match_links` widget kind, and the suggestions flag of the full `transactions` widget.
  - `listMatchLinks` also selects the links that have a record in one transaction, for transaction detail.
  - A category suggestion also carries the day of the transaction it rests on, for `as on <date>`.
  - Account search offers `system:suspense` as a bulk source when every selected transaction holds exactly one bank line, and then offers flow, owned, and party accounts as its replacement.
- Frontend:
  - A `match-links` feature with the widget: proposed links with Approve and Reject, Approve all exact, Find links now, and the approved links with Split apart. Approve sends the link's id. What the answer skipped is shown with its reason, and the list is read again.
  - Suggestions with Accept and Confirm in the browser, and the category in the Account Replace editor.
  - The Bank details block, the links, and Link to another record in transaction detail.
  - The bank line filter dimension, the Review count, and the link from the Plaid tab, which follows a remapped Review role.
- Document edits, with their kind for Task 5:
  - `docs/webui-design.md#review`, "earliest bank day first" becomes "newest first". Meaning changed.
  - Same section, "`Exact` or how the amounts differ" becomes what Decisions says a row shows. Meaning changed.
  - `docs/webui-design.md`, Account Replace, "When every selected transaction is a plain import" becomes "When every selected transaction holds exactly one bank line". Meaning changed.
  - `docs/webui-design.md`, the navigation rules, "how many proposed match links and unreconciled bank lines wait" becomes "how many proposed match links and transactions on the review list wait". Meaning changed: an approved transfer with both halves open counts once.
  - `docs/import-semantics.md`: under Operations, match links are also listed by transaction; under Review, a suggestion also names the day of the transaction it rests on. Wording only.
  - `docs/PLAID-TESTING.md`, the browser journey: after accepting a suggested category, confirm a line that is categorized and not reconciled.
- Update the package docs of every touched package.

- [ ] App-tests: the links of one transaction are listed, also after an approval; a suggestion carries its day; account search offers `system:suspense` for a selection in which every transaction holds one bank line and not for one that holds an ordinary transaction.
- [ ] The journey's second half runs on the demo process: on Review approve an exact link, reject another, accept a suggested category, confirm the line that is categorized and not reconciled, and see a line's bank details; split apart an approved link and see both records again.
- [ ] Screenshots at 1440x900 from `just ui-evidence` in its `demo` mode: Review with proposed links and suggestions; the approved links with Split apart; a bank line's detail with its Bank details block and links; Account Replace with `system:suspense` and a category; navigation with the Review count and the Settings attention mark.
- [ ] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(webui): add the Review page with match links`.

### Task 4: The recipes and the checklist for the manual Sandbox check

- Add the scratch server recipe: it clears every inherited `MINA_*` variable except the two keys, sets the Sandbox environment, listens on loopback only, and keeps its own config directory and database under `build/`, so that a restart continues from them.
- Add the forced-repair recipe: a small program of its own reads the connection from that scratch config directory, makes the one Sandbox call that requires a new sign-in for it, as the recorder does for its needs-repair scenario, and prints one fixed outcome.
- In `docs/PLAID-TESTING.md#manual-sandbox-check`, name both recipes and add two steps: open the load's run on Status and read what it lists; connect the same bank a second time and decline when Mina says it looks like an existing connection.
- `PROJECT_STATE.md`, in its existing form: add the web UI and demo parts of bank import, and replace the words that the browser has no screens for bank connections and that match links are settled through REST, CLI, and MCP.

- [ ] Both recipes refuse to run without the keys in their environment, naming the missing variable and nothing else.
- [ ] `just pre-commit` passes, because the forced repair is Go code, and `just prose-fmt` leaves no change.
- [ ] Commit as `chore(plaid): add the manual Sandbox check recipes`.

### Task 5: The content for the owner's approval

The repository owner approves a pull request of this size from a short illustrated page. The pull request description carries its content in a section named `For approval`, and the PR owner builds the page from it. It is public text on demo data, as the screenshots are.

- [ ] **How it is used:** each new screen or capability in one or two sentences with one example on demo data, each tied to a screenshot of Task 2 or 3: the Plaid tab, mapping and unlinking, bank feed state on an account, a load's run on Status, the Review page with its links, a suggested category accepted, bank details and links in transaction detail, Account Replace with `system:suspense`, and the two marks in navigation.
- [ ] **Why restricted:** every restriction the browser adds or shows, each with its reason in one sentence, such as what Approve all exact leaves for one at a time, when `system:suspense` is offered, and what demo cannot do. A restriction whose only reason is precision or tidiness is removed, not listed.
- [ ] **Meaning changed or not:** every sentence of `docs/webui-design.md` the pull request changes, as it was and as it is, marked `meaning changed` or `wording only`. Tasks 2 and 3 name the ones known now; a sentence that changes during the work joins the list.
- [ ] The states that no screenshot shows, which are the sign-in flow, are named with the step of the manual Sandbox check that covers each.
