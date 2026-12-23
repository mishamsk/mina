# github.com/mishamsk/mina/internal/services/pages

## Purpose

- Serves page definitions: Mina's defaults for catalogued built-in pages, stored overrides, and custom pages, and validates every stored document.

## Implicit Contracts

- Page reads and full validation check SQL configuration only. Saves check syntax and permissions before the reference lease. Preview and stored reads share one slot through cleanup, with a two-second cancellation timer starting at admission.
- One decoder checks a whole document for writes, reads, and full database validation; widget configuration stays the written JSON text so omitted fields, `false`, empty arrays, and filter text survive unchanged.
- Every built-in page has a default in `builtinDefinitions`, detail templates included. A stored row replaces the default whole and stays until deleted, even when identical.
- Widget kinds keep their configuration rules in `widgetKinds` and their placement in `checkPlacement`; adding a kind changes neither the table nor stored layouts.
- Detail templates name their primary: the Account register, the Member browser, and the Category or Tag preview so a bare `transaction` opens its detail.
- Editability follows the kind and form: the six management lists and full Transactions are editors, and a page holds at most one, checked before and apart from each page's composition.
- Every controls widget is named by exactly one table's `controls`, checked before composition; list pages, Transactions and Member admit them beside their table, and a table's query never reads its controls widget.
- Widget switches are checked against each widget's decoded kind and form, and the header after composition: only a management list on the page offers `create`, and `entity_title` and `{id}` links need a page scope, `{id}` one naming a leaf or member. A `divider` takes no switch at all.
- Markdown text is checked only for being nonblank and is never parsed or sanitized here; the browser's Markdown widget owns safe rendering.
- Scope is declared, never inferred from IDs: each detail template must declare exactly its default URL scope, and every widget whose kind accepts that entity must bind `shell`. Overview and custom pages may fix one scope or read it from the URL, which compact previews inherit with `shell` or replace with their own fixed or URL scope; group URL inputs on one page read the shared `prefix` key, so they must name one entity kind; flow reports, whose selectors fix a selection, and other kinds take none there, and native lists take none at all. A detail template's declared scope picks its composition and drives config checks, so a Category leaf needs the Accounts breakdown, a Category group names child categories by group and child path, and an inheriting Member browser rejects member filter terms.
- A fixed scope is a reference checked like configuration: a leaf or member by ID, a group by path at or under. A page scope problem is reported at `scope.*` on save and as a `scope` notice on every widget that inherits it.
- Writes check references while holding the shared reference lease through the upsert, and reject the first unresolved one by indexed field. Reads and validation report each distinct problem once per widget and field as notices and warnings without changing the document.
- References use IDs, exact names, or at-or-under paths per [hierarchy semantics](../../../docs/hierarchy-semantics.md); filter terms come from the transaction DSL parser, and flow-report checks come from `dataaggregates`, and saved previews take 1–8 rows. Only unbound flow reports accept selectors. Saved chart exclusions match the breakdown independently of rank or membership. A single included Category path accepts both IDs and immediate child paths.
- A future anchor date is rejected only on save; the omitted CPI base is never written, so it keeps following the latest published month.

## Boundaries

- Owns: built-in page defaults, page document validation, page composition rules, and reference notices.
- Does not own: report or filter semantics (`dataaggregates`, `transactions`), persistence (`internal/store`), or browser rendering.
