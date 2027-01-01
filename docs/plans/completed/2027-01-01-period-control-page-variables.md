# Plan: The period control sets a page variable (mina#6kbs)

There is no migration, no conversion and no reading of the old form. Nobody uses Mina's custom pages yet, so nothing stored holds the old form: a period control whose `config` carries the window, and a `reads.period` that names a control widget, simply stop being accepted.

## Goal

A page's window of months or years becomes a page variable of a new kind, `period`. The period control sets that variable for the session, as an input control sets a value. Flow reports and browse tables keep following it through `reads.period`, and everything that reads page names can now read the window too: SQL, query and filter variables, measures, live text and any list's filter. The link from a widget to a control widget goes away, so two independent periods on one page are two variables.

- This is pull request 3 of report pages, on its own branch from `main`.
- A reader of a page sees the same control in the same place with the same charts, table and reset on reload.

The target form of a page. The two readers are written as today; the filter and the big number show what becomes possible:

```json
{
  "id": "custom_spending_review", "title": "Spending review",
  "variables": [
    {"id": "review", "kind": "period", "label": "Review window", "grain": "month", "period_count": 12},
    {"id": "food", "kind": "filter", "label": "Food", "over": "records",
     "expression": "category:\"Food:*\" and initiated<=$(today)"}
  ],
  "widgets": [
    {"id": "review", "kind": "period_control", "area": "header", "title": "Review window",
     "config": {"variable": "review"}},
    {"id": "food_chart", "kind": "flow_report", "title": "Food spend", "reads": {"period": "review"},
     "config": {"include_category_path": ["Food"], "economic_intent": "expense"}},
    {"id": "lines", "kind": "transactions", "title": "Food transactions", "reads": {"period": "review"},
     "scope": {"source": "fixed", "entity_kind": "category", "scope_kind": "group", "path": "Food"},
     "config": {"form": "browse"}},
    {"id": "food_total", "kind": "stat",
     "config": {"label": "Food, {{review.first_day | month}} to {{review.last_day | month}}",
                "measure": "net_spend", "filter": "food",
                "from": "$(review.first_day)", "to": "$(review.last_day)"}}
  ]
}
```

## Constraints

