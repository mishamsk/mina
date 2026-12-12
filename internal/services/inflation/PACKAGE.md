# github.com/mishamsk/mina/internal/services/inflation

## Purpose

- Owns the household's CPI area choice, the built-in area catalog, and the index semantics in [inflation semantics](../../../docs/inflation-semantics.md).

## Implicit Contracts

- The `inflation-index` section validator needs only the catalog, so a replacement through the generic household config operations validates and commits by itself.
- Catalog entries are never removed: a stored area must stay valid for every later validator.

## Boundaries

- Owns: section definition, catalog, and the series identity derived from an area.
- Does not own: section persistence or revisions (household config), section registration (runtime), or HTTP mapping.
