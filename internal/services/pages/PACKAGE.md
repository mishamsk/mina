# github.com/mishamsk/mina/internal/services/pages

## Purpose

- Serves page definitions: Mina's defaults for catalogued built-in pages, stored overrides, and custom pages, and validates every stored document.

## Implicit Contracts

- Page reads and full validation check SQL configuration only. Saves check syntax and permissions before the reference lease. Preview and stored reads share one slot through cleanup, with a two-second cancellation timer starting at admission.
- One decoder checks a whole document for writes, reads, and full database validation; widget configuration stays the written JSON text so omitted fields, `false`, empty arrays, and filter text survive unchanged.
- Every built-in page has a default in `builtinDefinitions`, detail templates included. A stored row replaces the default whole and stays until deleted, even when identical.
- Widget kinds keep their configuration rules in `widgetKinds` and their placement in `checkPlacement`; adding a kind changes neither the table nor stored layouts.
- Composition is host by host: `hosts` names what Accounts, Account and Account group require, and each also takes the read-only set in any order around it, as Overview and custom pages take it alone. The read-only set is the Overview and custom kinds, transactions only as compact previews, and `account_summary` and `account_register` only with `read_only` true; other pages keep their fixed composition.
- Detail templates name their primary: the Account register, the Member browser, and the Category or Tag `table` preview so a bare `transaction` opens its detail. An Account template's own summary and register are the account widgets bound to its shell and may omit `read_only`; every other account widget there fixes its entity.
- Editability follows the kind and form: the six management lists and full Transactions are editors. A page holds at most one, checked before composition, and it is the page's primary, checked after so an editor off its home page reports where it is not allowed.
- Every controls widget is named by exactly one table's `controls`, checked before composition; composition admits them wherever their table sits, and a table's query never reads its controls widget.
- Profiles report a page's declared scope and editor for the shell's page roles, from the same decoder and editor test, for every current page, a built-in default and a prepared write; writes are prepared, then stored, so the shell checks the candidate in between. Pages names no role.
- Widget switches are checked against each widget's decoded kind and form, and the header after composition: only a management list on the page offers `create`, and `entity_title` and `{id}` links need a page scope, `{id}` one naming a leaf or member. A `divider` takes no switch at all.
- Markdown text is checked only for being nonblank and is never parsed or sanitized here; the browser's Markdown widget owns safe rendering.
- Scope is declared, never inferred from IDs: each detail template must declare exactly its default URL scope. Decoding checks only what a kind may bind on its page, and placement checks that a template's required widgets bind `shell`. Overview and custom pages may fix one scope or read it from the URL, which compact previews and account widgets inherit with `shell` or replace with their own fixed or URL scope; Accounts and Account templates take fixed bindings, and Account templates also shell bindings, the preview's and their own pair's; account widgets have no default entity, so they always bind one; group URL inputs on one page read the shared `prefix` key, so they must name one entity kind; flow reports, whose selectors fix a selection, and other kinds take none there, and the other native lists take none at all. A detail template's declared scope picks its composition and drives config checks, so a Category leaf needs the Accounts breakdown, a Category group names child categories by group and child path, and an inheriting Member browser rejects member filter terms.
- A fixed scope is a reference checked like configuration: a leaf or member by ID, a group by path at or under. A page scope problem is reported at `scope.*` on save and as a `scope` notice on every widget that inherits it.
- Writes check references while holding the shared reference lease through the upsert, and reject the first unresolved one by indexed field. Reads and validation report each distinct problem once per widget and field as notices and warnings without changing the document.
- References use IDs, exact names, or at-or-under paths per [hierarchy semantics](../../../docs/hierarchy-semantics.md); filter terms come from the transaction DSL parser, and flow-report checks come from `dataaggregates`, and saved previews take 1–8 rows; a `table` preview needs a scope resolving to a Category or Tag and takes no filter. Only unbound flow reports accept selectors. Saved chart exclusions match the breakdown independently of rank or membership. A single included Category path accepts both IDs and immediate child paths.
- A future anchor date is rejected only on save; the omitted CPI base is never written, so it keeps following the latest published month.

## Boundaries

- Owns: built-in page defaults, page document validation, page composition rules, and reference notices.
- Does not own: report or filter semantics (`dataaggregates`, `transactions`), persistence (`internal/store`), or browser rendering.
