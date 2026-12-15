# Plan: Transactions is a page of widgets

## Goal

Complete Task 3 of [Agent-arranged pages of widgets](../2026-12-12-agent-arranged-pages.md). Render `/transactions` from one built-in page definition through the existing host. The full form of Overview's `transactions` kind supplies the browser, including editing, with configurable filter and sort defaults.

## Constraints

- Pure frontend refactor. Preserve the [Transactions screen](../../webui-design.md#transactions) at all breakpoints, including copy, controls, links, keyboard and focus behavior, test ids, loading, empty and error states. Keep the [page and widget contract](../../frontend-architecture.md#pages-and-widgets).
- No persistence, settings, migrations, REST, CLI, MCP, OpenAPI, generated-client or dependency changes. Keep the existing browser and resource machinery. No page editor, runtime definition validator or conversion of other routes.
- Each form owns its errors and Retry. Preserve main's retry eligibility and failure presentation. No tests mock partial failures.

## Design

### One kind, two forms

Extend `TransactionsWidgetConfig` in `frontend/src/models/page-definition.ts` with a plain JSON union on `form`. Keep `{ "form": "preview", "limit": 8 }` on Overview. Define `transactionsPageDefinition` as follows.

```json
{
  "id": "transactions",
  "title": "Transactions",
  "primary_widget": "list",
  "widgets": [
    { "id": "list", "kind": "transactions", "config": { "form": "full" } }
  ]
}
```

- Keep one registry entry. `features/ledger/transactions-widget.tsx` mounts only the chosen form and its hooks. Preview keeps its compact links, limit-keyed resource and independent refresh.
- **At most one full form per page.** The shell and palette address a single Edit mode, pending amount save and compact Edit sheet. One detail panel has one focus return path. URL prefixes alone cannot route these actions to two owners. Record this definition rule in [Pages and Widgets](../../frontend-architecture.md#pages-and-widgets) for Task 6 validation. No host special case.
- Duplicate Recent rows (mina#e3zs) remain unreachable. Only Overview loads a preview, at one limit, and the full form uses transaction pages outside the preview snapshots.

### Route and browser

- `pages/transactions-page.tsx` keeps the fixed frame, detail restore target, header title from the definition, Ledger eyebrow, help and `WidgetHost`. Follow Accounts for `PageHeaderSlotsContext`. Only the primary widget portals New transaction and the toolbar into offered slots, waiting for the targets to mount. Otherwise render both inline. Keep one toolbar through the Edit swap, roomy table sizing and compact Controls and Edit sheets.
- Keep `setLastTransactionsPageSearch(location.search)` on the route, including empty searches and overlay parameters. AppShell and the palette's Transactions command restore that exact search. Palette transaction results set `transaction` over the current Transactions search or the remembered one from another route. Preview and member browsers never replace that memory.
- Move the route's workflow into the full form. Reuse `useTransactionBrowserPage`, toolbar, filters, table, notices and detail panel. Preserve selection, dock, inline amount saves and conflicts, pending-save exit guards, recurring actions and focus restoration. Keep Edit mode, drafts, selection and native/USD display out of the URL and definition.
- Keep entry and detail as overlays. Ledger drives detail, including off-page fetch and response-local projections. The shell still runs the entry modal for create, edit, duplicate and split. Preserve launch context, selected-day seeding, Recent rows, and detail beneath the editor through save.
- Use the effective request for existing snapshot keys, relative-time staleness, reloads and Retry. Keep initial page errors in place, stale refresh errors beside retained rows and the existing shared lookup failure path, which suppresses page Retry. Preserve mutation refresh of the current view and loaded widgets, sibling invalidation and register/lookup refresh rules without bootstrapping unloaded widgets.

### Defaults and URL

Pick the following optional full-form fields from `NonNullable<ListTransactionsData["query"]>` through `@/api`. Use the existing [filter DSL](../../transaction-filter-dsl.md) and `normalizeTransactionFilters`. Page, page size (initially 1 and 50), date anchor and detail remain navigation state.

| Config | Mina's default | URL | Explicit clear or reset |
| --- | --- | --- | --- |
| `filter` | No expression | `filter` | `filterCleared=true` without `filter` |
| `transaction_class` | All classes | Repeated `class` | `class=` |
| `search` | No search | `q` | `q=` |
| `sort`, `sort_dir` | Initiated date, newest first | `sort`, `sortDir` | `sort=initiated_date&sortDir=desc` |

- In ledger, use `useWidgetUrl(widgetId)` for all list keys including the clear marker, `page`, `pageSize` and `anchor_date`. Primary keys stay bare, others use `<widgetId>.`. Keep shell overlay keys `transaction` and `entry` unprefixed for detail, entry restoration and focus guards. Preserve unrelated parameters. Keep shared helpers usable by member drill-downs, registers and fresh Transactions links with their current semantics.
- Derive controls and requests from the current location on every navigation. No initial write or store mirror. Read the first scalar and all allowed class values, deduplicated in picker order. Trim search for requests and writes. Each present key overrides its own default. Keep standing classes independent of DSL class terms.
- A present `filter` always wins, even over the marker. Preserve its exact source, including `filter=` as invalid read-only Advanced input sent to REST. Otherwise the marker suppresses the configured expression. Clear or removing the last chip writes the marker only against a configured expression. A new expression removes the marker. Returning to the configured source removes both. Preserve search and standing classes on expression clear. With no effective expression keep `includeExpectedByDefault: true` and the existing all-lifecycle request.
- Omit filter, search and class overrides when they match their normalized defaults. Read partial sort links per key with existing invalid-value fallbacks. Write sort as one choice encoded by two keys. When it differs, emit both, including `sort=updated_at&sortDir=desc` as asserted by `navigation.spec.ts`. Returning to the configured pair removes both. Preserve explicit position writes such as `page=1&pageSize=25`, page resets and the initiated-descending restriction on date jumps.
- Carry the same effective reads and scoped writes through `transaction-page-position.ts`, browser paging and sorting, date-jump cancellation and completion guards, and the filter editor's `popstate` source check. Debounced search and guarded async chip additions must use the live URL, including configured values absent from it. Preserve push versus replace and the synchronous background replace followed by overlay push so Back dismisses the overlay onto the updated list.

## As revised

By the repository owner's direction during review, this rule supersedes "Defaults and URL" and the variant clear criterion under Success Criteria:

- A page holds at most one full transactions widget, and it must be the page's `primary_widget`, so its list keys are the bare Transactions keys; previews are read-only and never driven by URL parameters.
- When the full widget's location carries none of `filter`, `class`, `q`, `sort`, `sortDir`, `page`, `pageSize` or `anchor_date` (empty or invalid ones count) and the configuration supplies list state, the frontend adds it to the URL with a history replace before the first request, keeping every other parameter; with nothing configured the URL is left alone.
- Otherwise the URL alone drives the widget with the Transactions screen's existing reads and writes, ignoring the configuration. Clearing is just the URL: filter and sort writes leave `page=1`, so a cleared filter stays cleared. There is no clear marker.

## Success Criteria

- [x] The definition alone drives the hosted browser. Existing links, including explicitly empty and Advanced filters, still work. From a filtered, sorted second page, leave and return via sidebar and palette separately. Verify restored controls, rows and URL, then open a palette result from another route and close detail onto the remembered list.
- [x] Matching before and after screenshots show bare `/transactions` loaded, table Edit mode with selection and dock, and the populated edit form over detail. Use `just ui-evidence` at 1440x900 for every build on the same day with matching density, sidebar, scroll and focus. Use the demo “Amazon gift card purchase” via `/transactions?q=Amazon%20gift%20card%20purchase` for both editing states.
- [x] One uncommitted variant changes only the full widget config to `{ "form": "full", "filter": "not category:* and initiated>=-29d and initiated<=-0d", "sort": "created_at", "sort_dir": "asc" }`. Screenshot bare `/transactions` showing the filter, order and matching rows. This means no categorized record and 30 UTC civil dates including today. The demo seed is pinned to May 31, 2026 but offsets follow the service clock. If needed, create a dated transfer through the throwaway demo UI and reopen the bare route.
- [x] In that variant, clear the expression. Verify `filterCleared=true`, no `filter`, and the broader list after reload, Back to the configured view and Forward to the clear. Check an explicit `filter=lifecycle%3Aexpected` replaces the default. Switch to Date newest first, jump to a day and restore the configured order. Verify the sort keys and anchor disappear and unrelated keys such as `other.q=keep` survive.
- [x] Document both forms and the one-full-form rule in `docs/frontend-architecture.md`. Use `write-package-docs` for every touched package, especially models, pages and ledger. Move ownership and URL rules with the workflow. Existing UX already matches `docs/webui-design.md`. Leave it and `PROJECT_STATE.md` unchanged.
- [x] `just pre-commit`, `just test` and `just test-frontend-e2e` pass on the shipped definition with unchanged assertions under `frontend/tests/e2e`.
- [x] The pull request carries the navigation results and all captures per `AGENTS.md` using `gh pr edit --attach '<file>#<one-line scenario>'`. Use only demo data. Record the PR on mina#ymgw and leave the issue open until merge.
- [x] Tick Task 3 in the [program plan](../2026-12-12-agent-arranged-pages.md) after the demo passes.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit and adjust its relative links.

## Tasks

### Task 1: Render Transactions from its definition

- [x] Capture before from the branch base before editing. Deliver the hosted full form, URL handling and contract docs together.
- [x] Verify navigation and editing, run `just prose-fmt` after doc edits and run the three application checks above during development and before committing.
- [x] Commit as `refactor(frontend): render Transactions from a page definition`.

### Task 2: Prove the definition drives the screen

- [x] Capture after from the implementation commit, compare with before, then run the variant checks. Restore the shipped definition and verify no variant diff remains. Never commit the variant.
- [x] Attach evidence, tick the program checkbox and run `just prose-fmt`.
- [x] Commit as `docs(plans): tick Transactions as a page of widgets`.
