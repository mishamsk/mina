# Plan: The full Transactions browser reads through the one transactions read (mina#7tmw)

## Goal

After M13 [part 4](2026-12-25-previews-one-read.md) and [part 5](2026-12-24-browse-transactions-table.md), previews and browse tables read transactions through one keyed read by their whole request. The full browser still reads the same requests a second way: its own pages in `store/transactions.ts`, its own stale marks, three refresh modes, and a refresh after an entry save that the shell picks by a DOM row and the pathname.

After this PR the full browser asks the keyed read like every other form. A full browser and a browse table that show the same request share one read, and every mounted transactions widget rereads through one refresh. The editor keeps what only an editor has: its selection, the write rule, conflict reconciliation, go to day with its projected rows, and its own patched rows.

Nothing in the contract changes. What a person can see is listed under [changes a person can see](#changes-a-person-can-see).

mina#t3wh follows and puts this browser on any page with any binding. The read this PR leaves needs no second move there: mina#t3wh passes the binding to the one function that builds a request's filter and deletes the Member rewrite.

## Constraints

- Owner decisions; do not reopen them.
  - r:pj51.r1: nothing depends on position, siblings or page id, and `primary_widget` means only the bare URL keys, the page's one editor and entry focus.
  - r:rkqe.r1 (6.1): the full browser offers Retry for a failed lookups read, and that Retry repeats the lookups read on its own.
  - r:ms7s.r1: a Member-bound browser offers Retry for a failed page read. It stays.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- Start after parts 1, 4 and 5 of mina#c57y are on the integration branch. First confirm these shapes there; if one is missing or materially different, stop and report to the PR owner before writing code.
  - `frontend/src/store/widgets.ts` counts the consumers that ask for each kind and key, takes generations from one counter for the store and deletes a removed key's entry.
  - One module in `features/ledger` is the keyed transactions read for previews and browse tables. Its key is the whole normalized server request and nothing else: filter, classes, search, sort, direction, offset and page size. Its snapshot holds transactions and the total.
  - A table that reads through it reads on mount and on every request change, joining a read in flight, and shows rows held for the request meanwhile. An instance keeps the result it last settled on while another request of the same bound entity loads. Rows of the same request stay beside a failed read, rows of another request give way to it, and Retry repeats that key's read. The refresh never joins a read in flight, and Retry does nothing while one is pending. `useListResource` returns `whenSettled` for awaiting a key.
  - Its one refresh starts a newer read for every key asked for, removes every other key, and settles when those reads settle. `refreshOverview`, Member writes and both recurring-definition fan-outs in `features/recurring` call it.
  - One function, `transactionListRequest`, builds a request's filter from a form's default, a binding and the table's own filter. It refuses every filter that does not parse, with or without a binding.
  - The browse form's parameters are the full form's without `anchor_date`. `use-transaction-list-url.ts` owns the list operations of both forms, and the full browser's Edit mode follows its own operations, not the address.
  - `TransactionBrowser` knows apart whether it pages and whether it writes. A table that does not write renders no amount input and keeps no row for a conflict.
  - Mounted transactions widgets publish the rows they display for Entry's Recent rows, without projected rows and rows kept for a conflict, and `entry-launch-context.ts` no longer reads `lastLoadedPageKey`.
  - Transaction writes call the six lists' shared refresh from part 1.
  - The full browser still reads through `useTransactionsResource` and the pages of `store/transactions.ts`, and the entry `onSaved` handler in `features/app-shell/app-shell.tsx` still picks a refresh mode by a DOM row and `/transactions`.
- No contract change: nothing under `api/` or `internal/` changes, and no generated file.
- No users until the pages roadmap ends. Add no compatibility code.
- Match the target: local, household scale, one process. Keep one path per behavior, delete rather than wrap, and write no temporal comments.
- Nothing this PR adds reads a pathname, a page id, a widget kind or a Member binding.
- Entry's launch date is mina#5m5t's. The Member rewrite (`withMemberScope`) and the Member browser's own Member read are mina#t3wh's. The command palette's transaction search is not a transactions widget and keeps its own fetch. Leave all four as they are.
- Files this PR changes:
  - `frontend/src/store/{transactions,widgets,index}.ts`.
  - In `frontend/src/features/ledger/`: the keyed read's module, `use-transactions-resource.ts`, `use-transaction-browser-page.ts`, `use-transaction-date-jump.ts`, `transactions-browser-widget.tsx`, `index.ts`, and these for the named line only: `use-transaction-list-url.ts` for the stale mark at prefill and the Member name it returns for the key, and `entry-panel.tsx` for the refresh after inline creation.
  - `frontend/src/features/ledger/transaction-browser.tsx`, only as [what the browser shows](#what-the-browser-shows) and [one refresh](#one-refresh) allow.
  - `frontend/src/features/app-shell/app-shell.tsx`: the entry `onSaved` handler only.
  - `frontend/src/features/accounts/use-account-register-transaction-detail.ts` and the refresh callers in `features/{accounts,categories,tags,members,recurring}`: the calls named under [one refresh](#one-refresh) only.
  - Any file, for the import of a name Task 3 renames, and to delete what the page store's removal leaves without a caller.
  - The docs listed below.
- If a rule here cannot land without another file or a wider change to a listed one, stop and report what and why to the PR owner.
- Docs: edit only these, through the `write-package-docs` skill for package docs. Replace sentences; add none that repeat another doc. Never edit `docs/architecture.md`, `VISION.md` or `SCOPE.md`.
  - `docs/frontend-architecture.md`, Pages and Widgets: the Retry bullet loses "with one exception: a full browser omits Retry for a ledger lookup failure". REST Data Access: the bullet on re-visiting a loaded page, only if it is then false.
  - `docs/webui-design.md`: no sentence is expected to change. If one about the Transactions or Member browser becomes false, replace it and name it in the report.
  - Only the sentences that become false or the contracts that are new in the `PACKAGE.md` of `ledger`, `store`, `app-shell` and any other package a commit touches. The ledger, store and app-shell sentences on stale pages, the last loaded page, refresh modes, serialized background refreshes, the Member name in a page's key and the "editable result" are replaced by the rules below, each stated once.
  - `PROJECT_STATE.md` does not change.
- Tests follow `docs/TESTING.md` and `docs/FRONTEND-TESTING.md`. Add no test and edit no spec: the existing browser specs are the proof. If one fails, stop and report the journey and the rule that changed it; do not restore a refresh mode, a stale mark or a retry to make it pass.
- Size is about 450 non-generated lines added or rewritten and about 1,000 deleted. If the added or rewritten lines head past about 650, stop and tell the PR owner.

## Decisions

For the PR owner to copy into the pull request.

- The Edit read is the newer read that starts when Edit mode reaches a request. Rows are writable only from that read or a later one, and only while the result on screen is the read's own. A pending or failed read leaves nothing writable; the one exception is today's, the refresh of the editor's own dock change while it runs.
- The editor's patched rows live in the editor instance and are never written into the shared read, so no other table can show them.
- Every write is followed by the same refresh with rows left on screen, and the shell waits for it after every entry save. The loading rows that show today after a delete, cancel, restore, post, dismiss or entry save go. This is a visible change beyond the two kinds the issue names; the shell's page test cannot go without it.
- When the refresh after a row or detail action fails, the error replaces the rows, as today: a row read before the write still offers its actions, and confirming a projection again would confirm the following occurrence.
- The shell publishes a saved transaction before it refreshes, for every operation, so the editor's patch always precedes the read that replaces it. After a conflict closed in the modal it therefore reads the latest transaction before the refresh, not after.
- Go to day asks the server where the day lands and stores nothing; the table then reads the landing page like any request. No result is ever set from outside the read.
- The Member browser's request is the one it sends today. Joining the Member outside the filter is mina#t3wh's.
- The one function refuses a filter that does not parse only where a binding's term must join it. Without a binding a browse table and a preview send it as written and show the server's error with Retry, as Transactions does.
- A failed lookups read keeps its place and wording and gains Retry, which repeats the lookups read alone.
- A module or export of the keyed read that still says "preview" is renamed, in a commit of its own.

## Rules this PR lands

### The one read

- The full browser asks the keyed transactions read for its request, through the hook a browse table calls. `useTransactionsResource`'s page read, its retained key and its relative-time stale mark are deleted.
- The request is built by the one function, with the full form's default, which is every lifecycle as for a browse table, the browser's own filter, and no binding. A Member browser's filter already carries its Member by id through `withMemberScope`. So the server receives the request it receives today, on both pages.
- An unparsable filter is handled as today on each page. Transactions sends it as written and shows the server's error with Retry. A Member browser, whose Member term must join it, shows its filter error and sends no request.
  - So the one function refuses a filter that does not parse only where it joins a binding's term to it. Without a binding every form sends the filter as written.
  - `withMemberScope` returns such a filter without its Member term, so the Member browser's own check is what withholds the request, as today.
- The key gains `anchor_date`, the one parameter only the full form has, and the snapshot keeps the offset the server returned. Nothing else joins the key: the Member's id and name, a flag for the lifecycle default, the widget, the form and Edit mode are not in it. The one function writes the every-lifecycle expression into the filter of a paged table that sends none, so a full browser with no filter and a table whose filter is that expression share one read.
- `store/transactions.ts` loses its pages: `pages`, `stalePageKeys`, `refreshFailedPageKeys`, `pageErrors`, the loading key, `pageGeneration`, `lastLoadedPageKey` and every function over them. Its ledger lookups, featured balances and session search stay as they are.
- A full browser and a browse table with the same request ask for one key, so one read serves both and one refresh rereads it once.

### What the browser shows

- The browser draws the rows the hook gives a browse table: those held for its request, else the result it last settled on, which is never another Member's, else loading rows. It derives none of this a second time.
- Returning to the page, and every change of search, filter, classes, sort, page or page size, reads the request. No held result is shown without a read.
- `TransactionBrowser`'s two inputs keep what a person sees today.
  - `loading` draws the "Loading" label, `aria-busy` and loading rows. The page read's part of it stays true only while a read is pending and the rows on screen, if any, are not that request's own. Its other parts stay as they are: a pending jump, the accounting-date read and the lookups.
  - `pageStale` now means the rows on screen are the request's own and await a read of it. Page-entry row focus and the pending marker keep following it.
  - So a return to a held list shows no "Loading" label, and entry focus still waits for the read.
- A failed read follows the lists' one rule. Rows of the same request stay beside "Transactions may be stale." with Retry. With rows of another request or none, "Transactions could not be loaded." replaces them with Retry. One failed request records the error, and nothing repeats it on its own. The editor's one exception, after its own row or detail action, is under [one refresh](#one-refresh).
- For an anchored request the editor keeps its read of the accounting date, which decides paging. Retry repeats the read whose error shows.
- The saved-filter prefill marks nothing stale: the prefilled address is a request change.

### The Edit read and the write rule

- Edit mode reaches a request when Edit is entered while the browser's request is ready, and whenever that request changes while Edit stays on: paging, a page size change and the cleanup after a historical go to day.
- Each time, a newer read of that request starts and the editor notes its generation. This is the Edit read. It never joins, so a read already in flight when Edit reached the request is superseded and can never commit, by the store's one counter.
  - Entering Edit on a request already shown starts it through one function in `store/widgets.ts` that starts a mounted key's read whether or not one is pending, the function the refresh calls for each key. Retry is not that function: it does nothing while a read is pending.
  - On a request change the Edit read is the table's own read of the new key, which `useListResource` starts when the key mounts. While Edit is on, that read starts a newer read where it otherwise joins one in flight.
- One request is sent per arrival. The editor never sends a second beside the table's own.
- The rows are writable only while all of these hold. Each action checks them against the store when it runs, not against the last render, and again after every wait that precedes its write, as the settlement and Category writes do today.
  - The browser's request is the one the Edit read was started for.
  - That key's last read succeeded, and it was the Edit read or a read started after it.
  - The result on screen, whose rows the action holds, is that key's result itself. An action never runs on rows a newer read has replaced, even one of the same request.
  - No read of the key is pending. Today's one exception stays: the read that the refresh of the editor's own dock change started leaves the result it will replace writable until it settles. The exception covers that one read, by its generation, and ends when another read supersedes it.
  - The editor holds no patch, see [the editor's own rows](#the-editors-own-rows).
  - The list may change (`canChangeList`), as today.
- Only active rows of that result can be selected or changed by the dock. Every selection key, Select page and each dock action rechecks the rule, and a bulk write still requires the rows it was shown (`requireCurrentSelection`).
- A pending read otherwise leaves nothing writable: after Edit reaches a request, during a refresh another write started and during Retry. The selection, the checkboxes and the dock stay on screen and unavailable, as they are today while a page rereads.
- A failed read leaves nothing writable until a later read of that request succeeds: Retry beside the error, any later refresh, or leaving the request and returning. This includes the failed refresh of a dock change. Rows beside the error are shown, not trusted.
- Amount inputs follow the same result through `amountEditPage`, as today.
  - A row's input works while the row is writable.
  - A row kept for a conflict can always be discarded. Its intentional retry needs a writable result of the same list, whether or not that result still holds the row.
- The selection belongs to the list the editor shows a result for: the request without its anchor, at the offset the server returned.
  - A change of list clears it, and so does showing no result: an error without rows, or a filter error.
  - Each writable result prunes it, and between writable results it is kept and shown.

### The editor's own rows

- A browse table or a preview draws its key's entry in the store and nothing else. Three kinds of row are the editor's, and none can enter an entry another widget asks for.
- Patched rows. The editor keeps its patches in its own instance, in `use-transaction-browser-page.ts`, and lays them over the result it draws. The store is never patched, and `updateDisplayedTransactionPage` is deleted.
  - Patches come from the editor's own inline amount save, from the winner of an amount conflict, and from an entry save that names a transaction it shows. It learns of an entry save from `transactionEntrySavedEvent`, which the detail panel already follows.
  - Discarding a conflict makes no patch. It refreshes and answers its input, see [one refresh](#one-refresh).
  - A patch replaces the row with its transaction id, and never with a version that is not newer by `updated_at`, the test a conflict's winner passes today. One the result does not hold follows the result's rows, as the stored page is patched today.
  - A patch is made for the request the editor showed when its write began, or when the entry save was published. It needs a result to lie over, and it is not kept once the editor has left that request.
  - Every patch is followed by the refresh. A patch is dropped when a read of its request that started after it succeeds. Until then nothing is writable, so a patched row never stands in for a result.
- Rows kept for a conflict stay where they are: in the writing `TransactionBrowser`'s own state, appended to what it draws.
- Projected rows exist only in the server's answer to a request with a future `anchor_date`. That parameter is the full form's alone, so no browse table or preview can ask for such a key, and the unanchored request a browse table can share holds no projection.

### One refresh

- The keyed read's refresh is the only thing that rereads transactions after a write, for every form. It is called where part 4 left it. No caller passes a request, a page, a row, a mode or a callback.
- Every call that invalidates, marks stale or refreshes transaction pages is deleted: in the resource hooks of accounts, categories, tags and members, in `features/recurring`, in the browser's own writes and in `use-transactions-resource.ts`.
  - Two paths do not reach the keyed refresh today and call it now: Entry's inline creation, in place of its test for page errors, and the browser's deferral of a projection, which calls recurring's own fan-out like every other definition write.
  - `invalidateTransactionsForRecurringDefinitionMutation` keeps only the event the provenance hook follows, and is named for that.
- One function in `use-transactions-resource.ts` is what a transaction write calls. It replaces `refreshTransactionPage`, its background and snapshot-preserving variants, `refreshTransactionPageAfterSave`, `refreshTransactionPageAfterEditModeSave` and `refreshViewsAfterEntrySave`, with the page-refresh callback queue and the background epochs.
  - It takes the written transactions, their earlier versions and any further account ids, and does what those functions do today apart from the page: the six lists' shared refresh, account headers, registers and cached transactions for the accounts involved, featured balances, and `refreshOverview`, which carries the keyed refresh.
  - The register detail's five calls and the option that seeds the account transaction cache move to it unchanged.
  - Settlement and reconciliation pass the selected transactions, as the dock's other changes do, and their read of each transaction after the write is deleted: the accounts involved are the selection's. A successful write therefore always reaches the refresh.
- Rows stay on screen while a refresh is pending. Nothing empties a table before rereading it.
- After its own write the editor waits for its request to settle: the read the refresh started, or a newer read that superseded it. It waits on the key through `whenSettled`, which the transactions hook passes on from `useListResource`. No second tracker of refreshes is kept.
  - It then takes its key's result, if it still shows the request the write started from. That result feeds every step that needs refreshed rows: the count of rows that left the view, the answer an amount input waits for (`AmountSavePageRefresh`), the focus that follows a removed row and the reconciliation of an open projected detail.
  - When that result is not available, because the read failed or the editor has left the request, those steps run as they do today after a failed refresh: an open projected detail reconciles against no rows. `whenSettled` never answers once the table has left the key, so the editor ends its wait then, without a result.
  - After a failed read each write keeps today's feedback. The three confirmations, of an expected transaction and of confirming or deferring the next projection, show their "could not be refreshed" warning. A dock change reports its completed counts without the rows that left the view. After leaving the request, the write shows its plain success notice.
  - Each write keeps today's order of its notice, its detail update and its focus relative to that wait.
- When the refresh after a row or detail action fails, the editor shows the read's error without rows, as today: delete, cancel, restore, post, dismiss and the three confirmations. A row read before the write still offers its actions, and confirming a projection again would confirm the following occurrence.
  - The editor withholds the rows; the store is not changed. From that failure on it draws no result read before the write, until a read of the request that started after the write succeeds: through Retry's pending read and a further failure too.
  - The key's entry keeps its rows, so a browse table that shares the request shows them beside the error by the ordinary rule.
  - In Edit mode rows offer no row action and the write rule withholds them, so they stay beside the error, as today.
- An inline amount save returns once the server accepts it and the row is patched, as today. Its input's answer comes when the request settles.
- `transaction-browser.tsx` keeps its focus handoffs after a write. Each runs off the editor's awaited write or the rows changing, as today, and rows now stay mounted where loading rows replaced them. If a handoff needs its rows and its target together and no longer gets both, the smallest change that makes it wait for both is allowed; name it in the report.
- The shell's entry `onSaved` handler publishes the saved transaction with `transactionEntrySavedEvent`, then awaits that function, then shows its notice. Its DOM row query, its pathname test and the mode are deleted. The order matters: a patch made after the refresh started would outlive it.
  - The modal closes after the refresh, so its opener rule runs over the rows as they then are.
  - The `refreshed` operation, which follows a conflict closed or discarded in the modal, keeps its contract in that same order. The shell first reads the latest transaction, publishes only what that read returns, and then awaits the function with every version it knows, the latest included. A failed read publishes nothing and shows no notice, and the refresh still runs. Today the read follows the refresh; it moves so that no publication ever follows one.

### Go to day

- A jump keeps its shape: it asks the server before the address changes, a rejected jump stays beside the control, and the address is written only after an answer.
- The jump asks one question, where the day lands. It builds its request with the one function, fetches it with the read's own fetch function, and stores nothing. `jumpToTransactionDatePage` no longer writes a page, compares page generations or marks other pages stale. A jump that is no longer the active one drops its answer, as today.
- The address then names the landing page, and the table reads it by the ordinary rule: one more local request per jump. A jump whose landing is the request already shown starts a newer read of it, through the function that starts the Edit read.
- The page hook hands the jump's anchor to the table, which finds and marks the day's row as today, only once a read of the landing request that started after the jump has succeeded. The day's row is never looked for among the rows of the list being left, nor among rows held for the landing page from an earlier visit. Focus returns to the control that started the jump, as today.
- A rejected jump rereads the browser's current request as Retry does, so a request that stopped resolving shows its error.

### Retry for a failed lookups read

- The full browser's state for a failed lookups read keeps its place and wording and gains Retry. That Retry calls `refreshLedgerLookups` and nothing else. A failed page read keeps its own Retry, which reads the page's key and nothing else.
- This is r:rkqe.r1 (6.1). The exception leaves `docs/frontend-architecture.md`.

### The five defects

| Defect | Outcome | Why |
| --- | --- | --- |
| mina#e8rv | Settled by construction | A list a person returns to reads its request, so a filter whose reference was deleted, moved or reassigned shows its error or its current rows. Edit writes only from the Edit read, so no held row is selectable. |
| mina#3s64 | Settled by construction | Repeating a search is a request change, and every request change reads. |
| mina#b4bm | Settled by construction | One failed read records its error. The branch that repeats a failed reread is deleted with the stale marks. |
| mina#r6fw | Holds on the branch; kept by rule | A write requires the result on screen to be the current request's own, read by the Edit read or later, so rows of the page being left are never writable. Nothing changes on screen. |
| mina#ms9z, wrong rows after a Member's name is reused | Holds on the branch; kept by construction | The request names the Member by id, and returning reads it. The Member's name leaves the key because nothing is reused without a read. |
| mina#ms9z, rows selected with none visible | Holds on the branch; kept by rule | The selection belongs to the list the editor shows a result for, and showing none clears it. |

### Changes a person can see

On Transactions and Member, and in one state of a browse table or preview.

- From the one function, on any page: a browse table or a preview without a binding, given a filter that does not parse, sends it and shows the server's error with Retry. Today it shows "This transaction filter could not be applied." and sends no request.
- From reading on mount and on every request change:
  - Returning to the page or to an earlier search, filter, sort or page always replaces the held rows with a fresh answer. Today a held page shows again without a read unless a write, a changed reread or a relative date marked it stale. Changes made in another tab or through REST, CLI or MCP therefore show on return.
  - Returning to a list whose filter no longer resolves shows the filter's error with Retry, beside the held rows when there are any, and in Edit mode nothing in it can be selected or changed. Today the old rows can show as current.
  - A failed read shows its error and Retry after one request. Today a held page whose reread fails can send it twice.
- From the one refresh:
  - After a delete, cancel, restore, post or dismiss, and after an entry save, the table keeps its rows while it rereads. Today it shows loading rows for that moment, except after editing a row that is on screen on Transactions.
  - After an entry save that edits a row on screen on Transactions, the modal closes when the reread settles, not before it.
  - When the reread after an entry save fails, the rows stay beside its error. Today they do only after editing a row that is on screen on Transactions.
  - When the reread after confirming an expected transaction, or after confirming or deferring a projection, fails, the error shows with Retry at once. Today the table first sends the request once more by itself.
  - After a go to day is accepted, the landing page's answer takes one more request. Until it arrives the table shows the rows it holds for the landing page, or else the rows of the list being left, and the day's row is marked when it arrives.
- From r:rkqe.r1: Retry in the full browser's failed-lookups state.

## Success Criteria

- [ ] The full browser, browse tables and previews read transactions through one keyed read, and a full browser and a browse table with the same request send one request and reread once.
- [ ] `store/transactions.ts` holds no transaction page, and none of these names is left in `frontend/src`: `transactionPageKey`, `useTransactionPageView`, `updateDisplayedTransactionPage`, `invalidateTransactionPages`, `markTransactionPageStale`, `lastLoadedPageKey`, `refreshViewsAfterEntrySave`, `refreshTransactionPageAfterSave`, `pageRefreshMode`.
- [ ] `app-shell.tsx` queries no transaction row and tests no pathname to refresh after an entry save.
- [ ] Rows are writable only by [the write rule](#the-edit-read-and-the-write-rule), and the editor's patched, conflict and projected rows never show in a browse table with the same request.
- [ ] Each of the five defects ends as [the table](#the-five-defects) says.
- [ ] Transactions and Member look and behave as on the base at 1440x900 apart from [changes a person can see](#changes-a-person-can-see), and the existing browser specs pass unchanged.
- [ ] Docs and package docs state the new rules within the doc boundaries above.
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e`. `just test-integration` is not run: no CLI, REST or process behavior changes.

## Tasks

### Task 1: The full browser reads through the one read

Land [the one read](#the-one-read), [what the browser shows](#what-the-browser-shows), [the Edit read and the write rule](#the-edit-read-and-the-write-rule), [the editor's own rows](#the-editors-own-rows), [one refresh](#one-refresh) and [go to day](#go-to-day) in one commit: the page store cannot go while one of them still reads it. Update the package docs named in [Constraints](#constraints).

- [ ] The names listed in [Success Criteria](#success-criteria) are gone from `frontend/src`.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass, with no spec edited.
- [ ] Commit as `refactor(ui): read the full transactions browser through the one transactions read`.

### Task 2: Retry for a failed lookups read

Land [Retry for a failed lookups read](#retry-for-a-failed-lookups-read) and remove the exception from `docs/frontend-architecture.md`.

- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(ui): offer Retry for a failed lookups read in the full transactions browser`.

### Task 3: Name the read for every form

Only if the keyed read's module, its exports or its store kind still say "preview": rename them for a transactions read, in every file that imports them and in the package docs. A pure rename; no behavior and no other line changes. Skip the task and say so in the report when the names already fit.

- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(ui): name the keyed transactions read for every form`.

### Task 4: Prove the pages

Serve demo data with `just ui-evidence <free port>`. Save scratch definitions and make outside changes through its REST API; they are evidence, never committed. Read requests in the browser's network panel.

Manual checks, recorded with their results for the PR owner and not automated:

- mina#e8rv: on Transactions apply `not category:"<an unused category>"`, open Overview, delete the category through REST and return by the sidebar. The filter's error shows with Retry, and in Edit mode no row can be selected. Repeat on a Member page.
- mina#e8rv: filter Transactions by a Member's name, open Overview, give that name to another Member through REST and return. The rows are the ones a reload shows.
- mina#e8rv: filter Transactions by `not category:"<a group>:*"`, open Overview, move the group away through REST and return, then move it back and return. Each time the rows, and in Edit mode what Select page selects, are what a reload gives.
- mina#3s64: search a merchant, clear the search, rename the merchant through REST and repeat the search. The result is the one a reload shows.
- mina#b4bm: return to a list whose saved filter no longer resolves. One failed request is sent before Retry shows, and Retry loads the list once the reference is restored.
- mina#r6fw: open `/transactions?page=2&pageSize=100`, enter Edit and press Next, Select page and Unreconcile as fast as possible. No write is sent for a row of page 2. Repeat after going to a future day.
- mina#ms9z: on a Member page, give the Member's name to another Member through REST, open Overview and go Back. The rows are that Member's.
- mina#ms9z: open Transactions with an invalid filter in the address, clear it, enter Edit and select the page, then go Back. The error shows with no rows and nothing selected, and Forward returns a list with nothing selected.
- Save a Transactions definition with a browse table after the full browser, configured with the filter `amount<50`, and open Transactions with that filter in the address so that both send one request. Loading the page sends it once, and an entry save rereads it once.
- On that page, enter Edit and wait for the checkboxes, change a listed row's amount to 60 in a second tab, then save 30 for it inline. The full browser keeps the row with its draft and the conflict message, and the browse table does not show the row. Discard the conflict and leave Edit.
- On that page, go to a future day: the full browser shows projected rows, and the browse table keeps its list and shows none.
- Delete a row, cancel one and restore it: the table never shows loading rows, and after the delete focus is on the row now in its place.
- After going to a future day, confirm the next projection from its row and defer another: focus lands where it does on the base.
- Edit a row from its detail panel, and create a transaction with `n`, on Transactions and on a Member page: the tables update without a reload or loading rows, and focus returns to the row or the opener.
- In Edit mode a tag added through the dock keeps the selection, and the checkboxes stay available throughout.
- Go to a past day and to a future day: the landing page, the focused row and paging are as on the base. Going to the day already shown sends its request again.
- With `filter=(` in the address, Transactions shows the server's error with Retry, as on the base, and so does a primary browse table without a binding. A Member page and a primary browse table bound to an entity show their filter error and send no transactions request.
- With the lookups requests blocked in the browser, Transactions shows the lookups failure with Retry. After unblocking, Retry loads the page without a reload and sends no transactions request of its own.

Screenshots, each at 1440x900:

- Transactions and a Member page, compared by eye with the base.
- Transactions in Edit mode with rows selected after a dock change.
- Transactions with held rows beside a filter error and Retry.
- The failed-lookups state with Retry.
- Transactions with a browse table beside the full browser after go to day on a future date.

- [ ] Screenshots are captured and show no overlap, no missing heading and no page-level error block beyond the two error states asked for.
- [ ] Hand the check results and the screenshots to the PR owner.
- [ ] No commit.
