# Transaction Filter DSL

This document owns the transaction filter language: grammar, fields, matching semantics, limits, and error behavior. It serves `GET /api/transactions`, saved widget filters and the filter variables of [report pages](report-pages.md), which add [records](#over-records) and [named values](#named-values). On that endpoint the `filter` query parameter carries one expression string and is the only composable filtering input. `transaction_class`, `search`, `anchor_date`, `sort`, `sort_dir`, `limit`, and `offset` remain separate parameters outside the expression.

## Grammar

- A filter is a logical expression of terms joined by `and` and `or`, negated by `not`, and grouped with parentheses. `not` binds more tightly than `and`, and `and` binds more tightly than `or`; adjacent expressions must include `and` or `or`.
- Keywords `and`, `or`, and `not` are case-insensitive.
- Whitespace outside quoted values is insignificant, including around fields, operators, values, keywords, and parentheses. Whitespace inside a quoted value is data, and values containing whitespace must be quoted: `member : "Avery Blake"` is valid while `member : Avery Blake` is not.
- Membership terms have the shape `field:value`. Unquoted values cannot contain a colon; values containing a colon must be double quoted so the membership separator is unambiguous.
- Comparison terms use `field OP value`, where `OP` is one of `=`, `>`, `>=`, `<`, or `<=`.
- Values containing whitespace, parentheses, quotes, or colons beyond the membership separator must be double quoted with `"…"`, except [named values](#named-values); inside quotes, `\"`, `\\`, and `\*` represent a quote, backslash, and literal asterisk respectively. The asterisk escape distinguishes an exact entity FQN equal to `*` or ending in `:*` from an all-entity or hierarchy scope.
- An empty expression is invalid; `filter` must contain at least one term.
- Valid examples include `amount > 5`, `amount=19..20`, `member : "Avery Blake"`, `memo:"%dinner%"`, `not transaction:#42`, and `(tag:A or tag:B) and not lifecycle:cancelled`.

## Fields

- Membership fields: `account`, `category`, `tag`, `member`, `recurring_definition`, `currency`, `role`, `class`, `lifecycle`, `settlement`, `shape`, `memo`, `transaction`, `record`, `bank_line`.
- Comparison fields: `amount`, `amount_usd`, `initiated`, `pending`, `posted`.
- Field names are lowercase and case-sensitive.

### Value vocabularies

- `account`, `category`, `tag`, and `recurring_definition` take exact FQN or prefix-scoped values (for example `account:"checking:Chase"` and `category:"Food:*"`) as defined in Hierarchy scoping; `member` takes an exact household-member name. All five entity-valued fields also take an unquoted `#<entity-id>` literal, which matches that stable positive signed 64-bit ID from 1 through 9223372036854775807 exactly; quote a human-readable value beginning with `#` to keep it in name/FQN form.
- `recurring_definition` matches direct definition provenance, independently of lifecycle selection, including expected, active, and cancelled transactions and future projections. IDs also match provenance from cancelled definitions; FQNs and hierarchy scopes use active definitions, as for other entities. Negation includes transactions without recurring provenance.
- `transaction` and `record` take only the unquoted `#<id>` literal, the stable ID of one transaction or journal record.
- `memo` takes a pattern for the whole memo, ignoring case, as DuckDB's `ILIKE` does: `%` is any text and `_` any one character. `memo:"%lisbon%"` matches a memo that contains the word and `memo:"lisbon"` one that is only that.
- `currency` takes ISO 4217 codes or quoted crypto codes prefixed with `C::`, for example `currency:"C::BTC"`. Fiat values normalize to uppercase and must be exactly three letters; the `C::` prefix keeps the remainder of the value verbatim.
- `role` takes a `RecordRole` enum value: `expense`, `refund`, `income`, `clawback`, `exchange`, `adjustment`, `balance`.
- `class` takes a `TransactionClass` enum value: `spend`, `income`, `refund`, `clawback`, `transfer`, `currency_exchange`, `adjustment`, `mixed`.
- `lifecycle` takes a `LifecycleStatus` enum value: `active`, `expected`, `cancelled`.
- `settlement` takes a `SettlementSummary` enum value: `pending`, `posted`, `mixed`, `not_applicable`.
- `shape` takes a `TransactionShapeType` enum value: `spend`, `refund`, `income`, `clawback`, `adjustment`, `exchange`, `transfer`.
- `bank_line` takes `unreconciled` or `reconciled` and matches a [bank line](import-semantics.md#terms) with that reconciliation status; a record that is not a bank line matches neither. The [review list](import-semantics.md#review) is `bank_line:unreconciled and lifecycle:active`.
- `amount` and `amount_usd` take nonnegative decimals within DECIMAL(18,8) precision. Equality also accepts an inclusive atomic interval `lower..upper`, with two nonnegative bounds and lower no greater than upper; equal endpoints match exactly. Intervals are unsupported for other operators and fields.
- Date and timestamp values accept an absolute civil date (`YYYY-MM-DD`), an RFC3339 timestamp, or a signed relative offset such as `-30d` or `+1w`. Units are `s`, `m`, `h`, `d`, `w`, `mo`, `y`; `mo` means calendar months so `m` can mean minutes. Relative offsets resolve against one server instant per read, which [Reference zone](#reference-zone) names, never wall time by another path. Calendar-month and calendar-year offsets preserve the clock's time and use calendar normalization rather than clamping: overflow from a nonexistent target date rolls forward (`2024-01-31 +1mo` becomes `2024-03-02`, and `2024-02-29 +1y` becomes `2025-03-01`).

### Field cardinality

- `account`, `category`, `tag`, `member`, `currency`, `role`, `shape`, `memo`, `record`, and `bank_line` are multi-valued per transaction.
- `class`, `lifecycle`, `settlement`, `recurring_definition`, and `transaction` are single-valued per transaction; contradictory conjoined terms still parse and simply match nothing.
- Browser presentation and editing behavior for these cardinalities is owned by the [web UI design](webui-design.md#tables-and-filtering).

## Matching semantics

- Every leaf term is a transaction-level predicate unless a page's filter variable picks [records](#over-records). For record-derived fields — account, category, tag, member, currency, role, memo, record, bank_line, pending, posted — the term means "at least one active journal record satisfies this". Transaction-derived fields test the attribute directly: `transaction` reads the transaction's own ID, `lifecycle` reads the lifecycle column, `settlement`, `shape`, and `class` use their server-derived summaries, and `initiated` compares the transaction's initiated civil date. Amount terms test semantic candidates below. Boolean operators compose complete transaction-level predicates.
- A record keeps its ID only while an edit retains it, so a `record` term stops matching once its record is removed or replaced. Projected transactions have no stored IDs: `transaction` and `record` terms never match them, and their negations do. The table a page's filter variable gives SQL never holds a projected transaction, but a list that names the variable may show one.
- Entity-ID literals compare journal-record references or direct recurring-definition provenance directly by stable ID without name/FQN resolution. When a filter runs, a well-formed ID that does not exist matches nothing; [Errors](#errors) says when a page refuses one.
- `account:A and account:B` matches a transaction holding records on both accounts, because each term is an independent record-level existence test. Only a filter over records asks for both on one record.
- `not term` matches transactions where the complete transaction-level predicate `term` is false, including amount terms evaluated over semantic candidates. Negation respects hierarchy scoping identically to the positive form.
- Single-valued transaction attributes conjoined with contradictory terms simply match nothing; validation does not special-case them.

### Over records

- A page's filter variable with `over` set to `records` picks records, each judged by itself. `and` means the same record: `account:Checking and category:Groceries` matches nothing unless one record carries both.
- A value a record lacks fails the plain term, so `not memo:"%gift%"` and `not category:Groceries` keep a record without one.
- Hierarchy scopes, entity-ID literals, exact names and `not` work as over transactions.
- A filter variable without `over`, the Transactions list and every filter written in a widget pick transactions.

| Reads | Fields |
| --- | --- |
| the record itself | `account`, `category`, `tag` (any tag it carries), `member`, `currency`, `role`, `memo`, `pending`, `posted`, `record`, `bank_line` |
| its whole transaction | `transaction`, `initiated`, `lifecycle`, `recurring_definition`, `class`, `shape`, `settlement` |
| the record's own absolute size | `amount`, whose currency suffix tests the record's currency, and `amount_usd`, which fails without a stored USD amount |

### Semantic amounts

These rules hold over transactions.

- Candidates are every server-derived shape amount, separately by shape and native currency, as defined in [accounting semantics](accounting-semantics.md). Aggregate the shape's signed contributions first, then compare their absolute magnitude. Transfer candidates accompany economic shapes; compact-row primary amounts do not limit candidates. Never sum currencies or construct a transaction-wide total.
- Ten expense records of 10 supply spend 100, not ten candidates of 10. Spend 54 plus lending 18 supplies 54 and 18, not funding 72. Spend 100 plus refund 20 supplies 100 and 20, not net 80 or total 120. Exchange supplies sold and bought amounts separately; adjustments and transfers preserve their shape aggregation, including meaningful zero.
- `amount` compares native magnitude; `amount_usd` compares the magnitude of the same shape/currency candidate's stored USD aggregate. Missing contributors or an out-of-range USD aggregate make only that USD candidate unavailable. No partial sum, zero substitution, or query-time conversion is allowed; its native amount remains available.
- Each comparison independently requires a candidate. Amounts 10 and 100 satisfy `amount>19 and amount<20`, including when parenthesized. `amount=19..20` requires one candidate inside both inclusive bounds and fails for those amounts. Exact equality remains an ordinary comparison; separate bounds are never fused.
- NOT negates the complete predicate: `not amount_usd=19..20` also matches transactions with no available USD candidates. Account, category, tag, member, role, shape, and class filters select transactions without restricting or recomputing amount contributions; a category matching one expense contribution of 10 still tests the full spend amount of 100.

### Explicit amount currencies

- `amount` accepts an optional currency suffix with no separating whitespace: `amount=50USD`, `amount>19EUR`, or `amount=19..20USD`. The suffix applies to the entire comparison or interval and must match the same semantic candidate's native currency. Fiat codes normalize to uppercase; crypto uses the existing `C::` prefix and preserves token case, with the complete operand quoted, for example `amount="0.1C::BTC"`. Supply a range's currency once after its upper bound; per-bound suffixes are invalid.
- Without a suffix, `amount` considers every native currency. `amount_usd` compares stored USD equivalents across all candidates and does not accept a currency suffix. Neither field performs query-time conversion.
- Over transactions, standalone `currency:` terms only test membership. They never qualify amount candidates, regardless of AND, OR, NOT, or grouping. A transaction containing spend 100 USD and 19.50 EUR matches `currency:USD and amount=19.5`, but fails `amount=19.5USD`. `currency:EUR and amount=100USD` independently requires EUR membership and a USD amount of 100; `not amount=19..20USD` means no USD candidate lies inside that interval.
- Over records, both terms test the one record, so `currency:USD and amount=19.5` picks the same records as `amount=19.5USD`.

## Hierarchy scoping

- For `account`, `category`, `tag`, and `recurring_definition`, a quoted value ending in an unescaped `:*` scopes the term to that node and all its active descendants (for example `category:"Food:*"`); the quoted value without the suffix matches that exact FQN only. A bare `*` scopes to all entities of the kind. A literal asterisk is otherwise ordinary FQN content; an exact FQN equal to `*` or ending in `:*` escapes the relevant asterisk (for example `tag:"\*"` and `category:"Compat:\*"`).
- Scope values need not name a stored entity, because intermediate hierarchy segments are implicit groups. When a filter runs, a scope with no active entity at or under it matches nothing; [Errors](#errors) says when a page refuses one. Exact human-readable FQN values must resolve to an existing active entity; entity-ID literals compare directly without reference resolution.
- Member values never scope; they match one name exactly.

## Named values

- `$(name)` reads one of a page's values or lists, `$(query.figure)` one figure of its queries or periods, and `$(today)` the page's date. A page's filter variables, a widget's own `filter` and a list request that names a page may read names. Everywhere else a name is an invalid request. A filter names no other filter.
- A name is the whole value, unquoted: no interval, currency suffix, offset or other text around it. `category:"$(housing)"` is a category with that name.

| Position | Takes |
| --- | --- |
| after `:` on `account`, `category`, `tag`, `recurring_definition`, `member` | a text or a text list |
| after `:` on `transaction`, `record` | an integer or an integer list |
| after `:` on `memo` | a text, read as a pattern |
| after a comparison on `initiated`, `pending`, `posted` | a date |
| after a comparison on `amount`, `amount_usd` | a decimal or an integer |

- A text on `account`, `category`, `tag` or `recurring_definition` is a path: it matches the active entity at that path and every active entity under it, without `:*`. A text on `member` is that exact name, which must exist.
- A name's value follows the rules for a literal in its place, whether the page saves it, one read is given it or a query returns it: a negative or out-of-range amount, an ID below 1, an invalid FQN and a missing member fail the filter.
- A name reads alike for stored and projected transactions.
- A list matches when any element does. An empty list or a missing figure matches nothing and its negation everything.

## Default exclusion

- Without `filter`, expected transactions are excluded by default. Supplying any filter expression disables that implicit exclusion; the expression is then solely responsible for including or excluding lifecycle states.

## Composition with `transaction_class`

- The `transaction_class` query parameter and the parsed expression are independent predicates combined with AND. A request may supply either, both, or neither. A `class:` term inside the expression narrows further under the same AND.

## Limits

- Structural expression syntax outside quoted `account`, `category`, `tag`, `member`, and `recurring_definition` values is limited to 4096 characters; quoted reference payloads are excluded so every otherwise-valid existing FQN or member name remains filterable. Expressions containing more than 100 terms, nested deeper than 10 levels, or using a relative-offset magnitude above 100000 units are rejected as invalid requests. A named value counts as written. These caps are deliberate guardrails against pathological input, not semantic boundaries.

## Errors

- Parse failures return the standard invalid-request envelope with a message naming the offending token and its byte offset. Missing boolean operators, malformed term forms, and violated limits report the applicable requirement. When a page refuses a filter, the message starts with the field, such as `widgets[0].config.filter` or `variables[0].expression`.
- When a filter runs, an exact name without an active entity returns HTTP 400 with public code `invalid_request` and message `transaction filters reference missing or inactive resource`, while a hierarchy scope or a well-formed ID that finds nothing is no error. Hidden entities resolve normally.
- Saving a page checks what its filters name, and a preview what its filter variables name. Both refuse a missing ID or scope as they do a missing name: see [filter tables](report-pages.md#filter-tables).
- Invalid value shapes — unknown fields, bad enum values, malformed dates, negative or out-of-range amount operands, invalid currency suffixes, and missing, malformed, negative, reversed, or out-of-range interval bounds — are invalid requests. An interval counts as one term under the existing syntax and term limits.
- A malformed entity-ID literal is an invalid request with `entity-ID literal must use # followed by a positive base-10 integer`; fields outside `account`, `category`, `tag`, `member`, `recurring_definition`, `transaction`, and `record` reject entity-ID literals as unsupported. `transaction` and `record` reject every other literal.
- A name that is unknown, of the wrong type for its position, another filter, or in a field that takes none is an invalid request with the byte offset of the value.

## Reference zone

- Relative offsets use the transactions service clock, or in a filter that reads a page's names the instant that fixes `today` for the read. `initiated` applies the offset in the server clock's location and compares the resulting civil date there. `pending` and `posted` apply the offset in UTC and compare instants. Days and weeks are calendar units. Seconds, minutes and hours measure elapsed time.
- RFC3339 timestamps require an explicit `Z` or numeric offset and normalize to UTC. `initiated` compares literal civil dates directly and uses the UTC civil date of an RFC3339 timestamp. Bare civil dates used with `pending` or `posted` resolve to midnight UTC, so an upper bound such as `posted<=2024-06-04` excludes timestamps later that day.
