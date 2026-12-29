# frontend/src/features/reference

## Purpose

- Owns reusable reference search, tree presentation, and drill-down loading and missing-entity states.

## Implicit Contracts

- Reference list keys are shared with return navigation. Economic intent applies only to Categories.

- Full-page trees opt into the shared guarded [table-entry focus contract](../app-shell/PACKAGE.md) and follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); navigation and leaf editor activation preserve the row opener and native link gestures. Members, Categories and Tags include saved defaults in the entry identity and wait for the matching list result or error.

- Reference trees register row navigation help for their widget under the caller’s title and include activation help only with a destination or activation handler. Toolbar search shares the same owner across portals.

- Narrow trees reserve room for the intent badge and size the actions column by table width so nested names stay reachable. Reference trees follow the [fill scroller](../../components/PACKAGE.md) in every state; callers place the tree directly in a growing flex column beneath headers and banners. The scroller is the containing block for absolutely positioned screen-reader labels, so they never extend the page.
- Reference lists use the first search and hidden values from [widget controls](../widget-url/PACKAGE.md). Toolbar writes start from the live parameters so consecutive actions preserve changes made before render.
- The toolbar writes a trimmed search on input and retains the typed draft until blur or an explicit reset. Focus and blur alone never write. Widgets supply their controls and defaults so clearing a configured filter sticks.
- The toolbar search field marks its native input for app-shell list-search shortcut resolution, registers List search help for exactly its mounted lifetime, and opts out of browser value-history suggestions so Mina's server-filtered search remains the only search experience.
- Tree rows preserve the canonical order of server-filtered leaves and derive only their ancestors; group API data supplies group state only. Do not perform another substring match, render orphan groups, or use a group's hidden state to hide visible descendants.
- Tree navigation uses caller-supplied `rowHref` destinations for name links and shared row shortcuts. Editor actions use `onRowClick`, whose caller guards leaf eligibility, and pass the row as the opener; embedded controls never activate the row. A leaf row is keyed by its entity id and a group row by its path, so a renamed leaf keeps its row.
- Full-page reference trees use the shared compact-shell Controls/document-scrolling contract; report previews and bounded overlay tables do not.

## Boundaries

- Owns reference search controls, FQN tree derivation and presentation, and drill-down state cards.
- Does not own: entity resource loading, mutation refresh fan-out, route registration, or ledger resource lifecycle.
