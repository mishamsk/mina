# Plan: Report pages — measures and everything a reader sees (mina#aasm)

## Goal

A Mina page can be a household spending report: big numbers fed by a sum over one filter or by text, sentences that quote the page's figures, bar and other chart displays on the SQL widget, group cards, an input control, flow reports and transaction lists that take a page filter, and a print layout. This is pull request 2 of three and builds on the [groundwork](completed/2026-12-30-report-pages-groundwork.md), which owns variables, filters and page SQL.

- It ends with the approved four-sheet report as one printable page on demo data, every element in its form.
- Every new block is authored through REST, CLI and MCP. The browser gets no page editor.

## Constraints

- Meanings come from the approved design and are fixed: what a sum counts, what each widget does and looks like, which capabilities are in. Spellings and storage are settled below. A change of meaning, or dropping or moving a capability, goes to the PR owner before acting; carry on with independent work meanwhile.
- The look is the approved mockups and the design text the PR owner hands over with this plan. Where this plan and that text disagree on a spelling, this plan wins; on a look, the text wins.
- `docs/report-pages.md` and the groundwork plan settle how names are written. Plan against the groundwork branch as it stands when a task starts and reread a contract before relying on it; its review may still move code.
- No migration. Every new field is optional in the stored page document, and a stored page reads, renders and re-encodes as before. A Markdown block without `live` keeps `{{` as written text.
- One of each. [One source for each shared thing](#one-source-for-each-shared-thing) says where each lives. Restructure the code that owns a thing; never add a parallel path.
- Mina computes and the browser draws: every sum, count, total, share, fold and comparison comes from the server. The browser formats, measures text and lays out.
- Every widget task from Task 5 on delivers its paper look with it, as the design text gives it.
- `VISION.md`, `SCOPE.md`, `docs/architecture.md` and the committed demo generator (`internal/services/demo`) do not change. Ground-truth sentences change only as [Documents](#documents) says.
- Server behavior is proven by app-tests through the in-process REST client on invented ledgers or the demo household. Frontend e2e stays a few essential journeys, one per family of blocks at most. No unit tests, no injected failures, no tests of what cannot happen in one local process, no performance work.
- Nothing private in the repository, the pull request or its screenshots: invented names and the demo household only.

## Settled spellings

### Page definition

| `kind` | `config` | Beside `config` |
| --- | --- | --- |
| `stat` (new) | `label`, required; `value`, or the [measure fields](#measure-fields), which win over it; `captions`, a list of lines; `align`: `left` (the default) or `center` | `title`, `show_header`, `width`, `group` |
| `group` (new) | `split`: a number for each column | `title`, `show_header`, `width` |
| `input` (new) | `variable`: the id of a `value` variable; `choices`: values of that variable's type | `title`, `show_header`, `width` |
| `markdown` | adds `live`: `true` makes `text` live text | adds `group` |
| `sql` | `display` adds `bar`, `combo`, `donut` and `scatter`; adds [`chart`](#chart-displays) and `formats` | adds `group` |
| `flow_report` | adds `filter`: the id of a filter variable, accepted where its Category and Tag selectors are | |
| `transactions` | `filter` may be `$(id)` alone, the id of a filter variable over transactions; an expression may read the page's names | |

- `group` beside `config` holds the id of a `group` widget of the same page. Only `markdown`, `sql` and `stat` take it, and a group never holds a group.
- `label`, `value`, each of `captions`, and a live block's `text` are [live text](#live-text-and-formats). Titles stay plain text.
- An input control is a date field for a date, a number field for an integer or a decimal, and a choice wherever `choices` is given. A text variable needs `choices`. The control always offers the variable's own value too.
- A field that only ever names a page object holds its bare id: `group`, `variable`, and `filter` on a big number or a flow report. A field that otherwise holds a literal writes a name as `$(name)`, as a filter does: `from`, `to`, and a list's `filter`.
- A save checks every name, kind and format by field, such as `widgets[3].config.filter`. What a query returns is checked when it runs.
- A widget that names a variable shows that variable's saved-reference notice, as a SQL widget does.

### Measure fields

| Field | Holds |
| --- | --- |
| `measure` | `net_spend`, `net_income`, `net_flow`, `count`, or `amount` with a filter over records |
| `filter` | the id of a filter variable, over transactions or records |
| `from`, `to` | the first and last initiated date of the window: a date, or `$(name)` for a date value, a date figure or `today` |
| `compare` | optional `previous_year` |

- A sum counts active transactions whose initiated date is inside the window. Over a filter on transactions it counts, by role, every record of each picked transaction; over a filter on records, only the picked records.
- `net_spend`, `net_income` and `net_flow` add each record's [contribution](../accounting-semantics.md#contributions). `amount` adds the picked records' stored USD amounts with their stored signs and no roles.
- `count` is the transactions or the records the filter picks inside the window, by what the filter picks.
- A record that would count but has no stored USD amount is left out and counted as unconverted.
- `previous_year` moves both ends of the window back one calendar year, February 29 to February 28, and never touches the filter.

### Live text and formats

- A figure is written `{{name}}`, `{{query.figure}}` or `{{today}}`, with an optional format after a bar: `{{headline.spent | usd_compact}}`. It reads a `value` variable, one figure of a row query, or `today`.
- A save refuses an unknown name, a list, a filter and an unknown format. Live text has no escape for `{{`.
- A value lands in text only: it is never read as Markdown, and a figure inside code or a link address stays as written.

| Format | Takes | Reads |
| --- | --- | --- |
| `usd` | integer, decimal | Mina's exact amount, `19,604.72 $` |
| `usd_compact` | integer, decimal | `$18.4k`, `$1.2M`, `$412`, `−$800` |
| `usd_compact_signed` | integer, decimal | `+$1.1k`, `−$800` |
| `pct` | integer, decimal | `34%`; the value is in percent, as `change_percent` is |
| `pct_signed` | integer, decimal | `+12.4%`, `−0.8%` |
| `number` | integer, decimal | a grouped number, `1,204` |
| `date` | date | Mina's civil date, `Oct 31` |
| `month` | date | `Sep 2026` |
| `month_name` | date | `Sep` |

- Without a format a text reads as written, an integer as plain digits, a decimal as the SQL table shows it, and a date as `date`.
- `formats` on a SQL widget is an object from a column's name to a format. It holds for that column's table cells and for its axis, labels, legend and tooltip in a chart.
- In a chart an amount reads compact on the axis, value labels and amount legend and exact in the tooltip, whichever of the `usd` formats its column has. A series without a format reads as a number, compacted the same way without the symbol.

### Chart displays

| `display` | Result | `chart` | The read adds under `chart` |
| --- | --- | --- | --- |
| `trend` | the axis first, in date order when it is a date and in row order otherwise; then numeric series | none | nothing |
| `bar` | the axis first, in row order; then numeric series | `orientation`: `upright` (the default) or `sideways`; `stack`; `shares`, stacked too; `light`: series drawn lighter | with `stack` or `shares`, `totals`, one for each row; with `shares`, `shares`, one percent for each row and series, and `not_drawn` |
| `combo` | as `bar` | `lines`: up to two series drawn as lines; `light` | nothing |
| `donut` | a name, then a numeric amount | none | rows as returned when there are five or fewer, else the five largest in query order, then `Other`; rows with a negative amount last; `total`; `shares`, one percent for each row; `not_drawn` |
| `scatter` | the columns its settings name | `x`, `y`; optional `size`, `series`, `name` | nothing |

- Settings name columns by the name the query returns. The database numbers a repeated name, so names are unique.
- A `light` series follows the series it restates. A single sideways bar of shares draws as the strip with its amount legend; it has no setting.
- `shares` and `donut` draw positive amounts only, and their totals, shares and `Other` count those alone. `not_drawn` counts the negative ones, which the card states under the chart.
- A result that does not fit its display or a setting that names no column is refused with a message that starts `display:`.

### Reads

| Operation | Carries | CLI under `mina client` | MCP |
| --- | --- | --- | --- |
| `getWidgetFigures` (new) · GET `/api/pages/{page_id}/widgets/{widget_id}/figures` | repeatable `input`, each `<id>=<value>` | `pages figures PAGE WIDGET --input id=value` | `pages_figures` with `input` |
| `getSQLWidgetData`, `previewSQLWidget` | the answer gains `chart`; the preview body gains `chart` and `formats` | unchanged commands | unchanged tools |
| `listTransactions` | adds `page_id` and repeatable `input`; with them `filter` may read that page's values, lists, figures and `today` | generated flags | generated arguments |
| `getHouseholdFlowReport` | adds `page_id`, `filter` (the id of a filter variable of that page) and repeatable `input` | generated flags | generated arguments |

- The figures read serves a big number and a live Markdown block. Any other widget answers 404.
- It answers 200 even when a variable failed: each figure carries its own state, and the rest of the block still reads.
- On every other read a failed variable is the 400 the SQL read gives today, starting `variables[i].<field>:`.
- A block that reads names reads again when a session input it reads changes. Figures also read again when the server's date ends, as SQL reports do.

| Figures answer | Holds |
| --- | --- |
| `today`, `today_ends_at` | as on the SQL read |
| `figures` | one entry for each `{{…}}` of the widget, in order of first appearance: `text` (what stands between the braces), `type`, `format` when one is written, `state`, `value` (a string as a SQL cell is rendered, only in state `value`) and `variable` (the id that failed, only in state `failed`) |
| `failures` | one entry for each variable the widget needs that failed by itself: `variable`, `label` and `message`, worded as the SQL read words it |
| `measure` | only for a big number fed by a measure |

| `measure` in the answer | Holds |
| --- | --- |
| `measure`, `counts` | the measure, and `transactions` or `records`: what its filter picks |
| `state` | `value`; `missing` when a window date is missing; `failed` when its filter or a window date failed |
| `from`, `to` | the window it used |
| `matched` | how many transactions or records the filter picks inside the window; this is what `count` shows |
| `value` | the sum as a decimal string; null for `count`, and when records count but none has a stored USD amount |
| `unconverted` | how many records the sum left out |
| `baseline` | with `compare`: `from`, `to`, `matched`, `unconverted` and `value` of the window a year earlier |
| `change_percent` | the signed percent against the baseline; null when either side is null, the baseline is zero or the percent is out of range |

### Marker states

| State | In a sentence | In place of a big number's value |
| --- | --- | --- |
| loading | a skeleton chip | skeleton blocks the size of what is coming |
| `value` | the formatted figure | the value |
| `missing` | `no value` | `no value`, with no failure line |
| `failed` | `unavailable` | `unavailable` with its glyph |

- A block with a failed figure adds one failure line for each entry of `failures`, naming the variable by its label, with the error detail and Retry.
- A measure with `matched` at zero reads `$0`, or `0` for a count, in muted ink above `Nothing matched`. A null `value` reads `no value` above `N unconverted`. A sum that is zero with matches stays in ink.
- A chart, table, list or flow report that needs a failed variable shows that sentence as its own error, taking the label from the definition it already holds.

## One source for each shared thing

| Thing | Where it lives | Who reads it |
| --- | --- | --- |
| Format names | one enum in `api/openapi.yaml`, generated for Go and TypeScript; the pages service checks a format against its type | page decoding, the figures read, the browser |
| Format rendering, the live figure, `FigureMarker` and the failure line | a new `frontend/src/features/page-figures`, which also owns the `stat` kind; exact amounts through the ledger feature's `formatDecimalAmount` and `AmountText`, dates through `utils/date` | the big number, live Markdown, SQL tables and every chart |
| Series slots and colors, the legend, the hover band and the label-fit arithmetic | one shared chart module beside the chart wrapper in `frontend/src/components`, pure arithmetic in `frontend/src/utils` | the SQL widget's charts and the flow report, whose private `seriesPalette` and, with the combined display, overlay-line style move there |
| Chart sizes on screen and on paper | `ChartContainer` in `frontend/src/components/ui/chart.tsx` | every chart |
| Rows of adjacent narrow and wide widgets | `widgetRows` in `frontend/src/features/widget-host` | a page and a group card's inside |
| The `N unconverted` disclosure | the flow report's `UnconvertedDisclosure`, moved where both can import it | flow reports and the big number |
| The contribution rule and record roles | `contributionUSD`, `recordsTable` and `recordRoleExpression` in `internal/store`, from the groundwork | measures read `records`; flow reports keep their own use of the rule |
| Resolving a block's names | one path in `internal/services/pages`: each needed variable becomes a value, missing or failed | the SQL read, the figures read, measures, and the names a list or a flow report reads |
| The filter parser, compiler and matcher | `transactions.ParseFilter`, `filterCompiler` in `internal/store` and the in-memory matcher | filter variables, measures, lists and flow reports; nothing compiles a filter another way |
| Totals, shares and the `Other` fold | the display step of the pages service, beside the `trend` check | bar, combined and donut |

- A list and a flow report receive what the pages service resolved through types the transactions package owns. Neither service imports `pages`, and `internal/httpapi` decides nothing.
- A measure's SQL belongs to `internal/store` and reads the `records` table and the filter's table inside the read's one snapshot, so no role or contribution is defined twice.

## Print

The design text names chart sizes as the one real risk. A throwaway page outside the repository, built with Recharts 3.8.0 and React 19.2 as `frontend/package.json` pins them and printed to PDF by headless Chromium, settled it:

| Fact | The plan relies on |
| --- | --- |
| Headless Chromium fires `beforeprint` and `afterprint` for print-to-PDF as for the print dialog | the real page can be printed by a script for acceptance |
| A class set on the root in `beforeprint` lays the page out at paper width before the print layout. A shell that keeps its screen-height frame and inner scroller prints one clipped sheet | the paper layout is a class, and the shell lets go of its height and scrolling under it |
| With the class alone the charts kept their screen size in the document and came out empty on paper: the chart container measures again only after the print layout | charts are not left to measure themselves |
| `ResponsiveContainer` given a numeric width and height does not measure. Set inside `flushSync` in the same handler, bars, axes and every value label were drawn before it returned, at 446 by 150 in a half row, from a 1440px and from an 820px window | `ChartContainer` takes numeric paper sizes while printing, measured from its holder after the class is set, and drops them in `afterprint` |
| The holder could shrink (`min-width: 0`, hidden overflow), so its measured width was the paper column's and not the old chart's | keep that on the chart's holder |
| From the 820px window, where rows stack on screen, rows shared on paper under rules keyed on the class | paper rules hang on the class and never on a viewport query |
| Page-margin boxes printed the foot with `counter(page) " / " counter(pages)`, and dividers with `break-after: page` beside cards with `break-inside: avoid` gave four Letter landscape sheets | the foot and the breaks are plain CSS. The foot's title comes from a rule the page writes, since a margin box cannot read the document |

- Paper heights are fixed, not settings: 150px for upright bars with level labels, 170px with upright ones, 136px for a trend.
- Acceptance, in Task 9: with the demo report open on the seeded server, print it to PDF from headless Chromium with the CSS page size, once from a 1440x900 window and once from a phone-width one. Both PDFs have exactly four US Letter landscape sheets, each ending at its divider. Every bar carries its value, nothing is cut at an edge, and each foot reads the page title and `n / 4`.
- If a sheet runs over, shorten the demo's own content, such as a table row, before touching paper type or spacing.
- The script that prints is throwaway and stays out of the repository. The four sheets go into the pull request as images.

## Design calls

- Wording lands with the task that makes it true, not in one early commit, so a display that is dropped takes its sentences along.
- The tasks most likely to be dropped come last, in reverse drop order, though three of them need nothing from the groundwork: cutting from the end is free, and the report needs none of them.
- A figure in text is `{{name | format}}`, the design's own spelling, beside `$name` in SQL and `$(name)` in a filter.
- Nine formats, not five: a signed compact amount, a month, a month's name and a grouped number are what the report's own sentences and its six-month trend need.
- A measure always takes a filter and both window dates. A sum over everything is a filter that says so.
- `matched` is what the filter picks inside the window, whatever the roles, so a filter that picks only transfers gives `$0` in ink, not `Nothing matched`.
- The server works out a stack's totals, a bar's shares and a donut's fold: the frontend rule is that the browser never computes a metric or a total.
- A trend's value axis starts at a round value below its lowest point, because its lines are read by their shape. Bars are read by their length and always start at zero.
- Bar, combined and donut read columns by position, as `trend` does. Scatter names its columns, because position cannot tell a size from a series.
- One new read for figures, and no preview of a big number or a live block: an agent saves the page and reads the widget.
- A list that names a filter variable is the browser writing that variable's expression where the widget's `filter` goes, from the definition it already holds. The server only resolves the values an expression reads, for the page the request names.
- A preview whose expression reads the page's names draws no View all and no chip links, because the Transactions page cannot read another page's names.
- A term that reads a name shows in the filter bar's read-only Advanced state, as memo and id terms do.
- A flow report takes `filter` only where it takes its own selectors, so one that follows its page's Category or Tag takes none. A filter makes it a selection, and its details popover names the filter by the variable's label.
- A group card holds Markdown, SQL widgets and big numbers only: the approved look defines a flat form for those and no other.
- An input control offers a text variable only as a choice, takes no header placement, and sends its page's session inputs with every read of that page.
- The report demo is its own `just` recipe and gets CPI months through the real loader pointed at a local fixture endpoint, so nothing is written into a database file.
- The demo page holds no date: its one `dates` query reads `$today` and works out a cutoff, the last day of the last completed month, and every year start, comparison, title and label derives from that. On January 3 the page shows the full year before.
- Evidence is reproducible because the recipe takes an optional date: it anchors the demo data there, and the seed script stores the same `page.json` with the one `$today` in `dates` replaced by that date as a `DATE` literal.
- Print is accepted by a printed PDF in the pull request, not by a frontend e2e test.

## Documents

Each task writes the sentences it makes true, in the same commit; the approved wording goes in word for word. The pull request description lists every ground-truth sentence the pull request adds or changes, with its document.

- `docs/webui-design.md`, the approved wording by section:
  - Amounts and currency: the three compact-amount sentences (Task 1).
  - The SQL widget paragraph: replaced by the approved sentence, naming only the displays that exist, and keeping the groundwork's two sentences on refresh and on a failed variable (Tasks 2, 12, 13, 14).
  - Custom pages: chart displays (Tasks 2, 12, 13, 14), group card (Task 3), print (Task 4), live text and figure markers (Task 5), big number (Tasks 5 and 6), input control (Task 11).
  - Shared Design Primitives: `FigureMarker` (Task 5).
  - Beyond the approved wording, in Custom pages: a transaction list may name a filter variable and read the page's names, and such a preview draws no View all (Task 7); a flow report narrowed by a filter says so in its details popover (Task 8).
- `docs/webui-theme-arcade-cabinet.md`, the approved wording: each color rule, type size and component note with the task that first draws what it describes. The rule against an ink form as a large fill stays, and the new chart rule states its one exception.
- `docs/report-pages.md`: live text and formats; how a widget setting names a variable; a read is one block, with the figures read and its states; measure fields, linking to accounting semantics for meanings; the sentence "The browser sends no inputs and does not understand `$(name)` itself: only the server reads variables. No transaction list takes a filter variable." is replaced by what Tasks 7 and 11 make true; a link to the example page (Task 9).
- `docs/accounting-semantics.md`, under Contributions: what a measure counts over each kind of filter, `count`, `amount`, the window and the comparison (Task 6).
- `docs/household-flow-reporting.md`, Selections: a report may take a page filter. Over transactions it narrows the matched transactions (Task 8). Over records it narrows the records summed and the excluded-activity counts, the report's own Tag choices stay transaction-wide and its Category choices per record, and a tag on a balance record alone gives spend under a Tag scope and nothing under a record filter (Task 10).
- `docs/transaction-filter-dsl.md`: a list request that names its page, and a widget's `filter`, may read that page's names; the matcher for projected transactions reads them too (Task 7).
- `docs/frontend-architecture.md`, Pages and Widgets: `group` among the widget fields; the owner list gains `stat` in `page-figures`, `group` in `layout-widgets` and `input` in a new `input-control`; session inputs beside the period window; the refresh rule for figures, lists and flow reports that read names; the paper layout and how charts get their size.
- `api/openapi.yaml` and `api/client-surfaces.yaml`: schemas, field help and the page tool's guide teach the new kinds, settings, formats and reads.
- `PROJECT_STATE.md`: each capability with the task that ships it, and the demo recipe.
- Package docs through `write-package-docs` for every package touched.

## Contracts from the groundwork

Read at the groundwork branch's tip, ef07aa0f. Each is provided unless the last column says otherwise.

| Task | Needs | State |
| --- | --- | --- |
| 1 to 4, 12 to 14 | the SQL widget and its read as they are, with typed cells | provided |
| 5 | a variable is a value, missing or failed; the failure message; `today` and `today_ends_at`; inputs | provided inside the SQL read, which stops at the first failure. Task 5 turns it into the one path every block uses and lets a figures read go on past a failure |
| 6 | the `records` table with both contributions; both filter-table shapes; a filter parsed on each read with its names' values | provided |
| 7 | the resolver, and a term that carries the value its name held | provided. The groundwork left the matcher, the browser's parser and lists to this pull request |
| 8, 10 | one filter compiler that binds by position, over transactions or records; one contribution rule | provided |
| 11 | `input` on a read | provided on the SQL read; Tasks 5, 7 and 8 carry it on theirs |

## Where each design item lands

| Item | Task |
| --- | --- |
| `p-measure` | 6 |
| `p-stat` | 5 (fed by text, alignment, layout, markers), 6 (fed by a measure, comparison) |
| `p-text` | 1 (formats), 5 (live text) |
| `p-bar` | 2 |
| `p-combo` | 12 |
| `p-donut` | 14 |
| `p-scatter` | 13 |
| `p-group` | 3 |
| `p-flow` | 8 (a filter over transactions), 10 (a filter over records) |
| `p-list` | 7 |
| `p-input` | 11 |
| `p-print` | 4 (layout and chart sizes), each later widget's own task (its paper look), 9 (the four sheets) |
| `p-demo` | 9 |

## If the work must shrink

Drop from the end: Task 14 (donut), then 13 (scatter), 12 (combined), 11 (input control), 10 (flow reports over a record filter). Each needs only the tasks named in it and nothing needs it, so the PR owner drops it by not starting it.

- A dropped task writes no spelling, schema or sentence, and its design item moves to pull request 3. Without Task 10 a flow report refuses a filter over records on save.
- The report of Task 9 uses none of the five.

## Screenshots

`UI impact: yes`. At 1440x900, on pages stored through REST on the evidence server:

- The demo report: the first sheet's cards, a sheet with the bar pairs and the shares strip, and the sheet with the trend beside two centered big numbers.
- Big number and live text states on one page: a comparison, an unavailable baseline, `Nothing matched`, `N unconverted`, `no value`, and a failed variable with its failure line.
- The chart displays that ship beyond the report's on one page: sideways and stacked bars, combined, donut, scatter.
- The input controls with one invalid entry, beside a big number they drive.
- A flow report narrowed by a filter beside a list that names one.
- Overview's flow report, whose axis reads compact amounts in mono.
- The four printed sheets, as images of the PDF.

## Success Criteria

- [x] `just report-demo 18094` serves the demo household with five more years of history up to today, and `/pages/custom_household_spending` shows the four sheets as one page, every element in its form.
- [x] That page passes the print acceptance in [Print](#print).
- [x] Every item in [Where each design item lands](#where-each-design-item-lands) is delivered or was dropped by the PR owner, and the documents say what [Documents](#documents) lists.
- [x] Every screen and stored page that uses none of the new fields looks and behaves as before, except what the approved look gives every chart: axis text in mono, a 30% grid, compact amounts on the flow report's axis, its filled hover band and the shared tooltip on the trend, whose value axis starts below its lowest point.
- [x] The pull request description states `UI impact: yes`, attaches the [screenshots](#screenshots), lists every ground-truth sentence it adds or changes with its document and marks those beyond or amending the approved wording, and has a "Known limits" list that names the missing View all and chip links on a list preview whose expression reads the page's names.
- [x] `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` pass on the final commit.
- [ ] The PR owner records the pull request on Kata `mina#aasm` and leaves it open; the implementer does not write to Kata.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

Tasks 1 to 4 need nothing the groundwork has yet to finish. Tasks 5 to 9 build on its contracts and end with the report. Tasks 10 to 14 are the ones [to drop first](#if-the-work-must-shrink). Unless a task says otherwise it changes what the page API answers and what the browser shows, so it runs `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e` before its commit. Generated code is regenerated through the Justfile as `docs/generated-files.md` says, and `just prose-fmt` runs before a commit that touches documents.

### Task 1: Formats and the chart ground

Add the format enum and `formats` on the SQL widget, where it holds for table columns and the trend. Build the one format module. Add the five `--chart-N-bright` tokens, set chart text to mono on `ChartContainer`, and move series slots, the legend and the hover band into the shared chart module, with today's trend and the flow report as its first readers.

- [x] A stored table shows columns by their formats, with the design's edge cases right: 999,950 reads `$1.0M`, a negative reads with a true minus before the symbol, and an exact amount keeps its marker. One frontend e2e test shows such a table.
- [x] An unknown format is refused on save by field. A format on a column the query does not return, or on a type it does not take, is refused by the read.
- [x] The flow report and the trend look as before except for mono axis text, compact amounts on the flow report's axis, the 30% grid and the filled hover band of the approved look, and neither keeps a palette or legend of its own.
- [x] Commit as `feat(pages): formats for report figures and one chart ground`.

### Task 2: Bar display

Add `bar` with its settings, the display check and the totals and shares of [Chart displays](#chart-displays), on the stored read and on preview. Draw it as the design text says: grouped or stacked, upright or sideways, shares of 100%, a lighter series, a value on every bar by the label-fit rule, axis names that wrap or thin, the single bar of shares as a strip with its amount legend, and the tooltip with exact amounts.

- [x] App-tests cover each refusal, exact totals, and shares that round as flow-report percentages do.
- [x] Every bar series takes a shape that still carries a `0` label at zero; a missing value has no bar and no label.
- [x] One frontend e2e test stores a page and sees a grouped bar chart with its legend and a value on each bar.
- [x] Commit as `feat(pages): bar display for SQL widgets`.

### Task 3: Group card

Add the `group` kind, `split`, and `group` on Markdown and SQL widgets. The host draws a group as one card and lays its widgets out inside it with the page's own row rule, flat and under their own smaller titles.

- [x] A save refuses an unknown or non-group id, an empty group, a group inside a group and a kind a group does not hold, each by field.
- [x] Inside a group a narrow and a wide widget share a row 2:3, or by `split`, and stack when the card is too narrow. A full widget takes its own row.
- [x] A widget's notices, errors and Retry work inside a group as outside. One frontend e2e test shows a chart above its note in one card.
- [x] Commit as `feat(pages): group card`.

### Task 4: Print

Build the paper layout and chart sizes as [Print](#print) settles them: the class set in `beforeprint`, the shell released, shared rows forced, dividers as sheet breaks, nothing split across sheets, chrome hidden, the foot, and numeric paper sizes through `ChartContainer` for the trend and the bar display.

- [x] A stored page with two dividers, a group of two bar charts and a trend prints from headless Chromium as three US Letter landscape sheets, from a wide and from a phone-width window, with a value on every bar and nothing cut off.
- [x] After printing, the page on screen is as it was: no paper class, and charts back at their screen size.
- [x] This task changes no API: run `just pre-commit`, `just test` and `just test-frontend-e2e`.
- [x] Commit as `feat(pages): print a page on US Letter landscape`.

### Task 5: Live text and the big number fed by text

Turn the groundwork's SQL read into the one path that resolves a block's names, each to a value, missing or failed, and that can go on past a failure. Add live text with its save checks, `live` on Markdown, the `stat` kind fed by text with `captions` and `align`, `group` on it, and the figures read over REST, CLI and MCP. In the browser build `page-figures`: the live figure, the markers, the failure line, and the big number in all its text-fed states and layouts, refreshed by the rule SQL reports follow.

- [x] App-tests cover a figure in each state; a failed query marking its own dependents and no others; two failed variables giving two failures; an input replacing a value; and each save refusal by field.
- [x] A value is never read as Markdown, a figure works inside a Markdown table cell although it holds a bar, and a block without `live` shows `{{` as written.
- [x] The big number matches the design text at its three widths, centered, and as a flat tile in a group; a failure line names its variable by label and its Retry reads the block again.
- [x] One frontend e2e test shows a live sentence and a big number with their figures, then a broken query as `unavailable` with its failure line while another block still reads.
- [x] Commit as `feat(pages): live text and the big number`.

### Task 6: Measures over one filter

Add the [measure fields](#measure-fields) to the big number and `measure` to the figures read, worked out in the read's snapshot from the `records` table and the filter's table. Draw the measure-fed states: a compact amount or a count, the tooltip that is also its accessible name, the change line, the unavailable baseline, `N unconverted`, `Nothing matched` and `no value`.

- [x] On one invented ledger with a refund, a clawback, a stored USD amount whose sign differs from the record's own, an unconverted record, and an expected and a cancelled transaction: net spend, net income and net flow over a filter that picks everything equal the flow report's totals for the same months.
- [x] Over transactions a dinner of 54 with 18 lent to a friend is 54 of net spend, and income in a picked transaction does not reduce it. Over records a shop split into 80 of groceries and 40 of household goods is 80, and a tag carried only by a balance record gives zero with one match.
- [x] `count` follows what the filter picks, `amount` adds stored signs and reports unconverted records, and `amount` over a filter on transactions is refused on save.
- [x] The comparison moves the window and not the filter, a zero baseline gives a null change, a missing window date gives a missing measure, and a filter with a failed name gives a failed one.
- [x] Commit as `feat(pages): measures over one filter`.

### Task 7: Transaction lists read the page's names

Let a `transactions` widget's `filter` be `$(id)` alone or an expression that reads the page's names, in all three forms. Add `page_id` and `input` to the transactions list, resolved through the pages service. Teach the matcher for projected transactions to read a term's named value, and the browser's filter parser to accept `$(name)` as a value.

- [x] A list that names a filter variable shows the same rows, caption and defaults as one with that expression written in its place, bound to an entity or following a period control included.
- [x] Through the list with a page: a value, a list matching at and under each path, a figure and `today` each narrow the rows; an empty list matches nothing and its negation everything; a stored and a projected transaction answer alike.
- [x] A save refuses a filter over records, an unknown name and a wrong type in a widget's `filter`, by field. A reference without `page_id` is refused as today.
- [x] A term that reads a name shows as written in the Advanced state, and a preview whose expression reads names draws no View all or chip links.
- [x] One frontend e2e test covers a list that names a filter variable.
- [x] Commit as `feat(transactions): lists name a page filter and read page values`.

### Task 8: Flow reports take a filter over transactions

Add `filter` to the flow-report widget and `page_id`, `filter` and `input` to the household flow report. A filter over transactions narrows the transactions the report matches, beside the report's own selections.

- [x] On an invented ledger a report with a filter equals the same report over only the transactions the filter picks: top line, breakdown, trend, unconverted counts and excluded-activity counts.
- [x] The report stays on active transactions through today whatever lifecycles the filter admits.
- [x] A save refuses an unknown id, a variable that is not a filter, a filter on a report that follows its page's entity, and, until Task 10, a filter over records.
- [x] The details popover names the filter by its variable's label.
- [x] Commit as `feat(reports): flow reports narrowed by a page filter`.

### Task 9: The report on demo data

Add `scripts/report-demo/` with a dependency-free seed script, run by a tool the project already pins, and `page.json`, the example page definition. Add `just report-demo [port] [date]` in the `demo` group: it serves the demo household as `ui-evidence` does, anchored at the real current date or at the given one, adds five years of history and tags up to that day through REST, loads CPI months for those years through the inflation loader pointed at a local fixture by `[inflation.bls] base_url`, stores the page, prints its address and serves until interrupted. Nothing under `internal/services/demo` changes.

The page, `custom_household_spending`, titled `Household spending`, is the mockups' four sheets, separated by dividers:

- Sheet 1: a Markdown title; three group cards split 1:3, each a centered big number beside a Markdown block; a row of three narrow big numbers with a change against a year earlier; Markdown footnotes.
- Sheet 2: a title; two narrow big numbers; a full-width group card of two narrow bar charts over five years, recorded beside a lighter series in today's dollars; a group card with the single bar of shares above a note; footnotes.
- Sheet 3: a title; two narrow big numbers; the same group card of two bar charts; a wide trend beside a narrow group card of two centered big numbers; footnotes.
- Sheet 4: a title; two narrow big numbers; the same group card of two bar charts; a full-width table with amount formats; footnotes.

Each pair of charts sits in a group card because a page puts every run of adjacent narrow and wide widgets into one wrapping row.

- [x] The page uses a filter over records with tag, category and memo terms; a list used as an exclusion; record ids picked through a list query; a filter over transactions feeding a list query feeding a filter over records, summed with `amount`; `median` and `cpi`; big numbers fed by measures and by text; and live sentences.
- [x] The committed page holds no date. Only its `dates` query reads `$today`; no other variable, query, filter, window or sentence reads `today`, and every title, label and comparison derives from the cutoff in `dates`. The page uses only what page SQL admits; a function it lacks is a question for the PR owner.
- [x] Run without a date and pinned to an early January date, the page reads sensibly and prints four sheets.
- [x] The print acceptance in [Print](#print) passes, and the report's screenshots and four printed sheets are captured from a pinned run.
- [x] `docs/report-pages.md` links to the example page and `PROJECT_STATE.md` is current.
- [x] This task changes no application code: run `just pre-commit` and the recipe itself.
- [x] Commit as `chore(demo): household spending report page on demo data`.

### Task 10: Flow reports over a record filter

Needs Task 8. A filter over records narrows the records the report sums, and its excluded-activity counts count the transactions that have a picked adjustment or exchange record. The report's own Tag choices stay transaction-wide and its Category choices per record.

- [x] On an invented ledger a shop split into 80 of groceries and 40 of household goods reports 80 under a groceries record filter, and the rejected sibling record does not come back through its transaction.
- [x] A tag carried only by a balance record gives spend under the report's Tag scope and nothing under a record filter on that tag.
- [x] Unconverted and excluded-activity counts follow the picked records.
- [x] Commit as `feat(reports): flow reports over a record filter`.

### Task 11: Input control

Needs Task 5. Add the `input` kind, its session value for one page, and the page's session inputs on every read of that page: SQL, figures, lists and flow reports.

- [x] A date or a number applies on Enter or on leaving the field and Escape restores it; an entry that cannot apply stays with its reason and changes nothing; up to four choices are toggle buttons and more are a select; Reset shows only while the value differs from the page's own.
- [x] Every block that reads the variable follows the control, the value lasts for the session as a period window does, and a reload returns to the page's own.
- [x] A save refuses a variable that is not a `value`, a text variable without `choices`, and `choices` of the wrong type.
- [x] It prints as its label and value. One frontend e2e test changes an input and sees a big number follow, then Reset restore it.
- [x] Commit as `feat(pages): input control`.

### Task 12: Combined display

Needs Task 2. Add `combo` with `lines`: bars with one or two lines on one scale, bar values inside the foot of each bar, line values in the tooltip, and legend entries that draw the dash and dot. The flow report's overlay-line style moves into the shared chart module.

- [x] App-tests cover the refusals: a line that is not a series, and more than two.
- [x] The flow report's trend line looks as before.
- [x] Commit as `feat(pages): combined display for SQL widgets`.

### Task 13: Scatter display

Needs Task 1. Add `scatter` with its named columns: one mark for each row over two titled numeric axes, a size column scaling marks, a series column giving color and shape, and the row's name and values in the tooltip. It prints its marks against the grid.

- [x] App-tests cover a named column that is missing or of the wrong type.
- [x] Commit as `feat(pages): scatter display for SQL widgets`.

### Task 14: Donut display

Needs Task 1. Add `donut`: the server keeps the five largest slices and folds the rest into `Other`, last and neutral, with the total and each share; the browser draws the ring with the compact total in its middle and a legend of every amount and share.

- [x] App-tests cover five rows or fewer left as they are, more folded exactly, and a negative amount left out.
- [x] Commit as `feat(pages): donut display for SQL widgets`.
