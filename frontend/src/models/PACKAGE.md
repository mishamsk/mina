# frontend/src/models

## Purpose

- Owns frontend UI-state shapes, canonical transaction-filter and sorting values, and page definition and widget types; none are generated API DTOs.

## Implicit Contracts

- Transaction-entry drafts own their active tab; UI preferences contain only theme and sidebar state.

- Account, Category, and Tag hierarchy scopes share canonical descendant-filter construction; a fixed page scope serializes to the same stable-ID or descendant term.

- Recurring-definition membership chips share entity FQN, scope, and string ID-literal handling and expose only any-of and none-of operators.
- Transaction filters retain the original DSL text, including an explicitly empty invalid value, require explicit boolean operators, tokenize on space, tab, CR and LF and trim Unicode whitespace at keyword, field, value and membership boundaries like the service, accept complete quoted values and nonempty comparison operands before editable canonicalization, decode DSL quote, backslash, and literal-asterisk escapes, distinguish unquoted entity-ID literals from quoted human-readable `#` values, stop structural parsing at the backend's nesting cap, parse the row-renderable subset into ORed rows of ANDed membership, initiated-date range, and amount-condition chips, and serialize frontend-built expressions canonically with explicit grouping for each OR row; unsupported expressions keep their exact source for read-only Advanced display, REST and URL state share that source, and structured cache signatures distinguish every field and an absent filter from an explicitly empty one.
- Amount conditions preserve exact and strict comparisons, atomic inclusive intervals, explicit native currency suffixes, and repeated fields as separate chips; paired comparisons never become Between. Decimal draft comparison uses scaled integer text to preserve all eight fractional digits.
- Membership chips model `any of`, `all of`, and `none of` directly; equivalent conjoined same-field negations merge into one `none of` chip, and a one-value `all of` uses redundant grouping as a UI round-trip hint without duplicating its backend predicate. Enum vocabularies are constrained by generated REST types, and the row adapter rejects structures it cannot represent without semantic loss, including empty entity values rejected by REST.
- Entity-overview links construct only their owning exact or descendant FQN scope; literal asterisks stay distinct from the `:*` scope marker.
- Entity-chip mutations require row-renderable filters; Advanced expressions remain unchanged until Clear. Exact entity activation narrows a same-field hierarchy scope instead of joining the scope's alternatives, and same-text human and stable-ID predicates remain distinct alternatives.
- Required drill-down and preview scopes remain independently ANDed with activated entity filters without duplicating exact predicates already required in a row; member drill-downs replace URL-backed member chips with their fixed `#<id>` member literal, no-op scope removal preserves the exact source and chip order, and removing a member-only OR alternative preserves its match-all meaning rather than narrowing the expression.
- Category and Tag scopes encode exact FQNs or explicit `:*` prefixes in the expression; entity-ID literals retain their `#<entity-id>` representation independently from human-readable values.
- Status view selection, filters, pagination, and detail identity are URL query state rather than frontend-owned persisted models.
- Editable journal-record drafts retain server record identities; only newly introduced draft records lack an identity.
- Page definition and widget types follow the [page and widget contract](../../../docs/frontend-architecture.md#pages-and-widgets). Detail definitions omit entity identity. Both account kinds take their generated configurations, whose `read_only` hides their writes. The `sql` kind uses the generated preview configuration. The `flow_report` configuration uses the generated household flow query. List widgets select their filters from generated list queries, with an additional `hide_zero_balances` flag for Accounts. `category_list` takes one optional economic intent. The `transactions` kind uses `form` to select `preview` with the generated row `limit`, optional `filter` and `style` or `full` with a filter, classes, search and sort from the generated transaction list query. The `recurring_list` configuration takes only `q` from the generated definition list query.
- Converted journal drafts retain the originating shorthand input fingerprint so saving can distinguish unchanged source input from later edits, including after reload.

## Boundaries

- Owns UI data shapes, transaction-filter canonicalization, and page and widget types as plain JSON-shaped data only.
- Does not own Mina's page definitions (`internal/services/pages`), generated API DTOs, transaction URL parsing or writing (ledger), or browser persistence and compatibility handling (services and stores).
