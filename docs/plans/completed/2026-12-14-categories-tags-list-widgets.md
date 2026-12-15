# Plan: Render Categories and Tags from page definitions

## Goal

Render `/categories` and `/tags` through `WidgetHost` without changing either list's appearance or behavior. This covers two of the five screens in [Task 4](../2026-12-12-agent-arranged-pages.md#task-4-the-list-screens-are-pages-of-widgets). Leave that milestone unchecked.

## Constraints

- Keep this a standalone frontend refactor. No persistence, migrations or REST, CLI or MCP changes. Leave detail pages, other lists, Transactions and the transaction editor untouched.
- Follow `accountsPageDefinition` in `page-definition.ts`. Give `categoriesPageDefinition` and `tagsPageDefinition` one primary `list` each with `config: {}`. Register `category_list` and `tag_list` from their respective features in the existing registry.
- Routes retain the fixed frame, header, help and compact Controls integration. Only the primary widget may fill offered header slots with its New action and toolbar. Otherwise render both inline with the tree.
- Configure only `q` (empty), `include_hidden` (false) and, for Categories, a single optional `economic_intent` (All when omitted). Use generated types. The effective intent also seeds New category.
- Use existing `widget-url` scoping. Configuration fills only absent keys. The first URL value wins even when empty or invalid. Only `hidden=true` enables hidden rows and only `income` or `expense` selects an intent.
- Preserve URL writes on both built-in pages. Trim search, omit empty `q`, remove `hidden` when off and remove `economic_intent` for All. Keep history pushes, Back/Forward and unrelated parameters. No URL seeding, new parameters or new value formats.
- Reuse the reference toolbar, trees and existing keyed resources. Keep search drafts, panels, dialogs, notices and focus local to the widget. Preserve open editors across filtering, category delete eligibility refresh, mutation refreshes and keyboard behavior.
- Each widget owns loading, empty states, errors and Retry for its current request. Preserve initial errors and the refresh banner alongside the retained tree. Keep existing retries and mutation feedback. No partial-failure mocks.

## Success Criteria

- [x] Before editing, capture both loaded default routes on the branch base. Rebuild with `just ui-evidence` for each capture set using demo data at 1440×900 with matching browser, density, sidebar and scroll position.
- [x] Both lists follow the [widget contract](../../frontend-architecture.md#pages-and-widgets). Verify deep links, clearing filters and history on both pages, including preservation of an unrelated parameter. Update the kind ownership list and affected package docs.
- [x] With default definitions, `just prose-fmt`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass. Leave the frontend e2e suite unchanged.
- [x] The PR description reports the unchanged e2e result and includes both before/after pairs. Compare decoded pixels at full size and report **0 differing pixels** separately for Categories and Tags.
- [x] Attach a fifth screenshot to the PR description showing bare `/categories` with Income selected and matching rows after changing only its definition to `config: { "economic_intent": "income" }`. Verify `?economic_intent=expense` overrides it. Restore the default without committing the variant.
- [x] The PR owner records the PR URL on the assigned issue and leaves it open.
- [x] When the PR owner calls for it after the PR converges, move this plan to `docs/plans/completed/` in a documentation-only commit.
