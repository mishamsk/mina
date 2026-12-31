# frontend/src/features/page-names

## Purpose

- Holds what the browser itself knows of a page's names: its variables as the stored definition writes them and the session inputs that replace their values.

## Implicit Contracts

- Only the server works a name out. The browser reads a variable's label, a filter variable's expression and what an input control shows from the definition it holds.
- A request that reads names carries the page's variables and session inputs in its key, so a change of either is another request.
- `inputsRead` tells which session inputs a filter reads, through the queries and filters it names too, for what must change only with them.
- Equal numbers have one spelling, `inputText`, so typing the page's own value another way still ends the session's.
- An error that starts with a variable's field is that variable's failure. The error carries only the field, so the label comes from the definition.
- Every place that names a failed variable takes its words from `failureText`.
- This feature imports no other feature, so the ledger may use it below the features that build on the ledger.

## Boundaries

- Owns: a page's variables and inputs as a widget sees them and the sentence for a failed variable.
- Does not own: requests (`page-reads`, `ledger`), or the page definition itself (`store`).
