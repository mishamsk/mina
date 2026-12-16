# Plan: Read-only SQL widgets

## Goal

Complete Task 8 of [Agent-arranged pages of widgets](2026-12-12-agent-arranged-pages.md#task-8-the-sql-widget-shows-a-query-as-a-table-or-a-trend). An agent previews a query, saves a table and a trend on one page, and repairs a broken query while the rest of the page works. Mina computes the results. The browser requests them by page and widget ID.

## Constraints

- Allow any number of `sql` widgets on stored `overview` overrides and `custom_` pages only. Keep the existing grid, IDs, widths, order, primary rules, whole-page saves and server defaults. No migration or shipped layout changes.
- Keep existing transport rules. Add no SQL or result size limits, truncation, limiting projections, outer limits or size tests. DuckDB materializes results, so large queries can exhaust shared memory. Only MCP tool descriptions should suggest selecting needed columns and filtering or aggregating rows.
- Keep native list and detail grids, editable widgets, layout, navigation, page hiding and flow-report category subsets out of scope. No browser authoring, shared parameters, extra displays, reporting schema or forecasting engine.

## Page and agent contract

Extend `PageWidget` in `api/openapi.yaml` with a `SQLPageWidget` branch of `oneOf` using `kind: sql` as a single-value enum. Require a closed config with nonblank `query` text without NUL and `display` of `table` or `trend`. Preserve the SQL as written. Share the config with preview.

| Protected operation | CLI under `mina client … pages` | MCP |
| --- | --- | --- |
| `previewSQLWidget` · POST `/api/pages/sql/preview` with the config | `preview-sql --json @config.json` or `--json -` | `pages_preview_sql` with `body` |
| `getSQLWidgetData` · GET `/api/pages/{page_id}/widgets/{widget_id}/data` | `sql-data PAGE WIDGET` | `pages_sql_data` with both IDs |

- Register the decoder in `widgetKinds` (`internal/services/pages`) and allow placement through `dashboardKinds` in `checkPlacement`. In `Service.Put` check syntax and the allowlist before the shared reference lease, outside the execution slot. Reject invalid or unsafe text atomically without binding against ledger data or running the report. A missing column can be saved. Page reads and full validation check SQL config shape only. Renames can silently change matches without notices. Schema changes may break execution or alter answers. Keep definitions readable, replaceable and deletable.
- Use `Service.Get(ctx, pageID, false)` and find the stored SQL widget by ID. Return 404 `not_found` for `SourceDefault`, a missing page or widget, or a different kind. Use that snapshot's query and display only. No body, query overrides or sibling execution. Send `Cache-Control: no-store` on the data GET.
- Register both generated surfaces in `api/client-surfaces.yaml`. Mark both MCP tools read-only, non-destructive, idempotent and closed-world. Describe the supported tables, SQL, result types, casts and rename behavior in shared OpenAPI field help. List `sql` in `PageDefinition` and `pages_put` help. Explain how to preview, edit the latest `pages_get` definition and save the whole page with `pages_put`. Explain schema inspection via `mina db schema`, `GET /api/accounting-schema` or `schema_get`. The target DDL includes tables outside the allowed set.
- Keep existing household authentication, origin checks and trusted local dispatch. Never use navigation visibility or client attribution as authorization. Authorized page readers and accepted page-write audit entries can see saved SQL. In `internal/httpapi` retain preview POST outcome metadata without either body on every status. GET stays unaudited. Keep SQL and rows out of URLs and logs.

## Read-only execution

`internal/services/pages` owns the runner contract, orchestration and display rules. `internal/store` owns DuckDB parsing, execution and conversion. `internal/runtime` shares one execution slot per app across preview and saved reads on both REST trees. Set the serving pool to three connections, leaving two available for ordinary work. Keep other profiles and supplied handles unchanged.

- Wait under the caller's request deadline after page lookup, holding no connection or lease. No separate wait timeout or busy 409. Start the two-second cancellation deadline at admission. It covers connection acquisition, parsing, binding, execution and scanning. Honor earlier cancellation. Use the runtime clock. Release the slot after cleanup, which can outlast the deadline.
- Parse authored text as bound data with `json_serialize_sql(CAST(? AS VARCHAR))` on save and every run. Preparation can execute preceding statements. Check the complete DuckDB tree before preparation, including nested and unused branches. Accept one SELECT with an optional final semicolon. Use DuckDB's parser without adding a grammar or keyword scanner.
- Bind allowed bare names to the selected accounting schema through store-owned CTEs using `AppDB.accountingName`. Embed the checked query between newlines, omitting only its final terminator. Parse the exact final SQL as data before preparing it. Require one intact wrapper, the expected qualified sources and the checked inner query. Preserve the returned columns and order. Keep ordinary values parameter-bound.
- Pin one live connection, explicitly issue `BEGIN TRANSACTION READ ONLY` and use `QueryContext`. The pinned Go driver rejects the `BeginTx` read-only option. Check cancellation while scanning. Close rows and roll back on that connection with cancellation detached. Discard uncertain connections. Keep live backup attachments, encryption and instance settings intact.

### Allowed reporting SQL

- Bare tables are `account`, `category`, `tag`, `member`, `"transaction"`, `journal_record`, `record_link`, `budget`, `credit_limit_history`, `exchange_rate`, `inflation_index_observation`, `transaction_template`, `transaction_template_record`, `recurring_definition` and `recurring_definition_record`. Explicit reads include hidden and historical rows. Authors own filtering, ordering and units.
- Support `*`, aliases, qualified columns, DISTINCT, nonrecursive WITH, joins, correlated subqueries, UNION / UNION ALL, INTERSECT, EXCEPT, WHERE, GROUP BY, HAVING, FILTER, windows, ORDER BY and author-supplied LIMIT and OFFSET.
- Allow literals, scalar casts, arithmetic, comparisons, boolean and null tests, CASE, BETWEEN, IN, EXISTS, LIKE / ILIKE, concatenation, `coalesce`, `nullif`, `lower`, `upper`, `trim`, `length`, `substr`, `starts_with` and `split_part`.
- Support DATE literals, CURRENT_DATE, interval arithmetic, `date_trunc`, `date_part`, `extract`, `year`, `month`, `day`, `strftime` and `list_contains` for tag IDs. Allow only `generate_series`, `range` and `unnest` as table functions. Check their arguments.
- Support `abs`, `round`, `count`, `sum`, `avg`, `min`, `max`, windowed aggregates, `row_number`, `rank`, `dense_rank`, `lag` and `lead`.
- Reject unknown constructs and out-of-scope names before binding. Exclude other commands, qualified sources, user parameters, dynamic SQL, sequences, files, network, replacement scans, extensions, session and catalog access, audit, imported payloads, settings, page data, runtime objects and backup targets.

## Results and browser

- Both operations return `{display,columns:[{name,type}],rows:[[string|null,…],…]}` with metadata even when empty. Keep typed values until rendering. Map VARCHAR / ENUM to `text`, BOOLEAN to `boolean`, signed integers including HUGEINT fitting int64 to `integer`, DECIMAL with scale ≤8 fitting `values.Decimal` to eight-place `decimal`, DATE to civil `date` and TIMESTAMPTZ to UTC RFC 3339 `instant`. Reject overflow and unsupported types. Suggest `CAST(x AS DECIMAL(18,8))` for floating averages or division and `CAST(x AS DATE)` for period starts.
- Table keeps all columns. Trend requires strictly increasing non-null dates followed by one or more integer or decimal series. Null breaks a line. Validate shape on the server. Use approximate numbers only for chart coordinates and exact values in accessible tooltips.
- Return 400 `invalid_request` for config, SQL, binding, conversion, shape or execution deadline errors. Name the field on preview and its indexed path on PUT. Give the parse position, rejected construct, authored missing identifier or column and cast hint when available. Omit raw engine messages, unrelated candidates, values, paths and wrapper SQL. Preserve normal auth and internal errors.
- Extend `PageWidget` in `frontend/src/models/page-definition.ts` with the generated config. Register `features/sql-widget` in `widget-host/widget-registry.ts`. Use the generated GET through `@/api` with only the two IDs. Keep results in memory by both IDs. Refetch on mount and refresh loaded widgets on browser mutations and successful inflation index loads. Cancel superseded reads and ignore stale replies. Keep any snapshot on failure with inline guidance, expandable error and Retry. Use accessible tables, right-aligned numbers, local instant formatting and the shared Recharts wrapper with ordinal keys. Treat labels and cells as plain text.

## Approved documentation

- Apply the four exact architecture and compatibility edits in program Task 8 verbatim. No other changes to those documents, Vision or Scope.
- `docs/frontend-architecture.md` · In Pages and Widgets change only the end of the feature ownership list from “`transactions` in `ledger`.” to “`transactions` in `ledger`, `sql` in `sql-widget`.”
- `docs/webui-design.md` · Under Screen Specifications add “A SQL widget shows a saved query as a read-only table or trend. Tables keep all returned columns in order and stack labeled values on narrow screens. Trends use the first column as the period and each remaining column as a series, with gaps for missing values. A failed query shows its error and Retry inside the widget.”
- Record the widget in `PROJECT_STATE.md`. Document exported Go contracts and update touched package docs with `write-package-docs`.

## Success Criteria

- [ ] Follow `docs/TESTING.md` and both applicable guides. Exercise the allowlist and HTTP behavior through generated REST in `internal/apptest/runtime` with embedded DuckDB. Cover representative date and tag queries, refused writes and unsafe sources, atomic saves, preview diagnostics, lookup by ID, display shape, auth and audit. Use fake time for deadline tests. Keep CLI and MCP wiring smokes in `cmd/mina/testdata/script` and one short visible browser journey with isolated setup. No unit tests or faked partial failures.
- [ ] Demonstrate interruption of a slow query through the pinned Go driver at the two-second deadline, cleanup and slot reuse. Show a healthy neighbor succeeds, page saves bypass the wait and Accounts remains responsive during overlapping SQL and flow reads.
- [ ] With `just ui-evidence` at 1440×900, preview and save a custom page via CLI or MCP. Anchor the year to date at 2026-05-31. In a category table reclassify groceries and dining in SQL using live expense flow records of active transactions. Use signed USD with refunds and disclose missing conversions. Plot monthly actuals through May and forecast through June using the preceding month in SQL. Save a misspelled column name, reload for the inline error beside the working widget, preview the fix, replace the latest whole definition and Retry. Capture changed states with demo data only. Check the narrow layout, keyboard use and ID-only requests.
- [ ] Run `just openapi`, `just frontend-openapi`, `just fmt`, `just frontend-fmt`, `just prose-fmt`, `just openapi-check` and `just frontend-check`. For application changes run `just pre-commit` and `just test` during development and before commit, plus `just test-integration` and `just test-frontend-e2e` before commit. Use `just test-race-concurrency` for new concurrent scenarios. Documentation-only commits get `just prose-fmt` only.
- [ ] Use signed commits. Open one ready PR with `UI impact: yes`, validation and sanitized screenshots. Record the PR on the issue and leave it open for the initiator. Tick Task 8 after its demo passes. Move only this milestone plan to completed in a signed docs-only commit when the PR owner requests it after convergence.
