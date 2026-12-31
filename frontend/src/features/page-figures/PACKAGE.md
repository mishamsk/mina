# frontend/src/features/page-figures

## Purpose

- Words every figure of a report page in the format its author chose, draws live text and owns the `stat` widget kind.

## Implicit Contracts

- [Report pages](../../../../docs/report-pages.md#formats) owns the formats. The server returns exact figures as text. A format that does not take its column's type counts as absent, which `fittingFormats` decides once for every display of a SQL widget.
- A compact figure is rounded before its unit is picked. Exact amounts come from the ledger feature and dates from `utils/date`, so a page and the rest of Mina word them alike. A point in time reads in the browser's time zone, in a table and in a chart.
- Without a format a decimal reads grouped. An integer reads as plain digits in live text, on a scatter and as a bar's name, where it may be a year, and grouped in a table and in a chart's tooltip. A bar's label and a chart's axis are compact. An axis label is empty for a value it would have to round, so that no such value is a tick.
- The server names a figure by what stands between its braces, and the browser finds it by that text. A figure the last answer lacks is loading while a read runs and `unavailable` otherwise, also when the first read failed. One it holds stays through a refresh and after a failed one.
- `FiguresFrame` reads the figures of one widget and draws its error, its card and one line for each failed variable. The text shows before its figures do, except a big number's value. Its unbroken figures get smaller by arithmetic until they fit the card.
- The server works out a measure, its baseline and its change. This feature words them and decides between a value and a marker: a count shows `matched`, a measure in state `failed` reads `unavailable`, and any other without a `value` reads `no value`.

## Boundaries

- Owns: figure formatting for text, tables and charts, live text, figure markers, failure lines and the big number.
- Does not own: requests (`page-reads`), Markdown (`layout-widgets`), series colors, legends and chart layout (`components`), or table cells (`sql-widget`).
