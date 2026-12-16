# Plan: Agent-arranged pages of widgets

## Goal

Mina's screens become pages of widgets. Mina ships the widgets and a default definition of each page; a household's agent rearranges pages, navigation and the default page through CLI or MCP; the browser shows whatever is there. With nothing stored, Mina looks and behaves as it did before this plan.

- **Widget**: a self-contained block that loads and draws itself, given a kind and that kind's configuration.
- **Page**: a named, ordered list of widgets with coarse size hints.
- **Shell settings**: the navigation layout and the default-page policy.

## Constraints

- Tasks 1–5 are pure refactors: no stored data, no migration, no REST, CLI or MCP change, and no change in what any screen shows or does.
- Customization is authored only through REST, CLI and MCP. The browser gets no page, widget or navigation editor; every control a screen had before this plan keeps working.
- A stored page with a built-in page's identity replaces that whole page and freezes it: Mina's later changes to that page's default do not arrive until the stored page is deleted. Deleting a stored page restores Mina's default.
- Status and Settings stay fixed screens outside the page system and stay reachable whatever the navigation says. Transaction entry, editors, the command palette and detail panels stay shell overlays. The featured-balances strip stays shell content.
- Widget configuration is plain data, typed in `api/openapi.yaml` and validated by the server on write. The MCP generator rejects OpenAPI discriminators, so the widget-kind union must not need one.
- Stored pages are household config in a feature-owned table, per `docs/settings-architecture.md`, and are protected from loss and corruption like other accounting data.
- The flow-report widget's configuration is the flow report's own configuration (`docs/household-flow-reporting.md`), whole: every field the report accepts, inflation adjustment and base period included, is a widget field.
- The URL wins and clearing sticks: configuration supplies defaults, explicit URL state overrides them, a filter the person cleared is not re-applied from configuration, existing deep links keep their meaning, Back and Forward work, and each widget on a page keeps its own state.
- A widget whose configuration or query fails shows its error in place; the rest of the page loads.
- Mina computes and the browser draws. The browser never sends SQL.
- The repository owner approved the governing-document wording quoted in Tasks 6 and 8. Apply it exactly, in the task that names it, and change nothing else in `docs/architecture.md`, `docs/compatibility.md`, `VISION.md` or `SCOPE.md`.
- Out of scope: agent-supplied HTML, JavaScript or CSS; theming; configurable actions that change data; an agent or chat inside Mina; a forecasting engine; alerts and scheduled reports; per-person or per-device profiles; SQL displays beyond table and trend; shared page parameters such as a period picker.

## Success Criteria

- [ ] Every routed screen except Status and Settings renders from a page definition, and a database with no stored pages looks and behaves as it did before this plan.
- [ ] Using only CLI or MCP, an agent can read any page including Mina's default, override a built-in page, create and delete a custom page, arrange navigation and set the default page.
- [ ] The motivating case works end to end: Overview holds only a flow report of ten named series over six months for a category subset, Accounts opens on owned and party accounts with non-zero balances, and deleting both stored pages restores Mina's.
- [ ] A SQL widget shows a query as a table or a trend, and a broken query shows its error in place.
- [ ] The governing documents carry the approved wording.
- [ ] Each task's pull requests pass `just pre-commit` and `just test`, plus `just test-integration` and `just test-frontend-e2e` where `AGENTS.md` requires them.
- [ ] When the last task's pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

Each task is a milestone that ends in a demo. It starts with its own plan in `docs/plans/`, lands as one or more pull requests, and is ticked here when its demo passes. Evidence screenshots of report widgets set an explicit anchor date, because `just ui-evidence` pins demo data to a fixed date while reports follow the clock.

A refactor task (1–5) is proven the same way each time:

- The screen looks and behaves as before: before-and-after screenshots match and the frontend end-to-end suite passes with no change to what it asserts.
- The screen renders from one page definition held as data in the frontend. The pull request shows a screenshot of the uncommitted variant its task names, proving the configuration drives the screen.

### Task 1: Overview is a page of widgets

