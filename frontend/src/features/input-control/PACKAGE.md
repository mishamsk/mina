# frontend/src/features/input-control

## Purpose

- Owns the `input` widget, which sets one value variable of its page for the session.

## Implicit Contracts

- What is typed is the field's own until it applies. An entry that cannot apply never reaches the page, and only Escape or Reset drops it.
- The browser checks an entry's form and the server its meaning.
- The control draws no result: every block that reads the variable follows it through its own read.

## Boundaries

- Owns: the field, the choices, Reset and the printed line.
- Does not own: the session's value and its spelling (`page-names`, `store`), or how a value reads (`page-figures`).
