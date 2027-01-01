# Plaid Testing

Read [Testing](TESTING.md) first for shared rules and test-class navigation, and the guide of each test class you touch. [Plaid](plaid.md) and [import and match link semantics](import-semantics.md) own the behavior under test.

## Principles

- Plaid coverage lives inside the four test classes. No test contacts Plaid, and no test needs Plaid keys.
- The real SDK and the real adapter always run. Only the wire is replaced, at one seam: the HTTP client and endpoint the adapter gives the SDK.
- Two sources answer at that seam. Recorded Sandbox answers prove that Mina's requests are ones Plaid accepts and that real answers decode and import correctly. A scripted bank proves Mina's rules for everything Sandbox cannot produce.
- There is no stand-in provider above the adapter.
- A test scripts what Plaid would answer; no failure is injected anywhere else.

## Harness

- Every app-test client routes Plaid to a transport that fails the test on any request the test did not set up.
- Plaid keys are cleared from the environment around every test client, and provider configuration lives in a directory made for the test.
- Both sources drive `app-tests` through REST with the fake clock.
- A restart is a new test client on the same test-owned database and provider configuration. A restore reopens an earlier copy of that database.

## Recorded Answers

- A replay uses every recorded answer exactly once, in order, and fails when a request differs from the recorded one.
- Recordings are readable JSON in the app-test harness's test data, each with a note stating the bank, the test user, the date, and the SDK version.
- Scenarios:
  - **Sign-in:** start, still pending, and a finished connection; a finished repair.
  - **Import:** the bank and its accounts; a first import for two accounts, with Plaid's whole object on each line; a repeat load that changes nothing; a load after a restart that sends the stored position back and changes nothing; a read from the start that changes nothing.
  - **Updates:** new activity from Sandbox's changing test user, with added lines and pending lines that post and then hold the posted object. It is a recorded scenario only when Sandbox links the posted line to its pending one; otherwise the scripted bank owns it.
  - **Needs repair:** a connection forced into requiring a new sign-in.
  - **Disconnect.**

## Scripted Bank

- The scripted bank answers in Plaid's wire format. Its answers start from Plaid's published schema and are re-seeded from recordings.
- Sandbox cannot produce changed lines, data changing while pages are read, rate limits, bank errors on data calls, account ids that change, or a newly shared account; the scripted bank owns these.
- Database validation runs after every link scenario.
- Scenarios:
  - **Bank changes:** a date; details only; a field the SDK does not know, alone; an amount with one other record, with a split, and on an approved transfer; a split difference corrected twice, then gone; an amount changed by hand, left alone until the bank changes the line; an exchange.
  - **Deletions:** a plain import; a categorized line; an entry merged with its bank line; one half of an approved transfer; the same deletion read twice; a line a person deleted that the bank lists again; a pending line a person deleted that the bank then posts; a line the bank deleted and lists again, booked as new and proposed as a possible duplicate when the deleted one carried work.
  - **Replacements:** pending to posted with Plaid's link, with the same amount and with a tip, on two pages of one load; a posted line that names a pending one an earlier load deleted, booked as new and proposed as a possible duplicate when the deleted one carried work; a posted line that names a pending one dated before the first day; a new line that names nothing, imported as an ordinary new line.
  - **Reading:** several pages; data changing while pages are read; history not ready yet; a line that cannot be booked.
  - **Reading position:** a load after a restart that continues from the stored position and applies a deletion made meanwhile; a restored older database, which loads what changed since its own position; a mapping that differs from the one the position was read under, which reads the history and the changes since the position, so that a deletion on another account of the same connection is applied; a read from the start that changes nothing; a position Plaid does not accept; a new connection whose history arrives in two parts across a restart, with two genuine identical lines and one overlap; a pending bill line the bank no longer lists, which stays; a first day moved earlier; an account mapped after earlier loads, which still gets its history.
  - **Trouble:** a rate limit; an unreachable bank; a sign-in required in the middle of a run. Each scenario runs beside a connection that loads.
  - **Sign-in:** a result that looks like an existing connection, declined and accepted; abandoned; expired; the reads after the exchange failing, then working; provider configuration that cannot be written, found before the exchange; an exchange with no answer; Plaid's connection limit reached; a sign-in forgotten by a restart.
  - **Repair:** a repair; one left unfinished; an account newly shared in a repair; a consent about to expire.
  - **Connecting again as new:** the suggested mapping and first day; a leftover pending line beside its posted version, proposed as a possible duplicate; a first day moved back, with the overlap proposed.
  - **Provider configuration:** missing; unreadable and left untouched; made for the other environment; a mapping whose Mina account is gone.
  - **Match links:** each of the four kinds proposed after a load that ran recurring catch-up first; a find-links request running catch-up too; exact and not exact; two bank lines for one bill; a third candidate arriving before approval; approval with the amount rule for one other record and for a split that stays unreconciled; a recurring transfer linked on each side; a request naming several links that leaves transfers and possible duplicates alone; a proposal gone stale before approval; a rejection, then the same pair not proposed again in either order; a link made by hand; a bank change or deletion on either id after a merge; split apart for each kind, followed by an unchanged load, and refused where it cannot be clean; two identical lines the bank lists side by side, not proposed; a bank-deleted line that carried work beside a new line of the same amount, proposed as a possible duplicate, and one that carried no work, not proposed; a possible duplicate merged, then a read from the start that imports neither line again.
  - **Review and balance:** the category of an earlier reconciled line; an earlier split, which gives no suggestion; a merchant never seen; a bank balance that matches, differs, or is missing; state unknown after a restart until a refresh.

