# Report Pages

A page declares named variables once, and its filter variables and SQL read them by name. This document owns page variables, the names page SQL may use and how one block of a page is read. [Transaction Filter DSL](transaction-filter-dsl.md) owns the filter language, [accounting semantics](accounting-semantics.md) what a sum means and [web UI design](webui-design.md) what a reader sees.

[`scripts/report-demo/page.json`](../scripts/report-demo/page.json) is a whole report written this way: a household's year on four printed sheets, with every date worked out from `today`. `just report-demo` serves it on demo data.

## Variables

- A page definition may hold `variables`, an array. Every variable has an `id`, a `kind` and a `label` for people.
- An id matches `^[a-z][a-z0-9_]*$` and is unique on the page. `today`, `records` and `cpi` are reserved.

| `kind` | Fields | Example |
| --- | --- | --- |
| `value` | `type` (`date`, `integer`, `decimal` or `text`) and `value` | `{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-06-30"}` |
| `list` | `type` (`text` or `integer`) and `values`, which may be empty | `{"id":"housing","kind":"list","label":"Housing","type":"text","values":["Home:Rent","Home:Power"]}` |
| `period` | optional `grain` (`month` or `year`), `period_count` and `anchor_date` | `{"id":"review","kind":"period","label":"Review window","grain":"month","period_count":12}` |
| `query` | `sql`, and either `columns` (each figure's name and type) or `list` (`text` or `integer`) | `{"id":"dates","kind":"query","label":"Report dates","columns":{"year_start":"date"},"sql":"SELECT date_trunc('year', $as_of) AS year_start"}` |
| `filter` | `expression` in the [filter language](transaction-filter-dsl.md) and optional `over`: `transactions` (the default) or `records` | `{"id":"home","kind":"filter","label":"Home","over":"records","expression":"category:$(housing) and initiated<=$(as_of)"}` |

- A date is `"YYYY-MM-DD"`, a decimal is a string within `DECIMAL(18,8)` and an integer is a JSON number within 64 bits.
- `today` is built in and never declared: the server's date, fixed once for a whole read.
- A query is one read-only `SELECT` like a widget's. With `columns` it returns at most one row of exactly those columns and types, in any order; a whole number serves as a decimal. With `list` it returns one column of that type, whose NULLs are left out.
- A period is a run of calendar months or years that ends in the month or year of its `anchor_date`, or of `today` without one. It reads as a query's figures do: `first_day`, `last_day` and `grain`.
- A filter may read values, lists, query results, a period's figures and `$(today)`, never another filter.

## One Name, Two Spellings

| Where | Write | Example |
| --- | --- | --- |
| in a filter | `$(name)` as the whole value | `category:$(housing) and initiated<=$(today)` |
| in SQL, a value or a list | `$name` | `date <= $as_of AND list_contains($housing, category)` |
| in a filter, one figure of a query or a period | `$(query.figure)` | `initiated>=$(dates.year_start)` |
| in SQL, the figures of a query or a period | the one-row table `query` | `date >= (SELECT year_start FROM dates)` |
| in SQL, a filter | the table `name` | `record_id IN (SELECT record_id FROM home)` |
| in a transaction list's `filter`, a filter over transactions | `$(name)` alone | `"filter": "$(trips)"` |
| in a widget setting that takes only a page object | the bare id | `"filter": "home"`, `"reads": {"period": "review"}` |
| in the window of a [measure](#measures) | `$(name)` or `$(query.figure)` | `"to": "$(dates.cutoff)"` |

- A query's list reads like any other list, `$(name)` in a filter and `$name` in SQL.
- A text means different things in the two: on `account`, `category`, `tag` or `recurring_definition` in a filter it is a path that also matches everything under it, on `member` an exact name, and in SQL only the text.

## Names in Page SQL

Page SQL is one read-only `SELECT` over the whole accounting schema, `page` and `api_audit_entry` included, with a table written `account` or `mina.account`. Mina adds the page's names and its own [reserved tables](#reserved-tables). Values reach the query as bound parameters, never as SQL text.

| To read | Write | Type |
| --- | --- | --- |
| the server's date | `$today` | `DATE` |
| a date, integer, decimal or text value | `$as_of` | `DATE`, `BIGINT`, `DECIMAL(38,8)` or `VARCHAR` |
| whether a list holds something | `list_contains($housing, c.fqn)` | `BOOLEAN` |
| a list as rows | `FROM unnest($housing) AS t(path)` | `VARCHAR` or `BIGINT` |
| a query's or a period's figures | `FROM dates` | a table of exactly one row, one typed column per figure |
| a filter over transactions | `FROM trips` | a table of `transaction_id` |
| a filter over records | `FROM home` | a table of `record_id` and `transaction_id` |

- A bare name in `FROM` is first a `WITH` name in scope, then a filter, a period or a query with figures of the page, then an accounting table. `mina.account` always reads the accounting table.
- `$name` is case-sensitive. A table whose id is an SQL keyword is read in quotes: `FROM "any"`.
- `$today` is the page's date. `current_date` is the database's own clock.
- DuckDB fails a product of two stored amounts or rates once it reaches 100. Widen one: `amount * CAST(rate AS DECIMAL(38,8))`. Values, figures and `cpi.index_value` are wide already, so a record's spending in the prices of another month is `net_spend * base.index_value / cpi.index_value`, with `base` a second join of `cpi`.

## Functions and Results

- Any DuckDB function works, `median(x)` and `quantile_cont(x, q)` among them, except those that read or list files, run SQL given as text, change the database's state or show its settings and secrets. `FROM` takes no file, web address or other database either.
- Results show at most 8 decimals, rounded. A result that cannot be shown, as a division by zero or a number beyond `DECIMAL(18,8)`, or 64 bits when whole, reads as no value.
- A timestamp without a zone, as `date_trunc` returns, shows as a date when no row has a time of day. A type without its own display, such as a list, shows as text.

## Filter Tables

- A filter's table holds every stored match in any lifecycle its expression admits, expected and cancelled ones included, and never a projection or a deleted row. `records` holds active transactions only.
- Joined with `records` on `transaction_id`, a filter over transactions gives every record of each active match. Joined on `record_id`, a filter over records gives only the records that match.
- A tag may sit on a balance record alone. A record filter then picks that record, whose contributions are NULL, so sum `net_spend` or `net_income`, or restrict `role`, rather than `amount`.
- The names, paths and ids in a page's filters, a widget's own `filter` included, and in the values and lists their terms read, must exist when the page is saved. A path needs an active entity at or under it. When one goes missing later, every widget that reads the filter shows a notice. An exact name that no longer exists also fails the filter; a path or an id then matches nothing.

## Reserved Tables

- `records` has one row per record of an active transaction. Expected, cancelled and deleted transactions are never in it.
- `net_spend` and `net_income` are the record's [contribution](accounting-semantics.md#contributions), the rule flow reports sum by too. A [flow report](household-flow-reporting.md) also has its own dates, scope and attribution.
- Each is NULL when the record's role does not count or it has no stored USD amount, and a sum over none is NULL. So write `coalesce(sum(net_spend), 0)`, and `coalesce(sum(net_income), 0) - coalesce(sum(net_spend), 0)` for net flow.
- To count what those sums leave out for lack of a USD amount, count records with `amount_usd IS NULL` and the `role` `expense` or `refund` for spending, `income` or `clawback` for income.
- `records` includes active transactions dated after today. Add `date <= $today` to leave them out.
- `cpi` has one row per month of the household's chosen price index, the same months, values and kinds the index read serves. It is empty when no index is chosen.

| Table | Columns |
| --- | --- |
| `records` | `record_id`, `transaction_id`, `date` (the initiated date), `role`, `account_id`, `account`, `category_id`, `category`, `member_id`, `member`, `tag_ids`, `tags`, `memo`, `currency`, `amount`, `amount_usd`, `net_spend`, `net_income` |
| `cpi` | `month` (its first day), `index_value`, `kind` |

- `account`, `category` and `tags` are FQNs and `member` is a name. `tags` and `tag_ids` are lists in the same order: `list_contains(tags, 'Trips:Coast')`.

## Formats

A format says how one figure reads. `formats` on a SQL widget maps a column's name to its format, for that column's table cells and for a chart's axis, labels, legend and tooltip.

| Format | Takes | Reads |
| --- | --- | --- |
| `usd` | integer, decimal | the exact amount, `19,604.72 $` |
| `usd_compact` | integer, decimal | `$18.4k`, `$1.2M`, `$412`, `−$800` |
| `usd_compact_signed` | integer, decimal | `+$1.1k`, `−$800` |
| `pct` | integer, decimal | `34%`, of a value already in percent |
| `pct_signed` | integer, decimal | `+12.4%`, `−0.8%` |
| `number` | integer, decimal | a grouped number, `1,204` |
| `date` | date | `Oct 31`, with the year when it is not this one |
| `month` | date | `Sep 2026` |
| `month_name` | date | `Sep` |

- In a chart an amount reads compact on the axis, value labels and legend and exact in the tooltip, whichever `usd` format its column has. A bar series without a format reads the same way without the symbol.
- A save refuses an unknown format. A format that does not take its column's type counts as absent, and one on a column the query does not return fails the read with a message that starts `formats:`.

## Live Text

A big number's `label`, `value` and `captions`, and the `text` of a Markdown block with `live`, quote page figures between double braces: `{{totals.spent | usd_compact}} through {{dates.cutoff}}`.

- A figure is a `value` variable, one figure of a query with columns or of a period, or `today`, with an optional format after a bar. The same text may quote any number of them.
- Without a format a text reads as written, an integer as plain digits, a decimal as a SQL table shows it and a date as `date`.
- A save refuses an unknown name, a list, a filter and an unknown format. Every `{{` in live text starts a figure; without `live` a Markdown block keeps it as written text.
- A value is only ever text: it is never read as Markdown, and a figure inside code or a link address stays as written.

## Measures

A big number may take its value from a measure over one filter instead of a text, and does when it has both. [Accounting semantics](accounting-semantics.md#contributions) says what each one counts.

| Field | Holds |
| --- | --- |
| `measure` | `net_spend`, `net_income`, `net_flow`, `count`, or `amount` with a filter over records |
| `filter` | the id of a filter variable, over transactions or records |
| `from`, `to` | the first and last initiated date: a date, or the name of a date value, a date figure or `today` |
| `compare` | optional `previous_year` |

- The figures read answers it under `measure`: the window it used, how many transactions or records `matched`, the exact `value`, the `unconverted` records left out, and with `compare` the `change_percent` and the `baseline`, which counts its own `unconverted`.
- `matched` counts what the filter picks whatever its role, so transfers alone give the net measures zero with matches. A `count` is its `matched` and always has a null `value`; a null sum means that records count and none has a stored USD amount.
- Its `state` is `missing` when a date of the window is missing, and `failed` when the filter or a date failed.

## Chart Displays

A SQL widget's `display` is `table` or one of these. `chart` beside it holds the settings of its display and names columns as the query returns them.

| `display` | Result | `chart` |
| --- | --- | --- |
| `trend` | the axis first, in date order when it is a date and in row order otherwise; then numeric series | none |
| `bar` | the axis first, in row order; then numeric series | `orientation`: `upright` (the default) or `sideways`; `stack`; `shares`, stacked too; `light`: series drawn lighter |
| `combo` | as `bar` | `lines`: up to two series drawn as lines; `light` |
| `donut` | a name, then a numeric amount | none |
| `scatter` | one mark for each row that has both `x` and `y`, in the columns its settings name | `x` and `y`, numeric; optional `size`, numeric, `series` and `name` |

- Give every column its own name with `AS`, because settings find a column by its name. A `light` series follows the series it restates.
- The server works out what a chart adds to its rows: with `stack` or `shares` a total for each row, and with `shares` each series' percent of its row, rounded to 8 decimals. A row that sums to zero has no shares.
- A donut of up to five rows keeps them as returned. With more, the server keeps the five largest of the rows not named `Other`, in row order, and adds up all the rest in a last row `Other`. It works out the total and each row's share of it. The amount's column names the total.
- `shares` and `donut` draw positive amounts only, and their totals, shares and `Other` count those alone. A negative amount has no share, comes after `Other` in a donut, and counts in the answer's `not_drawn`, which the card states under the chart.
- A single `sideways` bar of `shares` draws as a strip whose legend carries the amounts.
- A scatter's axis takes its column's name as its title. It reaches zero unless its values lie close together and far from it, as years do, and a whole number without a format reads as plain digits. A negative size draws the smallest mark.
- A result that does not fit its display and a setting that names no such column fail the read with a message that starts `display:`.

## Dependency Order

- Variables may be declared in any order and read each other by name. A read works out only the variables its block needs, each after those it reads itself. A filter runs once per read, and the queries and the measure that need it share its table. A list or a flow report makes it part of its own query.
- A save refuses a `$name` that is not a value or list of the page, a name of the wrong kind or type in a filter and a variable that needs itself. An unknown table or column, a type error in SQL and what a query returns show only when it runs.
- A page's answer lists under `reads` which variables each variable and each widget reads, directly or through others.

| A variable is | When | Then |
| --- | --- | --- |
| a value | it was worked out | whatever reads it gets that value |
| missing | its query returned NULL for the figure, or no row | it is NULL in SQL, and a filter term on it matches nothing |
| failed | its query broke, ran over two seconds or returned another shape, or its filter names an entity by an exact name that is gone or reads a value its term does not take | everything that needs it fails with its message |

- A list query that returns no row is an empty list, not a missing value. A term on an empty list matches nothing and its negation everything.

## Reading a Block

- A read is one block, a SQL widget, a big number or a live Markdown block, with its session inputs. All its queries see one snapshot of the ledger and one `today`, and each may run for two seconds.
- An input `<id>=<value>` replaces a `value` or `period` variable for that read only. The text after the first `=` is parsed by the variable's type, and for a period is `<grain>:<period_count>` or `<grain>:<period_count>:<anchor_date>`.
- An unknown id, a variable of another kind or a value of the wrong type is an invalid request that starts `input:`. The last input for an id wins.
- A failure of the block's own query is an invalid request that starts `query:`. A failed variable starts it with its own field instead, such as `variables[2].sql:`, and the first to fail is the one named. Blocks that do not need it read normally.
- The figures read of a big number or a live Markdown block starts over without a variable that failed, so its answer still comes from one snapshot. It gives each figure as `value`, `missing` or `failed`, and lists under `failures` every variable that failed by itself, with its label and the message above.
- The answer carries `today`, the date it used, and `today_ends_at`, the instant that date ends on the server.
- The browser reads such a block again when a session input it reads changes, and once `today_ends_at` passes: by a timer, or when a tab that slept becomes visible. The app itself never edits a page, so a page edited elsewhere shows when it is opened again or reloaded.
- A transactions list request may name a page with `page_id`, and its inputs with `input`. Its `filter` then reads that page's names, worked out in one read before the list's own. A failed variable is the invalid request above.
- A list widget may write the names in its own `filter`, or name a filter over transactions, `$(name)` alone. The browser then sends that variable's expression: only the server reads names. Such a list reads again when a session input that its filter reads changes.
- A household flow report request may name a page too, with `filter` holding the bare id of a filter variable. [Household flow reporting](household-flow-reporting.md#selections) says what the filter narrows. A flow report that names one reads again when a session input that the filter reads changes.
- An input control names one `value` variable by its bare id. The browser keeps what it sets for the session and sends it with every read of that page that depends on the variable, so those blocks follow it. The stored page does not change. A period control names one `period` variable the same way.
- A preview takes the unsaved `variables` and checks them as a save does. A save names a problem by field, such as `variables[0].sql` or `widgets[2].config.query`.
