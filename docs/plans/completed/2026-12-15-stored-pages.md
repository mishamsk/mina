# Plan: Store and reset pages

## Goal

Complete stored pages in [Agent-arranged pages of widgets](../2026-12-12-agent-arranged-pages.md). An agent can list pages, read the current or built-in layout, replace a page, create a custom page and delete a stored version through REST, CLI or MCP. Reload shows the result. An empty store preserves every shipped screen and link.

## Constraints

- Land two successive pull requests. Keep this plan active through both. Start the second only after the first has converged and merged.
- Move each built-in definition once from `frontend/src/models/page-definition.ts` to `internal/services/pages` as it enters the catalog. Preserve IDs, titles, order, primary, widths and omitted fields. Serve the stored definition when present and Mina's default otherwise. No seeded rows, browser fallback copy or merge with a default.
- Preserve Status, Settings, the featured strip, entry, editors, overlays, palette and Overview landing. No browser authoring, page hiding, movable editors, navigation settings, fixed report targets, category subsets, SQL, Markdown or divider widgets.

## Page contract

A page is `{id,title,primary_widget?,widgets}`. Require matching URL and body IDs, a nonblank plain-text title and at least one ordered widget. Reserve the fifteen built-in IDs below. Custom IDs match `^custom_[a-z][a-z0-9_]*$`. A primary must name a widget on the page.

- Store `{id,kind,config,width?}` in the page JSON. Widget IDs match `^[a-z][a-z0-9_]*$` and are unique within the page. Keep `kind` a string. Preserve omission of `width`, which renders as `full`. Adjacent `narrow` and `wide` widgets share space 2:3 and stack below xl.
- Reject unknown kinds, unknown properties and nulls. Adding a kind extends supported types, validation, schemas and rendering without altering the table or rewriting stored layouts. No speculative variants.
- Editability belongs to the widget kind or form. The first pull request ships no editors. In the second, count the six management list kinds and full Transactions as editors. Reject more than one editable widget per page independently of the placement checks below. Preserve register detail actions. Store no editing flag.

| Page | Allowed widgets |
| --- | --- |
| `overview` and custom pages | Any combination of household `flow_report`, `balances`, `month_pulse` and compact `transactions` previews |
| `accounts`, `categories`, `tags`, `members`, `templates`, `recurring` | Exactly the page's own primary list |
| `transactions`, `member` | Exactly one primary `transactions` full browser |
| `account`, `account_group` | One `account_summary` and one primary `account_register` in either order |
| `category`, `category_group`, `tag`, `tag_group` | One entity `flow_report` and one scoped `transactions` preview in either order |

Native lists and detail widgets stay full-width. Detail definitions apply to every instance. The URL supplies the entity and the header shows its identity. Ordinary pages use the definition title.

### Configuration

