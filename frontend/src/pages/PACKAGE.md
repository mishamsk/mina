# frontend/src/pages

## Purpose

- Owns top-level route screens and route-local coordination.

## Implicit Contracts

- Only root restores the [last visit](../../../docs/frontend-architecture.md#browser-storage). Save it once the definition is available on navigation and persisted history restores. An exact address stays exact across role changes. A canonical group supplies the first prefix. Status and Settings keep only their path.

- One `PageScreen` renders canonical addresses and every page at its exact address under the [page instance contract](../../../docs/frontend-architecture.md#pages-and-widgets). A changed page read starts a fresh mount. A changed instance remounts the whole frame, including its header and drafts.
- Invalid entity addresses use the shared built-in titles or the custom placeholder without reading the definition. A failed shell read leaves exact addresses available.
- `StoredPage` resolves a matching URL scope once for the title, `{id}` links and both hosts under the [widget binding and placement rules](../../../internal/services/pages/PACKAGE.md#widget-binding-and-placement). The toolbar and body share controls, widget headings and create commands.
- A custom page focuses its heading on each instance mount when focus is on the body and no entry is pending.
- `StoredPage` tells once of each update of the open page. A focused control that the update removed or built anew leaves focus on the heading.
- A cached definition stays mounted during refresh and beside a refresh error with Retry. The page definition hook starts a [bare visit](../../../docs/frontend-architecture.md#pages-and-widgets) from the address owner’s declaration and the page’s URL inputs alone; overlay changes and prefill stay within it.
- The `transactions` role's address, whichever page serves it, records its address owner's parameters, empty ones included, for AppShell and palette restoration whenever they change; the same page at `/pages/<id>` neither records nor reads them.
- Route-local query updates preserve parameters owned by other layers.

- The Status route registers tab-navigation keyboard help; the active feature owns its additional row shortcuts.

- The browser data router renders every page through the AppShell layout outlet and rethrows route render errors to the application error boundary for its status panel and logging; routes do not own loaders or actions.
- Status owns the `tab` query parameter, places its Background operations and Audit log feature views directly below the header, and exposes REST-backed runtime, database, and development-build metadata through the Server info popup.
- Status tabs use roving focus with arrow, Home, and End navigation and label their shared tab panel.
- A page drawn in `PageFrame` writes its title into the printed foot from its shown heading, which may be an entity's name.
- Stored pages with a `fill` widget, Transactions, Member and the account pages included, use the screen-height `screenPageClassName`, which scrolls the page when the header, controls or warnings leave too little room for the reserved table height. Their designated table/list/register owns vertical scrolling, including bounded loading, error, and empty states; compact layouts keep headers/actions and rows in document flow.
- Overview and Category/Tag leaf/group reports scroll the document. Status also scrolls the document while capping its audit table internally; Settings is hybrid, retaining its own bounded route-level internal scroller in every shell.

## Boundaries

- Owns: route registration, route-local URL and overlay coordination, and screen composition.
- Does not own: app-shell startup or route-independent transaction entry, feature resource/cache lifecycles, generated API setup, shared stores, or reusable browser-side-effect adapters.
