# Plan: Arrange navigation and choose where Mina opens

## Goal

Complete [Task 7 of Agent-arranged pages](../2026-12-12-agent-arranged-pages.md#task-7-navigation-and-the-default-page-are-shell-settings). An agent can replace the household's navigation, choose a landing page or this browser's last location, and reset either choice independently through REST, CLI or MCP. The browser shows changes on reload. Hidden pages disappear from navigation and the command palette while their URLs keep working.

## Constraints

- Start after the first stored-pages pull request (PR #48). It catalogs Overview and custom pages. Do not wait for the second pull request, which extends the catalog to the remaining native pages. Reuse the page service, IDs, titles and routes. Leave page storage, writes and deletion with Task 6.
- One household, one process, one pull request. Reuse [household config](../../settings-architecture.md) without a migration. Keep Status, Settings, logout, transaction entry, editors, detail panels and app actions available.
- No browser authoring, arbitrary links, profiles, live updates, separate icon or title overrides, sidebar entity shortcuts, palette settings, ID search or reopening editors on startup. Editable widgets anywhere, multiple full transaction pages and a choice of jump target, page layout including Markdown, dividers and widths, SQL and report scope stay separate.

## Task 1 · Read, replace and reset shell settings

Register `navigation` and `default-page` as separate revisioned `household_config` sections in `internal/runtime`. Each starts at revision 1 if absent. Initialization and DELETE store the internal marker `{"use_default":true}` so the row keeps its revision counter and follows future defaults. Saving a full copy of today's defaults freezes that choice.

| Protected REST operation | `mina client … shell` | MCP |
| --- | --- | --- |
| GET `/api/shell` · `getShell` | `get` | `shell_get` |
| PUT `/api/shell/navigation` · `replaceNavigation` | `set-navigation` | `shell_set_navigation` |
| DELETE `/api/shell/navigation` · `deleteNavigation` | `delete-navigation` | `shell_delete_navigation` |
| PUT `/api/shell/default-page` · `replaceDefaultPage` | `set-default-page` | `shell_set_default_page` |
| DELETE `/api/shell/default-page` · `deleteDefaultPage` | `delete-default-page` | `shell_delete_default_page` |

- GET returns `pages` (eligible summaries including hidden pages), `navigation` and `default_page`. Each setting has `revision`, authored `value` only when overridden, `effective` of the same shape and `notices:[{field,message}]`. Edit `value` when present, otherwise copy `effective`. Effective navigation retains missing slots. Effective landing's `target` gives the resolved page ID or `last`. The browser's visit stays local.
- PUT requires a complete override in a closed typed `{expected_revision,value}` body. Reject empty objects, nulls and the internal marker. DELETE alone resets the choice, with query `?expected_revision=N` and no body. Both require the observed positive int64 revision and return 200 with `{revision}`. Reject stale revisions with 412. Advance once only when normalized bytes change. Repeating DELETE at the current revision is a no-op.
- Define all five in `api/openapi.yaml` and `api/client-surfaces.yaml` for local and remote CLI and both MCP transports. CLI uses `--json` for PUT and `--expected_revision N` for DELETE. MCP reads `structuredContent.body`, nests the PUT envelope in `body` and takes DELETE's `expected_revision` at top level.
- Keep authentication, origin and size checks. Register all four writes in `apiAuditAcceptedOnlyPayloads` in `internal/httpapi/api_audit.go`. Rejected requests retain metadata only. Keep generic household-config discovery and reads. In `internal/services/householdconfig` refuse generic PUT for both sections with 400 `invalid_request` pointing to shell operations. Preserve inflation writes.

### One complete list

- `internal/services/shell` owns both settings. The default order is `overview`, `transactions`, `recurring`, `accounts`, a separator labeled Reference, `categories`, `tags`, `members`, `templates`. Show featured balances and hide nothing.
- Resolve eligible pages from these eight standalone IDs and all current custom pages. Read page summaries once per shell read. Use the native name and `source: default` for any built-in awaiting catalog support. Use the catalog's `{id,title,source}` as soon as available. No duplicate links, extra page definitions or dependence on the catalog containing every built-in. Exclude detail definitions, Status, Settings and URLs.
- Require `order`, `hidden` and `show_featured_balances`. Each ordered item is a page such as `{"kind":"page","page_id":"accounts"}` or a separator such as `{"kind":"separator","label":"Reference"}`. Omit the label for a line. Preserve the exact sequence. Never append unlisted pages, even to the default list.
- Listed pages get a link and a command. Omitted pages remain searchable and eligible for landing. Explicitly hidden IDs get neither link nor command. Reject duplicate page IDs, overlap between arrays, blank labels and any layout without exactly one Transactions link. Normalize the hidden set for comparison.
- Landing requires `target` set to an eligible ID or `last`. The default is Overview regardless of the first link. Check submitted IDs against the eligible set on PUT. Reject unknown fields and invalid choices with 400 and the field path, e.g. `value.order[2].page_id`. Preserve prior choices. Repair or remove broken references when replacing that document.

### Visibility, deletion and recovery

- When changing either shell setting, compare the resulting configured landing ID with `hidden`. Serialize that check with the guarded write in the shell service. Reject hiding the chosen page, selecting a hidden page or deleting the landing override while Overview is hidden. Explain how to unhide it first. With `last` only Transactions is required. Navigation DELETE clears hides and keeps any valid custom landing.
- Page deletion never checks or rewrites shell settings. Retain authored IDs and revisions. Report each missing reference by field, including hidden IDs. For a missing navigation item show a noninteractive inline error naming the ID in its exact slot. Omit its command and preserve the rest. Restoring the ID restores its role. Deleting a built-in override restores the shipped page and title.
- A missing named landing opens Overview, or mandatory Transactions if Overview is hidden. A missing return location under `last` always opens Overview, even if hidden. Neither fallback changes the household's choice.
- Full startup and offline validation reuse structural checks and report dangling references as warnings. Full validation can precede `HouseholdConfig.Initialize` in `internal/runtime/app.go`. Accept absent rows as defaults without writing. Keep shallow checks unchanged.

- [ ] Follow [Testing](../../TESTING.md), [Backend Testing](../../BACKEND-TESTING.md) and [Frontend Testing](../../FRONTEND-TESTING.md). No unit tests or simulated partial failures.
- [ ] In `internal/apptest/runtime` use generated REST to cover defaults, complete replacements, field diagnostics, DELETE-only reset, stale edits, generic write refusal, accepted-only audit and recovery. Include both conflict directions, blocked landing DELETE, `last`, missing targets with Overview visible and hidden, and independent resets. Update discovery assertions in `household_config_test.go` and `migration_test.go`.
- [ ] Limit `cmd/mina/testdata/script` smoke coverage to local reopen, closed-file `mina db validate` warnings, remote CLI and MCP wiring. Check typed inputs and read-back through both transports.
- [ ] Commit as `feat(shell): manage household navigation and landing settings`.

## Task 2 · Use the household's navigation and landing choice

### Navigation and commands

- Replace the automatic Pages group and independent discovery request with the generated `@/api` shell read. After authentication or login hold the splash until preferences hydrate and the read settles. Start `app.tsx`'s bounded heading-focus attempt with the ready shell. A protected 401 returns to login.
- On read failure withhold configurable page links and commands and omit the strip. Keep Status, Settings, logout when enabled, actions, global search, entity links, direct URLs and Retry. Root opens Overview. Retry refreshes navigation in place.
- In `frontend/src/features/app-shell/app-shell.tsx` render the same real links, unfocusable separators and inline errors in the sidebar, rail and compact sheet. Keep icons, rail tooltips, accessible names, screen-reader labels and pinned utilities. With the strip off unmount both `BalanceStrip` instances and skip refreshes without consumers. Preserve account flags.
- Both menus use current titles. To rename a cataloged page, replace the complete definition through the pages API. Even a title-only override freezes that built-in until reset. Use stable IDs for identity.
- In `frontend/src/features/command-palette/command-palette.tsx` include all eligible nonhidden pages, including Recurring and omitted custom pages, plus fixed Status and Settings. Sort page commands first by case-folded display name then ID, independently of navigation. Exclude hidden commands before matching and keyboard selection. Preserve aliases, remaining group order, filtering, entity ranking, entry from templates and links within screens.
- Preserve global Space and apostrophe transaction search, account and group Cmd/Ctrl+Enter and its ribbon, all transaction jumps, Cmd/Ctrl+K, arrows, Enter, Escape, same-target activation, entry chords, row focus and dirty Recurring guards. Keep native modified clicks, plain-click sheet dismissal and focus transfer at breakpoints.
- Entry close prefers the opener then the list. Roomy falls back to Transactions. Only if the shell read fails and that link is absent mark the palette button as `data-entry-modal-restore-target`. It precedes the link and `ledger/entry-modal.tsx` takes the first visible match. Compact retains the Navigation trigger.

### Opening Mina

- In `frontend/src/pages/router.tsx` change only the destination of the existing root history replace. Path `/` selects the named page's bare path or the local return location. Keep dropping the root query and fragment. Do not forward or replay `entry`. Keep explicit links, reload, Back and Forward, `*` replacing to Overview, direct missing-page recovery and runtime's `/ui` 308 path and query handling.
- Always remember one concrete visit per browser profile and origin when the authenticated or auth-disabled shell runs, including history traversal. Read it before recording the result of a root redirect. This enables the first switch to `last` and retains searches even if never selected. People sharing the profile and origin can resume each other's visits. A fresh browser on `last` opens Overview.
- Use a separate `last-location` key in IndexedDB's existing `ui_preferences` store. No version bump. Leave the `preferences` record alone because theme and sidebar setters save whole snapshots. A missing or unusable bookmark leaves Mina usable.
- Save only a recognized route identity, required entity ID or group prefix and structured list state selected by the route's own URL helpers. Reuse `transactionListParamNames` and list owners' keys. Preserve repeats and explicit clears. No duplicate key list, raw URL or query, unrelated or credential parameters, fragments, `entry`, `transaction`, Status query state or REST snapshots.
- Restore only known internal routes and permitted state, with overlays closed. Reject root, wildcard and invalid targets. Check custom IDs against the current catalog including hidden pages. Invalid or deleted bookmarks open Overview. A missing entity on a valid detail route keeps its unavailable state. Widgets read only the live URL. Preserve `prefillTransactionListUrl` and the separate exact in-memory Transactions search including overlays for sidebar and palette returns.

- [ ] Use short isolated Playwright journeys in `frontend/tests/e2e` with API setup only. In `custom-pages.spec.ts` replace the automatic Pages group expectation with palette discovery and explicit placement, preserving widget and direct missing-page coverage. In `command-palette.spec.ts` expect Accounts first on stock data and preserve the keyboard test.
- [ ] Check renamed and omitted pages, hidden commands, compact navigation, entry focus, explicit links, return with a cleared filter and overlays closed, and Back. Reuse auth, modified-link, Transactions return and strip refresh coverage. No interception, timing or injected failures.
- [ ] Apply the approved documentation below, update `PROJECT_STATE.md` and commit as `feat(ui): follow household navigation and landing settings`.

## Approved governing text

Line numbers refer to the first stored-pages pull request at `5a43d51e`. Recheck these locations against the integrated files at implementation. Seek fresh approval only if the wording itself must change. Preserve surrounding sentences and leave other governing documents unchanged.

### docs/webui-design.md

- Layout & Structure, line 60 — keep the first two sentences. Replace everything from “Sections” through “every built-in link stays usable.” with “Default navigation lists Overview, Transactions, Recurring and Accounts, then a separator labeled Reference, then Categories, Tags, Members and Templates. The household can replace the whole list with page links and labeled or unlabeled separators. Only listed pages appear. Transactions is required. A deleted page leaves an inline error in place of its link. Status and Settings stay pinned below.”
- Line 61 — replace the first sentence with “By default, every navigation surface shows the featured-account strip. Hiding the strip leaves featured accounts unchanged.”
- After line 61 add “Agents configure navigation and landing through REST, CLI or MCP. Reload to see changes. If the shell settings cannot load, navigation offers Retry and withholds configurable links and balances. Fixed utilities and actions remain available.”
- Add the next bullet “Omitting a page from navigation leaves it in the command palette. Explicitly hiding it removes it from both places. Both menus use the page's configured title. Direct links still work.”
- Add the next bullet “The root path opens Overview by default. The household can choose a page or this browser's last location. A chosen page, including Overview on reset, cannot be hidden. A missing chosen page opens Overview, or Transactions if Overview is hidden. The last location can be hidden and falls back to Overview if missing. If shell settings cannot load, the root path opens Overview.”
- Command Palette, line 90 — replace the navigation bullet with “Page commands come first, sorted by configured name. Find entities by typed name including accounts, groups, categories, tags, members and templates. Hiding Templates leaves template entry available.”
- Tables and filtering, line 197 — replace the last sentence with “Sidebar and palette links restore this session's last Transactions search. Returning to the last location opens the underlying page with overlays closed.”
- Overview, line 254 — replace “The landing page.” with “The default landing page.”
- Custom pages, line 268 — replace only “Open them from navigation at `/pages/:pageId`.” with “Open custom pages at `/pages/:pageId` or, unless hidden, from the command palette. They appear in navigation only when listed.”
- Transaction entry, line 301 — replace “the Transactions link in roomy shells or the Navigation toolbar trigger in compact shells” with “the Transactions link in roomy shells, the command palette button if that link is unavailable, or the Navigation toolbar trigger in compact shells”.
- Status and Settings, line 354 — replace “default landing screen” with “the last open location”.

### docs/frontend-architecture.md

- Browser Storage, after line 75 — add “The shell remembers one return location in IndexedDB for this browser profile and origin, even when the household chooses a fixed landing page. It saves only a known route, its scope and supported list parameters, which may include searches. Only the root redirect may use the saved location.”
- Leave the Pages and Widgets rule at line 122 unchanged. Widgets read only the active URL.

## Demo

Use `just ui-evidence` with disposable browser profiles. Before changing the redirect, record the settled URL, visible page and modal for `/`, `/?entry=new` and `/overview?entry=new`. The shell observes `entry` during routing. Repeat on the finished build with stock settings and with Review selected. Show which destination opens, whether the editor opens and what Back does.

Let `$demo` be the demo server URL for `mina client --server "$demo"` and `mina mcp stdio --server "$demo"`. CLI examples below give the command suffix. Read `shell get` for revisions. The sequence assumes fresh sections. Reload after changes.

1. Create Review with `pages put custom_review --json '{"id":"custom_review","title":"Review","widgets":[{"id":"funds","kind":"balances","config":{}}]}'`. Reload. Show Review in the palette and at `/pages/custom_review`, absent from stock navigation.
2. Run `shell set-navigation --json '{"expected_revision":1,"value":{"order":[{"kind":"page","page_id":"custom_review"},{"kind":"separator"},{"kind":"page","page_id":"accounts"},{"kind":"page","page_id":"transactions"},{"kind":"page","page_id":"overview"},{"kind":"page","page_id":"recurring"},{"kind":"separator","label":"Reference"},{"kind":"page","page_id":"categories"},{"kind":"page","page_id":"tags"}],"hidden":["templates"],"show_featured_balances":false}}'`. Show Review first, the line, reordered links and Reference in the sidebar and compact sheet. Check that the rail keeps the same order with accessible labels. No strip or Templates command or link. Show working `/templates`, omitted Members in the alphabetical palette and intact transaction search.
3. Call MCP `shell_set_default_page` with `{"body":{"expected_revision":1,"value":{"target":"custom_review"}}}`. Show `/` opening Review. Compare `/?entry=new` with the stock redirect, then show `/overview?entry=new`, reload and Back. Visit `/accounts?type=party&nonzero=false`. Run `shell set-default-page --json '{"expected_revision":2,"value":{"target":"last"}}'`. Reopen `/` for filtered Accounts and show Overview in a fresh browser.
4. Visit Review in the original browser, run `pages delete custom_review` and reopen `/`. Show Overview, an error in the first navigation slot, the rest intact and no Review command. Recreate Review as in step 1 and show the link returns. Run `shell set-default-page --json '{"expected_revision":3,"value":{"target":"custom_review"}}'`, delete Review again and show both notices on `shell get` and Overview at `/`.
5. Recreate Review. Run `shell delete-navigation --expected_revision 2`. Show the stock Reference heading, Templates and strip restored. Review remains searchable and opens at `/` without a sidebar link. Call MCP `shell_delete_default_page` with `{"expected_revision":4}`. Confirm Overview at `/` and both settings without authored values or notices.

## Success criteria

- [ ] The demo shows the ordered sidebar, separators, custom first link, hidden Templates and strip, named and last-location redirects, deleted-page recovery and both independent resets. Record the root comparison and the CLI and MCP results. Capture each changed state at 1440×900 plus compact evidence. Set report widgets' anchor date explicitly to 2026-05-31 to match the demo.
- [ ] Update affected package contracts per `AGENTS.md` with each change. Regenerate with `just openapi` and `just frontend-openapi`. Run `just fmt`, `just frontend-fmt`, `just prose-fmt`, `just openapi-check` and `just frontend-check`.
- [ ] Pass `just pre-commit` and `just test` during development and before each signed application commit. Run `just test-integration` before commits affecting CLI, startup or HTTP and `just test-frontend-e2e` before commits affecting the browser, embedded UI or HTTP used by the frontend. Both suites must pass for delivery.
- [ ] Open one ready pull request with `UI impact: yes`, validation results and labeled, sanitized screenshots attached per `AGENTS.md`. Tick only Task 7's four boxes in the program plan once its demo passes. Leave the program plan in place.
- [ ] On request after review converges, move only this milestone plan to `docs/plans/completed/` and adjust relative links in a signed documentation-only commit.
