# frontend/src/features/page-figures

## Purpose

- Words every figure of a report page in the format its author chose.

## Implicit Contracts

- [Report pages](../../../../docs/report-pages.md#formats) owns the formats. The server returns exact figures as text and checks a format against its type, so a format that does not take the type is ignored here: a kept snapshot may meet a newer configuration.
- A compact figure is rounded before its unit is picked. Exact amounts come from the ledger feature and dates from `utils/date`, so a page and the rest of Mina word them alike.
- A figure without a format reads grouped in a table or chart and an integer reads as plain digits in text, where it may be a year.

## Boundaries

- Owns: figure formatting for text, tables and charts.
- Does not own: series colors, legends and chart layout (`components`), or table cells (`sql-widget`).
