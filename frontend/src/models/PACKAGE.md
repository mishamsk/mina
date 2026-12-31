# frontend/src/models

## Purpose

- Owns frontend UI-state shapes, canonical transaction-filter and sorting values, the page role table with its addresses, and the widget types the UI adds to the generated page definition; none are generated API DTOs.

## Implicit Contracts

- Transaction-entry drafts own their active tab; UI preferences contain only theme and sidebar state.

- Account, Category, and Tag hierarchy scopes share canonical descendant-filter construction; a fixed page scope serializes to the same stable-ID or descendant term.

- Recurring-definition membership chips share entity FQN, scope, and string ID-literal handling and expose only any-of and none-of operators.
- Transaction filters retain the original DSL text, including an explicitly empty invalid value, require explicit boolean operators, tokenize on space, tab, CR and LF and trim Unicode whitespace at keyword, field, value and membership boundaries like the service, accept complete quoted values and nonempty comparison operands before editable canonicalization, decode DSL quote, backslash, and literal-asterisk escapes, distinguish unquoted entity-ID literals from quoted human-readable `#` values, stop structural parsing at the backend's nesting cap, parse the row-renderable subset into ORed rows of ANDed membership, initiated-date range, and amount-condition chips, and serialize frontend-built expressions canonically with explicit grouping for each OR row; read-only displays substitute names only at literal token offsets, REST and URL state share the exact source, and structured cache signatures distinguish every field and an absent filter from an explicitly empty one.
- Amount conditions preserve exact and strict comparisons, atomic inclusive intervals, explicit native currency suffixes, and repeated fields as separate chips; paired comparisons never become Between. Decimal draft comparison uses scaled integer text to preserve all eight fractional digits.
- Membership chips model `any of`, `all of`, and `none of` directly; equivalent conjoined same-field negations merge into one `none of` chip, and a one-value `all of` uses redundant grouping as a UI round-trip hint without duplicating its backend predicate. Enum vocabularies are constrained by generated REST types, and the row adapter rejects structures it cannot represent without semantic loss, including empty entity values rejected by REST.
- Entity-overview links construct only their owning exact or descendant FQN scope; literal asterisks stay distinct from the `:*` scope marker.
- Entity-chip mutations require row-renderable filters; Advanced expressions remain unchanged until Clear. Exact entity activation narrows a same-field hierarchy scope instead of joining the scope's alternatives, and same-text human and stable-ID predicates remain distinct alternatives.
- Required drill-down dates and entity scopes remain independently ANDed with activated entity filters without duplicating exact predicates already required in a row.
- Category and Tag scopes encode exact FQNs or explicit `:*` prefixes in the expression; entity-ID literals retain their `#<entity-id>` representation independently from human-readable values.
- Status view selection, filters, pagination, and detail identity are URL query state rather than frontend-owned persisted models.
- Editable journal-record drafts retain server record identities; only newly introduced draft records lack an identity.
- The router, page resolver and canonical address builder share one role table. Page placeholders and default-view destinations share built-in titles. Entity addresses and URL inputs share the same leaf and group validation.
- `WidgetKind` and `WidgetConfig` derive from the generated `PageWidget` union, so a kind or configuration field added to the contract needs no edit here. `ResolvedScope` is the entity a widget's binding came to, never the binding itself.
- `page-input` spells equal numbers of a page's value alike and says whether a changed page still takes what its reader set.
- Converted journal drafts retain the originating shorthand input fingerprint so saving can distinguish unchanged source input from later edits, including after reload.

## Boundaries

- Owns UI data shapes, transaction-filter canonicalization, page routes with address building and entity-address parsing, and widget props and resolved scopes as plain JSON-shaped data.
- Does not own Mina's page definitions (`internal/services/pages`), generated API DTOs such as page, widget and configuration types, transaction URL parsing or writing (ledger), or browser persistence and compatibility handling (services and stores).