Build the widget host and the page definition, and express Overview as four widgets: flow report, balances, month pulse, and the Transactions widget in preview form for recent activity. This task's plan fixes the widget contract for every later task: kind plus configuration, per-widget state, errors in place, and the URL rules in Constraints. Design the definition's shape for Task 6, which stores it and serves it over REST.

- [x] Overview passes the refactor proof; variant: only the flow report, six months, ten named series.
- [x] `docs/frontend-architecture.md` states the page and widget contract and where widgets and page definitions live.

### Task 2: Accounts is a page of widgets

Express the Accounts screen as one account-list widget configured by account types, non-zero balances, hidden accounts and search. The screen's URL marks "all types" and "show zero balances" by an absent parameter; the widget must be able to express a cleared filter explicitly without changing what existing links mean.

- [x] Accounts passes the refactor proof; variant: owned and party accounts with non-zero balances.
- [x] In that variant, clearing the non-zero filter in the browser shows zero-balance accounts and survives reload, Back and Forward.

### Task 3: Transactions is a page of widgets

Express the Transactions screen as the Transactions widget in full form, configured by a default filter and sort; it is the same kind as Task 1's preview form. The full form owns URL state, a detail panel and edit mode, so this task's plan decides whether a page may hold more than one. The shell and command palette keep restoring the last Transactions search.

- [x] Transactions passes the refactor proof, editing included; variant: opens on uncategorized transactions from the last 30 days.

### Task 4: The list screens are pages of widgets

Express Recurring, Categories, Tags, Members and Templates as one list widget each, configured by that screen's existing filters.

- [ ] All five screens pass the refactor proof; variant: one of them opened with a non-default filter.

### Task 5: Detail pages are pages of widgets

Express the pages opened for one entity as page definitions that take the entity from the route. This task may split by entity type.

- Account and account group: a summary widget and a register widget, opened for an account or a group path.
- Category and Tag, leaf and group: the flow-report widget and the Transactions widget in preview form, opened for an entity or a path.
- Member: the Transactions widget, opened for a member.

Evidence:

- [x] Every detail page passes the refactor proof; variant: one detail page with a reordered or reconfigured widget.
- [x] No routed screen other than Status and Settings renders outside a page definition.

### Task 6: Pages are stored, read and written through CLI and MCP

