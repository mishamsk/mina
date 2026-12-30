# Plan: Report pages groundwork — page variables, filters over records and page SQL (mina#qh75)

## Goal

A page declares named variables once, and its filters and SQL can say everything a report needs: values, lists and `today`, query variables resolved in dependency order, filters that pick transactions or records with memo search and ids, and the `records` and `cpi` tables. This is pull request 1 of three; pull request 2 (measures and everything a reader sees) builds on the contracts written here.

- On demo data an existing SQL widget reads `$today`, a list, a query's figure and both kinds of filter table.
- The Transactions filter bar accepts memo and id terms.
- Nothing else looks different.

## Constraints

- The meanings in this plan come from the approved design and are fixed. Spellings and storage are settled below. A change of meaning, or moving a capability out of this pull request, goes to the PR owner before acting; carry on with independent work meanwhile.
- Out of scope: measures, big number, live text and formats, chart displays, group card, input control, print, flow reports taking a filter, transaction lists naming a filter variable or page values, filters naming filters, period dates as variables.
- No migration. Variables live in the stored page document; a document without `variables` decodes, reads and re-encodes exactly as today.
- Saved filters keep their meaning: every expression accepted today compiles to the same predicate, and `category:$housing` still names an entity called `$housing`.
- Saved SQL keeps working, except a query that defines a CTE named `records` or `cpi`; that one is refused in place and names the CTE.
- One of each: one filter parser and compiler for both universes and both binding styles, one record-role definition (`recordRoleExpression`), one contribution definition shared by flow reports and `records`, one dense CPI definition (`inflationIndexCTE`). Restructure; do not add a parallel path.
- Authored SQL never receives a decimal without a cast, and Mina's own SQL casts every bound value to its declared type. A decimal bound as text computes silently wrong numbers (`'0.03' * 100` is `0`).
- `VISION.md`, `SCOPE.md` and the committed demo generator do not change. Ground-truth sentences change only as [Documents](#documents) says; a sentence whose meaning would change beyond the design goes to the PR owner first.
- Tests are app-tests through the in-process REST client, plus frontend e2e for the filter bar. Fixtures use invented names or the demo household. Never open a real Mina database.
- Household bar: handle realistic edge cases, add no tests for failures that cannot happen in one local process, and do no performance work. A variable named by five blocks is worked out five times.

## Settled spellings

### Page definition

The root gains optional `variables`: an array of at least one variable, rejected when empty. Every variable has `id`, `kind` and `label` (nonblank plain text), takes no other properties than its kind's, and is rejected at `variables[i].<field>`.

| `kind` | Fields |
| --- | --- |
| `value` | `type`: `date`, `integer`, `decimal` or `text`; `value` |
| `list` | `type`: `text` or `integer`; `values`, which may be empty |
| `query` | `sql`, and exactly one of `columns` (an object of figure name to `date`, `integer`, `decimal` or `text`, at least one) or `list` (`text` or `integer`) |
| `filter` | `expression`; optional `over`: `transactions` (the default) or `records` |

- An id matches `^[a-z][a-z0-9_]*$`, is unique among the page's variables, and is not `today`, `records`, `cpi` or an accounting table page SQL reads. A figure name matches the same pattern.
- In JSON a date is `"YYYY-MM-DD"`, a decimal is a decimal string within `DECIMAL(18,8)`, text is a string and an integer is a JSON integer.
- `today` is built in and never declared: the pages service clock's civil date in the server's zone, fixed once per read. Relative offsets in a filter variable resolve against the same instant.

### Names in page SQL

Page SQL is a SQL widget query or a query variable's `sql`.

| Written | Is |
| --- | --- |
| `$today` | `DATE` |
| `$id` of a value | `DATE`, `BIGINT` or `VARCHAR`; a decimal value only as `CAST($id AS DECIMAL(18,8))` |
| `$id` of a list or of a list query | `VARCHAR[]` or `BIGINT[]`, read with `list_contains($id, x)` or `unnest($id)` in `FROM` |
| table `id` of a filter over transactions | `transaction_id` |
| table `id` of a filter over records | `record_id`, `transaction_id` |
| table `id` of a row query | exactly one row with a typed column per declared figure; every column is NULL when the query returned no row |
| `records`, `cpi` | the [reserved tables](#reserved-tables-and-functions) |

- The check refuses, on save and before every run: an undeclared `$name`, a positional parameter, `$id` of a filter or row query, a table named for a value or a list, a decimal value outside that cast, struct access on a parameter (the message gives the table form), and a CTE named `records`, `cpi` or any variable of the page.
- A CTE may still shadow an accounting table, as today. `current_date` stays admitted; `$today` is the documented date.

### Names in a filter

A reference is `$(name)`, or `$(query.figure)` for a row query's figure; `$(today)` is always available. No saved filter can hold one: today the lexer ends an unquoted value at `(`, so the form is a parse error in every field.

| Position | Takes |
| --- | --- |
| after `:` on `account`, `category`, `tag`, `recurring_definition`, `member` | a text value or a text list |
| after `:` on `transaction`, `record` | an integer value or an integer list |
| after `:` or `=` on `memo` | a text value |
| after a comparison on `initiated`, `pending`, `posted` | a date |
| after a comparison on `amount`, `amount_usd` | a decimal or an integer |

- A reference is the whole value: no interval, currency suffix, offset or quoting around it, and no other field takes one.
- An element on an entity field is a path: it matches the active entity at that path and every active entity under it. A member element matches that name exactly. A list matches when any element does.
- An empty list matches nothing and its negation everything. A missing figure fails the plain term, so its negation passes.
- Each reference reaches DuckDB as one value bound by name and cast in Mina's SQL to its declared type; a list is one bound list. The compiled filter's own literals bind by name too, under names that start with `ø`, a letter no variable id can hold: `database/sql` refuses a name that does not start with a letter, and DuckDB ignores ASCII case.
- The parser asks an injected resolver for each name and gets its kind and type, or that it is unknown. Parsing without a resolver (the Transactions list and widget `filter` configuration in this pull request) rejects a reference as an invalid request.
- A reference counts toward the expression's length and term limits.

### Filter language additions

- `memo:"text"` matches a memo that contains the text, ignoring case; `memo="text"` matches the whole memo exactly, case included. The text is literal, with no patterns, and must not be empty. An unquoted value starting with `#` is refused; other operators are refused.
- `transaction:#<id>` and `record:#<id>` take a positive 64-bit id and only `:`. Anything but an id literal or a reference is refused.
- Over transactions, `memo` and `record` mean at least one active record does; `transaction` tests the transaction itself. An id that does not exist matches nothing, and a record keeps its id only while an edit retains it.
- Projected transactions carry negative synthetic ids, so a positive id term fails and its negation passes. The in-memory matcher handles all three fields; no unknown field may fall through to tags in the compiler or the matcher.

### Filters over records

The same terms, each tested on one record. `and` means the same record, so `account:Checking and category:Groceries` matches nothing unless one flow record carries both.

| Reads | Fields |
| --- | --- |
| the record itself | `account`, `category`, `tag` (any tag the record carries), `member`, `currency`, `role`, `memo`, `pending`, `posted`, `record` |
| its whole transaction | `transaction`, `initiated`, `lifecycle`, `recurring_definition`, `class`, `shape`, `settlement` (the transaction summary) |
| the record's own absolute size | `amount` (intervals kept; a currency suffix tests the record's currency), `amount_usd` (a record with no stored USD amount fails) |

- A missing value fails the plain term before negation: each nullable predicate is coalesced to false, so `not memo:"gift"` and `not category:Groceries` keep a record without one.
- Hierarchy scopes, entity-ID literals and the exact-name rule work as over transactions. An exact name that does not resolve fails the filter with the message the Transactions list gives.
- A filter table holds every stored, untombstoned match of any role, with whatever lifecycle the expression admits; nothing is excluded implicitly and projections never appear.

### Reserved tables and functions

- `records`: one row per untombstoned record of an untombstoned active transaction, with `record_id`, `transaction_id`, `date` (the initiated date), `role`, `account_id`, `account`, `category_id`, `category`, `member_id`, `member`, `tag_ids`, `tags`, `memo`, `currency`, `amount`, `amount_usd`, `net_spend`, `net_income`. `account`, `category` and `tags` are FQNs and `member` is the name.
- Contribution: the sign comes from the record's own amount and the size from the absolute stored USD amount. `net_spend` is that signed amount on expense and refund records; `net_income` is its reverse on income and clawback records. Each is NULL when the record is not of that kind or has no stored USD amount. Net flow is income less spend.
- `cpi`: `month`, `index_value`, `kind` — the months the index read serves for the household's chosen index, estimated ones included; empty when no index is chosen.
- Functions admitted: `string_agg`, `greatest`, `least`, `date_diff`.
- `median(x)` and `quantile_cont(x, q)` are admitted as plain aggregates computed by Mina's rule, not DuckDB's: inputs as `DECIMAL(18,8)`, NULLs ignored, no rows gives NULL, linear interpolation between the two neighbouring values in exact arithmetic, rounded half-even once to 8 decimals. They take no `OVER` or `FILTER`.

### Reads

- A read is one block of one page with its session inputs. It holds the execution slot once, runs in one read-only snapshot with one `today`, and resolves only what the block names, directly or through other variables, in dependency order.
- A query variable runs as its own statement under its own two-second limit. A filter variable is never run alone: it compiles into the statement that names it.
- A row query returns at most one row whose columns are exactly the declared figures with the declared types; more rows, another column set or another type fails it. No row is not a failure: every figure is missing. A list query returns one column of the declared type with no NULL; no rows is an empty list.
- A failed variable stops everything that depends on it. The read answers 400 `invalid_request` with a message that starts `variables[i].<field>:` for the variable that failed first and carries that variable's own message. The block's own failure keeps `query:`. Blocks that do not depend on it read normally.
- What a reader sees in this pull request: a missing figure is a NULL in the SQL that reads it, shown as the table's empty cell, and a failed variable puts the SQL widget in its existing error state with that message. Pull request 2's displays draw their in-place marker from the same three states: a value, missing, failed.
- On save Mina builds the graph from the names and refuses a cycle, an unknown name and a kind or type the position does not take, at `variables[i].<field>` or `widgets[i].config.query`. Column names inside a row query's table are checked only when it runs.

| Operation | Carries | CLI under `mina client pages` | MCP |
| --- | --- | --- | --- |
| `getSQLWidgetData` · GET `/api/pages/{page_id}/widgets/{widget_id}/data` | repeatable query parameter `input`, each `<id>=<value>` | `sql-data PAGE WIDGET --input id=value` | `pages_sql_data` with `input` |
| `previewSQLWidget` · POST `/api/pages/sql/preview` | body `query`, `display`, optional `variables` (the unsaved definition's) and `inputs` (an array of `<id>=<value>`) | `preview-sql --json` | `pages_preview_sql` with `body` |

- An input replaces a `value` variable for that read. The text after the first `=` is parsed by the variable's type. An unknown id, another kind, a repeat or a value of the wrong type is a 400 that starts `input:`.
- Both answers gain `today`, the date the read used, and `today_ends_at`, the instant the server's date next changes.
- Preview checks `variables` exactly as a save does and keeps its audit rule: no body is retained.
- The browser re-reads a SQL widget when its page's variables or its own configuration change and when `today_ends_at` passes, by a timer and again when the tab becomes visible. It sends no inputs yet; a changed input is a different read.

## Facts established on Mina's driver

Run on 2026-12-30 against `duckdb-go` v2.10505.0 (DuckDB 1.5.5), the version `go.mod` pins, with a throwaway program outside the repository. Task 2 proves each one again through the API; the last column is what to do if that proof disagrees.

| Fact | The plan relies on | If the API proof disagrees |
| --- | --- | --- |
| A statement that mixes positional and named parameters is refused, in the parser too | every page statement binds by name only, the compiled filter included | nothing changes if mixing works |
| A date, integer or text binds with its exact type through `duckdb.Typed`; the same named value may appear in Mina's CTEs and in the authored text | `$today` and `$id` values in authored SQL | read values from a reserved one-row table cast in Mina's SQL; ask the PR owner first, because `$today` is the spelling the acceptance names |
| A decimal has no exact binding, and declaring a type earlier in the statement does not carry to later uses | the cast rule for decimal values, and row-query figures cast inside Mina's CTE | none needed |
| A struct parameter cannot be bound dependably (`$dates.as_of` parses, but a NULL field panics the driver) | figures are a one-row table, never struct access | none needed |
| Text and integer lists bind as one value, empty ones included, when the driver types them from Go; it panics on a plain slice whose element type differs from the one the statement infers (`list_contains($ids, 1)`). An empty list arrives untyped but `list_contains` is false and `unnest` gives no rows | `$id` lists in authored SQL, lists cast in Mina's filter SQL | read lists from a reserved one-column table cast in Mina's SQL |
| An inner CTE silently shadows an outer one of the same name | the check refuses reserved CTE names from the parse tree | none needed |
| Wrapping a query moves its parameter list to the outer statement (`named_param_map`); parameter nodes carry no position | the wrapped comparison ignores that list as it ignores offsets | none needed |
| `date_trunc('year', DATE)` returns a timestamp | documentation tells authors to cast back to `DATE` | none needed |
| A temporary macro named `median` wins over the builtin for an unqualified call on that connection | one way to deliver Mina's `median` and `quantile_cont`; unproven on Mina's pinned read-only connections | leave both names refused and ask the PR owner (Task 3) |

## Design calls

- Filter references are written `$(name)`: the closest form to `$name` that today's parser rejects in every field, since `$housing` is a legal entity name.
- A row query's figures are read in SQL as a one-row table named for the variable, not `$dates.as_of`: the driver cannot bind a struct or an exact decimal.
- A decimal value is written `CAST($id AS DECIMAL(18,8))` and the check enforces it: an uncast decimal would compute wrong numbers silently.
- A list, plain or from a query, is `$id` in SQL and never a table: one way to read a list, with functions already admitted.
- List elements on entity fields are paths matched at or under: the validity rule hierarchy semantics already gives group path references, and one bound list covers leaves and groups.
- References go only where a typed value is written (entities, members, ids, memo, dates, amounts): closed vocabularies stay literal and checkable on save.
- Four scalar types and two list types: every value the design names is a date, a number, a choice, an id or a path.
- `records` names its date `date`, carries names beside ids, and leaves a contribution NULL when a record contributes nothing, so `sum` works and unconverted records stay findable.
- `cpi` is the dense index with its `kind`: the same months the index read and real-dollar reports use.
- `median` and `quantile_cont` are Mina-computed plain aggregates: that is the exact rule the design requires; DuckDB interpolates through floating point and truncates.
- Only `records`, `cpi` and the page's variable ids are reserved CTE names; shadowing an accounting table stays legal, so saved queries keep working.
- Preview keeps its shape and gains `variables` and `inputs`: a SQL block names nothing else from an unsaved definition.
- Inputs are `<id>=<value>` strings in both transports: one parser, typed by the variable.
- A failed dependency is a 400 naming `variables[i].<field>`: the same indexed path a save reports.
- A row query with no row gives missing figures and dependents still run; more than one row fails.
- This pull request delivers the three states of a variable and the failure message, shown by the SQL widget's existing empty cell and error state; the marker in place of one figure is drawn by pull request 2's displays, since no block here shows a single figure.
- One slot per block read, two seconds per query: keeps one snapshot and one `today` across a block's variables.
- The browser refreshes on `today_ends_at` instead of polling: exact for a server in another zone, and nothing runs while the date stands.
- Memo and id terms show in the read-only Advanced state with no new chips: the design allows either, and nothing else may look different.
- A plain value or list that a filter term names is checked like a reference written in the expression, so a deleted hand-picked record warns instead of vanishing silently.
- A new `docs/report-pages.md` owns variables, page SQL names and reads: no existing document owns them, and pull request 2 extends it.
- An empty `variables` array is refused, so stored documents keep round-tripping exactly.

## Documents

Each task writes the part it makes true, in the same commit. The pull request description lists every ground-truth sentence the pull request changes, each with its document.

- `docs/architecture.md`, two sentences only. Replace "The only user-provided SQL text is a SQL widget query, which runs read-only." with "The only user-provided SQL text is page SQL, a SQL widget query or a page query variable, which runs read-only." Replace "SQL widget queries are the one exception." with "page SQL is the one exception."
- `docs/compatibility.md`, lines 8 and 16 only: the exclusion also covers the execution of page query variables. Nothing wider: stored definitions and filters stay guaranteed.
- `docs/hierarchy-semantics.md`, line 16 only: name page variables beside page shell and widget configuration. The validity rule is unchanged.
- `docs/report-pages.md`, new: variable kinds and shapes, `today`, names in page SQL, reserved tables and functions, dependency order, missing and failed variables, the read's transport and refresh, and the contracts pull request 2 consumes. It links to the documents below instead of repeating them.
- `docs/transaction-filter-dsl.md`: the language now also serves page filter variables; `memo`, `transaction` and `record`; the two universes with the field table; references and lists; the added errors.
- `docs/accounting-semantics.md`, under Record Roles: the contribution rule, what net spend, net income and net flow count, and that a record without a stored USD amount contributes nothing and is reported unconverted.
- `docs/household-flow-reporting.md`, Accounting Meaning: flow reports use that contribution rule; link, do not restate.
- `docs/webui-design.md`: under Tables and filtering, how memo and id terms read in the Advanced state; under the SQL widget, the refresh when the server's date changes.
- `docs/frontend-architecture.md`, Pages and Widgets: the definition's field list gains `variables`; a SQL report also refreshes when its page's variables change and when its read's date ends.
- `api/openapi.yaml` and `api/client-surfaces.yaml`: schemas, field help and the page and SQL tool descriptions teach variables, names, reserved tables and inputs.
- `PROJECT_STATE.md`: page variables, filters over records with memo and id terms, `records` and `cpi`.
- Package docs through `write-package-docs` for every package touched.

## Contracts pull request 2 consumes

| Contract | Written in |
| --- | --- |
| Contribution columns and the one rule behind them | `docs/accounting-semantics.md`; `internal/store/PACKAGE.md` names the single definition |
| Both filter-table shapes and the lifecycles a filter table holds; `records` holds active transactions only, so joining the two gives active rows | `docs/report-pages.md` |
| A tag can sit on a balance record, so SQL over a record filter restricts roles or uses the contribution columns | `docs/report-pages.md` |
| The universes field by field, and the default universe: a filter variable without `over` and every expression written in a widget pick transactions | `docs/transaction-filter-dsl.md` |
| References: the resolver, and values and lists bound by name, one bound list each | `docs/transaction-filter-dsl.md`; `internal/services/transactions/PACKAGE.md`; `internal/store/PACKAGE.md` |
| A resolved variable is a value, missing or failed, and a dependent carries the first failure | `docs/report-pages.md`; `internal/services/pages/PACKAGE.md` |
| A block's read: page, block, inputs, `today`, `today_ends_at`, and the failure message | `docs/report-pages.md`; `api/openapi.yaml` |
| Left for pull request 2: the browser's filter parser does not know `$(…)`, the browser sends no inputs, the in-memory matcher never sees a reference, and no transaction list names a filter variable | `docs/report-pages.md` |

## Where each design item lands

| Item | Task |
| --- | --- |
| `g-tests` | 1 |
| `g-vars` | 2 |
| `g-proof` | 2 (bound values), 3 (reserved names), 5 (a filter in the same statement) |
| `g-sql` | 3 |
| `g-lang` | 4 |
| `g-filter`, `g-records` | 5 |
| `g-query` | 6 |
| `g-order` | 2 and 5 (names, kinds and types), 6 (graph, cycles, failures) |
| `g-transport` | 2 (inputs, preview, date fields), 6 (failed dependency), 7 (browser refresh) |
| `g-docs` | every task, per [Documents](#documents) |

## Success Criteria

- [ ] On demo data served by `just ui-evidence 18093`, a custom page stored through REST shows one SQL widget that reads `$today`, a list, a row query's figure and a filter table of each universe.
- [ ] The Transactions filter bar accepts memo and id terms, and the frontend e2e suite covers it.
- [ ] Every other screen, every saved page without variables and every filter accepted before this pull request behaves as before; Task 1's tests pass unchanged except where a task names a changed refusal.
- [ ] Every item in [Where each design item lands](#where-each-design-item-lands) is delivered, and the documents say what [Documents](#documents) lists.
- [ ] The pull request description states `UI impact: yes`, attaches 1440x900 screenshots of the Advanced filter bar with memo and id terms and of the acceptance page, and lists every changed ground-truth sentence with its document.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass on the final commit.
- [ ] The PR owner records the pull request on Kata `mina#qh75` and leaves it open; the implementer does not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

Task 1 changes no product code. Task 2 is the first that could change the approach, so nothing else is built before it. From Task 2 on, every task changes what the page API answers, so each runs `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` before its commit. Generated code is regenerated through the Justfile as `docs/generated-files.md` says.

### Task 1: Tests around what changes next

Add app-tests that pass on the untouched code and pin the three seams the later tasks restructure.

- [x] The SQL check: one case for each admitted function and construct family and each class of refusal, including named and positional parameters, CTE scoping, a CTE that shadows an accounting table, and a refused construct inside an unused CTE.
- [x] The filter language: each field and operator, plain and negated, gives the same answer for a stored transaction through the list and for a projected one through the matcher; unknown fields and malformed terms keep their messages; `category:$housing` matches a category named `$housing`.
- [x] Page decoding: a stored page that uses every root field reads back as written, and an unknown root property or a null is rejected by field.
- [x] `just pre-commit` and `just test` pass.
- [x] Commit as `test(pages): pin the SQL check, filter language and page decoding`.

### Task 2: Values, lists and `today` in page SQL, proven on Mina's driver

Add `variables` with the `value` and `list` kinds, `$today` and `$id` in SQL widget queries, session inputs on the data read, `variables` and `inputs` on preview, and `today` and `today_ends_at` on both answers. Prove every row of [Facts established on Mina's driver](#facts-established-on-minas-driver) that this task can reach through preview and stored reads; where one disagrees, take its fallback or stop and ask as the row says. Write the architecture and compatibility sentences and start `docs/report-pages.md`.

- [x] `$today` follows the fake clock, stays one date across a read, and differs from `current_date` when the two clocks differ.
- [x] A date, an integer, a text and a cast decimal value compute exactly; text and integer lists work through `list_contains` and `unnest`, empty ones included; an input replaces a value and a bad input is refused.
- [x] Each refusal in [Names in page SQL](#names-in-page-sql) that needs no filter or query variable is rejected on save by field and again on a stored read.
- [x] A page stored before this task reads and round-trips unchanged, and CLI and MCP carry `input` and the preview body.
- [x] Commit as `feat(pages): read values, lists and today in page SQL`.

### Task 3: `records`, `cpi` and more functions

Add the two reserved tables, the admitted functions and the reserved CTE names. Extract the contribution rule into one store definition that flow reports and `records` both use. Deliver `median` and `quantile_cont` by Mina's rule; the mechanism is yours.

- [x] On one invented ledger with a refund, a clawback, a stored USD amount whose sign differs from the native one, an unconverted record, and an expected and a cancelled transaction, `sum(net_spend)` and `sum(net_income)` over `records` equal the flow report's net spend and net income for the same months, and flow-report answers are unchanged.
- [x] `cpi` equals the index read for a chosen index and is empty without one.
- [x] The four functions work; `median` and `quantile_cont` are exact for an even count that needs half-even rounding and for amounts beyond 2^53 hundred-millionths.
- [x] A CTE named `records` or `cpi` is refused by name, in a widget query and in an unused CTE alike; a CTE named for an accounting table still works.
- [x] If Mina-computed `median` and `quantile_cont` cannot be made to hold on Mina's connections, leave both refused, finish the rest of the task and ask the PR owner.
- [x] Commit as `feat(pages): add records, cpi and more functions to page SQL`.

### Task 4: Memo and id terms

Add `memo`, `transaction` and `record` to the parser, the SQL compiler, the matcher for projected transactions, saved-reference handling and the filter bar. A saved id term is a reference of kind transaction or record: checked on save, a notice on read and a validation warning once the id is gone; only the named ids are looked up.

- [ ] Through the Transactions list: contains ignores case and exact does not, both are literal, and each id term picks its transaction; negations and projected transactions behave as [Filter language additions](#filter-language-additions) says.
- [ ] A page that saves a missing id is rejected by field; once the transaction is deleted, the page read carries a notice for the missing transaction on that widget and full validation warns.
- [ ] In the filter bar an expression with these terms loads from the URL into the Advanced state with its source and Clear. An id reads as its transaction's date and title, a record adding its account label and amount; an id that resolves to nothing reads `Missing transaction` or `Missing record`; the URL keeps the id.
- [ ] A bound table's View all and chip links keep a memo value quoted.
- [ ] Frontend e2e covers the three bullets above that the browser shows.
- [ ] Commit as `feat(transactions): filter by memo and by transaction and record id`.

### Task 5: Filters over records and filter variables

Restructure the filter compiler so that each record-derived term yields one per-record condition: the transaction universe wraps it in the existing-record test, the record universe applies it to the row. Emit placeholders through one binder so the same compiler binds by position for the list and by name in a page statement. Add the `filter` kind, `over`, references to values and lists through the resolver, and filter tables in page SQL. Filter variables join saved-reference handling: a problem is rejected on save at `variables[i].<field>`, shown as a notice on every widget that names the variable, and warned by full validation.

- [ ] Each row of the [Filters over records](#filters-over-records) table has a case, with: `account:Checking and category:Groceries` matching nothing, a flow record matching an account and a category term together, `not memo:"gift"` keeping a record without a memo, a shop split into 80 of groceries and 40 of household goods picking only the 80, and a tag carried only by a balance record.
- [ ] Over transactions, a dinner of 54 with 18 lent to a friend picks the whole transaction, and its records' `net_spend` sums to 54.
- [ ] A filter table holds expected and cancelled matches unless the expression leaves them out, never a projection, and joined to `records` gives active rows only.
- [ ] `category:$(housing)` matches at and under each path; an empty list matches nothing and its negation everything; `initiated<=$(today)` follows the clock; a reference of the wrong kind or type, or in another position, is refused on save.
- [ ] One statement holds `$today`, a list and a filter table of each universe.
- [ ] Task 1's filter tests pass unchanged.
- [ ] Commit as `feat(pages): filter variables over transactions or records`.

### Task 6: Query variables and dependency order

Add the `query` kind in both shapes, the dependency graph on save, ordered resolution on read, and the missing and failed rules in [Reads](#reads).

- [ ] A chain of a value, a row query, a list query, a filter naming that list and a figure, and a query reading that filter's table resolves in order whatever the declaration order.
- [ ] On invented data two chained patterns work: a transaction filter, a list query of its transaction ids, a record filter naming that list and a plain sum of the picked records' amounts; and a list query of the transactions with more than one category, then a filter saying `not transaction:$(split)`.
- [ ] A cycle, an unknown name and a mismatched kind or type are refused on save by field.
- [ ] No row gives NULL figures and dependents still run; an empty list query is an empty list; a second row, another column set, another type and a NULL list element each fail the variable.
- [ ] A failed variable stops its dependents; the widget's read names it as [Reads](#reads) says; another widget on the page still reads.
- [ ] Each query has its own two-second limit under the fake clock, and one read uses one `today`.
- [ ] Commit as `feat(pages): query variables resolved in dependency order`.

### Task 7: The browser follows, and the acceptance page

Make the SQL widget re-read when its page's variables change and when `today_ends_at` passes. Store the acceptance page on the evidence server through REST; the demo generator does not change. Finish `PROJECT_STATE.md` and the frontend documents.

- [ ] A frontend e2e test stores a page with variables and sees its SQL widget show a value that came through a variable.
- [ ] The acceptance page of the first success criterion renders on `just ui-evidence 18093`, and both screenshots are captured at 1440x900.
- [ ] The date refresh is checked once, by hand in a browser or with the e2e browser clock, and described in the pull request; no test waits on real time.
- [ ] Commit as `feat(pages): refresh SQL widgets on variables and the server's date`.
