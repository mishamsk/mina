# Plan: one batch for the design-audit findings open on main (mina#yt5m)

## Goal

Fix every design-audit finding still open in code already on `main`, in one PR, so the rest of the pages roadmap starts from a clean base: S2, S3, S5, S8, S11, S12 and S15, the page-id half of S10, and the misleading comment at `frontend/src/features/app-shell/app-shell.tsx:497`. Each fix removes a duplicate or an implicit rule instead of patching around it. This PR covers audit fixes D (mina#rn2j), E (mina#0hb9) and F (mina#wrm7), mina#rxs7, the layout item of mina#3rpe and the notice-refresh defect filed as mina#50fk, mina#nr1w and mina#kgwj.

## Constraints

- Owner decisions stand: r:pj51.r1 (a block is configured by its own fields and explicit references), r:xhxq.r1 and r:xhxq.r2 (controls option A), r:vr75.r1 (Status and Settings are fixed system pages), r:kvpr.r1 (fifteen roles), r:phq2.r1 (ids are never user text), r:ewsc.r1, r:qezy.r1 (role keys stay), r:epmr.r1 and r:tdss.r1.
- The auditor confirms this plan before build and verifies each ledger row against the merged result.
- No users until the pages roadmap ends: no migration, no compatibility code and no tests for older shapes.
- Mina is local, household scale and one process. Restructure and delete; add no second path, no temporal comment and no defensive layer.
- Tests: existing suites stay green and follow the changed rules. Add Go app-test assertions only where a contract rule or its error path changes, and at most a unit test for a new pure function. No per-fix browser test, and nothing for injected or unrealistic failures.
- The contract changes only in description text and in where one rejection is reported. Generated Go, TypeScript, CLI and MCP outputs come only from `just openapi` and `just frontend-openapi`.
- Package docs change in the commit that makes them false, through the `write-package-docs` skill. `VISION.md`, `SCOPE.md`, `docs/architecture.md` and completed plans do not change. `PROJECT_STATE.md` does not change: nothing here is new progress against the vision.

## Design

Each decision below is the PR owner's, with its reason.

### S2: one row per widget kind

- `widgetKinds` in `internal/services/pages/widgets.go` becomes the only place that states what a kind takes. Its row has these columns:

| Column | Meaning |
| --- | --- |
| `decode`, `binds`, `inherits`, `fixedHint` | As today. |
| `takes` | The optional envelope fields the kind accepts, from `title`, `show_header`, `show_add`, `fill`, `controls` and `area`. |
| `editor` | The kind edits household data: a page holds at most one, as its primary. |
| `create` | The kind offers the create command a page header action may press. |
| `needsScope` | The kind has no default entity, so its `scope` is required. |
| `readOnly` | The kind takes `config.read_only`, which must be true unless the widget follows its page. |
| `label` | How messages name the kind or form. |
| `forms` | Rows by `config.form`, for a kind whose form changes these facts; only `transactions` has them. |

- Two named field sets keep the table readable: a heading (`title`, `show_header`) and a table (the heading plus `show_add`, `fill`, `controls`). Rows after the change:
  - The six management lists: table fields, `editor`, `create`.
  - `transactions` form `full`: table fields, `editor`, binds Member only. Form `preview`: heading fields, binds Account, Category, Tag and Member.
  - `account_register`: heading fields and `fill`, binds Account, `needsScope`, `readOnly`. `account_summary`: the same without `fill`.
  - `controls`: heading fields and `area`. `divider`: none. `flow_report` and every other kind: heading fields, with today's `binds`, `inherits` and `fixedHint`.
- The decoder resolves a widget's row once, through `forms` when present, and keeps it beside the decoded config. Every reader asks the row: `decodeWidget`, `decodeSwitches`, `decodeWidgetScope`, the header-action check, `admit` and `profile()`.
- Deleted: `headless`, `accountKinds`, `editorListKinds`, `editorKind`, `describeKind`, the `fullTransactions` type test, and the inline conditions at `decode.go:187,196,247-249,380` and `placement.go:88-93`. `decodeTransactionsConfig` stops dispatching on the form, and the full decoder loses its own binding check.
- `editorHomes` stays as the one table keyed by page id (mina#t3wh owns it), and `checkControls` keeps naming `controlsKind`, which is a reference check, not a per-kind fact.
- One rejection moves: a full browser bound to a non-Member is refused at `widgets[i].scope` by the shared binding message, not at `config.form`. Reason: the binding rule now lives in the row's `binds`, and the scope is the field that is wrong.
- The full browser's member-filter message stops saying the Member is inherited "from the page scope", which is false for a fixed binding (mina#kgwj note).
- Reason for `takes` as a list of names: the six envelope fields are data the decoder loops over, and the next kinds add a field or a name to one row. Reason for `forms`: preview and full differ in every fact, so one row for `transactions` would need a condition per column.

### S11, and the page-id half of S10

- The `role` struct in `internal/services/shell/roles.go` gains `page`, the built-in page that serves the role by default. `normalizeRoles`, `problems`, `resolveRoles` and the notice text read `page`; none reads the role key as a page id. Keys stay as they are (r:qezy.r1).
- The contract and `internal/services/shell/PACKAGE.md` say each role has a default page, not that the page has the role's name.
- `defaults()` in `internal/services/shell/shell.go` lists the default menu's page ids as ids and takes each title from the pages catalog. Which pages the default menu lists, and the eligibility half of S10, stay with mina#1nce.

### S8: one owner for the binding rule

- `internal/services/pages/PACKAGE.md` owns the binding and placement rule, as a table by kind that mirrors the S2 rows.
- The contract keeps one self-contained statement: the `PageWidgetScope` description for bindings and the `PageDefinition` description for the editor rule. Per-kind widget descriptions and the `pages put` text in `api/client-surfaces.yaml` stop restating it; the MCP tool keeps its syntax examples and inherits the rule through the schema description.
- `docs/frontend-architecture.md` (the scope bullet), the pages section of `docs/webui-design.md` and `frontend/src/pages/PACKAGE.md` keep one sentence each and link to the owner.
- Stale lines:
  - "today only their built-in pages do" (`api/openapi.yaml:416,8893`, `api/client-surfaces.yaml:119`) loses "today". The sentence itself leaves with mina#t3wh.
  - "Include Transactions once" (`api/openapi.yaml:313`, `api/client-surfaces.yaml:91`) and "Transactions is required" (`docs/webui-design.md:60`) become the rule `internal/services/shell/roles.go` enforces: the page serving the `transactions` role stays listed and not hidden.
  - `docs/frontend-architecture.md:131` states the one Retry exception that remains, without route names (see S5).

### S15: generated page types

- `frontend/src/models/page-definition.ts` stops redeclaring the envelope, the widget union, the definition and the per-kind config aliases. Callers import `PageDefinition`, `PageWidget`, `PageScope`, `PageWidgetScope` and the `*WidgetConfig` types from `@/api`.
- The model keeps only what the UI owns: `WidgetKind` and `WidgetConfig<K>`, both derived from the generated union, `WidgetProps` and `ResolvedScope`. A new envelope field or kind then needs no hand edit there.

### S3: one fill scroller

- `fillScrollerClassName` in `frontend/src/components/reference-table-frame.ts` is the only statement of how a table behaves inside a `fill` widget: zero flex basis, the reserved minimum from `--list-min-height`, and its own scrolling in roomy shells.
- Every fill-capable table puts it on the one element that holds its rows, and on the element that holds its loading, error or empty content: the transactions browser, the account register, the accounts tree, the reference tree (categories, tags, templates), members and recurring.
- Deleted: the seven inline copies of `roomy-shell:in-data-[widget-fill]:basis-0`, `referenceTableStateClassName`, the transactions browser's own `roomy-shell:min-h-48`, and the `reference-table-scroll` and `accounts-table-scroll` class names, which no style rule uses (their test ids stay).
- The minimum is stated once, on the host's fill wrapper. A list that does not fill reserves nothing and scrolls with its page.
- The `PageWidgetFill` description drops "12rem", and `docs/frontend-architecture.md:121` and the package docs describe the one class.
- Outcome for mina#wrm7 and the layout item of mina#3rpe: a tall error or empty state scrolls inside its table and never grows the page, and the register keeps its minimum in either widget order. The other two items of mina#3rpe have different causes and stay there.

### S5: one full browser component

- `TransactionsBrowserWidget` in `frontend/src/features/ledger/transactions-browser-widget.tsx` takes the widget's resolved binding: none, or a Member. `member-transactions.tsx` is deleted and `transactions-widget.tsx` renders the one component for form `full`. This is frontend only: the contract rule for what a full browser may bind and the editor table stay with mina#t3wh.
- What follows from the binding stays keyed by it: the Member read and its not-found notice, the request scope, the filter error for a member term, inert member chips, the hidden member dimension, and no New transaction button in a bound browser's empty state.
- Everything else takes the unbound browser's behavior: the direct Confirm next on the anchor projection, focus after a transaction change, the date-jump cancel timing, no page-size write on a search or filter change, one set of markers and one id prefix.
- A bound browser offers Retry for a failed page read, like the unbound one and every other widget (owner decision r:ms7s.r1). The member condition leaves `retryPageLoad`, and the documented exception goes. A full browser still omits Retry for a ledger lookup failure, bound or not.

### S12: one page-instance key and one focus-return rule

Page instance:

- A page instance is a page id plus the shell entity its address names. `frontend/src/store/page-instance.ts` holds the showing one: `usePageInstanceKey()`, `getPageInstance()` and `leavesPageInstance(current, next)`.
- `StoredPage` takes its page id, publishes the instance, and keys the whole page frame by the key, header included, so page help and other header state close when the entity changes, as on a detail page today. The four route-level keys (`account-page.tsx`, `account-group-page.tsx`, `entity-overview-page.tsx`, `member-page.tsx`) are deleted, and a custom page now resets when its entity changes, like a detail page.
- The key's entity part is the route's entity, or the value read through a declared URL scope. A fixed declared scope is constant for its page id and adds nothing.
- Status and Settings publish their page id too, so every route has an instance.
- Before a definition's first read completes, the entity is the route's own, if any. A custom page with a URL scope gains its entity when the definition arrives and remounts its frame once; the custom route's heading focus runs per page instance, so it survives that. Nothing can be dirty on a page in that state, and an entry opened in that moment closes to the primary widget or the heading.
- The key replaces every pathname comparison that S12 names:
  - the opener record (`overlay-opener.ts:75,120,168`): `pathname` becomes the key at capture.
  - the recurring-definition editor: `originPathname` becomes the origin key, which decides both the mount test (`app-shell.tsx:463-464`) and closing an editor left behind (`:507-515`).
  - the navigation blocker (`app-shell.tsx:469`): it holds a navigation that `leavesPageInstance`.
  - table entry focus (`use-table-entry-focus.ts:51-53`): the location read is deleted, because a table now remounts with its page instance.
  - the Transactions-link marker by page id (`app-shell.tsx:348`): deleted with the fallbacks below.
- `leavesPageInstance` decides before the next page exists, so it cannot ask for that page's key. It compares the address path and the value of the query input the showing entity is read from, and it is the only such comparison. Reason: the key of an address that is not showing needs the one route table mina#qwr4 builds; keeping the test in one function beside the key lets that PR replace its body.
- `refreshPageNotices` reads the showing page from the store, and `nativeNoticeRoutes` is deleted. Reason: this PR creates the answer to "which page is showing", and a hand-kept route list answering the same question beside it would be a second path; the swap is a deletion that fixes mina#50fk, mina#nr1w and the first item of mina#kgwj. This goes beyond the auditor's scope note for S18, so the auditor rules on it. The router and landing tables, and `currentStoredPageId` with its S17 reader, stay with mina#qwr4 and mina#5m5t.

Focus return:

- `captureOverlayOpener` and `restoreOverlayOpener` are the only mechanism. The restore order is: the opener, the same control in its row, the row, the row now at its index, the widget's restore target, a row, the widget's add control, then the page heading.
- An opener is explicit. Every transaction-entry open function takes the launching control: the pressed button, the focused element for the `n` shortcut, and the palette's own opener for a palette command. An address launch has none.
- A launch with no control inside a widget belongs to the page's primary widget, the same widget that takes page-entry focus. Transaction detail opened from the address belongs to its own widget and its transaction's row.
- A palette command whose target stays on the page instance, as `leavesPageInstance` decides, hands the palette's opener to the overlay it opens (mina#rxs7). The palette's own `commandIsCurrent` (`command-palette.tsx:984-994`) stays: it asks whether the target is the current address, path and query, which is not a page-instance test.
- Closing never takes focus from another open overlay, so closing the recurring editor leaves an open transaction detail focused (mina#rxs7).
- Widget-local panels and restructure dialogs in the account, category, tag, member and template lists use the same pair.
- The shared discard prompt belongs to the open editor, so its opener is the control focused inside that editor when the prompt opens, captured with `captureOverlayOpener`; a control outside the editor, such as the link that started the navigation, is never an opener. Keep editing restores that record with `restoreOverlayOpener`, and with no record calls the editor's `focus()`, the call a refused launch already makes. The outcome is unchanged: the control inside the editor that had focus, else the editor's focus target, and `recurring-page.spec.ts` keeps its Keep editing assertions as they are. `keepEditingControlRef` goes, and the editor guard's `focus` loses its control argument and its inside-the-editor test.
- Deleted: the `fallback` option and its four callers, `widgetFocusFallback` and its seven call sites, the entry modal's pointer tracker, `data-entry-modal-restore-target`, `data-template-editor-restore-target` and `data-widget-add`, and the use of `data-transaction-detail-restore-target` as an overlay fallback. That marker keeps its two other readers.
- Rows are keyed by entity: the reference and accounts trees key a leaf row by entity id and a group row by its path, for both `data-focus-row` and the React key. Members, recurring, transactions and the register already key by id.
- The comment at `app-shell.tsx:497` says what happens: a held navigation with nothing left to protect is released, and the page stays.
- `docs/webui-design.md:76,329` and the Overlays and Focus section of `docs/frontend-architecture.md` state this rule and lose the per-overlay fallbacks.

## What the household sees

- Moving between two entities that share an address path, such as two groups or a custom page with a URL scope, asks before discarding unsaved changes, resets the page content and closes a recurring-definition editor opened on the other entity.
- Closing transaction entry or the template editor when no opener is left focuses the page's primary table, else the page heading. It no longer falls back to the Transactions or Templates link in the sidebar, the palette button or the Navigation trigger, which a configured menu may not have.
- Entry opened from the command palette returns to the control focused before the palette, in compact shells too.
- A list panel whose row is gone returns to the row now at its position, not to the add control. Deleting a row from its own action does the same, where focus used to move to the list search.
- A palette command that changes what the same page shows leaves focus on the page's primary table, not the heading.
- Renaming a category, tag, template or account keeps focus on its row.
- Transaction detail opened from an address closes onto its transaction's row.
- The Member page's browser offers the direct Confirm next, offers Retry after a failed page read, and otherwise behaves like Transactions.
- In a filling table a long error or empty state scrolls inside the table. A full browser that does not fill no longer reserves a minimum height.
- Saved-reference warnings refresh after inline creation on every page, not only on some.

## Not in this PR

- mina#t3wh: where an editor may sit, what a full browser may bind, and `editorHomes`.
- mina#5m5t (S17): the behaviors gated by a pathname or page id at `app-shell.tsx:1097,1220,1322`, `command-palette.tsx:1047` and `entry-launch-context.ts:21,72`.
- mina#qwr4 (S18): the router and landing route tables and loading state for a remapped route.
- mina#1nce: which pages the default menu lists and menu eligibility.
- The ledger request guards that compare the rendered location with the live address (`use-transaction-browser-page.ts:160`, `transaction-search-input.tsx:45-49`, `use-entity-filter-request-guard.ts`). They detect a navigation the router has not committed yet, which no published key can show.
- mina#y8my, the four panels that can prompt during one save, and menu icons and palette keywords keyed by page id.

## Success Criteria

- [ ] Each of S2, S3, S5, S8, S11, S12, S15 and the S10 page-id half matches its design above, and every item listed as deleted is gone from the tree.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass at the head.
- [ ] Browser checks against `just ui-evidence` at 1440x900 and at a compact width: each filling table with rows, empty and a tall error; the Member page browser; every item under [What the household sees](#what-the-household-sees).
- [ ] The docs and contract text named above are updated, `just prose-fmt` is clean, and no doc restates the binding rule beyond one sentence and a link.
- [ ] The PR states `UI impact: yes` with screenshots of the changed states.

## Tasks

One commit each, in this order; every commit passes the checks its change needs before the next starts.

### Task 1: one row per widget kind

- S2 as designed, with `internal/services/pages/PACKAGE.md` and the Go app-test assertions for the moved rejection and the reworded message.
- Commit: `refactor(pages): state each widget kind's facts in one row`

### Task 2: explicit default page per role

- S11 and the S10 page-id half, with `internal/services/shell/PACKAGE.md` and the contract sentence.
- Commit: `refactor(shell): give each role an explicit default page`

### Task 3: one owner for the binding rule

- S8 as designed: the owner table, the contract and client-surface text with regenerated outputs, and the linking docs.
- Commit: `docs(pages): state the binding rule once and fix stale contract text`

### Task 4: generated page types

- S15 as designed.
- Commit: `refactor(ui): use the generated page definition types`

### Task 5: one fill scroller

- S3 as designed, with the `PageWidgetFill` sentence and regenerated outputs.
- Commit: `fix(ui): size every filling table through one scroller`

### Task 6: one full browser

- S5 as designed, with the ledger and pages package docs and the `docs/webui-design.md` lines that describe the Member browser separately or name pages where a full browser is meant, such as line 294.
- Commit: `refactor(ui): serve the bound and unbound full browser from one component`

### Task 7: page-instance key

- The S12 page-instance half, including `refreshPageNotices`, which keeps no route matching.
- The design sentences that say "pathname" state the page instance: `docs/webui-design.md:73,77,402` (leaving the page, and what the recurring-definition editor is bound to) and `docs/frontend-architecture.md:140,143` (the opener record, and what the app shell holds while an editor saves).
- Commit: `fix(ui): identify the showing page by its id and entity`

### Task 8: one focus-return rule

- The S12 focus half, the `:497` comment, the docs, and the e2e focus assertions that encode the deleted fallbacks (`custom-pages.spec.ts`, `navigation.spec.ts`).
- Commit: `fix(ui): return focus through one opener rule`