- The meanings under [Contract](#contract) are the approved design and are fixed. Spellings and structure are settled under [Settled here](#settled-here). A change of meaning, a dropped or added capability, or a change of look goes to the PR owner before acting; carry on with independent work meanwhile.
- No migration is added or edited, because `page.definition` is opaque JSON. No transitional reading, no upgrade test, no archived-database fixture and no special message for the old form. A stored page in the old form shows as the decoder shows any rejected document. `docs/compatibility.md` is not edited.
- No new operation, parameter, CLI or MCP command. No flow read changes on the server, and `internal/store` does not change.
- Restructure the code that owns a thing: no duplicate paths, no temporal comments, no speculative robustness, no injected-failure tests.
- Household scale: one process, no live updates. Anything that needs a second change at the same moment, or that a reload fixes, is not a problem to solve.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md` and `docs/compatibility.md` do not change. Ground-truth sentences change only as [Documents](#documents) says.
- Generated code comes only from `just openapi` and `just frontend-openapi`.
- Nothing private in the repository, the pull request or its screenshots: invented names and the demo household only.

## Contract

### The variable

- `{"id": "review", "kind": "period", "label": "Review window", "grain": "month", "period_count": 12, "anchor_date": "2026-05-31"}`. `id` and `label` follow the rules every variable has. The other three are optional and are the flow report's own fields, with its limits and defaults.

| Field | Holds | Omitted |
| --- | --- | --- |
| `grain` | `month` or `year` | `month` |
| `period_count` | 2 to 24 for months, 3 or more for years | 12 months, 6 years |
| `anchor_date` | a `YYYY-MM-DD` date; the window's last period is the month or year that holds it | the period that holds `today`, so the window moves with the calendar |

- The window runs from the first day of its first period to the last day of its last, with no cutoff at today.
- It reads as a query with figures reads: `first_day` and `last_day`, both dates, and `grain`, a text.

| Where | Write |
| --- | --- |
| in a filter | `initiated>=$(review.first_day) and initiated<=$(review.last_day)` |
| in SQL | the one-row table `review`: `FROM records r, review p WHERE r.date BETWEEN p.first_day AND p.last_day` |
| in a measure | `"from": "$(review.first_day)", "to": "$(review.last_day)"` |
| in live text | `{{review.first_day \| month}}` |
| on a flow report or a browse table | `"reads": {"period": "review"}` |
| on a period control | `"config": {"variable": "review"}` |

- The bare name is refused where a figure is expected, as a query's is: `$(review)` must be `$(review.first_day)`.
- A period reads nothing but `today`. It runs no SQL and names no entity, so it is never missing or failed and adds no notices.
- One rule for a window lives with the variable, and every path that takes a window applies it: the grain, the count's limits, and an end that is not in the future. It applies to a variable on save, to a previewed one and to a session input. Reading a stored page skips only the future check, as it does for a report's own anchor.

### The session input

- The browser keeps the window a person chose as a session input of the page, by variable id, like an input control's value.
- Its text is `<grain>:<period_count>` or `<grain>:<period_count>:<anchor_date>`, such as `review=month:6:2026-05-31`. It replaces the whole window for that read. Without the third part the window ends in the current period.
- It travels as `input=<id>=<text>` only with reads where the server works names out: SQL widget data, figures, SQL preview, and a list or flow read that names the page. A flow report or browse table with `reads.period` gets the window's fields or dates from the browser, as today.
- Text in another form, or a window that breaks the rule, is an invalid request that starts `input:`.

### The control

- `period_control` stays its own widget kind. Its `config` is exactly `{"variable": "<id>"}`, the bare id of a `period` variable of the page. It takes `title`, `show_header`, `width` and `area`, as today.
- It draws the Month/Year toggle and two-thumb window it draws today, with the same behaviour: choosing a grain sets that grain's default count and keeps the window's end, only a committed change of the end pins an `anchor_date`, and pressing the active grain at its default count does nothing.
- Shared with the input control: the browser keeps what it sets for the session by page and variable, setting the variable's own window again ends the session value, it resets when the variable or a control of it changes and on reload, it stays in place on every screen, and the stored page never changes.
- Two controls may name one variable and then show the same window. A page with more than one period control needs a title on each, and no two equal.
- Its heading shows only with a `title`. Its group's accessible name is the title, else the variable's label.
- It does not print, as today.

### The readers

- **Flow report.** `reads.period` names a period variable. The report may not set `grain`, `period_count` or `anchor_date`, draws no toggle or slider of its own, and gets the three request fields from the browser on every request. A report may combine `scope` and `reads`, so a report on a Tag page keeps following its page's period.
- **Browse table.** `reads.period` names a period variable. The browser turns the window into two dates and applies them outside the table's own filter: the caption's dates, the chip links, Clear, Reset list and the return to page one on a change all stay.
- **A reader of a rolling period starts the read it needs.** Today only the control starts the accounting-history read that says which month is current. A report or table that reads a period without an end date starts that shared read itself, so a page with a period and no control loads.
- **A report or table that names no period** keeps its own controls and behaviour.
- **Previews and the full browser** take no `reads`. Their `filter` may read the two dates like any name, and then shows as written.
- **Measures, filters, SQL and live text** need nothing built beyond the variable: they read a date figure already, and a block is read again when a session input it depends on changes.
- **The page answer's `reads`** lists the period for its control and for every widget that names it in `reads.period`.

### What a save refuses

Each names its indexed field, and the same decoder checks a page on read.

| Field | Refused when |
| --- | --- |
| `variables[i].grain`, `.period_count`, `.anchor_date` | what the flow report refuses for that field; a future `anchor_date` on save and preview only |
| `variables[i]`, any other field | not a field of a `period` |
| `widgets[c].config.variable` | missing, or not the id of a `period` variable of the page |
| `widgets[c].config`, any other field | not a field of the control, the three window fields included |
| `widgets[c].title` | the page holds more than one period control and this one has no title or repeats another's |
| `widgets[c].scope`, `.controls`, `.reads`, `.group`, `.show_add`, `.fill` | not supported by `period_control`, as today |
| `widgets[i].reads` | on a kind or form that does not take it, empty, or holding a key other than `period`, as today |
| `widgets[i].reads.period` | not the id of a `period` variable of the page |
| `widgets[i].config.grain`, `.period_count`, `.anchor_date` | the widget has `reads`, which supplies them, as today |

- An `input` control that names a period is refused as not a value variable, by the check it already has.

### Removals

- **The refusal of a control that no widget follows.** A control may serve only SQL and figures.
- **Control bookkeeping on the server:** the window fields in the control's `config` and its decoding as a flow report request, the kind's mark as a provider of a period, and the pass that ties followers to control widgets. What stays of that pass is the title rule and that `reads.period` names a period variable.
- **The browser's separate period state:** `periods` in the widgets store, `setPeriodWindow`, the reset of a period when its control's entry changes, and the lookup of a control widget by id to find a window. The reset rule for inputs counts period controls as controls of a variable instead.
- **The fixed word “Period”** as an untitled control's accessible name.
- **In the contract:** `grain`, `period_count` and `anchor_date` on `PeriodControlWidgetConfig`, and the sentence that a report or table must name the control.

## Settled here

- **Where the rule lives.** `pages` builds the one window rule from `dataaggregates`: its configuration check, its anchor check, and one new exported function for a window's first and last day that the flow report's own query uses too. `pages` restates no limit, default or calendar arithmetic.
- **How a period reaches its readers.** A period is a name that holds a row of figures, `first_day`, `grain` and `last_day`, filled from `today` when a read's names are built and again from its session input. Nothing runs for it and the dependency order gives it no reads. The name also says it is a period, so an input can tell it from a query.
- **Refusal wording.** As the input control's: `"<id>" is not a variable of the page` and `"<id>" is not a period variable` on `config.variable`, and `must name a period variable of the page` on `reads.period`. A variable's window fields carry the flow report's own messages. A session input in another form says `"<id>" must be written <grain>:<period_count> or <grain>:<period_count>:<anchor_date>`.
- **The session text in the browser.** Grain and count are always written out and the end date is written as the control commits it. The browser ends the session value when that text equals the variable's own window written the same way. The same month on another day is not chased.
- **Who starts the history read.** The one hook both readers take their window from starts it when the window it reads has no end date.
- **The schema.** `PagePeriodVariable` requires `id`, `kind` and `label`; `grain` is the flow report's grain, `period_count` an integer of at least 2 and `anchor_date` a date. `PeriodControlWidgetConfig` is `{variable}`, required.
- **Evidence.** The evidence page gives its period an explicit `anchor_date`, because `just ui-evidence` pins demo data to a date while a rolling period follows the clock.
- **Three sentences beyond the approved wording** keep documents accurate and are marked `added` under [Documents](#documents).

## Tests

[Testing](../../TESTING.md) owns how tests are written. This is the whole list. No test covers the old form, an upgrade or a request nobody sends.

App tests, new file `internal/apptest/runtime/page_periods_test.go`, Task 1:

- **A period is read by name.** One anchored period on a small invented ledger with transactions inside and outside the window. A SQL widget over the one-row table with `grain` among its columns, a big number's measure between the two days, a filter variable that reads both days, live text that quotes them, and a transactions list through `page_id` whose filter reads them. Each answers for the page's own window and for a session input.
- **A rolling period follows `today`.** Without an end date the figures end in the month of the test clock and move when the clock passes into the next month. A session input without an end date ends in the current period, and a year grain gives whole years.
- **Periods are refused by field.** One row per variable refusal in the table, a preview with a future `anchor_date`, `$(review)` where a figure goes, an input control that names the period, and one session input in another form that answers `input:`.

App tests, `internal/apptest/runtime/period_control_test.go` rewritten, Task 2:

- **Pages in the new form round-trip** without notices and with the period under the answer's `reads` for each control and each `reads.period` reader: the Spending review page with a header control, two reports and a browse table; two independent periods with distinct widget and variable ids; an overridden Tag page whose report combines `scope` and `reads`; a period with readers and no control; and a control no widget follows.
- **Control and reader refusals by field.** One row per widget refusal in the table.

Browser journey, `frontend/tests/e2e/period-control.spec.ts`, Task 2:

- The existing journey on the page in the new form, with every check it has now, plus one big number that follows the slider.
- A fresh visit to a page with a rolling period and no control: its chart and its table load.

## Documents

Each row is one change. Task 1 takes the sentences about the variable, its figures and inputs, Task 2 those about the control and `reads`. Package documents go through the `write-package-docs` skill.

| Document | Change | Task |
| --- | --- | --- |
| `docs/report-pages.md`, variables table | New row: `period`, optional `grain` (`month` or `year`), `period_count` and `anchor_date`, example `{"id":"review","kind":"period","label":"Review window","grain":"month","period_count":12}` | 1 |
| `docs/report-pages.md`, under that table | New bullet: “A period is a run of calendar months or years that ends in the month or year of its `anchor_date`, or of `today` without one. It reads as a query's figures do: `first_day`, `last_day` and `grain`.” | 1 |
| `docs/report-pages.md` | “A filter may read values, lists, query results and `$(today)`, never another filter.” becomes “A filter may read values, lists, query results, a period's figures and `$(today)`, never another filter.” | 1 |
| `docs/report-pages.md`, One Name, Two Spellings | “in a filter, one figure of a query” becomes “in a filter, one figure of a query or a period”; “in SQL, the figures of a query” becomes “in SQL, the figures of a query or a period” | 1 |
| `docs/report-pages.md`, One Name, Two Spellings | The row “in a widget setting that takes only a page object” gains the example `"reads": {"period": "review"}` | 2 |
| `docs/report-pages.md`, names table | “a query's figures” becomes “a query's or a period's figures” | 1 |
| `docs/report-pages.md`, under the names table, added | “then a filter or a query with figures of the page” becomes “then a filter, a period or a query with figures of the page” | 1 |
| `docs/report-pages.md`, Live Text | “A figure is a `value` variable, one figure of a query with columns or `today`” becomes “A figure is a `value` variable, one figure of a query with columns or of a period, or `today`” | 1 |
| `docs/report-pages.md`, Reading a Block | “An input `<id>=<value>` replaces a `value` variable for that read only. The text after the first `=` is parsed by the variable's type.” becomes “An input `<id>=<value>` replaces a `value` or `period` variable for that read only. The text after the first `=` is parsed by the variable's type, and for a period is `<grain>:<period_count>` or `<grain>:<period_count>:<anchor_date>`.” | 1 |
| `docs/report-pages.md`, Reading a Block | After the bullet that starts “An input control names one `value` variable by its bare id”, add to it: “A period control names one `period` variable the same way.” | 2 |
| `docs/transaction-filter-dsl.md` | “`$(query.figure)` one figure of its queries” becomes “`$(query.figure)` one figure of its queries or periods” | 1 |
| `docs/webui-design.md` | “A period control stays in place in the header band or page on every screen. Its title names the group even when hidden, with “Period” for a lone untitled control. Each linked flow report omits its own Month/Year toggle and slider.” becomes “A period control sets one period of its page for the session and stays in place in the header band or page on every screen. Its title names the group even when hidden, and an untitled control takes its period's label. Each flow report that reads the period omits its own Month/Year toggle and slider.” | 2 |
| `docs/household-flow-reporting.md` | “unless the report follows a separate period control” becomes “unless the report reads a period of its page” | 2 |
| `docs/frontend-architecture.md` | “Only a `reads.period` reference shares a window. The named control owns the session even when primary, independently of the page entity and address.” becomes “Only a `reads.period` reference shares a window, and it names a period variable. The window is a session input of its page, independent of the page entity and address.” | 2 |
| `docs/frontend-architecture.md` | “An input control's value” becomes “An input or period control's value” | 2 |
| `PROJECT_STATE.md` | “link reports and read-only browse tables to a shared period control” becomes “give reports, browse tables, SQL, measures and filters a shared period that a period control sets” | 2 |
| `api/openapi.yaml`, `PagePeriodVariable` | New schema in `PageVariable`, described with the variable's example and its three figures | 1 |
| `api/openapi.yaml`, `PageVariables` | “Named values, lists, filters and queries” becomes “Named values, lists, periods, filters and queries” | 1 |
| `api/openapi.yaml`, the list read's `page_id` and `LiveText` | “one figure of a `query` variable” and “one figure of a query with columns” each gain “or of a period” | 1 |
| `api/openapi.yaml`, `PageFilterVariable.expression`, added | “`$(query.column)` a query's figure” becomes “`$(query.column)` a query's or a period's figure” | 1 |
| `api/openapi.yaml`, `SQLWidgetQuery` | Add “A period variable is a one-row table named by its ID, with first_day, last_day and grain.” and name it among what a bare name in FROM reads | 1 |
| `api/openapi.yaml`, the `PageInput` parameter and the preview's `inputs` | Each says an input replaces `value` variables, and now says `value` or `period` variables | 1 |
| `api/openapi.yaml`, `PeriodControlPageWidget` | “Month or Year and a sliding window that sets one `period` variable of the page for the session, in the page or, with `area` set to `header`, the header band. Multiple period controls each need a distinct title. The window stays in memory across page and entity changes and resets on reload.” | 2 |
| `api/openapi.yaml`, `PeriodControlWidgetConfig` | `Example: {"variable":"review"}`, with `variable` described as “The ID of the `period` variable it sets.” | 2 |
| `api/openapi.yaml`, `PageWidgetReads` | “The period control on this page that supplies the window.” becomes “The `period` variable of this page that supplies the window.” | 2 |
| `api/client-surfaces.yaml`, `preview_sql`, `sql_data` and `figures` | An input replaces a value or a period, such as `["review=month:6:2026-05-31"]` | 1 |
| `api/client-surfaces.yaml`, `pages put` | “variables declares named values, lists, filters and queries once” gains periods | 1 |
| `api/client-surfaces.yaml`, `pages put` | The three sentences from “Flow reports and transactions browse tables can share a period_control” through “Give multiple period controls distinct titles.” become: “A period variable such as {"id":"review","kind":"period","label":"Review window","grain":"month","period_count":12} is a window of months or years, the last 12 months when it sets nothing. SQL reads it as the one-row table review with first_day, last_day and grain, and a filter or a measure as $(review.first_day). Flow reports and transactions browse tables follow it with "reads":{"period":"review"} and then leave grain, period_count and anchor_date out of config. {"variable":"review"} for period_control, a slider that sets it for the session (area "header" for the header band). Give multiple period controls distinct titles.” | 2 |
| `internal/services/pages/PACKAGE.md` | How a period is filled and where the one window rule comes from | 1 |
| `internal/services/pages/PACKAGE.md` | “A period control serves one or more widgets through `reads.period`.” becomes “A period control sets one period variable, and a flow report or browse table reads one through `reads.period`.” “Reports following a period control omit its three window fields.” becomes “Reports that read a period omit the three window fields.” | 2 |
| `internal/services/dataaggregates/PACKAGE.md` | The exported window days, if its contract there changes | 1 |
| `frontend/src/store/PACKAGE.md` | “A period session resets on any change to its widget entry.” goes, and the input sentence covers both controls | 2 |
| `frontend/src/features/period-control/PACKAGE.md`, `frontend/src/features/entity-overviews/PACKAGE.md` | Where the window lives and who starts the history read | 2 |
| `frontend/src/features/widget-frame/PACKAGE.md`, added | “defaulting to “Period”” becomes the period's label | 2 |

## Success Criteria

- [x] Through REST, CLI or MCP an agent declares a period, points a control, reports and a browse table at it, and reads it by name from SQL, a measure, a filter and live text, with and without a session input.
- [x] The Spending review page in the new form looks and behaves as it does on `main`, a big number on it follows the slider, and a page with a rolling period and no control loads on a fresh visit.
- [x] A save refuses each row of [What a save refuses](#what-a-save-refuses) by its field, and nothing in the code reads or mentions the old form.
- [x] Everything under [Removals](#removals) is gone, not bypassed.
- [x] Each task's commit passes, run one after another in this order: `just pre-commit`, `just test-integration`, `just test-frontend-e2e`, `just test`.
- [x] One pull request, opened ready for review once both tasks are done, with a conventional-commit title, the intent and the validation run.
- [x] Its description states `UI impact: yes` with 1440x900 screenshots of demo data served by `just ui-evidence 18095`: the Spending review page's control and reports, its browse table with the window's dates in the caption, and its big number before and after the slider moves.
- [x] Its description lists every ground-truth document sentence it changes, before and after, the three marked `added` among them.
- [x] The pull request is reported to the PR owner, who records it on mina#6kbs and closes the issue after the merge. The implementer does not write to Kata.
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: A page declares a period and reads it by name

Adds the `period` kind with its one window rule, its figures and its session input, on the server and in the contract. Nothing about the control or `reads` changes yet, so the commit only adds: the browser gains the regenerated types and no behaviour.

- [x] A saved or previewed page reads a period from SQL, a query or filter variable, a measure, live text and a list's filter, and an input replaces it for one read.
- [x] The three new app tests pass, and an existing test changes only where it pins a contract text this task rewrites.
- [x] The Task 1 rows of [Documents](#documents) are applied.
- [x] Commit as `feat(pages): period variables that page names read`.

### Task 2: The control and its readers name the period

Switches `period_control` and `reads.period` to the variable on the server, in the contract and in the browser, and carries out every removal. Server and browser change in one commit, because the old form stops being accepted the moment the new one is.

- [x] The control sets the variable for the session, its readers follow it, and blocks that read it by name follow the slider.
- [x] The page answer's `reads` lists the period for each control and each `reads.period` reader.
- [x] The rewritten app tests and the browser journey pass.
- [x] The Task 2 rows of [Documents](#documents) are applied and `just prose-fmt` leaves no change.
- [x] Commit as `feat(pages): period controls set a period variable`.
