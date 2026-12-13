# Plan: Accounts is a page of widgets

## Goal

Complete Task 2 of [Agent-arranged pages of widgets](../2026-12-12-agent-arranged-pages.md). Render `/accounts` through the existing widget host with one account list. Its four filters take defaults from the definition, and the URL remembers overrides, including cleared filters.

## Constraints

- Pure frontend refactor. No stored data, settings, migrations, REST, CLI, MCP, `api/openapi.yaml`, generated-client or dependency changes.
- Preserve the [Accounts screen](../../webui-design.md#accounts) at every breakpoint, including copy, controls, links, actions, keyboard and focus behavior, loading, empty and error states, Retry and test ids.
- Follow the [page and widget contract](../../frontend-architecture.md#pages-and-widgets). Build only what Accounts needs. Leave other routes, shell overlays, `docs/webui-design.md` and `PROJECT_STATE.md` alone.

## Design

### Definition and filters

Add `accountsPageDefinition` and the `account_list` branch of `PageWidget` in `frontend/src/models/page-definition.ts`. Register `AccountListWidget` from `features/accounts` in `features/widget-host/widget-registry.ts`.

```json
{
  "id": "accounts",
  "title": "Accounts",
  "primary_widget": "list",
  "widgets": [
    { "id": "list", "kind": "account_list", "config": {} }
  ]
}
```

All fields are optional. Derive the three server filters from `ListAccountsData`'s generated query through `@/api`. Only `hide_zero_balances` belongs to presentation.

| Config field | Mina's default | URL override | Explicit clear |
| --- | --- | --- | --- |
| `account_type` (`AccountType[]`) | `[]` (All types) | Repeated `type`, e.g. `type=owned&type=party` | `type=` |
| `hide_zero_balances` (boolean) | `false` | `nonzero=true` | `nonzero=false` |
| `include_hidden` (boolean) | `false` | `hidden=true` | `hidden=false` |
| `q` (string) | `""` | `q=cash` | `q=` |

- Keep the parser in `features/accounts`. Read all `type` values as a set in picker order (`owned`, `party`, `flow`, `system`). Ignore unknowns and duplicates. No valid selection means All types, even with a configured subset. Checking all four stays distinct from checking none.
- For scalar parameters keep the first value. Only literal `true` enables a toggle. Preserve search text from links and the raw focused draft, including trailing spaces. Trim for requests and control writes, skip normalized no-ops and release the draft on blur or history traversal.

### Widget URL helper

- Put the shared helper in `frontend/src/features/widget-url`, imported by the host and kind features. The host supplies `definition.primary_widget` through React context. Keep `WidgetProps` unchanged and keep kind features independent of the host and registry.
- `useWidgetUrl(widgetId)` scopes names to `name` for the primary widget and `<widgetId>.<name>` otherwise, including when the page names no primary. Expose two operations over `URLSearchParams` and arrays of strings so repeated keys and empty strings survive.
- `read(params, name, defaults)` returns all values for the scoped key when present and the encoded defaults only when absent. Derive the controls and list from the location on every navigation. Never seed the URL on mount or mirror committed filters in a store.
- `write(params, name, values, defaults)` returns a copy with just that key updated. Remove it when the canonical values equal the canonical defaults, otherwise write every value. The kind owns normalization and clear encodings, including `[""]` for an empty selection or search. No universal empty-value rule.
- Accounts keeps React Router's functional `setSearchParams` updates and pushes history. Toggle from the effective selection, including configured types absent from the URL. Preserve other keys, including other widgets' values and unprefixed `entry`. Leave navigation and overlay history policy to each caller.

### Screen ownership

- `pages/accounts-page.tsx` keeps `fixedPageClassName` and `PageHeader` and hands the definition to `WidgetHost`. Only the header title comes from the definition. Keep the eyebrow, help, New account action and toolbar in place. When the definition names a primary widget, the route offers action and toolbar slots that the primary widget fills with React portals, preserving `MobileTableControls` and the shrinking table frame without teaching the host about headers; otherwise the widget renders its controls inline in its own block.
- The widget owns the toolbar, tree, editor, restructure dialog, notices and opener focus. Keep the opened account available if filtering removes its row. Scope transient state and focus targets to the widget instance. Keep one chart load and one toolbar.
- Feed effective types, hidden inclusion and search to `useAccountsResource`. Keep normalized request keys, server filtering, pagination, balances and group reads. Apply `nonzero` only in `AccountsTree` to owned and party native standings, including remaining credit. Changing it alone makes no request.
- Keep the single shared chart in `use-accounts-resource.ts` and `store/accounts.ts`: one current request, generation, loading, error and Retry, serving whichever account list or group register is mounted, so a page holds at most one account list. Preserve the group register's unfiltered, hidden-inclusive load. A mutation marks the chart stale before refreshing it, and a load overtaken by an invalidation does not commit, so no pre-mutation snapshot returns.
- Keep the chart's existing retry policy and retained rows while loading. On failure `AccountsTree` shows “Accounts could not be loaded.” with expandable API details and Retry in the tree's place. Retry reloads that list's current request. Preserve mutation refresh and invalidation, including featured balances, Overview and ledger lookups. Refresh loaded lists only.

## Success Criteria

- [x] The definition alone drives the hosted list. With `config: {}`, existing deep links and control writes keep their meaning, and clearing filters returns to the bare URL when no other parameters remain.
- [x] Matching before and after screenshots show the loaded `/accounts` screen at the same scroll position, density and sidebar state. Capture all evidence with `just ui-evidence` demo data at 1440x900, rebuilding for each definition.
- [x] One uncommitted variant changes only `config` to `{ "account_type": ["owned", "party"], "hide_zero_balances": true }`. A screenshot at bare `/accounts` shows Owned and Party selected, the non-zero toggle active and the filtered tree.
- [x] In that variant turn off “Hide zero-standing accounts”. Verify `/accounts?nonzero=false` shows a zero-standing row such as `cash:Home-Stash` with both types still selected. Reload keeps it visible, Back returns to bare `/accounts` and hides it, Forward restores the clear and the row. Record the URLs and visible results.
- [x] Deselect both configured types in the variant. Verify `type=` restores All types across reload without losing `nonzero=false`. Returning each filter to its configured value removes its parameter.
- [x] The pull request includes the history check and the before, after and variant captures attached per `AGENTS.md` with `gh pr edit --attach '<file>#<one-line scenario>'`. Only demo data appears.
- [x] Amend Pages and Widgets in `docs/frontend-architecture.md` with the kind, owning feature and how the helper divides URL responsibilities between host and kind. Use the `write-package-docs` skill to update every touched package's `PACKAGE.md`, including the new helper.
- [x] `just pre-commit`, `just test` and `just test-frontend-e2e` pass with the default definition and unchanged assertions under `frontend/tests/e2e`. No tests mock partial failures.
- [x] Both Task 2 boxes in the [program plan](../2026-12-12-agent-arranged-pages.md) are ticked once the demo passes.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Render Accounts from the definition

- [x] Capture before from the branch base before changing the UI.
- [x] Deliver the hosted list, scoped URL helper and contract docs together. Open `/accounts?type=owned&type=party&hidden=true&q=cash&other.q=keep`. Verify the four controls, then clear the filters and check that only `other.q=keep` remains.
- [x] Run `just prose-fmt` after doc edits and the three application checks above during development and before committing.
- [x] Commit as `refactor(frontend): render Accounts from a page definition`.

### Task 2: Prove the defaults and overrides

- [x] Capture after from the implementation commit, compare it with before, then run the variant demo above. Restore the default definition without committing the variant.
- [x] Attach the evidence and tick program Task 2 after both checks pass.
- [x] Run `just prose-fmt` and commit as `docs(plans): tick Accounts as a page of widgets`.
