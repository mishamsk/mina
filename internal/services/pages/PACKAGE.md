# github.com/mishamsk/mina/internal/services/pages

## Purpose

- Serves page definitions: Mina's defaults for catalogued built-in pages, stored overrides, and custom pages, and validates every stored document.

## Implicit Contracts

- Full validation checks SQL configuration only, and a page read parses SQL only to tell which variables each variable and widget reads. Saves check syntax and permissions before the reference lease. Preview and stored reads share one slot through cleanup. One read holds it once for all its queries, and each query has its own two-second cancellation timer.
- [Report pages](../../../docs/report-pages.md) owns variables and names in SQL. One clock reading per block read supplies `today`, relative filter dates and the date fields of the answer.
- A filter variable is parsed after every variable is decoded, with a resolver over the page's names, so declaration order does not matter, and again by each read that reaches it, so the filter parser alone applies the rules for literals to whatever a name holds by then. Where a filter term reads a value or list as entity paths or names, or as transaction or record IDs, what it holds is a saved reference placed at `variables[i].value` or `variables[i].values[j]`. It keeps the filters it comes from, because one value can be missing under `not` in one filter and not in another, and only widgets that need a filter show its notice. Whether a term under `not` then matches everything is a fact about all its references together, so `problems` decides it after checking them.
- A period is a name that holds a row of figures, as a query is, so filters, measures, live text and SQL read it by the one path for figures. `sqlNames` fills it in from `today` when a read's names are built, and a session input replaces it, so nothing runs for it and it reads nothing.
- One window rule serves a period on save, in a preview and as a session input: the configuration and anchor checks of `dataaggregates`, whose `WindowDays` gives its days. This package restates no limit, default or calendar arithmetic.
- `dependencies` is the one order of variables: saves and previews run it over all of them, which checks every query variable and refuses a cycle, and a read runs it over what its block needs. `pageReads` takes from it what every variable and widget reads: a page's answer carries that, so the browser parses no SQL, and notices follow it.
- `resolve` is the one path that works a block's names out. It fills in what each query returned before the next one runs, so later queries and filters read it. A figure left nil is missing. A failed variable ends a SQL read with its field. A figures read is partial: it starts over in a new snapshot without that variable, because a failed statement spoils its transaction, and marks all that needs it with the ID of the one that failed. A filter that cannot be compiled fails itself, not the query that reads it.
- A list widget's `filter` is an expression or one filter variable. `ParsePageFilter` works out what a list request's expression reads, for the `transactions` service, and `PageFilter` works out the filter variable a flow report names, entity IDs included, for `dataaggregates`. Each service owns its port and never imports this package.
- Live text is parsed here and in the browser by the same braces. The service checks each figure's name and format on save and never formats a value.
- A big number's measure runs after its names are worked out, in the same snapshot. The store adds up; this package moves the window for a comparison and works out the change.
- One decoder checks a whole document for writes, reads, and full database validation; widget configuration and variables stay the written JSON text so omitted fields, `false`, empty arrays, and filter text survive unchanged.
- The browser alone renders a figure, and ignores a format that does not take its type. The service checks a format's name on save, and on a read that the query returned its column.
- `arrange` is the one step between a query's rows and its display. It checks the shape, puts a trend over dates in their order and works out every total and share, so the browser computes none.
- Every built-in page has a default in `builtinDefinitions`, detail templates included. A stored row replaces the default whole and stays until deleted, even when identical.
- `widgetKinds` owns each kind's configuration, binding, envelope fields and editor capabilities. The decoder resolves `config.form` before checking scope and resolves capabilities from `config.read_only` for placement, header actions and profiles.
- Every controls widget is named by exactly one table's `controls`, checked before placement, which admits it wherever its table sits; a table's query never reads its controls widget. A period control sets one period variable, and a flow report or browse table reads one through `reads.period`. Multiple period controls require distinct titles.
- A `group` widget holds only its columns' shares; `markdown`, `sql` and `stat` widgets name it in `group`. Every named group exists.
- Profiles give the shell each readable page's scope, editor and URL inputs. The page scope wins over a widget reading the same URL key. The shell checks a prepared write's profile before storage.
- A rejected stored document, including an override, is absent from both catalogs and counts as missing for shell references. Reading it directly returns a server error with the decoder diagnostic. Full validation reports the row. Default views, replacement and deletion remain available.
- The header is checked after placement. `entity_title` and `{id}` links need a page scope, with a leaf or member for `{id}`. A link is an `https` URL or an in-app path whose `/` is followed by neither `/` nor `\` and holds no control character, so no browser reads it as another host.
- Markdown text is checked only for being nonblank and, when live, for its figures. It is never parsed as Markdown or sanitized here; the browser's Markdown widget owns safe rendering.
- The shell shares the fixed scope reference check with page configuration: a leaf or member by ID, a group by path at or under. A page scope problem is reported at `scope.*` on save and as a `scope` notice on every widget that inherits it.
- Page reads, writes, SQL previews and full validation load stored entities only when a document names one. SQL widget data reads never load the reference snapshot. Writes hold the shared lease through upsert and reject the first unresolved reference by indexed field. A notice's message is the same diagnostic writes and validation give, IDs included; its reference describes the missing entity without an ID for the browser to prefix with its subject. A page read repeats a problem as a notice on every widget it affects, while validation warns once, by the field that holds the reference.
- Transactions and records are referenced by ID only, and the reference read looks up just those the documents name.
- References use IDs, exact names, or at-or-under paths per [hierarchy semantics](../../../docs/hierarchy-semantics.md). Filter terms come from the transaction DSL parser and flow-report checks from `dataaggregates`. Saved previews take 1–8 rows. Saved chart exclusions match the breakdown independently of rank or membership. A single included Category path accepts both IDs and immediate child paths.
- A future anchor date, a report's or a period's, is rejected only on save and, for a period, in a preview or a session input; the omitted CPI base is never written, so it keeps following the latest published month.

### Widget binding and placement

- A page may declare a fixed entity or read one from its address. An omitted widget binding uses the kind's default. A widget can bind its own fixed or URL entity or inherit the declared page scope with `shell`. It follows the page only when it binds `shell` and the page reads its scope from the URL. Leaf URL inputs take an ID in `?account=`, `?category=`, `?tag=` or `?member=`. Group inputs share a path in `?prefix=` and must name the same entity kind.
- A page needs at least one widget. Any page may hold one editor, as its `primary_widget`, among any other widgets.
- Heading fields are `title` and `show_header`. Table fields add `fill` and `controls`, plus `show_add` for editors. Filling requires full width. Only editable management lists offer the header's `create` command.

| Widget | Optional fields | Binding |
| --- | --- | --- |
| `account_list`, `category_list`, `member_list`, `recurring_list`, `tag_list`, `template_list` | Table | None |
| `transactions` full | Table | None, Account, Category, Tag or Member |
| `transactions` browse | Table and `reads` | None, Account, Category, Tag or Member |
| `transactions` preview | Heading | None, Account, Category, Tag or Member |
| `account_register` | Heading and `fill` | Required Account |
| `account_summary` | Heading | Required Account |
| `controls`, `period_control` | Heading and `area` | None |
| `divider` | None | None |
| `flow_report` | Heading and `reads` | None or follow the page's Category or Tag |
| `balances`, `group`, `input`, `match_links`, `month_pulse` | Heading | None |
| `markdown`, `sql`, `stat` | Heading and `group` | None |

- Account summaries and registers require `config.read_only` true unless they follow the page.
- A management list with `config.read_only` omitted or false and a full browser are the editors. Only a full browser takes `suggest_categories`. Both preview styles take an optional filter.
- Reports with `reads.period` omit the three window fields. Only unbound reports take selectors and `filter`, the ID of a filter variable. A report following a Category leaf needs the Accounts breakdown. For a Category group it names children by group and child path.

## Boundaries

- Owns: built-in page defaults, page document and variable validation, widget placement rules, and reference notices.
- Does not own: report or filter semantics (`dataaggregates`, `transactions`), persistence (`internal/store`), or browser rendering.
