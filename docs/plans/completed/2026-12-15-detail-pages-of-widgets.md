# Plan: Render entity detail pages from widget definitions

## Goal

Complete [Task 5 of Agent-arranged pages](../2026-12-12-agent-arranged-pages.md#task-5-detail-pages-are-pages-of-widgets). Each of the seven detail routes supplies its entity to a built-in page definition rendered by `WidgetHost`. Editing the definition alone changes the composition.

## Constraints

- Frontend refactor only. Preserve main's [screen behavior](../../webui-design.md), copy, layout at every breakpoint, scrolling, keyboard and focus behavior, links, overlays, loading, empty and error states, subject only to the account header Retry addition below. No other page changes, new URL behavior, storage, settings, migrations, REST, CLI, MCP, generated code or Task 6 work.
- Follow the [page and widget contract](../../frontend-architecture.md#pages-and-widgets). Use plain data alongside `accountsPageDefinition` in `frontend/src/models/page-definition.ts`, the existing registry and unchanged `WidgetProps`. Keep route identity separate from configurable defaults. Routes validate positive leaf IDs or trimmed group `prefix`, retain the frame, identity header and help, and supply scope at render time. No hard-coded entity values, duplicate page bodies, generic binding language or new cache layer.
- Follow `account_list` and reuse `ReferenceWidgetFrame` where it fits. Only the named primary widget can portal actions or toolbar into offered route header slots. Otherwise keep controls inline. Preserve compact Controls and Edit sheets.
- Each widget owns its loading, errors and available Retry actions in place. Keep main's messages, presentation, retained snapshots and retry eligibility, adding Retry only to failed account header reads. Preserve Member transaction errors without Retry. Adding it would require navigation and error-key rules outside this refactor. Retry the failed read with its current parameters. Keep invalid, missing and deleted entity states distinct. Preserve stale-response guards and refresh loaded data after mutations without starting unloaded widgets.
- Preserve deep links, explicit clears, push versus replace, reload, Back and Forward, unrelated parameters and bare `transaction` and `entry` overlays. Keep controls out of the URL where they are local today. No mirrored URL state.

## Detail definitions

| Route and demo target | Widgets in order |
| --- | --- |
| `/accounts/:accountId` · `bank:Chase:Sapphire` | `account_summary`, primary `account_register` |
| `/accounts/group?prefix=bank:Chase` | `account_summary`, primary `account_register` |
| `/categories/:categoryId` · `Food:Groceries` | `flow_report`, `transactions` preview |
| `/categories/group?prefix=Food` | `flow_report`, `transactions` preview |
| `/tags/:tagId` · `Shared:Family` | `flow_report`, `transactions` preview |
| `/tags/group?prefix=Shared` | `flow_report`, `transactions` preview |
| `/members/:memberId` · `Avery` | Primary `transactions` full |

### Account and account group

- `features/accounts` owns both kinds with `config: {}`. Add them to `features/widget-host/widget-registry.ts`. Reuse account header, chart and register resources. Keep the leaf's standing, credit history, featured action and exact account-ID Transactions link. Keep the group's unfiltered, hidden-inclusive chart, separate owned and party subtotals and combined prefix register including flow accounts.
- Keep register reads independent of summary widget state. Reuse `AccountRegisterTable` and ledger detail, including row walking, URL-first focus, actions, lookup retries and focus restoration. Use `features/widget-url` for register `page` and `pageSize`, preserving bare primary keys, explicit page resets, size choices and group prefix.

### Category and Tag leaves and groups

- Reuse `flow_report` from `features/entity-overviews` and `transactions` from `features/ledger`. The generated entity overview response already contains scope, dataset and up to eight transactions. Share that request snapshot across the header and widgets without making either widget depend on its sibling mounting first. Show a shared read failure once. Chart, range, index and preview lookup errors and retries stay local and leave the other widget usable.
- Honor the whole [flow configuration](../../household-flow-reporting.md) with controls overlaid, including inflation and base period. Preserve top-line cards, scope-specific breakdowns, contributor resets and selections until leaving the entity. Chart changes update only the dataset. Preserve the failed-refresh rule in [entity-overviews](../../../frontend/src/features/entity-overviews/PACKAGE.md) so a later successful chart change retries an already failed refresh and only refresh success clears its alert.
- Use `{ "form": "preview", "limit": 8 }` for the fixed newest active rows through today. Keep the full-width table, nominal amounts, read-only detail and scoped Transactions link. URL parameters never drive preview rows, and chart controls never filter them. Keep the existing detail overlay URL. Preserve exact leaf FQNs, descendant `:*` scopes and chip navigation with the required scope retained. Allow only a minimal documented preview filter field if needed. Leave Overview's compact preview unchanged.

### Member

- Resolve the member by route ID before loading the full browser. Retain the `ReferenceDrilldownPage` behavior in ledger's `transactions` kind. Apply the current name as required scope on every request, separate from URL filters and defaults. Hide the member dimension, keep member-chip navigation, and preserve Advanced expressions, search, sort, paging, date jump, Edit mode and detail. No New transaction action or updates to the remembered Transactions search.
- Allow at most one full transactions widget per page, always primary. Ship `{ "form": "full" }`. Reuse `prefillTransactionListUrl` for configured defaults only when none of `filter`, `class`, `q`, `sort`, `sortDir`, `page`, `pageSize` or `anchor_date` is present. Empty or invalid values count as present. Use the prefilled values for the first request and replace history once. Otherwise the URL alone controls the editable list state.

## Success Criteria

- [ ] Before editing, capture all seven loaded routes above on the main baseline. Resolve IDs through demo links. Rebuild with `just ui-evidence` for each capture set using only demo data at 1440×900, matching browser, day, density, sidebar, focus and scroll. For all four reports explicitly set the final visible period to May 2026 (`anchor_date=2026-05-01` via the range control) with the same window on both builds. The demo seed is dated 2026-05-31.
- [ ] Check register paging and detail focus, report controls with unchanged previews and scoped links, and Member filtering, clearing and editing. Confirm scope and unrelated parameters survive navigation and history. Check `frontend/src/pages/router.tsx` against the hosted routes. Only Status and Settings remain fixed screens outside page definitions.
- [ ] Document kind ownership and route scope in `docs/frontend-architecture.md`. Use `write-package-docs` for each touched package and update affected contracts. Leave `PROJECT_STATE.md` and the UX spec unchanged. Run `just prose-fmt` after doc edits.
- [ ] With shipped definitions, `just pre-commit`, `just test` and `just test-frontend-e2e` pass during development and before each signed application commit. Keep the e2e suite unchanged, including `accounts-page.spec.ts` and `reference-drilldowns.spec.ts`. No mocked failures.
- [ ] Repeat all seven captures with the shipped definitions. Compare decoded pixels at full size and require zero differing pixels for each pair. For screenshot 15, reverse only the two widgets in the Category group definition and capture Food with the preview above the anchored report. Restore the shipped order and verify the variant never enters a commit.
- [ ] The PR description states `UI impact: yes`, the account header Retry as the only deliberate difference from main, why Member transaction errors have no Retry, validation results and all seven pixel counts. Attach all seven labeled pairs and the variant there per `AGENTS.md`. The PR owner records the URL on the assigned issue at opening and leaves it open.
- [ ] Tick only the two [Task 5 evidence boxes](../2026-12-12-agent-arranged-pages.md#task-5-detail-pages-are-pages-of-widgets) once the demo and route audit pass. Leave the program plan in place.
- [ ] When the PR owner calls for it after convergence, move this milestone plan to `docs/plans/completed/` and adjust relative links in a signed doc-only commit.
