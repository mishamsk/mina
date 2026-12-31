# frontend/src/features/page-figures

## Purpose

- Words every figure of a report page in the format its author chose, draws live text and owns the `stat` widget kind.

## Implicit Contracts

- [Report pages](../../../../docs/report-pages.md#formats) owns the formats. The server returns exact figures as text and checks a format against its type, so a format that does not take the type is ignored here: a kept snapshot may meet a newer configuration.
- A compact figure is rounded before its unit is picked. Exact amounts come from the ledger feature and dates from `utils/date`, so a page and the rest of Mina word them alike.
- A figure without a format reads grouped in a table or chart and an integer reads as plain digits in text, where it may be a year.
- The server names a figure by what stands between its braces, and the browser finds it by that text. A figure the answer lacks is loading while a read runs and `unavailable` otherwise, so an edited page never shows a stale or empty figure.
- `FiguresFrame` reads the figures of one widget and draws its error, its card and one line for each failed variable. The text shows before its figures do.
- The server works out a measure, its baseline and its change. This feature words them and decides between a value and a marker: a count has no `value`, and a null `value` of any other measure reads `no value`.
- Every place that names a failed variable takes its words from `failureText`.

## Boundaries

- Owns: figure formatting for text, tables and charts, live text, figure markers, failure lines and the big number.
- Does not own: requests (`page-reads`), Markdown (`layout-widgets`), series colors, legends and chart layout (`components`), or table cells (`sql-widget`).
