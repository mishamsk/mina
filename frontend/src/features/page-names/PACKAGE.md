# frontend/src/features/page-names

## Purpose

- Holds what the browser itself knows of a page's names: its variables as the stored definition writes them, for the widgets that use them outside SQL and live text.

## Implicit Contracts

- Only the server works a name out. The browser reads a variable's label and a filter variable's expression from the definition it holds, never a value.
- A request that reads names carries the page's variables in its key, so a changed variable is another request.
- An error that starts with a variable's field is that variable's failure. The error carries only the field, so the label comes from the definition.
- Every place that names a failed variable takes its words from `failureText`.
- This feature imports no other feature, so the ledger may use it below the features that build on the ledger.

## Boundaries

- Owns: a page's variables as a widget sees them and the sentence for a failed one.
- Does not own: requests (`page-reads`, `ledger`), or the page definition itself (`store`).
