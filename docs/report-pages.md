# Report Pages

A page declares named variables once, and its SQL reads them by name. This document owns page variables, the names page SQL may use and how one block of a page is read. [Transaction Filter DSL](transaction-filter-dsl.md) owns the filter language, [accounting semantics](accounting-semantics.md) what a sum means and [web UI design](webui-design.md) what a reader sees.

## Variables

- A page definition may hold `variables`, a non-empty array. Every variable has an `id`, a `kind` and a `label` for people.
- An id matches `^[a-z][a-z0-9_]*$` and is unique on the page. `today`, `records`, `cpi` and the names of the accounting tables SQL reads are reserved.

| `kind` | Fields | Example |
| --- | --- | --- |
| `value` | `type` (`date`, `integer`, `decimal` or `text`) and `value` | `{"id":"as_of","kind":"value","label":"As of","type":"date","value":"2026-06-30"}` |
| `list` | `type` (`text` or `integer`) and `values`, which may be empty | `{"id":"housing","kind":"list","label":"Housing","type":"text","values":["Home:Rent","Home:Power"]}` |

- A date is `"YYYY-MM-DD"`, a decimal is a string within `DECIMAL(18,8)` and an integer is a JSON number within 64 bits.
- `today` is built in and never declared: the server's date, fixed once for a whole read.

## Names in Page SQL

Page SQL is one read-only `SELECT` over the accounting tables. Values reach it as bound parameters, never as text.

| To read | Write | Type |
| --- | --- | --- |
| the server's date | `$today` | `DATE` |
| a date, integer or text value | `$as_of` | `DATE`, `BIGINT` or `VARCHAR` |
| a decimal value | `CAST($rate AS DECIMAL(18,8))` | `DECIMAL(18,8)` |
| whether a list holds something | `list_contains($housing, c.fqn)` | `BOOLEAN` |
| a list as rows | `FROM unnest($housing) AS t(path)` | `VARCHAR` or `BIGINT` |

- A decimal is refused outside exactly that cast, because an uncast one computes wrong numbers.
- Names are case-sensitive in `$name`. Positional parameters, unknown names, and fields or elements of a name are refused.
- A CTE cannot take the id of a page variable. It may take the name of an accounting table, which it then hides.
- `date_trunc` returns a timestamp: write `CAST(date_trunc('year', $today) AS DATE)`.
- An unnested empty list has no element type: cast its column, as in `lower(CAST(path AS VARCHAR))`, before a text function.
- `$today` is the page's date. `current_date` is the database's own clock.

## Reading a Block

- A read is one SQL widget with its session inputs. It uses one `today` and stops after two seconds.
- An input `<id>=<value>` replaces a `value` variable for that read only. The text after the first `=` is parsed by the variable's type.
- An unknown id, a variable of another kind, a repeated id or a value of the wrong type is an invalid request that starts `input:`.
- A failed query is an invalid request that starts `query:`. Other blocks of the page read normally.
- The answer carries `today`, the date it used, and `today_ends_at`, the instant that date ends on the server.
- A preview takes the unsaved `variables` and checks them as a save does. A save names a problem by field, such as `variables[0].value` or `widgets[2].config.query`.
