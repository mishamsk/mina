# Plan: Select Categories, Tags and intent for flow reports

## Goal

M9 completes [Task 9 of Agent-arranged pages](../2026-12-12-agent-arranged-pages.md#task-9-the-flow-report-widget-covers-a-category-subset). An agent can preview and save six months of expenses excluding mortgage with ten named series on Overview or a custom page. Reconcile the cards, breakdown, totals and trend to the selected records.

## Constraints

- Only selectors in `flow_report.config` fix a general report’s selection, even for a single Category or Tag. Store only authored fields. No target field, automatic transaction preview, browser authoring, new URL state, independent title, arbitrary predicates, Account or Member selection, or Tag breakdown.
- Keep #53’s `PageDefinition.scope` and `widgets[].scope` separate. In `internal/services/pages/widgets.go` allow selectors only when `decodeFlowReportConfig` receives nil scope. Reject them on inherited Category and Tag templates and all four detail reads. Preserve URL identity, group checks, shared read, nominal preview and links. Missing context must never widen a read.
- M10 owns shell and widget scope changes in parallel. M12 owns independent placement. Leave defaults, layout, navigation, storage and dictionary edits alone. No migrations, rewrites, upgrade or compatibility code or tests.
- Apply the [approved wording](#approved-wording) verbatim during implementation. Return material differences for approval. Leave all other protected wording and completed plans untouched.

## Agent contract

Extend `getHouseholdFlowReport` and the closed `FlowReportWidgetConfig` in `api/openapi.yaml` with the same optional fields alongside all nine chart and inflation controls. Discover targets with `list` and `list-groups` under `categories` and `tags` including hidden entries.

| Fields | Values |
| --- | --- |
| `economic_intent` | One `CategoryEconomicIntent` (`expense` or `income`) |
| `include_category_id`, `exclude_category_id`, `include_tag_id`, `exclude_tag_id` | Arrays of positive int64 leaf IDs |
| `include_category_path`, `exclude_category_path`, `include_tag_path`, `exclude_tag_path` | Arrays of literal FQN paths |

Require `minItems: 1` and `uniqueItems: true` per selector array. Use exploded form queries, repeated CLI flags and JSON arrays in page definitions and MCP. Preview by explicit GET and save this `page.json` with `PUT /api/pages/overview` as `application/json`.

```http
GET /api/overview/flow?economic_intent=expense&exclude_category_path=Housing%3AMortgage&grain=month&period_count=6&anchor_date=2026-05-31&named_series_count=10&trend=rolling_sum HTTP/1.1
```

```json
{
  "id": "overview",
  "title": "Overview",
  "widgets": [{
    "id": "flow",
    "kind": "flow_report",
    "config": {
      "economic_intent": "expense",
      "exclude_category_path": ["Housing:Mortgage"],
      "grain": "month",
      "period_count": 6,
      "anchor_date": "2026-05-31",
      "named_series_count": 10,
      "trend": "rolling_sum"
    }
  }]
}
```

- Under `./bin/mina --config-file /dev/null client --server "$demo"` run `overview flow --economic_intent expense --exclude_category_path Housing:Mortgage --grain month --period_count 6 --anchor_date 2026-05-31 --named_series_count 10 --trend rolling_sum` and `pages put overview --json @page.json`. MCP `overview_flow` takes the config directly. `pages_put` takes `page_id` and the definition as `body`.
- Expect 200 `HouseholdFlowDataset` with `core_metric:"net_spend"`, `bar_groups:["net"]`, `breakdown_dimension:"categories"` and `anchor_period:"2026-05"` in `configuration`. Only selected general reads add `configuration.scope`, here `{"economic_intent":"expense","include_categories":[],"exclude_categories":[{"fqn":"Housing:Mortgage"}],"include_tags":[],"exclude_tags":[],"categories_available":true}`.
- Keep this response distinct from `HouseholdFlowEntityResponse.scope`. Omit absent intent. Return all four arrays, IDs first with current names (`{"id":17,"fqn":"Housing:Utilities"}`), then literal paths (`{"fqn":"Housing"}`), preserving order within each source array. Keep overlaps and exclusions visible without expanding descendants or adding a prose label.

## Report and page behavior

1. **Resolve once.** In `internal/services/dataaggregates/household_flow.go` use one resolver for [selections](#selections) and detail reports. Preserve detail errors. Read active references from needed Category and Tag caches as in `DescendantEconomicIntents`. Skip plain Household. Use `services.ValidateFQN` and `FQNAtOrUnder` with literal stars.
2. **Keep names and figures consistent.** Wire `leases.references` from `internal/runtime/app.go`. Hold the shared lease from reference resolution through the read and any detail preview to prevent mid-read moves. Keep `flowReportSnapshot` for effective configuration, CPI and figures. No new locks or snapshot readers.
3. **Apply both dimensions together.** In `internal/store/data_aggregates.go` pass the same resolved sets to both stages with bound values. Distinguish unrestricted from empty. In `flowMatchedTransactions` keep one row per active transaction through today, check Tag inclusion and veto independently across all active records including funding, and require a qualifying leg for any Category or intent rule. In `flowEconomicComponents` reapply eligible Category IDs per leg before conversion counts, CPI and all aggregates. Keep exact math, `net` versus `inflow`/`outflow`, zero periods, CPI gaps and pinned or latest base. Use the merged valuation contract (`amount_usd` here, `amount_base`, `base_currency` and Real availability if landed independently).
4. **Disclose excluded activity.** Keep `flowSummary` counts distinct per matched transaction per shape across the prior eleven complete months plus this month through today, independent of CPI, anchor and checklist. Category or intent rules eliminate standalone adjustments and exchanges. Tags alone can match both.
5. **Keep contributor identities stable.** For one included Category path use `category:<child FQN>` for immediate children, even leaves. Supply `category_id` for a leaf link. An exact leaf at the selected path uses `category:<id>` directly and keeps Categories available. Preserve `category:<id>` for other leaf breakdowns, `account:<id>` and `other`. Echo `configuration.excluded_contributor_ids` and apply these chart exclusions only after ranking and folding into Other in `retainedContributorsCTE`. An absent key is inert.
6. **Validate saves without executing reports.** Reuse `dataaggregates.CheckConfiguration`, the pages decoder, store-backed reference walk and shared lease through PUT commit. Reject unknown fields, nulls, invalid arrays or paths, unresolved terms, wrong placement and invalid breakdowns with 400 `invalid_request` at the first bad field, such as `widgets[0].config.exclude_category_path[0]`. Leave the previous page intact. Full validation reports structural errors and dangling-reference warnings by page, widget and field.
7. **Separate chart keys from selectors.** Saved `excluded_contributor_id` entries must be unique and nonempty. Allow `other` in either dimension and active IDs of the right kind regardless of membership or rank. For Categories under one included path also allow immediate child paths (`SearchFQNInScope`) with an active leaf at or below them. Keep both forms valid across reuse. A Category ID is inert while the path is a group. Preserve the separate shared detail-template checks.
8. **Surface failures locally.** A dangling saved chart key warns on page GET but the report still runs. A missing selector, even an unused exclusion, warns on page GET and stops only that report until repaired or resolved again. Still issue the report GET and return 400 naming the selector. Map typed data in `internal/httpapi/strict_data_aggregates.go`. In `parameter_errors.go` infer “at most once” from raw repeats only for known scalar schemas, using explicit binder errors when the schema is unavailable. Preserve empty-value diagnostics.

## Browser

- In `frontend/src/features/entity-overviews/household-flow-widget.tsx` preserve page and unselected headings. For selections show `metricLabel` and append “Expenses” or “Income” only for explicit intent. The demo reads **Net spend · Expenses** with **Excluded Categories** showing `Path Housing:Mortgage`.
- For `{"economic_intent":"expense","include_category_path":["Housing"],"exclude_category_id":[17],"include_tag_path":["Housing","Food, Home & Travel"],"exclude_tag_id":[8]}` show **Net spend · Expenses** and four lists. Preserve case and punctuation in each FQN.

| Included Categories | Excluded Categories | Included Tags | Excluded Tags |
| --- | --- | --- | --- |
| Path Housing | ID 17 Housing:Utilities | Path Housing<br>Path Food, Home & Travel | ID 8 Trips:Work |

- In `flow-report.tsx` drive the disabled toggle and explanation from `categories_available`. Preserve disambiguated names, full-path tooltips and `deeperCategoryHref`. Count only included series actually returned. All restores the selected chart. None leaves the cards and counts intact.
- Keep the authored query through `api/ledger.ts` and `use-household-flow-widget.ts` across controls, Retry, mutation refresh and CPI refetch. Key snapshots by full request and sessions by page and widget. Preserve loaded-only refresh, stale-response protection, resets on universe or disclosure changes and trend-only retention. No browser accounting.

## Verification

Follow [Testing](../../TESTING.md), [Backend Testing](../../BACKEND-TESTING.md) and [Frontend Testing](../../FRONTEND-TESTING.md). Extend realistic generated REST scenarios in `internal/apptest/runtime/{entity_overview,inflation_report,pages,native_pages}_test.go`. Keep process coverage to wiring and browser coverage to one journey. No unit tests, per-fix e2e tests, interception, timing tests or simulated partial failures.

- **Split and trend.** Freeze server-local today at 2026-08-15. For the example add Groceries of 12 in December, 18 in January, 15 in March and 9 in April. In May split 40 Utilities and 900 Mortgage Principal, then refund 10 Utilities. Include income as a control. Expect ranks Groceries 54 then Utilities 50 by absolute activity, monthly nets 12, 18, 0, 15, 9, 30 and running totals 12, 30, 30, 45, 54, 84. Hide Utilities for 54 with unchanged ranks and cards.
- **Calendar cards.** Add retained expenses of 30 in July 2025, 60 in June 2026, 90 in July and 100 through August 15 plus current mortgage and a future control. Assert exact decimals for August 100, May–July average 60, July over June +50% and July over prior July +200%. Moving the chart leaves all four unchanged.
- **Selection.** Compare single Category and Tag IDs and group paths with detail datasets apart from the selector echo. One Category ID plus intent still rejects Categories. Save Housing with `category:Housing:Mortgage` unchecked, add intent, Tags and a partial exclusion and retain the child key. An ID and overlapping path give leaves without double counting. Check hidden idle intent, empty matches, Other including lookback, conversion counts and CPI gaps.
- **Tags.** Tag a split twice including funding, count once and veto with another Tag. With Tags alone count one adjustment and one exchange from two tagged transactions on September 1, 2025 (expense plus adjustment, separate exchange) and ignore August 31. Add an expense rule for one adjustment and zero exchanges.
- **Rejections.** With `apptest.ReplaceRawQuery` reject duplicate paths and `include_category_id=17&include_category_id=abc` with specific 400 messages naming the array and problem. Retain scalar and empty-value errors. Reject a typo, unresolved exclusion, wrong-dimension key, nonchild path and selectors on an inherited report on PUT without changing the page.
- **Saved references.** Save a chart exclusion for an active leaf below the cutoff and verify it echoes without changing Other. Move an included leaf and verify its ID now shows the new FQN in the heading. Empty a path, then create a leaf there and give it activity. The parent’s missing checklist reference warns but still renders, its exclusion works again on reuse and the leaf links correctly. The selected path itself recovers from 400 with one linked series. Delete an unused excluded ID to verify strict resolution.
- **Clients.** In `cmd/mina/testdata/script` cover MCP array input and a CLI round-trip with `--include_category_path 'Food, Home & Travel' --include_category_path Housing` against both populated paths. Reuse existing offline warning coverage. In `frontend/tests/e2e/overview-page.spec.ts` use isolated API setup only, then check the combined heading and four lists above, chart-only toggling and reload through visible UI.

## Demo on disposable data

1. Start `just ui-evidence` with `demo=http://127.0.0.1:18083` as the client target. Save the example, read back and reload. Take today from `overview accounting-history-range` (`end_date`). Page through `categories list --include_hidden` and `transactions list --filter lifecycle:active --limit 500 --offset 0` to `total_count`. Independently total active expense legs through today by initiated month and leaf, with and without `Housing:Mortgage`. Use native sign times absolute stored equivalent, count missing values and rank by visible absolute activity descending then series ID ascending. Reconcile ten names, Other, all six totals and cumulative points, plus the four cards for their actual calendar months including unavailable zero-baseline comparisons.
2. Omit only `exclude_category_path` for the intent-only control. The seed includes Principal, Interest, Escrow and Insurance. Verify against active rows that excluding mortgage removes 3,000 each month December–March, zero in April and May (expected payments) and 12,000 at the last trend point.
3. Record both current cards. Add an active split dated today of 900 Principal and 40 Utilities against −940 checking. Reload and repeat both reads. Verify **+940** for intent alone and **+40** for the selection. Other cards and the May-anchored chart stay unchanged when today is after May 2026.
4. On `custom_housing` pair the example with `{"include_category_path":["Housing"],"anchor_date":"2026-05-31"}`. Switch one to Accounts for independence. Move only `Housing:Mortgage:Principal` to `Housing:Principal` and reload. Against step 3 expect no notice, +2,200 in each paid month, +8,800 at the trend endpoint and +900 on the selected current card.
5. Restore Principal before moving the entire mortgage path to `Housing:Loan`. Reload for a notice and error next to healthy Housing. Use CLI `pages get` and `pages put` to change both exclusions to `Housing:Loan` in the returned `definition` objects. Verify step 3 totals return on reload. Run `pages delete custom_housing` and `pages delete overview` and confirm all four defaults return.
6. Capture each changed state at 1440×900 with explicit May anchors. Check narrow wrapping, drill-down and keyboard access. Use only public-safe synthetic evidence.

## Success criteria

- [ ] Report, save, reload, recovery and reset pass the verification and demo above. Tick only Task 9 in the parent plan after the demo passes.
- [ ] Apply the wording below, document exported Go APIs and use `write-package-docs` for each touched package.
- [ ] Run `just openapi`, `just frontend-openapi`, `just fmt`, `just frontend-fmt`, `just prose-fmt`, `just openapi-check` and `just frontend-check`. Pass `just pre-commit` and `just test` during development and before commit, plus `just test-integration` and `just test-frontend-e2e` before commit. Docs-only changes take `just prose-fmt` only.
- [ ] Deliver signed commits in one ready PR titled `feat(reports): scope flow widgets by category and tag` with `UI impact: yes`, validation, sanitized screenshots and normal review rounds. Record the PR on the originating issue and leave it open for the initiator to close after merge.
- [ ] On PR-owner request after convergence, move only this milestone plan to `docs/plans/completed/` in a docs-only commit.

## Approved wording

### `docs/household-flow-reporting.md`

**Opening paragraph** · Replace “across Household, Category, and Tag scopes” with “across Household, Category, Tag and selected scopes”.

**Scope and Attribution** · Replace “A Tag scope matches” with “A Tag detail report matches” and “Category and Tag reports retain” with “Category and Tag detail pages retain”.

**Scope and Attribution** · Insert the following section immediately before “Members”.

### Selections

- On Overview and custom pages, omitting selectors gives the Household report. Include a single Category or Tag by ID or path to report on that target. Selections have no transaction preview.
- IDs follow active leaves through moves. Literal paths match active leaves at or below them by case-sensitive segments, including a leaf reusing a group path. Hidden leaves participate. Moving only some Categories out of an excluded path brings their otherwise eligible activity back without a notice. Any unresolved selector, including an exclusion, makes the report request invalid.
- Within Categories and within Tags, take the union of inclusions or start unrestricted when omitted. Count overlaps once. Exclusions win.
- A Tag inclusion requires a match to at least one included Tag on any active record. An excluded Tag on any active record drops the whole transaction. Tag exclusions alone keep untagged transactions.
- Apply Category inclusions, exclusions and optional expense or income intent to individual categorized economic-flow records. With any Category or intent rule, a transaction must have a retained record. Apply selection before summaries, ranking, contributor filters and trend lookback.
- For any Category or intent rule, determine the metric from all eligible Categories before Tag matching or date limits. Include hidden and idle leaves. Expense alone gives net spend, income alone gives net income and mixed intent gives net flow. An empty set keeps the explicit intent or defaults to net flow.

**Accounting Meaning** · Replace “Tags and Household are mixed.” with “Tags alone and Household are mixed.”

**Shared Configuration** · Replace the first sentence with “Every scope accepts the same chart and inflation settings.” Insert these rows immediately after Household.

```markdown
| Only included Category term is an ID | By eligible intent | Accounts | Accounts |
| Only included Category term is a path | By eligible intent | Categories | Accounts, Categories |
| Other selection with Category or intent rules | By eligible intent | Categories | Accounts, Categories |
| Tag rules alone | Net flow | Categories | Accounts, Categories |
```

**Shared Configuration** · Replace the first two bullets after the table with these bullets.

- For selections, count only included Category IDs and paths before expansion. Tags, exclusions and intent never change the breakdown rule.
- Category breakdown uses immediate children for Category groups and when the only included Category term is a path. Child identities follow their paths even when a leaf replaces a child group. A leaf occupying the selected path itself is its sole possible Category contributor and uses its ID. Other Category breakdowns use leaves. Account breakdown uses contributing accounts and their effective display labels.
- Category leaf details and selections whose only included Category term is an ID require Accounts. Choosing Categories is invalid and returns a validation error.

**Whole-Scope Summaries** · Replace the first bullet with “All flow reports show the current calendar-month total through server-local today, independently of the chart anchor.” Keep the full-scope disclosure rule unchanged.

### `docs/webui-design.md`

**Overview** · Insert these bullets after the flow report description, before the Real controls.

- On Overview and custom pages, a selected flow report shows its metric and any explicit intent above the cards. Use separate labeled lists for included and excluded Categories and Tags, omitting empty lists. Mark each item by ID or path and wrap its full current FQN at narrow widths. Show “Flow report” until the first result and label the loading state “Loading flow report”. On failure show “Flow report could not be refreshed.” with Retry and retain any previous result with its heading. A missing selector also shows the saved configuration notice on page load.
- The checklist is the only legend. All and None affect only the chart within the selection. Category links open whole leaves or groups without the report’s other rules. When the only included Category term is an ID, disable Categories and explain “Categories is unavailable because this report already fixes one category.”

### `api/openapi.yaml` and `api/client-surfaces.yaml`

**`getHouseholdFlowReport`** · Replace the OpenAPI summary, description and 200 description respectively with the following text.

- “Get a household or selected flow report.”
- “Returns household net flow by default. Select by expense or income intent and include or exclude Categories and Tags by leaf ID or literal path. Match any inclusion per dimension, then apply exclusions. Categories filter economic records. Tags match whole transactions. Selection applies to cards and chart. Contributor exclusions affect only the chart after ranking. The metric is net spend, net income or net flow. Net flow measures the selected checkbook-accounting change in the tracked household position. It does not measure exact household net worth. Transfer movement is excluded.”
- “Presentation-ready household or selected flow dataset.”

**`HouseholdFlowBreakdown`** · Replace the parameter description with “Contributor dimension. Category leaf details and selections whose only included Category term is an ID require Accounts. All other reports default to Categories and allow Accounts.”

**`HouseholdFlowConfiguration.scope`** · Add “Present only for selected reports. Shows the effective selectors and whether Categories is available. Entries with an ID give its current FQN. Entries without an ID give a literal path.”

**`getHouseholdFlowReport.mcp.description`** · Replace with “Read household net flow or select a report by economic intent and included or excluded Category and Tag IDs or paths. Categories filter records. Any included Tag qualifies a transaction and any excluded Tag vetoes it. Returns net spend, net income or net flow with ranked contributors, period totals and trend. Selection affects the whole report. Contributor exclusions affect only the chart. Transfer movement is excluded.”

### `PROJECT_STATE.md`

**After the configurable flow reports bullet** · Insert “Agents can configure flow reports on Overview and custom pages through REST, CLI and MCP. They can select expense or income intent and include or exclude Categories and Tags by leaf ID or path, including groups.”
