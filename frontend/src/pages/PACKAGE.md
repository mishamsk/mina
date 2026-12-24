# frontend/src/pages

## Purpose

- Owns top-level route screens and route-local coordination.

## Implicit Contracts

- Only root resolves the household destination. Matched routes update the bookmark on navigation and persisted browser history restores. Only decoded scope and list parameters survive, including the standard URL input keys of Overview and custom pages, excluding overlays, fragments and Status state.

- `page-shell` frames Overview, Transactions, custom pages, the six list pages and the Account and Account group pages. `StoredPage` shows the definition read's skeleton, failed read with Retry, or deleted page with a link back to Overview, then the widgets with their notices. The definition's title replaces the route's fallback once loaded, verbatim when stored. A loaded definition with a `fill` widget takes the roomy screen-height frame; otherwise, and while loading, the page scrolls as a document. Header-area widgets render in the toolbar row through a second host sharing the page's controls registry; a route may reserve that row while the definition loads. `PageShell` frames a route's content without a definition, such as an invalid-address message. Routes keep their definition read and policy and address validation; built-in routes reserve the eyebrow line while it loads.
- Every route that reads a definition draws its `header`; `StoredPage` also owns the create commands its widgets register and, with `entity_title`, titles the page by its effective scope.
- Detail routes validate IDs or trimmed group prefixes and supply required scope separately from the hosted definition. Detail headers show the entity's identity while the definition asks for an entity title, and give a link's `{id}` the route's entity ID.
- Account and group routes give `StoredPage` their validated ID or prefix as its entity, keyed by it so another account or group remounts the header and widgets, and reserve their default summary and register while definitions load.
- Category and Tag headers share the overview read with the report and preview, displaying one loading or error state for that read. Category and Tag overview selections belong to the current entity, report widget ID and configuration.
- Member reads the exact member by stable route ID before scoping transactions by that ID and displaying its current name; route changes abort obsolete reads and explicit list edits reuse the resolved identity. It waits for the current name and template together on bare re-entry.

- A custom page focuses its heading and brings it into view on mount only when focus is on the body and no entry is pending.
- Overview and custom pages (`/pages/:pageId`) render through `StoredPage` and let their widgets read URL inputs from standard query keys; the definition supplies the title and header, and loading shows skeletons rather than a default.
- Accounts, Categories, Members, Recurring, Tags and Templates render through `StoredPage` and reserve the roomy toolbar while the definition loads. Native management lists keep control edits explicit while cached defaults refresh.
- Transactions renders through `StoredPage` with its own read policy; its browser's frame carries the detail restore marker that entry seeding reads.
- Native routes read their definition through `page-definitions`; headers render before it loads. Transactions and Member keep the browser mounted and defer bare-URL prefill and list reads until the definition refreshes. Overlay changes stay within the same list visit.
- Transactions records its exact search, empty and overlay parameters included, for AppShell and palette restoration whenever it changes; no widget replaces that memory.
- Route-local query updates preserve parameters owned by other layers.

- The Status route registers tab-navigation keyboard help; the active feature owns its additional row shortcuts.

- The browser data router renders every page through the AppShell layout outlet and rethrows route render errors to the application error boundary for its status panel and logging; routes do not own loaders or actions.
- A page that coordinates a local panel or restructure dialog retains its opener and restores focus on close; use a visible page control or the compact Controls trigger as the fallback when that opener no longer exists.
- Category and Tag group routes use canonical `/categories/group?prefix=FQN` and `/tags/group?prefix=FQN` forms; leaf routes retain numeric IDs.
- Status owns the `tab` query parameter, places its Background operations and Audit log feature views directly below the header, and exposes REST-backed runtime, database, and development-build metadata through the Server info popup.
- Status tabs use roving focus with arrow, Home, and End navigation and label their shared tab panel.
- Member and stored pages with a `fill` widget, Transactions and the account pages included, use the screen-height `screenPageClassName`, which scrolls the page when the header, controls or warnings leave too little room for the reserved table height. Their designated table/list/register owns vertical scrolling, including bounded loading, error, and empty states; compact layouts keep headers/actions and rows in document flow.
- Overview and Category/Tag leaf/group reports scroll the document. Status also scrolls the document while capping its audit table internally; Settings is hybrid, retaining its own bounded route-level internal scroller in every shell.

## Boundaries

- Owns: route registration, route-local URL and overlay coordination, route parameter validation, and screen composition.
- Does not own: app-shell startup or route-independent transaction entry, feature resource/cache lifecycles, generated API setup, shared stores, or reusable browser-side-effect adapters.
