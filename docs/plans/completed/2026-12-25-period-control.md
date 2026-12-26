# Plan: A period control that flow reports and browse tables follow (mina#01py, M18)

## Goal

Last milestone of the pages program, on the [lego pages design](2026-12-23-lego-pages.md). A page can hold a date-range control of its own: Month or Year plus a sliding window. Flow reports and read-only transaction tables follow it when their definition names it, so one window drives several charts and the list under them.

The model is the owner's: a control defines a variable, and a widget that supports the variable follows it. Two controls of one type are two independent variables. A widget that follows a control draws no inline control of its own for the same thing, and a widget that follows none keeps its own.

Two PRs, both after M13: PR 1 adds period controls and flow reports that follow them, and PR 2 adds browse tables that follow them. They build on the work under [Assumptions](#assumptions).

## What a household can build

### The real page: Spending review

- The control sits in the header band. Below it: the household flow report, a Food spending report, and a read-only table of Food transactions with its own search row. All three follow the control.
- It opens on the last 12 months.
- Drag the window to January–June 2025: both charts redraw for those six months and the table lists the Food transactions dated in them.
- Switch to Year: both charts go yearly for 2020–2025, because the window still ends where it was left, and the table covers the same years.
- The cards above each chart (this month, average, comparisons) always describe the current calendar, as on every flow report.
- The table lists whole transactions of every lifecycle, as Transactions does, through the window's last day. So it need not add up to the charts, which count only the reportable part of active transactions and stop at today.
- Searching in the table changes only the table, and it stays on Food. Nominal or Real on one report changes only that report.
- A reload returns to the 12 months. The table's own search stays, because the table is the page's primary and its search lives in the address.

### Two controls on one page

- A page may hold a "This year" control and a "Long run" control. Each chart or table names one of them, and moving one leaves the other's followers alone.
- When a page holds more than one, each needs its own title, so a person can tell them apart.

### On a page that shows one entity at a time

- The control belongs to the page, not to the entity. On a Tag page with a period control, the chosen window stays from one tag to the next, so every tag is read under the same window.
- Each report still starts fresh with its entity, as today, apart from the window: its Nominal or Real, breakdown and excluded contributors return to its configuration.

### Built-in pages

- No built-in definition changes. No built-in page has a control that drives more than one widget, so none uses this, and a report that follows no control keeps its own.
- One rule reaches built-in reports: [the trend and exclusions rule](#how-a-report-follows-the-window) below.

### Not built

- A control type other than the reports' date range. Search, filters and entity pickers stay with their own widgets.
- A follower other than a flow report and a `browse` transactions table. Both transaction preview styles, the full Transactions browser, account registers, the six management lists, balances, month pulse, SQL widgets and every other kind reject `reads` and keep their own date behavior. A SQL widget's query is its own text.
- The window in the address.
- A shared day jump: Go to day stays the full browser's own action.
- Where a page's one editor may sit (M15), page roles (M14), Status and Settings.

## Constraints

- Owner decisions; do not reopen them.
  - r:ewsc.r1 (B1): values that widgets of any kind read through an explicit reference, not a toolbar shared by tables of one kind.
  - r:rkqe.r1: the model under [Goal](#goal). A reload, or a link someone else opens, shows the saved starting window (5.1). After a change of grain a report shows its configured trend, or the usual one for that grain (5.4).
  - r:bb4z.r1: this scope.
    - One control type in this version, the reports' date range.
    - A report that follows a control has no Month/Year buttons or slider of its own, even as the only follower.
    - Pressing the Month or Year button already selected does nothing when the window is already that grain's usual length.
    - A page's author may link a read-only transactions list to the date range (2.2): it then shows the transactions dated in the window that also match its own filters, whole, so it need not add up to the charts.
  - r:pj51.r1: a block is configured by its own fields, and every connection is an explicit reference. Nothing depends on position, siblings, primary status or page id.
  - r:w058.r1 (G1, H1) and r:ewsc.r1 (D1): only the primary owns URL keys, a primary `browse` table included; every other widget keeps its state for the session.
  - r:phq2.r1: an id is never user text.
  - r:vr75.r1: Status and Settings are fixed system pages, out of scope.
- No users until the pages roadmap ends: no migration, no compatibility code for older page documents, PUTs or links, and no tests for them.
- No rule keyed by page id, position or primary status, no per-kind condition outside `widgetKinds`, no text derived from an id, no temporal comments.
- Generated code comes only from `just openapi` and `just frontend-openapi`.
- Tests follow `docs/TESTING.md` and its guides: Go app tests for the contract and every rejection, one browser journey on Spending review, nothing for injected, delayed or unrealistic failures.
- Package docs go through the `write-package-docs` skill. `docs/architecture.md`, `VISION.md` and `SCOPE.md` are not edited.
- Sizes are handwritten lines, generated code excluded, with lines moved unchanged counted apart. Re-estimate each PR against the merged work it builds on before starting.

### Assumptions

If any of these has landed differently when a PR starts, stop and report to the PR owner before writing code.

- **On `main`:**
  - `title` is an optional widget field outside `config`; a kind without a domain heading draws none without it, and `period_control` joins `markdown`, `sql` and `controls` there.
  - Each kind has one row in `widgetKinds`, with `takes` listing its optional envelope fields and `forms` holding rows by `config.form`; the form's row is resolved before the envelope is checked. M18 adds `reads` and `area` to `takes` where the [contract](#contract) says, and no other list of names.
  - Every configurable page admits read-only widgets, so every one admits a `period_control`.
  - The page types the frontend uses come from the generated client, so a new kind and a new envelope field need no hand-written model.
  - One page-instance key identifies the showing page and its entity. A control's window is never keyed by it.
- **mina#qwr4:** widget session state adds the definition's view to its key. Whether a widget's session follows the entity stays that widget's own rule.
- **M13:**
  - Part 2: a widget's session state in `store/widgets.ts` is kept per page and widget id and dropped on reload or when the widget's own entry in the definition changes in any field. `widget-url` gives the primary the address and every other widget session parameters, and its setter can change one control without touching other keys.
  - Part 4: a transactions widget says what it lists in a caption that stays when its heading is hidden.
  - Part 5: `transactions` has a read-only `browse` form that pages, takes `controls`, `fill`, `title` and scope bindings, and has no go to day. One function builds every form's request filter: the form's default lifecycles, then the binding joined outside the table's own filter. A filter is joined only when it parses on its own. One module owns every list operation, and one function decides what an entity chip does.
- **mina#sz1q:** a relative date on `initiated` resolves on the server's calendar, so a table's own filter can say `initiated<=+0d` and mean the server's today.

## Contract

### The control and its variable

- A control is a widget of its own kind. M18 adds one: `period_control`, the reports' date range.
- Each control defines exactly one variable, its window, and the variable is the control's: a follower names the control by widget id, as a table names its `controls` widget. There is no separate list or namespace of variables.
- Two controls on one page are two widgets, so two variables. Nothing ties them.
- A window is a run of calendar months or years: `grain`, `period_count` and optional `anchor_date`, the flow report's own three request fields with its limits and defaults, as [household flow reporting](../../household-flow-reporting.md#shared-configuration) states them. Without `anchor_date` the window ends in the current period and moves with the calendar.
- Its `config` holds the starting window: any of the three fields, an omitted one taking the report's default. `config: {}` is the last 12 months.
- A person changes the window only through the control. Agents set `config`.
- A control type is added only with a page that needs it, as its own kind with its own row in `widgetKinds`. No kind carries a type field, and nothing dispatches on one.

### The `period_control` widget

- It draws the Month/Year toggle and two-thumb window that a flow report draws today: the same component.
- It emits only the window. Choosing Month or Year sets that grain's default count and keeps the window's end, as the toggle does today, so Year after a window ending June 2025 is 2020–2025.
- It pins a window as the report's slider does today: once the end thumb has moved, the window carries an `anchor_date`, the current period included. Only a window that never moved its end follows the calendar.
- It takes `title`, `show_header`, `width` and `area`.
  - `title` is the control's label: its heading, and the name of its group of controls for assistive technology. Without a title the control draws no heading and the group is named "Period"; the widget names its own group then, because the frame names a section only from a heading. `show_header: false` hides the heading and keeps the name. No id supplies a name.
  - A page that holds more than one period control needs a `title` on each, and no two may be equal, so no two controls share a name.
  - `area: "header"` puts it in the header band's toolbar row; otherwise it sits in the page. It draws in place on every shell, phones included.
- The header band draws its `area: "header"` widgets in definition order under the ordinary width rules, as it draws two controls widgets today. A table's row and a period control may share it, on one row or more as their widths allow. On phones only a table's row and paging move to the Controls sheet; a period control stays where its `area` puts it, and the band keeps no empty row for what moved out.
- It takes no `scope`, `controls`, `reads`, `show_add` or `fill`.
- It is a read-only widget: every configurable page admits it, any number of times. Naming it `primary_widget` gives it nothing.

### `reads`

- A widget follows a control only when its definition says so, in its own field `reads: {"period": "<widget id>"}`, beside `scope` and `controls`. Nothing follows a control by being near it.
- It sits outside `config` because a `config` mirrors its request field for field and is sent whole; a binding is not a request field.
- `reads` is an optional envelope field. The `widgetKinds` rows of `flow_report` and of the `transactions` form `browse` list it in `takes`, and no other row does, so every other kind and form rejects it by the check that already rejects any field a row does not take. No second list of followers exists.
- One decoder checks its shape and that it names a period control on the page. Any number of followers may name one control, unlike a `controls` widget, which one table names.

| Kind | What the window does | Its own control for it | May not set |
| --- | --- | --- | --- |
| `flow_report` | Sent as the request's `grain`, `period_count` and `anchor_date`, all three replaced together. | The Month/Year toggle and window are not drawn. The rest of its chart deck stays. | `config.grain`, `config.period_count`, `config.anchor_date` |
| `transactions`, form `browse` | Narrows the request to transactions whose `initiated` date lies from the window's first day through its last. | None exists: a browse table has no go to day, and following a control gives it none. | nothing |

- No backend change to reads. `GET /api/overview/flow`, the Category and Tag overview reads and `GET /api/transactions` already take these parameters, so the server applies every window and filter.
- A widget may combine `scope` and `reads`: a report bound to a Tag page's entity may follow that page's control.
- A report or table that names no control keeps its own controls.

### Where the window lives

- The window is the control widget's own session state, held as a flow report holds its window today: in `store/widgets.ts` by page id, the definition's view once mina#qwr4 adds it, and widget id. The entity the page shows never enters the key.
- It starts from `config`, is kept while the app stays open, and returns to `config` on reload or when the control's own entry in the definition changes. The starting window is resolved from the definition, so a follower that renders before its control reads the same one.
- The control binds no entity, so the window is kept whatever entity the page shows: on a Tag page it stays from one tag to the next. The page frame remounting with its page instance leaves it, because it lives in the store.
- A follower reads the window through one store accessor under that key. It keeps no copy.
- A follower bound to an entity starts a new session with each entity, by its own rule, and reads the window as it then is. A follower bound to none keeps its session.
- The window is never read from or written to the address, and a change adds no history entry.
- A fresh load opens the page with every control at its `config`. An in-app link or palette jump to a page already visited in this session finds the window last chosen.
- Widgets' own state is untouched. The primary owns the bare URL keys, a primary `browse` table included, and every other widget keeps its state for the session.

### The window a follower reads

- A follower reads the window resolved to its periods: the grain, the count and the period the window ends in. A window with an `anchor_date` ends in that date's period. One without ends in the current period, and which period is current is the server's: the one that holds the `end_date` of the accounting-history range read, which is the server's local today as of the last successful read.
- That read is one snapshot the control and all its followers share, so they cannot disagree on which month is current. The browser's own date never decides it.
- A follower of a window without an anchor sends no request until that read has succeeded. Until then it shows its loading state, and after a failed first read that read's error with Retry in place of its content. A failed repeat keeps the period it has. A window with an anchor waits for nothing.
- The history's start never narrows a window. It bounds only what the slider offers.
- When a repeat of the read moves the current period on, a window without an anchor has changed, and its followers treat that as any other change of the window.

### The control's bounds

- The control has no report result to draw from. Its bounds come from the accounting-history range read, which a report's own window control already makes; that read becomes the one shared snapshot.
- The slider behaves as the report's does today, which is the same component:
  - The selected end is the period that holds the anchor, or the current period when the window has none. The start follows from the count.
  - The slider covers the history, the selected window and at least the smallest window the grain allows. A short or empty history never shortens the configured window.
  - Moving only the start keeps an omitted anchor. Committing a changed end pins it, the current period included.
  - The limits and defaults are the report's: 6 to 24 months with 12 by default, 3 years or more with 6 by default.
- The control draws its window once that read has succeeded. A failed first read shows its error with Retry; a failed repeat keeps the bounds it has and offers Retry.
- The read is repeated on mount, after a transaction save and when the browser sees a new local month, as the report's own read is today. A window change repeats nothing, and no timer is added.

### How a report follows the window

- A report's authored `config` and its session identity do not change when the window changes. A session belongs to its configuration, its entity and the control it names, so rewiring `reads` starts a new one.
- What a following report asks for and what it shows are kept apart.
  - It asks for the window. Every request it sends carries the control's resolved window as it then is, with the report's own session choices: `grain`, `period_count`, and as `anchor_date` the first day of the window's last period, which is what a report's own slider sends for a pinned window. For the current period the server returns what it returns for an omitted anchor, cut at today (`internal/services/dataaggregates/household_flow.go`). The report keeps no copy of the window, and nothing else can set it.
  - It shows the last result the server accepted, which may lag: the chart stays on screen while the next one loads, and its axis names the periods it holds.
- Every change of the window reaches the report the same way, as one selection change through its own controller, by the operation its own toggle and slider use: a person's change, the current period moving on, and the window's return to `config` when a saved definition changes it. Older requests are superseded, and a late response never lands in a session that has been replaced.
- On failure the report keeps its last result with its error. The chart on screen keeps the request that produced it, so its axis always describes the window it was read under. While that is not the control's window, loading or failed, its contributor checklist is disabled, as it is today while a change is pending: its contributors are another window's ranking.
- Retry, mutation refresh and the stale-response check all use the selection as it then is, after `reads` is rewired and after a change that failed before any result arrived too, so none brings back a window the control no longer shows.
- So the selection a report last asked for is held apart from the result it last accepted, with the exclusions and trend that selection carries. Initial load, a selection change, Retry and mutation refresh all build their request from it. On main, refresh rebuilds from the accepted controls and the loaded keys, which after a failed change would reread the old window, and a read that failed with no result is not among the loaded keys (`use-household-flow-widget.ts`, `store/widgets.ts`).
- A change of the window, in grain, count or last period, clears the report's contributor exclusions, a resize from the left included: [household flow reporting](../../household-flow-reporting.md#shared-configuration) says a new range is a new ranked universe. Nothing else the control does clears them.
  - The report's existing resets stay: a refetch whose result has another anchor period or inflation disclosure is a new ranked universe too (`flow-report-refetch.ts`).
  - Authored exclusions apply when a session starts, on first load and after a reload. Retry and refresh keep the choices then current.
- Choosing Month or Year sets that grain's default count. When that leaves the window as it was, nothing changed, so nothing is cleared. This holds for a report's own toggle too, which today clears exclusions on that press.
- On a change of grain a report's trend becomes what its configuration gives for the new grain: its `trend` when set, else that grain's default. A same-grain change keeps the trend chosen, and choosing the grain already shown is not a change of grain. This is the rule the server applies to a configuration, and it holds for a following report and for a report's own Month/Year toggle alike.
- A report that follows no control keeps its own toggle and slider, under the same two rules: a window change clears exclusions, and a change of grain sets the trend.

### How a browse table follows the window

- Only the `browse` form follows. It is the read-only, paged transactions table; both preview styles and the full browser reject `reads`.
- The window applies to `initiated`, the transaction's own date: the first day of the window's first month or year through the last day of its last. The browser turns the resolved window into those two dates by calendar arithmetic only.
- The window has no cutoff at today. A following table lists the transactions saved with a later date inside the window, under the ordinary browse rule for lifecycles, and asks for no recurring projections.
- The one request builder applies, in order, the form's ordinary lifecycle default, the binding when the table has one, both `initiated` bounds, and the table's own filter when it has one, grouped once: `<scope term> and initiated>=<first> and initiated<=<last> and (<filter>)`. The window is never an editable filter row and never one of the table's list values: the table never prefills, writes or clears it, and Clear on its filter bar leaves it. Search and classes keep their ordinary meaning.
- The table's own filter still applies inside the window, and may name `initiated` itself. A page that wants no row dated after today, as its charts have none, sets `initiated<=+0d` as the table's configured filter.
  - A configured filter is a starting value: a list key in the address or Clear replaces it. What must hold whatever the address says belongs in a `scope` binding.
- The filter language's limits apply to the whole composed expression, the window's two terms included. One that exceeds them shows the table's ordinary request error. No restriction is dropped or rewritten to make it fit.
- The table's caption shows the window's first and last dates, beside the bound entity when it has one. The caption always describes the rows on screen, and it stays when `show_header: false` hides the heading, as a transactions widget's caption does. It is text: no filter row, no link and no go to day.
- A table never shows or publishes rows of another window. When the window changes it shows its loading state unless it already holds rows for the new request. A failed read keeps rows already held for that same request beside the error and Retry, and otherwise shows the error without rows. Search, sort and paging inside one window keep the rows on screen while they load, as on any browse table.
- A change of a window that was already resolved, a person's committed change or the current period moving on, returns each following table to page one before it asks for the new rows. A drag in progress, a press or a refresh that leaves the resolved window as it was, mount, reload and the first resolution of the dates leave the page alone.
  - It is an ordinary write of `page` through the table's own setter in the list-state module, with no history rule of its own. A primary already on page one writes nothing. Otherwise it writes `page` alone, keeping its other list values, scope keys and fragment, by history replace; with a detail open it rewrites the entry behind the panel as every primary list write does, so Back closes the panel onto page one of the new window. A secondary changes only its session page.
  - The window itself adds no history entry, and an entry behind the current one keeps the list parameters it had.
- An entity chip follows M13 part 5's one rule. Where it opens Transactions, for a table without a filter bar, the link also carries the window as its two dates, as they were when the link was drawn: page one with the table's search, classes and filter, its bound entity, the chip's entity and the two bounds. It never carries the control's id, grain or session state. The filter model shows what it can as editable chips, ordinarily the two bounds as one date-range chip, and the rest as an Advanced filter.
- Rewiring `reads` changes the table's own entry in the definition. A secondary table then starts again from its configuration; a primary keeps the list parameters in its address. A change to the control's `config` alone leaves the table's own list choices, apart from the return to page one.
- It publishes the rows it displays for Entry's Recent rows, as every transactions widget does.

### Who draws what

- A window's control is drawn by its `period_control` widget and nowhere else.
- A report that follows no control owns its window and draws that control inside its chart, as today. For any one window there is one control and one owner.
- A table's search and filter row is drawn by that table, in the `controls` widget it names.

### The `controls` kind and field

- Unchanged: the kind, the field `controls: "<widget id>"`, one table per controls widget, and that a table without `controls` has no row but still follows its configuration and its own URL or session state.
- A `controls` widget places one table's own row and holds no state. A `period_control` owns a window that several widgets may read. A page may hold both, as Spending review does.

### Save rejections

Each names its indexed field. The same decoder checks a page on read.

- `widgets[c].config.<field>`: whatever the flow report rejects for `grain`, `period_count` or `anchor_date`, through `dataaggregates.CheckConfiguration`. A future `anchor_date` is rejected on save only, by the check that today covers a flow report's saved anchor.
- `widgets[c].title`: missing when the page holds more than one period control, or equal to another's.
- `widgets[c]`: a period control that no widget follows.
- `widgets[c].scope`, `.controls`, `.reads`, `.show_add`, `.fill`: not supported by `period_control`.
- `widgets[i].reads`: on a kind or form whose row does not take it, empty, or holding a key other than `period`.
- `widgets[i].reads.period`: names no period control on the page.
- `widgets[i].config.<field>`: a field the control supplies to a report. Presence is enough.
- `widgets[i].area`: on a kind whose row does not take it; `controls` and `period_control` do.
- Controls name no stored entity, so they add no reference notices.

## The real page

```json
{
  "id": "custom_spending_review",
  "title": "Spending review",
  "header": {"help": "Household flow, Food spend and Food transactions under one review window."},
  "primary_widget": "lines",
  "widgets": [
    {"id": "review", "kind": "period_control", "area": "header", "title": "Review window", "config": {"grain": "month", "period_count": 12}},
    {"id": "household", "kind": "flow_report", "title": "Household flow", "reads": {"period": "review"}, "config": {}},
    {"id": "food", "kind": "flow_report", "title": "Food spend", "reads": {"period": "review"}, "config": {"include_category_path": ["Food"], "economic_intent": "expense"}},
    {"id": "lines_row", "kind": "controls", "config": {}},
    {"id": "lines", "kind": "transactions", "title": "Food transactions", "controls": "lines_row", "reads": {"period": "review"}, "scope": {"source": "fixed", "entity_kind": "category", "scope_kind": "group", "path": "Food"}, "config": {"form": "browse"}}
  ]
}
```

- The table is held to Food by its `scope`, which every request carries. Its `config` sets no list value, so opening the page writes nothing to the address.

The example assumes the server's date is in December 2026, history reaches back past 2020, the linked search has a second page, and the inflation index is loaded, so Real is offered.

| When | Review window control | The two charts | Food transactions | Address |
| --- | --- | --- | --- | --- |
| Fresh load, no query | Month, Jan 26 – Dec 26 | Each charts those 12 months from its configuration. The cards show the current calendar, here and in every row. | Food transactions dated 1 Jan through 31 Dec 2026, page one. | no query |
| The window is dragged to Jan–Jun 2025 | Jan 25 – Jun 25, 6 mo | Both keep their chart on screen, then show those six months. Each clears its contributor exclusions and keeps its Nominal or Real, breakdown, series count and trend. | Food transactions dated 1 Jan to 30 Jun 2025, on page one. Its search and filter stay. | unchanged; a `page` past one is replaced by one, with no history entry |
| Year is then chosen | Year, 2020 – 2025: the window still ends in 2025 | Both show 2020–2025 yearly, each with its configured trend or the yearly default. | Food transactions dated 2020 through 2025, on page one. | as in the row above |
| "costco" is typed in the table's row | unchanged | unchanged | Food transactions matching "costco" inside the window. | gains `q=costco` and `page=1` |
| Real is chosen on Food spend | unchanged | Only Food spend reloads. | unchanged | unchanged |
| Reload | back to its `config` | The starting window and their configuration. | Food, "costco" from the address, inside the starting window. | unchanged |
| Fresh load of a link with `?q=costco&page=2` | its `config` | The starting window and their configuration. | Food, "costco", page two, inside the starting window. | as linked |
| In-app return in the same session, from the palette or a Markdown link | the window last chosen | That window. A report's own choices follow the existing session rule. | Food, with whatever list keys the address then carries, inside that window. | as navigated |

- Were `lines` not the primary: it would ignore `q` and `page` in a link, keep its own search and page for the session, an in-app return included, and go back to its configuration on reload. The window would reach it the same way.
- With a second control: add `{"id": "long_run", "kind": "period_control", "area": "header", "title": "Long run", "config": {"grain": "year", "period_count": 10}}` and a third report with `"reads": {"period": "long_run"}`. Moving "Long run" reloads only that report; moving "Review window" reloads only the other three followers.

## Cross-widget state

| State | Crosses widgets | How |
| --- | --- | --- |
| A control's window | Yes, the only crossing | The control writes it. A widget reads only the control its `reads` names, through one store accessor keyed by page id, the definition's view and that control's widget id. |
| Day jump, Edit mode and selection | No | They belong to the full browser, which follows no control. |
| Checks before a change | No | Nothing vetoes a window change. Each follower reloads on its own. |
| `/`, Clear search, focus return | No | No search variable exists, so each table's row stays its own. The period control is an ordinary control inside its widget. |
| Paging, contributor selection, trend | No | Each follower changes its own when its window changes, by the rules above. |
| Loading, errors and Retry | No | Each follower shows its own. The control never waits on a follower. |
| Mutation refresh | No | Unchanged: every loaded widget reloads its current request. |

- The accounting-history range is a fetched snapshot shared by request, like any shared read. It is not widget state.
- There is no callback registry. The host gives each widget its `reads`, as it gives a table its controls widget.
- Nothing is worked out from position, primary status or what else is on the page.

## Built-in changes

- No built-in definition changes, and none holds a `period_control` widget.
- The Overview, Category and Tag reports keep their window control, drawn where and how it is today. Its code moves so the report and `period_control` share one component.

## Work

### PR 1: Flow reports follow a period control

Starts after M13 merges. Its page does not hold the `browse` table. If its new or rewritten lines head past about 1,200, stop and tell the PR owner.

| Part | New or rewritten | Moved unchanged |
| --- | --- | --- |
| `internal/services/pages`: the kind, `reads`, the whole-page checks, the save-only anchor check at its indexed field, `PACKAGE.md` | 165 | 0 |
| `api/openapi.yaml` and the `pages put` text in `api/client-surfaces.yaml` | 90 | 0 |
| Go app tests | 105 | 0 |
| Frontend: a `period-control` feature with the kind, its session window in `store/widgets.ts`, the accessor that gives a follower the resolved window, the host's `reads` context and the registry | 190 | 0 |
| Frontend: the window control, its period helpers and its history read leave `flow-report.tsx`; the control takes a plain window and the read becomes one shared snapshot | 90 | 240 |
| Frontend: `flow_report` follows the window by the [rules above](#how-a-report-follows-the-window): the selection it asked for held apart from the result it accepted, through initial load, a change, Retry and refresh; the wait for the current period; no window control of its own; the trend and exclusions rules in its own toggle | 260 | 0 |
| One browser journey | 70 | 0 |
| Docs: `docs/frontend-architecture.md`, `docs/webui-design.md`, the control, trend and exclusions sentences in `docs/household-flow-reporting.md`, package docs, one clause in `PROJECT_STATE.md` | 50 | 0 |
| Total | 1,020 | 240 |

- [ ] The first commit only moves the window control and its history read, with no change in behavior.
- [ ] The pages contract accepts and rejects exactly the [contract](#contract) for `period_control` and for `reads` on `flow_report`, and every built-in default still round-trips.
- [ ] Go app tests in one new file: a custom page and a Tag page each round-trip with a control their reports follow, a page with two controls followed by different reports round-trips, and one row per rejection above that applies.
- [ ] A report that follows a control goes through its existing controller, refresh and stale-response paths, with refresh and Retry built from the selection it asked for. No second request path is added, and a report that follows none behaves as on main apart from the trend and exclusions rules.
- [ ] One browser journey, `frontend/tests/e2e/period-control.spec.ts`, on Spending review without `lines`, `lines_row` and `primary_widget`, and with a `help` that names no table. Moving the final thumb back one month shows an 11-period window in both charts; choosing Year shows both yearly; the address gains no query; a reload returns both to 12 months. API setup stays separate from the visible checks.
- [ ] Existing browser specs pass unchanged, the Overview and Category report journeys included.
- [ ] Manual checks recorded in the PR:
  - The Overview report's window still drags and steps by keyboard and clears its exclusions.
  - On Overview, with a trend picked by hand and a contributor excluded: pressing the grain already shown at its usual length changes nothing, and pressing it after a resize restores the length, clears the exclusion and keeps the trend.
  - On Spending review, excluding a contributor and then shortening the window from the left clears the exclusion.
  - Saving a transaction after a window change refreshes both charts at the chosen window.
  - Back after a window change leaves the page.
  - A report saved with a `trend` keeps it across Month, Year and Month again, with its own toggle and under a control.
  - On a Tag page with a period control, the chosen window stays from one tag to another.
  - With the second control added, moving one control reloads only the reports that name it.
  - A page with a table's row and a period control both in the header band draws both, and at 390x844 the row opens in the Controls sheet while the period control stays in the band with no empty row.
  - With the browser set offline, a window change leaves each earlier chart with its error. Back online, Retry on one report and a saved transaction each load the window the control shows.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass, each run as its own command.
- [ ] `UI impact: yes`, with 1440x900 screenshots from `just ui-evidence <free port>`: Overview and a Category page compared with main; Spending review's reports at the starting window and at Jan–Jun 2025. The demo history starts six months before its pinned anchor date, so first add one Food spend dated January 2025 through the evidence server's REST API; it is evidence, never committed.
- [ ] One ready pull request, `feat(pages): let flow reports follow a period control`. Return its URL to the PR owner, who records it on mina#01py.

### PR 2: Browse tables follow a period control

Starts after PR 1 merges. If its new or rewritten lines head past about 450, stop and tell the PR owner.

| Part | New or rewritten | Moved unchanged |
| --- | --- | --- |
| `internal/services/pages` and contract text: the `browse` form takes `reads` | 20 | 0 |
| Go app tests | 30 | 0 |
| `frontend/src/features/ledger` and one pure date helper: the window's two dates in the one request builder, the wait for the dates, page one on a window change through the list-state module, the dates in the caption | 160 | 0 |
| `frontend/src/models/transaction-filters.ts` and the one chip function: the two bounds in a chip's link | 45 | 0 |
| The journey extended to the whole real page | 50 | 0 |
| Docs, and one clause in `PROJECT_STATE.md` | 25 | 0 |
| Total | 330 | 0 |

- [ ] The contract accepts `reads` on a `browse` table and rejects it on a preview and on the full browser.
- [ ] The journey now saves the whole page, with three spends set up through the API: a Food spend named "costco" dated in the server's current month, another dated in the month before, and a Food spend with another name dated in the month before. Moving the final thumb back one month removes the current month's row. Typing "costco" in the table's row removes only the other-named row and puts `q` in the address, and both charts still show the 11-period window. A reload brings the current month's row back and keeps the search. Year is exercised apart from that sequence, in the same journey.
- [ ] Manual checks recorded in the PR:
  - A fresh link with a search that has more than 50 matches and `page=2` opens on that search and page, still Food, inside the starting window.
  - Open the page directly on `page=2` with no detail open: a window change shows page one, and Back leaves the page rather than returning to page two.
  - On page two with a row's detail open, a window change keeps the panel, and Back closes it onto page one of the new window.
  - On page two, pressing the grain already shown at its usual length leaves the table on page two.
  - On a copy of the page with a second following table that is not the primary, with the primary on page one and the second table on page two, a window change returns the second table to page one and the address does not change.
  - Typing in the table's row sends no flow report request.
  - A window change shows the table's loading state and then the new rows, never the earlier window's rows under the new dates.
  - A Food spend dated later than today inside the window shows in the table and not in the charts; use Year when the month has no later day. On a copy whose table sets `initiated<=+0d` as its configured filter, opened at its bare address, it shows in neither.
  - On a copy of the page without `lines_row` and without `controls` on the table, a chip opens Transactions with Food, the window's two dates and that entity.
  - With `show_header: false` on the table, its caption still shows the window's dates.
  - The entry modal's RECENT rows, at most 12, come from the table's current page.
- [ ] The same seven commands pass.
- [ ] `UI impact: yes`, with 1440x900 screenshots of Spending review at its starting window, at Jan–Jun 2025 with the January 2025 spend as the boundary row, and with a search in the table.
- [ ] One ready pull request, `feat(pages): let browse tables follow a period control`. Return its URL to the PR owner.
- [ ] When the PR owner calls for it after both converge, move this plan to `docs/plans/completed/` in a doc-only commit, and in that commit point its links at their new relative paths and repoint the links to it in the plans still under `docs/plans/`.

## Risks

- **Report session code is intricate.** It guards stale responses, exclusions and refresh. The window must travel the report's own selection path, and the existing report journeys plus the manual exclusion checks are the regression proof.
- **Moving the window control touches every built-in report.** Mitigated by a first commit that only moves it, with screenshots against main.
- **A failed report lags.** It keeps its last chart, whose axis names its periods, and shows its error with Retry while the control and the other followers show the new window.
- **A follower of a window without an anchor waits for the history read.** It is one small read the control needs anyway, shared by the page.
- **A link's `page` after a fresh load.** The window returns to its starting value while the address keeps `page`, so the number may point past the end, as any stale `page` in a link does today.
- **A list and its charts differ.** The table lists whole transactions of every lifecycle through the window's last day; the charts count the reportable part of active ones through today. The plan states it and gives the filter that aligns the dates.
- **Sizes rest on unmerged work.** The report's controller is the least certain part.
