# Plan: Render Recurring from a page definition

## Goal

Deliver the Recurring slice of [Task 4](../2026-12-12-agent-arranged-pages.md#task-4-the-list-screens-are-pages-of-widgets). Render `/recurring` through `WidgetHost` with one primary list and preserve the [definition management screen](../../webui-design.md#recurring-transactions-and-definitions), including editing.

## Constraints

- Frontend refactor only. No storage, migration, REST, CLI or MCP changes. Leave Transactions, transaction entry, other routes and the program checklist untouched. No dependency on #38.
- Follow the [widget contract](../../frontend-architecture.md#pages-and-widgets) and Accounts pattern. Define `recurringPageDefinition` in `page-definition.ts` with `primary_widget: "list"`, kind `recurring_list` and `config: {}`. Register the widget from `features/recurring`. Its only option is `q` from the generated `ListRecurringDefinitionsData` query.
- The route keeps the fixed frame, header, help and slots. Only the primary widget with slots portals New definition and the search toolbar into the header. Otherwise render both inline. Preserve compact Controls, keyboard shortcuts and focus restoration.
- Use `features/widget-url` for search only. The first explicit `q` wins, including `q=`. Only absence uses the configured search (default empty). Preserve focused drafts, trimmed writes, push history, unrelated parameters and the fragment. Typing and Clear search both omit the key at the configured default and write `q=` when clearing a nonempty default.
- Keep the single mounted list resource, next-due ordering, retained rows during reload, skeleton, both empty states, notices, row actions and mutation refresh. List Retry reloads only this widget's current query.
- Preserve `#definition-<id>` history and shell-owned editing, including overlay deferral, dirty navigation and close behavior. Resolve from the loaded list or by ID when filtered out. Missing targets clear the fragment by replacement with a notice. Transient lookup failures retain the fragment and offer a separate in-place Retry.

## Success Criteria

[PR #42](https://github.com/mishamsk/mina/pull/42) includes all three captures. The default captures differed by zero pixels. All 280 browser tests passed without retries with a 90-second test timeout. The Go suite passed with a 45-minute package timeout.

- [x] Rebuild with `just ui-evidence` for each of the three demo captures at 1440×900. Capture loaded `/recurring` before editing and after the refactor with identical browser, sidebar, focus and scroll state. Verify zero differing pixels.
- [x] Change only the definition's `config` to `{ "q": "Mortgage" }` without committing it. Capture bare `/recurring` showing Mortgage and only `Household:Mortgage`. Verify `?q=Netflix` overrides it and clearing shows all rows at `?q=` after reload. Back and Forward must restore the search for each history entry. A backlink to a filtered-out definition must open its editor without changing the search. Restore `{}` before committing.
- [x] Record widget ownership in the frontend architecture and update affected package contracts with `write-package-docs`. Run `just prose-fmt` after doc edits.
- [x] With shipped defaults, `just pre-commit` and `just test` pass during development and before commit, and `just test-frontend-e2e` passes before commit. Leave e2e unchanged and add no partial-failure mocks.
- [x] Attach before, after and variant screenshots to the PR description per `AGENTS.md`. The PR owner records the PR URL on the issue and leaves it open.
- [x] When the PR owner requests it after convergence, move this plan to `docs/plans/completed/` in a docs-only commit.
