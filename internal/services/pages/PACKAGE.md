# github.com/mishamsk/mina/internal/services/pages

## Purpose

- Serves page definitions: Mina's defaults for catalogued built-in pages, stored overrides, and custom pages, and validates every stored document.

## Implicit Contracts

- One decoder checks a whole document for writes, reads, and full database validation; widget configuration stays the written JSON text so omitted fields, `false`, empty arrays, and filter text survive unchanged.
- Before upgrading a development database, manually remove any saved transaction preview filters that use `amount_usd`. Mina preserves filter text without rewriting it or accepting `amount_usd` as an alias. An unsupported filter can block startup with full validation and prevent page listing even with shallow validation.
- All fifteen built-in IDs are reserved; only IDs with a default in `builtinDefinitions` are served or stored. A stored row replaces the default whole and stays until deleted, even when identical.
- Widget kinds keep their configuration rules in `widgetKinds` and their placement in `checkPlacement`; adding a kind changes neither the table nor stored layouts.
- Writes check references while holding the shared reference lease through the upsert, and reject the first unresolved one by indexed field. Reads and validation report each distinct problem once per widget and field as notices and warnings without changing the document.
- References use IDs, exact names, or at-or-under paths per [hierarchy semantics](../../../docs/hierarchy-semantics.md); filter terms come from the transaction DSL parser, and flow-report checks come from `dataaggregates`, and saved previews take 1–8 rows. Saved exclusions must match the report breakdown.
- A future anchor date is rejected only on save; the omitted CPI base is never written, so it keeps following the latest published month.

## Boundaries

- Owns: built-in page defaults, page document validation, page composition rules, and reference notices.
- Does not own: report or filter semantics (`dataaggregates`, `transactions`), persistence (`internal/store`), or browser rendering.