## Other Test Classes

- **Audit log, an `app-test`:** after a finished sign-in, a mapping change, a refused mapping change, and a disconnect, the audit log read through its API holds no token, sign-in address, handle, Plaid connection or account id, or mapping. An ordinary edit of an imported transaction is logged as any edit is, and may show the bank line's id. The bodies logged for an accepted edit, an approval, and a split hold no `raw_payload`.
- **Migration, an `app-test`:** the migration that adds match links and reading positions follows the migration-fixture rule of [Backend Testing](BACKEND-TESTING.md), on an archived database that holds data.
- **Launched process, one `e2e-test` script without network:** with both keys the CLI reports Plaid as configured with no connections; with one key it reports Plaid as off and names what is missing; a one-shot session lists the connections of a prepared provider configuration and answers that a sign-in needs the running server; the loading operation is listed as scheduled with a schedule and as manual without one.
- **Browser, one `frontend-e2e-test` journey on demo data:** open Settings, switch to the Plaid tab, and see both demo connections and their states; change a mapping and confirm its first day; unlink a mapped bank account; on Review approve an exact link, reject another, accept a suggested category, confirm a line that is categorized and not reconciled, and see a line's bank details; split apart an approved link and see both records again. Plaid's sign-in page is never automated in a test.
- **Docker, one added `docker-lifecycle-test` check:** with made-up keys the CLI inside the container reports Plaid as configured, and a provider configuration placed in the config directory is still there after the container is recreated.

## Capturing Recordings

- `just plaid-record` is not a test. It runs on request with Sandbox keys in the environment, and never in tests, pre-commit, or CI. Run it again when the adapter's requests change, when the SDK is upgraded, or on request.
- It runs the recorded scenarios in record mode: the same scenario code talks to Plaid Sandbox, and any other host is refused.
- Transaction recordings start from a test connection that Sandbox creates directly, so they need no browser, and replay from a prepared connection that carries the recording's placeholders. Sign-in recordings pause until Plaid's Sandbox sign-in page is completed with Plaid's public test login.
- `just plaid-sign-in <address file>` completes that page while `just plaid-record` waits. It needs no keys, and prints whether it finished or the step it reached.
- Preparing Sandbox, such as creating the test connection, asking for new activity, or forcing a sign-in-required state, is recording plumbing. It is neither product code nor part of a recording.
- A Sandbox sign-in address carries a token: recording writes it to a private temporary file, never to a terminal or a log.
- Scrubbed, each to a stable placeholder so that relationships between answers survive: the client id and secret, every token, sign-in addresses, request and session ids, cursors, and every id Plaid generated for the run, wherever it appears.
- Kept: amounts, dates, names, last digits, and Plaid's public ids of its Sandbox test banks.
- A new recording replaces the tracked one only after three gates, in this order: it is scrubbed; it is searched, in the process that recorded it, for every key, token, address, and id the run used, also encoded; and it replays offline in a fresh process without keys, on a set clock, with its scenario passing.
- Every refreshed recording is read as a diff before it is committed.

## Manual Sandbox Check

- What no automated test covers is Plaid's real sign-in page in a person's browser and the return to Mina from it. It is checked by hand, on a scratch database with Sandbox keys, never on household data.
- `just --dotenv-path <keys file> plaid-sandbox-serve` serves that scratch Mina on this machine only. Its books and connections stay in `build/plaid-sandbox`, so a restart continues from them and removing the directory starts over.
- First: connect and return to Mina to see it pick up the result; map an account; load; open the load's run on Status and read what it lists.
- To have a link to approve, enter a transaction that repeats one posted bank line, with the same account, day, and amount; then on Review, Find links now and approve it.
- Then: categorize a line; connect the same bank a second time and decline when Mina says it looks like an existing connection; force a repair and repair it; restart Mina and load again; disconnect.
- `just --dotenv-path <keys file> plaid-sandbox-repair` forces the repair and shows no credential. Refresh the connection in Mina to see it.
