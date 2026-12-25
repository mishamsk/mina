# Plan: Widget titles, position-free slots, one in-app link rule (mina#1vkd)

## Goal

Land design audit findings M1, M2, S1, S4 and S9 exactly as approved in the audit ledger: a widget's heading comes from an optional `title` or its kind's own domain heading and never from its id; a required slot is met by any widget that passes its test; controls widgets draw no invented heading; protocol-relative links are not in-app links; and the missing-scope notice names entity kinds in English.

## Constraints

- Implement only the approved fixes for M1, M2, S1, S4 and S9. Do not take S2, S15 or any other finding; any design choice not settled here goes back to the PR owner.
- `title` sits on the widget envelope beside `show_header`, never in `config`.
- No visible text or accessible name derives from a widget id anywhere, the SQL widget's table and trend labels included.
- No new per-kind condition outside `widgetKinds`: the divider's "no heading" is one field on its `widgetKinds` row, read by both `show_header` and `title`, replacing the inline `kind != "divider"`.
- No rule, comment, package doc or contract text reads widget position.
- No compatibility code, no injected-failure tests, no per-fix browser tests, no temporal comments or docs.

## Success Criteria

- [ ] **M1, backend and contract:** every kind but `divider` accepts an optional `title`, nonblank plain text by the same rule as the page `title`; `divider` rejects it; it round-trips through REST. `api/openapi.yaml` adds one shared `title` schema to every widget schema but `DividerPageWidget`, drops "headed by its widget ID" from `MarkdownPageWidget`, and `api/client-surfaces.yaml` mentions `title` beside `show_header`.
- [ ] **M1, frontend:** the host passes `title` with the switches; `WidgetFrame` draws `title` when set, else the kind's own heading, and names the section and its compact Controls group with that text. `markdown`, `sql` and `controls` pass no heading of their own, so without a `title` they draw no `h2` and their section has no accessible name. `widgetTitle` is deleted. The SQL table and chart carry no label of their own. `title` joins the hand-written `PageWidgetOf` model. Markdown heading ranks stay as they are.
- [ ] **S1:** the built-in Transactions, list and Member pages drop `show_header: false` from their controls widgets.
- [ ] **M2:** in `internal/services/pages/placement.go` a required slot is met by any widget passing its test, and a primary slot requires `primary_widget` to name a widget that passes that test, not the first one found. The Account template still holds exactly one own summary and one own register. The `hosts` comment, `internal/services/pages/PACKAGE.md` and `docs/webui-design.md` ("their preview stays primary") state the rule without position.
- [ ] **S4:** `validLink` rejects a leading `//`. One pure helper in `frontend/src/utils` decides "in-app path" (`/` but not `//`), used by both the header action and the Markdown link.
- [ ] **S9:** the missing-scope notice reads "an account", "a category", "a tag" or "a member" from one label per entity kind.
- [ ] **Docs:** `docs/frontend-architecture.md` (widget switches and `WidgetFrame` bullets), `docs/webui-design.md` (Markdown block, shared-shell heading sentence, Category and Tag primary) and the package docs of `widget-frame`, `layout-widgets`, `sql-widget`, `widget-host`, `page-scope`, `app-shell` and `internal/services/pages` state the new rules and nothing about id headings or a Controls heading.
- [ ] **Tests:** Go app tests show a stored `title` round-trip, `title` rejected on `divider`, blank and non-string, the `//` link rejection, the reworded primary rejection and one accepted Tag page whose `primary_widget` names its second unfiltered shell-bound preview. `TestBuiltinPagesSetWidgetSwitchesAndHeaderActions` follows S1. The two browser journeys that relied on id headings (`layout-widgets.spec.ts`, the SQL case in `custom-pages.spec.ts`) give the plan widget a `title` and locate untitled widgets by `data-widget-id`, asserting no heading. No new browser test.
- [ ] Generated code regenerated with `just openapi` and `just frontend-openapi`.
- [ ] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] The PR states `UI impact: yes` with 1440x900 `just ui-evidence` screenshots of a custom page holding titled and untitled Markdown and SQL widgets, and of a built-in list page showing no change.
- [ ] The PR is recorded on mina#1vkd as `work.pr_url`; the issue stays open.
- [ ] When the PR owner calls for it after convergence, move this plan to `docs/plans/completed/` in a doc-only commit.

## Not in scope, reported

- Browsers resolve `/\host` like `//host`. The approved S4 fix names only `//`, so this PR leaves `/\` as it is and the PR owner reports it for a ruling.