Add page storage and the REST operations, with CLI and MCP entries, to list pages, read a page (Mina's default when none is stored), store an override, create or replace a custom page, and delete a stored page. Every widget kind's configuration is validated on write. Until Task 7, custom pages appear in the sidebar after Mina's entries in name order. This task may split: the page store with Overview's widget kinds first, the remaining kinds after.

- Stored configuration may hold group paths, such as a Transactions filter on a category group or a flow report scoped to a group. This task's plan defines rename and dangling behavior under `docs/hierarchy-semantics.md`; a reference that no longer resolves shows a notice in place.
- A stored flow-report widget that omits the inflation base period keeps following the latest published month; a stored base period pins it.

Apply this wording:

- `docs/settings-architecture.md`: replace "Favorites and preferred reports: household config; every replica should show the same ones." with "Pages, navigation, and the default page: household config; an agent authors them and every replica should show the same ones."
- `docs/settings-architecture.md`: replace "Theme, table density, default landing screen, drafts: browser-local." with "Theme, table density, the last open location, drafts: browser-local."
- `docs/settings-architecture.md`: replace "Transaction templates, recurring definitions, budgets: tables." with "Transaction templates, recurring definitions, budgets, pages: tables."
- `docs/hierarchy-semantics.md`: replace the sentence beginning "Two sanctioned exceptions reference group paths by FQN string" with "Three sanctioned exceptions reference group paths by FQN string instead of referencing a leaf row: `budget.category_fqn`, page widget configuration, and a possible future featured-groups table."
- `docs/hierarchy-semantics.md`: replace "Groups have no identity, so nothing outside the sanctioned FQN-string exception tables may durably reference a group." with "Groups have no identity, so nothing outside the sanctioned FQN-string exceptions may durably reference a group."

Evidence:

- [ ] The CLI prints Mina's Overview definition. An agent stores an Overview holding only the flow report at ten named series over six months; a reload shows it; deleting it restores Mina's Overview.
- [ ] An agent overrides Accounts to owned and party accounts with non-zero balances. Clearing that filter in the browser sticks across reload, Back and Forward, and the frontend end-to-end suite covers it.
- [ ] A custom page showing the flow report beside uncategorized transactions from the last 30 days appears in the sidebar and disappears when deleted.
- [ ] An invalid configuration is rejected on write with an error naming the field. A stored widget that no longer resolves shows its error in place while the rest of the page loads.
- [ ] Full database validation covers stored pages and the entities they reference.
- [ ] `docs/webui-design.md` describes Overview's composition as Mina's default page definition, and `PROJECT_STATE.md` records stored pages.

### Task 7: Navigation and the default page are shell settings

Store the navigation layout and the default-page policy as household config, one document each, written through the shell's own operations because they refer to pages. The navigation layout orders entries, adds separators, places custom pages, hides entries and switches the featured-balances strip off. The default page is a named page or the last open location, which stays browser-local. An absent document means Mina's navigation and Overview as the default page.

- [x] An agent reorders the sidebar, adds a separator, puts a custom page first, and hides Templates and the featured-balances strip; deleting the document restores Mina's navigation.
- [x] An agent sets the default page to a custom page, then to the last open location; opening Mina lands accordingly.
- [x] A deleted page leaves an inline error in its navigation slot. A missing named landing opens Overview, or Transactions if Overview is hidden. A missing last location opens Overview.
- [x] `docs/webui-design.md` describes the fixed navigation and featured-balances strip as Mina's default configuration.

### Task 8: The SQL widget shows a query as a table or a trend

Add one widget kind: a query plus a display, either table (columns as returned) or trend (first column is the period, the others are series). The server runs the query read-only; the browser asks for a stored widget's data. Through CLI and MCP an agent can run a query to see its rows or its error before saving it. Queries read the accounting schema directly and may break when it changes.

- Execution must be cancellable, bounded in runtime and result size, and limited in concurrency so that ordinary requests keep working while widgets run. This task's plan picks the read-only mechanism and verifies it on the embedded DuckDB engine through the Go driver.

Apply this wording:

- `docs/architecture.md`: replace "User-provided values in SQL must use parameter binding." with "User-provided values in SQL must use parameter binding. The only user-provided SQL text is a SQL widget query, which runs read-only."
- `docs/architecture.md`: replace "Dynamic filters, sort keys, and field names must come from typed allowlists." with "Dynamic filters, sort keys, and field names must come from typed allowlists; SQL widget queries are the one exception."
- `docs/compatibility.md`: add directly after the bullet beginning "Household config is accounting data.": "SQL widget query execution is not compatibility-guaranteed: accounting-schema changes may make a query fail or change its results. Stored definitions remain protected against loss or corruption."
- `docs/compatibility.md`: append to the bullet beginning "Compatibility review checks backend changes": "SQL widget query execution is excluded, as stated above."

Evidence:

- [ ] An agent builds a page with a category table that reclassifies categories in SQL and a monthly trend with a forecast line computed from history.
- [ ] A query that writes is refused. A broken query shows its error in the widget while the rest of the page loads, and the agent repairs it through CLI or MCP.
- [ ] A slow query is cancelled at its bound and other screens stay responsive while it runs.
- [ ] `PROJECT_STATE.md` records the SQL widget.

### Task 9: The flow-report widget covers a category subset

Add a flow-report scope that selects Category leaves and groups and excludes others, so the top line, breakdown and trend all describe the subset. `docs/household-flow-reporting.md` owns its semantics. This task needs only Task 6 and may move directly after it.

- [ ] An agent stores an Overview whose flow report shows expenses excluding mortgage; the top line, breakdown and trend agree with the same subset computed from transactions.
- [ ] A selected category that was renamed, moved or deleted behaves as `docs/hierarchy-semantics.md` and Task 6 define, with a notice in place when it no longer resolves.
- [ ] `docs/household-flow-reporting.md` and `PROJECT_STATE.md` describe the scope.
