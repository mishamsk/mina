# frontend/src/features/reference

## Purpose

- Owns reusable reference search, tree presentation, the management list frame, and drill-down loading, error and missing-entity states.

## Implicit Contracts

- Reference list keys are shared with return navigation. Economic intent applies only to Categories.

- Trees follow the shared [roving focus contract](../../hooks/PACKAGE.md), [table rules](../../../../docs/webui-design.md#tables-and-filtering), and [theme](../../../../docs/webui-theme-arcade-cabinet.md); navigation and leaf editor activation preserve the row opener and native link gestures. Only a primary list passes an `entry`, which opts its tree into the shared guarded [table-entry focus contract](../app-shell/PACKAGE.md). Members, Categories and Tags include saved defaults in the entry identity and wait for the matching list result or error.

- Reference trees register row help for their widget under the caller’s title only with a destination or activation handler. Toolbar search shares the same owner across portals.

- `ReferenceWidgetFrame` frames all six management lists. A list is primary when its widget id equals `PrimaryWidgetContext`; then its action and toolbar go through `WidgetActions` and `WidgetToolbar` and its body fills a `fixed` page. Otherwise one natural-height block holds an `h2` with the list's default page title, one wrapping row with the toolbar and action, then the body.
- Roomy reference trees use the shared reference table frame and bounded loading/error/empty surfaces. As a primary's body they fill a shrinking flex slot beneath the page header and banners, and the inner viewport alone scrolls loaded rows; the viewport is the containing block for absolutely positioned screen-reader labels, so they never extend the page. Loading/error wrappers reserve shadow padding without shifting their cards.
- Reference lists use the first URL value for scoped search and hidden filters under the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets). Toolbar writes start from the live browser query so consecutive actions preserve changes made before the router renders.
- The toolbar pushes a trimmed search on input and retains the typed draft until blur or an explicit reset. Focus and blur alone never write the URL. Widgets supply scoped URL access and defaults so clearing a configured filter sticks. Other callers use bare keys and omit empty search and disabled hidden visibility.
- The toolbar search field marks its native input for app-shell list-search shortcut resolution, registers List search help for exactly its mounted lifetime, and opts out of browser value-history suggestions so Mina's server-filtered search remains the only search experience.
- Tree rows preserve the canonical order of server-filtered leaves and derive only their ancestors; group API data supplies group state only. Do not perform another substring match, render orphan groups, or use a group's hidden state to hide visible descendants.
- Tree navigation uses caller-supplied `rowHref` destinations for name links and shared row shortcuts. Editor actions use `onRowClick`, whose caller guards leaf eligibility, and return the opener for focus recovery; embedded controls never activate the row.
- Member drill-down loading and error cards own bounded roomy scrolling so expanded details retain access to Retry.
- In compact shells management list trees grow with the document, as report previews do, while bounded overlay tables keep their own scrolling. Only a primary list's toolbar joins compact Controls; previews and overlay tables never do.

## Boundaries

- Owns: reference search URL helpers, FQN tree derivation and presentation, and drill-down state cards.
- Does not own: entity resource loading, mutation refresh fan-out, route registration, or ledger resource lifecycle.
