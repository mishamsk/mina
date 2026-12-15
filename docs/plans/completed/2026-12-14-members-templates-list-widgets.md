# Plan: Render Members and Templates as list widgets

## Goal

Render `/members` and `/templates` from built-in page definitions, each with one primary list widget. Preserve the [reference screens](../../webui-design.md#reference-data) exactly with Mina's defaults. This is one slice of [Task 4](../2026-12-12-agent-arranged-pages.md#task-4-the-list-screens-are-pages-of-widgets). Leave its checkbox open.

## Constraints

- Pure frontend refactor on main's Accounts foundation. No storage, migrations, REST, CLI, MCP, generated code or dependency changes. Leave other routes, member drill-down, Transactions, transaction entry and shell editors unchanged. No dependency on the Transactions refactor.
- Follow the [page and widget contract](../../frontend-architecture.md#pages-and-widgets). Reuse the host, header slots, URL helper, toolbar and feature resources. No new list framework or cache layer.

## Design

Alongside `accountsPageDefinition` in `page-definition.ts`, add two plain definitions with `primary_widget: "list"`, one full-width widget with `id: "list"` and `config: {}`. Register both kinds in `widget-registry.ts`. Derive only the optional fields below from the generated list queries through `@/api`.

| Definition | Kind and owning feature | Config defaults | URL keys |
| --- | --- | --- | --- |
| `membersPageDefinition` | `member_list` in `members` | `q: ""`, `include_hidden: false` | `q`, `hidden` |
| `templatesPageDefinition` | `template_list` in `templates` | `q: ""` | `q` only |

- The routes keep the fixed frame, header with definition title, eyebrow, help and `WidgetHost`. As in `account_list`, each widget portals its New action and toolbar into offered primary slots, otherwise renders both inline. Keep compact Controls, scrolling, keyboard shortcuts, row activation, test IDs and focus recovery. Scope search targets and openers to the widget instance. Keep drafts, dialogs and notices transient.
- Read each key through `useWidgetUrl` on every navigation. The first present value wins, including empty text. Only literal `true` enables hidden members. An absent key uses its configured default without writing the URL. Keep primary keys bare, prefix others with `<widgetId>.` and preserve unrelated keys including `entry`. Templates ignores and preserves `hidden`.
- Preserve `ReferenceToolbar` behavior for every caller. Keep raw linked text and focused drafts, trim requests and search writes, and retain functional history pushes on change and blur, even for unchanged normalized text. Toggle from the effective value. Remove a key when writing its default. Clear nonempty or enabled defaults with `q=` or `hidden=false`.
- Each widget owns loading, empty states, errors and Retry for its current request. Preserve server filtering, pagination, canonical order, stale-response guards and mutation refreshes. Keep existing first-load errors and refresh banners with retained rows, including the current API detail and retry behavior in each state.
- Members keeps `useMembersResource` and its single current request, automatic retries, lookup refresh and rename invalidation. Keep the side panel and opened member usable if filtering removes its row.
- Templates keeps the unfiltered snapshot shared with the palette. A nonblank search loads and retries only the filtered tree, with no fallback to the complete snapshot. Keep retained filtered rows non-actionable after mutation until refreshed. The widget owns move/rename and deletion and preserves the existing editor, Use and Create recurring launches.

## Success Criteria

- [x] Before editing, capture both loaded routes from the branch base. Rebuild with `just ui-evidence` for each version, using only local demo data at 1440×900 with matching sidebar, density, focus and scroll. Compare each default page before and after the refactor. Both pairs must match pixel for pixel.
- [x] Clear the controls at `/members?q=Avery&hidden=true&other.q=keep` and `/templates?q=Cleaning&hidden=true`. Only `other.q=keep` and `hidden=true` respectively remain.
- [x] Use `write-package-docs` for each touched package, correct ownership in affected package docs and list both kinds in the frontend architecture. Run `just prose-fmt` after doc edits. Leave `PROJECT_STATE.md` unchanged.
- [x] With shipped definitions, `just pre-commit`, `just test` and `just test-frontend-e2e` pass during development and before the signed implementation commit. Keep the browser suite unchanged. No partial failure mocks.
- [x] Temporarily change only the Members config to `{"q":"Avery","include_hidden":true}`. Capture bare `/members` showing Avery alone and Include hidden pressed. Clear search, blur, then turn off Include hidden. Reload `/members?q=&hidden=false` and verify all three demo members appear with the toggle off. Back restores the pressed toggle with `q=` intact. Forward restores both clears. Returning to the configured values removes both keys. Restore `{}` without committing the variant.
- [x] Attach all five screenshots to the pull request per `AGENTS.md` and report both pixel comparisons and the URL checks.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a signed doc-only commit.
