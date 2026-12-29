# frontend/src/store

## Purpose

- Owns Zustand UI state, transient resource snapshots, and browser-state bootstrap.

## Implicit Contracts

- The [editor guard](../../../docs/frontend-architecture.md#overlays-and-focus) checks every launch, from a control or the address, before entry leaves Edit mode. It retains only the open editor's id, prompt label, dirty and saving state, root element and focus callback. It refuses to relaunch an editor registered as saving; a launch that never relaunches the open editor asks with `relaunch: false`.
- Generic transaction-entry launches carry no tab; ledger selects the saved draft tab or Spend. Entry tabs belong to saved drafts, not UI preferences.

- Transient shortcut groups register and unregister by owner and group id. Closing help retains the launch opener for close-time focus restoration.

- Bootstrap installs protected-request invalidation before loading authentication, then settles UI persistence before the app shell replaces its splash state; failure becomes bootstrap state rather than preventing the shell from mounting.
- Advancing the authentication generation aborts session-bound work and rejects late status and logout completions.
- Preference writes update memory first; an IndexedDB failure leaves that value active and records the persistence error.
- Management lists (except the [unfiltered template lookup](../features/templates/PACKAGE.md)) and transaction lists share a read per normalized request on mount and on each request change. A pending read keeps its own result even when empty or falls back to nonempty rows from another request, while a failed read keeps only matching rows. Transaction snapshots carry rows, total count, the successful generation and the list identity at the server's returned offset. Refreshing these lists or SQL reports reloads each mounted key once, superseding pending reads, and removes unmounted keys.
- The generation counter also orders transaction reads against writes. Every write to an existing definition goes through `sendDefinitionWrite`, which counts it until it is answered, and its caller starts the refresh at once. Every refresh of transaction lists, for any write, first records the newest generation. A read follows the last write when no such write is unanswered and its generation is newer than the recorded one. Rows are judged by the read that brought them: those read before the write fail until a newer read succeeds, whatever request, page or visit shows them, while those read after it pass when the list mounts again, during its reread and beside a failed one.
- Entity picker candidates are request-scoped backend results and are not stored in Zustand; broader lookup snapshots remain available for record rendering and draft transformations.
- Template mutation versions advance even without a complete snapshot so template searches can identify rows retained across writes.
- Account headers and register pages keep separate generations, and each rejects only its own pending reads. A header invalidation, single or bulk, advances the header generation and releases every header loading flag; a register invalidation advances the register generation and releases every register page's loading flag. Register pages keep one loading flag per page key.
- Account transaction detail reads and retained mutation responses seed the disposable cache; register loading never fetches transaction detail, and mutation invalidation removes affected entries.
- Transaction-entry route results apply only to their exact requested entry. An entry launch waits for Edit-mode amount saves to succeed, and cancellation or any failed save discards the deferred launch; its opener, which only an address launch omits, create-only initiated date, which the shell settles once before the panel opens, and resolved initial template are transient launch state, its captured Recent context may contain complete transactions or register presentation summaries, and a shape-changing inline conflict may carry its transient amount and matching record IDs into an Advanced edit launch.
- Template editor launches are route-independent; recurring-definition launches capture their origin page instance, and closing one releases the editor guard before the panel unmounts. Both retain their opener and source defaults or edited definition only in transient memory; an open recurring editor rejects replacement launches, and closing it clears its payload. The editable Recurring list owns fragment resolution, and each launch function returns whether it opened, so a caller changes the address only for an accepted launch.
- Widget snapshots and sessions follow the [page and widget contract](../../../docs/frontend-architecture.md#pages-and-widgets). List controls keep one in-memory parameter set and a token stable across writes. A period session resets on any change to its widget entry. A report tracks its requested selection separately from its displayed result and resets on a change of configuration or period binding. Each snapshot key carries its loading flag, error and whether that error is a not-found. Reads and direct writes draw generations from one counter, so removing and recreating a key rejects pending responses. A failed read keeps the snapshot. SQL snapshots use the page read and widget ID, with null for a removed widget, and refresh on every mount. A mounting widget reloads a `widgets.ts` resource snapshot loaded in an earlier local month.
- Shareable Status state stays in the route URL and has no Zustand persistence lifecycle.
- Featured balances survive shell remounts until a refresh or invalidation, including changes made while the strip is hidden.
- Page definition records are transient REST snapshots keyed by page id and view, tagged with the visit that requested them. Ledger launch contexts read loaded records outside React. A failed refresh keeps the record and its visit so URL scope and page identity survive. A missing page clears both.
- The resolver reads the effective role targets published before rendering routes and, at an exact page address, the loaded definition, whose URL scope says which input names the page's entity. The showing page instance is published in a layout effect, so mount-time passive effects and later handlers read the new page while render and child layout effects still see the previous one.

## Boundaries

- Owns browser-local state and the state-side of transient resource caching. Feature resource controllers own API loading and mutation invalidation fan-out; accounting data remains backend-owned. See [frontend architecture](../../../docs/frontend-architecture.md).
- The app shell owns `entry` URL/history synchronization and route fetching; this package represents the requested entry and guards its result.
- IndexedDB services own database opening, schema/versioning, and storage access; this package chooses only the UI state to hydrate or persist.
