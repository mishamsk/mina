# Plan: Markdown text and divider widgets on Overview and custom pages (mina#2gca)

## Goal

M16 adds two layout widget kinds to the shared grid: `markdown`, a block of formatted household notes, and `divider`, a horizontal rule. Each is an independent block on Overview and custom pages whose look depends only on its own configuration. Both take full, narrow and wide placement and need no data read, scope, URL state or editor. A custom page in the PR evidence shows them beside data widgets at 1440x900 and stacked under the header on a phone. Placement on other built-in pages comes with mina#b580.

## Constraints

- Scope: the two kinds, their save rules, their rendering, one browser journey and the docs that describe them. List and detail page composition stays exactly as it is, messages included. Built-in defaults and demo data do not change.
- No users until the pages roadmap ends: no migration, no compatibility shim for older page documents, and no tests for them.
- M12 steps 3 to 5 (mina#2tm1, mina#1c6r, mina#gyz0) run on other branches. Do not touch `frontend/src/pages/*`, `frontend/src/features/app-shell/*`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/components/mobile-table-controls.tsx`, `internal/services/pages/defaults.go` or `frontend/tests/e2e/custom-pages.spec.ts`.
- Shared files take additions only:
  - `internal/services/pages/widgets.go`: two `widgetKinds` entries and one Markdown config decoder.
  - `internal/services/pages/placement.go`: the two names appended to `dashboardKinds`, or to whatever set names the Overview and custom kinds if b580 has restructured placement by rebase time.
  - `internal/services/pages/decode.go`: in `decodeSwitches`, the `show_header` entry is taken by every kind except `divider`. This one-token edit is the only non-additive change and was flagged to the PR owner; if the PR owner refuses it, stop and ask.
  - `api/openapi.yaml`: two `PageWidget` branches with their schemas and a Markdown config schema, and the two kinds appended to the Overview and custom list in the `PageDefinition` description.
  - `api/client-surfaces.yaml`: the two kinds appended to the `putPage` MCP description.
  - `frontend/src/models/page-definition.ts`: two lines in the widget union. `frontend/src/features/widget-host/widget-registry.ts`: two entries.
  - Steps 3 and 4 also edit the single-line `PageDefinition` and `putPage` descriptions. On rebase keep both sides' words.
- Generated Go, TypeScript, CLI and MCP outputs come only from `just openapi` and `just frontend-openapi`, rerun after every rebase.
- Markdown never renders raw HTML, runs a script or loads a remote resource. It renders through `markdown-to-jsx` (see Library), configured once in the Markdown widget: raw HTML, inline or block, shows as literal text; overrides name only standard lowercase elements; `evalUnserializableExpressions` stays off; nothing uses `dangerouslySetInnerHTML`.
- Tests follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Contracts go in a new `internal/apptest/runtime/layout_widgets_test.go`, the browser journey in a new `frontend/tests/e2e/layout-widgets.spec.ts`. No tests for injected, delayed or concurrent failures.
- Size is about 400 non-generated lines, excluding the lockfile and generated code. Past about 600, stop and tell the PR owner why.

## Contract

| Kind | `config` | Takes | Rejected on save |
| --- | --- | --- | --- |
| `markdown` | `{"text": "<Markdown>"}`: required, nonblank, stored as written | `width`, `show_header` | missing, blank or non-string `text`; any other config key; `show_add`, `fill`, `scope` |
| `divider` | `{}` | `width` | any config key; `show_header`, `show_add`, `fill`, `scope` |

- Overview and custom pages take both kinds any number of times, in any order and width, beside their other kinds. Other pages reject them with today's `is not allowed on page` message.
- Rejections reuse today's indexed messages: `is not supported by <kind>` for switches, `<kind> cannot take …` for a scope binding, `has no create command` for a header action naming one. The one new message is `widgets[i].config.text: must be nonblank Markdown text`.
- Neither kind edits, reads data, writes URL parameters or registers shortcuts. `primary_widget` keeps today's rule.

### Presentation

- A Markdown block draws through `WidgetFrame`. Its title comes from the widget id as the SQL widget's does, through one helper both kinds call (for example exported from `features/widget-frame`), so `show_header` shows or hides it and a hidden heading still names the section. The body is a white card with ink outline and pixel shadow holding prose, rendered from configuration with no skeleton.
  - It renders what the library supports by default, CommonMark plus GFM tables, strikethrough and task lists. A leading `---` is a rule, not front matter.
  - Raw HTML shows as written text.
  - An image shows its alt text and loads nothing, so opening a page fetches nothing remote.
  - Links keep the library's URL sanitizer. In-app paths (starting `/`, not `//`) render as React Router links, other URLs as native anchors, per the navigation link rules in `docs/webui-design.md`.
  - Markdown headings rank below the widget's `h2`: `#` renders as `h3`, `##` as `h4`, `###` as `h5`, and deeper levels as `h6`, so the page keeps one `h1`.
  - Long words wrap, and wide tables and code blocks scroll inside the card, so a narrow column never widens the page.
- A divider is a plain `<hr>` across its column on the ground, a separator to assistive technology, with no `WidgetFrame`, heading, section name or tab stop.
- The host's layout is unchanged: adjacent narrow and wide widgets share a row 2:3 from `xl` and stack below in definition order, so the header, the compact toolbar and tab order are unaffected.
- A new feature package, `frontend/src/features/layout-widgets`, owns both kinds and the Markdown dependency.

### Library

`markdown-to-jsx`, the latest 9.x pinned to an exact version, because its majors 8 and 9 shipped within a month of each other. Nothing in `frontend/package.json`, its lockfile or `go.mod` renders Markdown today.

- No dependencies. `react-markdown` is safe by default too, but pulls about 80 packages.
- It builds React elements, so no HTML string reaches the DOM. `marked` and `micromark` emit HTML strings that need `dangerouslySetInnerHTML`, and `marked` passes raw HTML through by default.
- It has a raw-HTML switch (`disableParsingRawHTML`, plus `ignoreHTMLBlocks` if HTML blocks still parse), a built-in sanitizer that drops `javascript:`, `vbscript:` and non-image `data:` URLs, and per-element overrides for headings, links and images (`disableFrontmatter` covers the leading rule).

### Decisions to review

State these in the PR description.

- The Markdown heading text comes from the widget id, as the SQL widget's does, so `show_header` is the only heading control and there is no `title` field.
- A divider rejects `show_header`, as #68 rejects `show_add` and `fill` on kinds without them, through the one-token `decodeSwitches` edit.
- Images show their alt text instead of loading.
- Demo data stays unchanged: the evidence page is saved through REST while `just ui-evidence` runs.

## Success Criteria

- [ ] Agents save Overview and custom pages holding `markdown` and `divider` widgets through REST, CLI and MCP, read them back as written, and get each Contract rejection by indexed field.
- [ ] The browser renders Markdown blocks and dividers per Presentation. Narrow and wide rows holding them stack in definition order below `xl`, with the header, the compact toolbar and focus order unchanged.
- [ ] `docs/frontend-architecture.md`, `docs/webui-design.md`, `docs/webui-theme-arcade-cabinet.md`, `PROJECT_STATE.md`, the OpenAPI and MCP descriptions and the package docs of every touched package describe the two kinds, and `just prose-fmt` has run.
- [ ] `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass on the rebased branch.
- [ ] A ready-for-review pull request carries a conventional-commit title, `UI impact: yes`, the decisions to review, the validation run and the screenshots from Task 3.
- [ ] The pull request is recorded on mina#2gca, which stays open; whoever started the implementer closes it after the pull request merges.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Save and serve the two kinds

Add the kinds, the Markdown decoder, the placement entries and the `show_header` exception, then the OpenAPI schemas and the `putPage` description, and regenerate.

- [ ] App tests in `layout_widgets_test.go`: an Overview override and a custom page holding multi-line Markdown with HTML-looking characters at narrow and wide widths, one with `show_header` false, beside a full-width divider, read back as written. Each rejection in the Contract table is asserted once by field.
- [ ] `internal/services/pages/PACKAGE.md` is updated through the `write-package-docs` skill.
- [ ] `just pre-commit`, `just test` and `just test-integration` pass.
- [ ] Commit as `feat(pages): accept Markdown text and divider widgets`.

### Task 2: Render the two kinds

Add the pinned dependency, the `layout-widgets` feature, the shared title helper, the model union lines and the registry entries.

- [ ] Docs: in `docs/frontend-architecture.md`, `show_header` and `WidgetFrame` cover every kind but `divider`, the kind-owner list names `layout-widgets`, and one rule says Markdown renders only through the Markdown widget's `markdown-to-jsx` setup with raw HTML off. `docs/webui-design.md` Custom pages describes both kinds' visible behavior. The theme's Component Notes cover the Markdown card (sans prose, headings bold and never uppercased since the text is the household's own, code in mono on `--band`, links underlined with the standard focus ring) and the divider (a 2px `--frame-muted` rule). `PROJECT_STATE.md` lists both kinds among the custom page widgets. Package docs for `layout-widgets` (new), `widget-frame` and `sql-widget` if the helper moves there, through `write-package-docs`.
- [ ] Browser journey in `layout-widgets.spec.ts`: save a custom page through the API with a narrow Markdown block (a `#` heading, emphasis, a list, an in-app link and raw `<b>` and `<script>` text) beside a wide `balances`, then a divider and a Markdown note with `show_header` false. At 1440x900: the id-derived heading shows, the Markdown `#` is a level-3 heading, the raw HTML reads as literal text, the divider's wrapper holds a separator, and the link opens Transactions with its filter. At 390x844: the page `h1` sits above the first block, the Markdown block sits above `balances`, the document has no horizontal overflow and the Navigation toolbar button shows. Delete the page at the end.
- [ ] `just frontend-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): render Markdown text and divider widgets`.

### Task 3: Proof and pull request

- [ ] Rebase onto `origin/main`, rerun `just openapi` and `just frontend-openapi`, and rerun the Success Criteria commands if the rebase changed anything.
- [ ] Serve `just ui-evidence` on a port other than 18083 and save a custom page such as `custom_household_notes` through REST: a narrow Markdown plan (heading, list, emphasis, an in-app link to filtered Transactions) beside a wide `flow_report` anchored at 2026-05-31, a divider, then a wide `balances` beside a narrow Markdown note with `show_header` false.
- [ ] Capture that page at 1440x900 and at 390x844 for the stacking, and attach both with one-line scenarios.
- [ ] Push the branch, open the pull request and record it on mina#2gca.