Require a closed config object. Use the corresponding generated request names, types and enums. Omitted fields retain the [widget defaults and URL rules](../../frontend-architecture.md#pages-and-widgets).

| Kind | Supported fields |
| --- | --- |
| `balances`, `month_pulse`, `account_summary`, `account_register` | Exactly `{}` |
| `account_list` | `account_type` array, `include_hidden`, `hide_zero_balances`, `q` |
| `category_list` | `q`, `include_hidden`, one `economic_intent` |
| `tag_list`, `member_list` | `q`, `include_hidden` |
| `template_list`, `recurring_list` | `q` only |
| `transactions` full | Required `form:"full"`. Optional `filter`, `transaction_class` array, `search`, `sort` and `sort_dir`. Reject member terms on the Member template |
| `transactions` preview | Required `form:"preview"` and integer `limit` from 1 to 8. Optional fixed `filter` only on compact previews |
| `flow_report` | All nine fields of the [flow report](../../household-flow-reporting.md) |

- Share configuration checks with `internal/services/dataaggregates/household_flow.go` without running reports on save. Preserve `breakdown`, `grain`, `period_count` (month 6–24, year ≥3), `anchor_date`, `named_series_count` (≥5) and `trend`. Category leaves require Accounts breakdown. Other scopes allow Accounts or Categories. Check future anchors on save and execution only.
- `excluded_contributor_id` takes unique nonempty identities from `internal/store/data_aggregates.go`. Accept `other`, `account:<id>` for Accounts, `category:<id>` for household or Tag Categories and `category:<child FQN>` for Category group Categories. Check the underlying reference independently of current rank. Exclusions change chart values after ranking. Top-line cards and previews retain their scope. Count included series actually returned in `flow-report.tsx` so an absent excluded series cannot produce a negative count.
- `inflation_adjustment` defaults to `none`. Only `cpi` accepts `inflation_base_period` in `YYYY-MM` form. Omission follows the latest published month. An explicit month stays pinned across refresh and Nominal → Real. Never save a response-derived base. Preserve [CPI coverage](../../inflation-semantics.md), nulls, disclosure, nominal previews and the Nominal escape. Overlay controls on the whole request. Reset contributor choices on universe or disclosure changes and retain them on trend-only changes.

## Storage and validation

- Add only the next numbered migration under `internal/store/migrations`, expected `00022_create_page.sql`. One accounting table `page(page_id TEXT PRIMARY KEY, definition JSON NOT NULL)`. Use qualified names, bound values, normal backup and one validated upsert or delete. Last successful write wins, including over unseen edits.
- Preserve false, empty arrays and searches, omitted fields and original filter text. Even an identical copy freezes a page until deletion. Preserve [accounting meaning](../../compatibility.md) across upgrades. Any required change to persisted meaning or representation needs a new migration.
- Use one pages decoder and one reference walk for writes, reads and full database validation. Check the stored key against the document, structure, kind, config and composition. Hold the [shared reference lease](../../architecture.md) from reference validation through commit. Use store reads that include hidden rows and work during offline validation.
- Traverse the [transaction filter](../../transaction-filter-dsl.md) parser's terms under AND, OR and NOT, respecting escaping, ID literals and UTC-relative dates. The ordinary resolver skips IDs and scopes. Check active accounts, categories, tags, members and recurring definitions, including paused definitions. Existing cancelled recurring IDs remain valid provenance. Wildcards without a target and plain searches need no lookup.
- IDs follow renames. Exact names and FQNs must resolve. Keep authored text unchanged on moves and deletes. Use `services.FQNAtOrUnder` for `:*` and contributor paths, with case-sensitive segment boundaries. Check a child path across the hierarchy once for the shared template. A populated prefix stays valid. Reusing a name or path automatically matches the new data. Preserve budget rewrites.
- Reject unresolved saves at the first indexed field. If a target later vanishes, keep the page readable. On reload show a warning on the affected widget above its usual result or error. Identify the saved configuration even when URL filters win. Warn that a missing group under `not` can match every row, including in editable Transactions. Keep normal requests and URL prefill.
- Extend `internal/services/dbvalidation` and both full startup and offline validation. Broken documents or invariants are errors. Dangling references are warnings by page, widget and field. Preserve shallow validation. Review registrations and waivers, repin `store.PinnedMigrationContentHash` and regenerate the accounting schema.

## REST, CLI and MCP

Declare protected operations in `api/openapi.yaml` and both generated surfaces in `api/client-surfaces.yaml`. CLI commands below follow `mina client` with a database or server selected and the `pages` group.

| Operation | CLI · MCP | Result |
| --- | --- | --- |
| `listPages` GET `/api/pages` | `list` · `pages_list` | 200 `{pages:[{id,title,source}]}`. Each built-in once, including detail templates, then customs by case-folded title and ID |
| `getPage` GET `/api/pages/{page_id}` | `get ID [--view default]` · `pages_get` | 200 `{definition,source,notices:[{widget_id,field,message}]}`. Source is default, override or custom. Explicit default reads the original even under override |
| `putPage` PUT same path | `put ID --json @file` · `pages_put` | Body is exactly `PageDefinition`. Create or replace and return the current record with 200 |
| `deletePage` DELETE same path | `delete ID` · `pages_delete` | 204. Remove only the stored row. The next read returns the current built-in default or 404 for a deleted custom |

- Return 404 `not_found` for unknown reads, a custom page's default or a delete without a stored row. Reject invalid writes with 400 `invalid_request` and leave prior data intact. Preserve authentication, same-origin checks and body limits. Audit accepted write payloads and rejected metadata only.
- Use one typed `PageDefinition` for PUT and reads. Define closed `oneOf` branches with single-value `kind` enums and nested `form` alternatives. No discriminator, const or injected defaults. `x-go-type: json.RawMessage` on the definition changes Go binding only. Keep all schema properties for TypeScript and the generated MCP input. CLI accepts inline JSON, `@file` or `--json -`.
- Keep kin-openapi validation. In `internal/httpapi/middleware.go` give page PUT errors indexed field names such as `widgets[0].config.period_count`. Use the schema pointer and, for ambiguous union errors, the same pages decoder on the restored request body. No second union matcher or database lookup in diagnostics. Keep malformed JSON generic.
- Mark MCP reads read-only, writes destructive, all closed-world and idempotent. Edit `structuredContent.body.definition` from `pages_get` and pass it as nested `body` alongside `page_id` to `pages_put`. Verify real tool discovery and invocation over stdio and HTTP, including typed inputs and actionable errors.

## Tasks

### PR 1 · Overview and custom pages

- [x] Before adding DDL, follow the [migration fixture procedure](../../../internal/apptest/testdata/migrations/README.md) on clean main. Use `just frontend-install` if dependencies are absent, then `just build`, the guarded disposable database, REST seed, offline validation and archive steps. Expect `v00021.duckdb.gz`. In `internal/apptest/runtime/migration_test.go` use `apptest.NewFromMigrationFixture(t, 21)` to prove preservation and no overrides through REST. Adjust numbering to the actual predecessor.
- [x] Ship storage, full validation, all four operations, Overview and custom pages with the four read-only kinds. Reject unsupported page IDs and forms. Check Go binding, generated TypeScript and nested MCP input before relying on the generated contract.
- [x] After authentication load sidebar summaries and the current definition independently. Put custom links after Templates before pinned utilities in both roomy and compact navigation. Use `/pages/:pageId` for custom pages. Keep built-in links usable if discovery fails. Show Retry for failed reads and a way back to Overview for a deleted page.
- [x] Render through `WidgetHost` without flashing the default. Preserve per-widget state, independent errors and loaded-only refresh after mutations. Keep report controls usable at the actual widget width. Key compact previews by filter and limit, show both when filtered, distinguish no matches from no activity and carry the expression to Transactions. Revalidate relative filters on remount.
- [x] For entry's Recent rail, read this page's loaded previews in widget then row order. Deduplicate persisted transaction IDs before taking 12. Show overlapping previews with different limits after visiting another page. Preserve other launch contexts.
- [x] Run the following against `just ui-evidence`. Reload after the PUT to see just the report configured for ten named series over six months. Compare the built-in definition while overridden, edit the stored copy through MCP and reset with `pages_delete` and `{"page_id":"overview"}`. Reload for all four original widgets.

```sh
./bin/mina --config-file /dev/null client --server http://127.0.0.1:18083 pages get overview
./bin/mina --config-file /dev/null client --server http://127.0.0.1:18083 pages put overview --json '{"id":"overview","title":"Overview","widgets":[{"id":"flow","kind":"flow_report","config":{"grain":"month","period_count":6,"named_series_count":10,"anchor_date":"2026-05-31"}}]}'
./bin/mina --config-file /dev/null client --server http://127.0.0.1:18083 pages get overview --view default
```

- [x] Store the following page via `pages_put` with `page_id` set to `custom_review` and the object as `body`. Create a transfer and a categorized transaction dated today UTC in the demo. Show the matching transfer over 30 inclusive UTC dates beside the report. Check sidebar order, narrow stacking, reload and disappearance on delete.

```json
{"id":"custom_review","title":"Review","widgets":[{"id":"flow","kind":"flow_report","width":"wide","config":{"anchor_date":"2026-05-31"}},{"id":"recent","kind":"transactions","width":"narrow","config":{"form":"preview","limit":8,"filter":"not category:* and initiated>=-29d and initiated<=-0d"}}]}
```

- [x] Reject an unknown nested key and a monthly period count of 5 with field names. Move a subtree used by `category:"Food:*"` and reload for a warning beside healthy balances. Repair the saved filter. Show the validation warning separately on a closed test database.
- [x] Replay stored requests with omitted and pinned CPI bases through REST against the deterministic BLS fixtures. Only the omitted base advances after a new publication. Check that excluding absent Other on empty data shows 0 of 0.
- [x] Apply the exact documentation replacements below. Commit as `feat(pages): store Overview and custom pages`.

#### Approved documentation replacements

In [Settings Architecture](../../settings-architecture.md) replace the favorites, theme and transaction templates examples respectively.

- “Pages, navigation, and the default page: household config; an agent authors them and every replica should show the same ones.”
- “Theme, table density, the last open location, drafts: browser-local.”
- “Transaction templates, recurring definitions, budgets, pages: tables.”

In [Hierarchy Semantics](../../hierarchy-semantics.md) replace the exception sentence in Model and the group identity bullet in Known Trade-offs. Keep the adjacent at-or-under rule.

- “Three sanctioned exceptions reference group paths by FQN string instead of referencing a leaf row: `budget.category_fqn`, page widget configuration, and a possible future featured-groups table.”
- “Groups have no identity, so nothing outside the sanctioned FQN-string exceptions may durably reference a group.”

In [Frontend Architecture](../../frontend-architecture.md) replace the models bullet, the final sentence of the page definition bullet and the preview parenthesis in the two forms bullet respectively.

- “`frontend/src/models` owns frontend-only types, constants and view models.”
- “`internal/services/pages` owns the defaults for built-in pages in the REST catalog. The browser reads catalogued pages through the generated client.”
- “(compact with an optional fixed filter on Overview and custom pages, a full-width table on Category and Tag pages)”

### PR 2 · Native lists and detail pages

- [x] Add the remaining fourteen built-ins and their configurations. Remove the last browser defaults. Round-trip all fifteen built-ins. Show a single misplaced editor fails placement and two editors fail the separate count check. Reject a non-primary full browser and missing or duplicate scoped previews. Keep one account chart, one editor and no empty toolbar or spurious compact Controls source.
- [x] Preserve bare primary keys, explicit clears, unrelated URL state and history. Set the Accounts list config to `{"account_type":["owned","party"],"hide_zero_balances":true}`. Bare entry hides zero primary native standings. Clear to `?nonzero=false` with both types selected and a zero row visible. Reload, Back to hidden, Forward to visible. Clear types to `type=`. Delete the override and verify bare defaults. Cover the non-zero history journey in `frontend/tests/e2e/accounts-page.spec.ts` with isolated fixtures.
- [x] Preserve `prefillTransactionListUrl`. When none of `filter`, `class`, `q`, `sort`, `sortDir`, `page`, `pageSize` or `anchor_date` is present, configured values drive the first request and one history replace. Any key, even empty or invalid, selects URL alone. Verify Clear via `page=1`, restored Transactions search, a missing negated path with warning, entry, Edit and Recurring backlinks.
- [x] Reorder account and Category group widgets. Check register paging, one panel on a direct `?transaction=<id>` link, Escape focus and scoped links. Keep the shared overview read, one shared error and Retry, newest active nominal preview through today and chart-only updates. Member retains the current name resolved by ID outside editable filters, including after Clear. Preserve OR composition and existing in-place errors if scoping exceeds filter limits.
- [x] Commit as `feat(pages): support native list and detail overrides`.

## Success criteria

- [x] Follow [Testing](../../TESTING.md), [Backend Testing](../../BACKEND-TESTING.md) and [Frontend Testing](../../FRONTEND-TESTING.md). In `internal/apptest/runtime` use generated in-process REST for valid and invalid bodies, omission preservation, frozen copies, reset, audit, references and report semantics. Keep process smokes in `cmd/mina/testdata/script` to CLI reopen and remote use, MCP and file diagnostics. Browser journeys use visible UI and URL assertions with isolated API setup. No unit tests, tool tests or simulated partial failures.
- [x] For each application change regenerate with `just openapi` and `just frontend-openapi` when schemas change. For migrations run `just accounting-schema` and `just accounting-schema-check`. Run `just fmt`, `just frontend-fmt` and `just prose-fmt` as applicable, then `just openapi-check` and `just frontend-check`. Run `just pre-commit` and `just test` during development and before each application commit, plus `just test-integration` and `just test-frontend-e2e` before committing. Docs-only commits get prose formatting only.
- [x] Update [Web UI Design](../../webui-design.md) for Overview's shipped composition, custom links, warnings and clears, and [Project State](../../../PROJECT_STATE.md) for delivered scope. Document exported Go APIs and update affected package contracts with `write-package-docs`.
- [x] Use signed commits and ready PRs per [AGENTS.md](../../../AGENTS.md). Capture changed states at 1440×900 with `just ui-evidence` and demo data only. Anchor report screenshots explicitly in May 2026. Include sanitized CLI, MCP, validation and browser evidence. Record both PRs on the assigned issue and leave it open for the initiator.
- [x] After the complete demo, tick only the six stored-pages boxes in the program plan. At the PR owner's request after the second PR converges, move this plan to `docs/plans/completed/` and adjust relative links in a signed docs-only commit. Keep the program plan active.
