# frontend/src/pages

## Purpose

- Owns top-level route screens and route-local coordination.

## Implicit Contracts

- Only root resolves the household destination. Matched routes update the bookmark on navigation and persisted browser history restores. Only decoded scope and list parameters survive, including the standard URL input keys of Overview and custom pages, excluding overlays, fragments and Status state.

- `page-shell` frames Overview, custom pages and the six list pages. `StoredPage` shows the definition read's skeleton, failed read with Retry, or deleted page with a link back to Overview, then the widgets with their notices. The definition's title replaces the route's fallback once loaded, verbatim when stored. Only the definition's primary is offered header slots. A route may reserve the roomy toolbar while the definition loads without registering compact controls. `PageShell` frames a route's content without a definition, such as an invalid-address message. Routes keep their definition read and policy, eyebrow, help, layout and address validation.
- Detail routes validate IDs or trimmed group prefixes and supply required scope separately from the hosted definition. Detail headers show the entity's identity instead of the definition title.
- Account and group routes reserve their default summary while definitions load. The account identity header shares the summary read. Group routes with a summary defer register presentation until the chart has a snapshot, without delaying the register read.
- Category and Tag headers share the overview read with the report and preview, displaying one loading or error state for that read. Category and Tag overview selections belong to the current entity, report widget ID and configuration.
- Member reads the exact member by stable route ID before scoping transactions by that ID and displaying its current name; route changes abort obsolete reads and explicit list edits reuse the resolved identity. It waits for the current name and template together on bare re-entry.

- A custom page focuses its heading and brings it into view on mount only when focus is on the body and no entry is pending.
- Overview and custom pages (`/pages/:pageId`) render through `StoredPage` with the document layout and let their widgets read URL inputs from standard query keys; the definition supplies only the title and loading shows skeletons rather than a default.
- Accounts, Categories, Members, Recurring, Tags and Templates render through `StoredPage` with the fixed layout and reserve the roomy toolbar while the definition loads. Native management lists keep control edits explicit while cached defaults refresh.
- Transactions renders the definition title, falling back to the built-in title while it loads, supplies the eyebrow and help, and offers action and toolbar slots to a loaded definition's primary widget.
- Native routes read their definition through `page-definitions`; headers render before it loads. Transactions and Member keep the browser mounted and defer bare-URL prefill and list reads until the definition refreshes. Overlay changes stay within the same list visit.
- Transactions records its exact search, empty and overlay parameters included, for AppShell and palette restoration whenever it changes; no widget replaces that memory.
- Route-local query updates preserve parameters owned by other layers.

- The Status route registers tab-navigation keyboard help; the active feature owns its additional row shortcuts.

- The browser data router renders every page through the AppShell layout outlet and rethrows route render errors to the application error boundary for its status panel and logging; routes do not own loaders or actions.
- A page that coordinates a local panel or restructure dialog retains its opener and restores focus on close; use a visible page control or the compact Controls trigger as the fallback when that opener no longer exists.
- Category and Tag group routes use canonical `/categories/group?prefix=FQN` and `/tags/group?prefix=FQN` forms; leaf routes retain numeric IDs.
- Status owns the `tab` query parameter, places its Background operations and Audit log feature views directly below the header, and exposes REST-backed runtime, database, and development-build metadata through the Server info popup.
- Status tabs use roving focus with arrow, Home, and End navigation and label their shared tab panel.
- Roomy fixed routes use `fixedPageClassName`: Transactions, Accounts, account/account-group registers, Categories, Tags, Members, member drill-down, Templates, and Recurring. Native lists and Member reserve a minimum table height and allow page scrolling when the header, controls or warnings leave too little space. Their designated table/list/register owns vertical scrolling, including bounded loading, error, and empty states; compact layouts keep headers/actions and rows in document flow.
- Overview and Category/Tag leaf/group reports scroll the document. Status also scrolls the document while capping its audit table internally; Settings is hybrid, retaining its own bounded route-level internal scroller in every shell.

## Boundaries

- Owns: route registration, route-local URL and overlay coordination, route parameter validation, and screen composition.
- Does not own: app-shell startup or route-independent transaction entry, feature resource/cache lifecycles, generated API setup, shared stores, or reusable browser-side-effect adapters.
