# frontend/src/store

## Purpose

- Owns Zustand UI state, transient resource snapshots, and browser-state bootstrap.

## Implicit Contracts

- The [editor guard](../../../docs/frontend-architecture.md#overlays-and-focus) checks every launch, from a control or the address, before entry leaves Edit mode. It retains only the open editor's id, prompt label, dirty and saving state, root element and focus callback. A launch that never relaunches the open editor asks with `relaunch: false`.
- Generic transaction-entry launches carry no tab; ledger selects the saved draft tab or Spend. Entry tabs belong to saved drafts, not UI preferences.

- Transient shortcut groups register and unregister by owner and group id. Closing help retains the launch opener for close-time focus restoration.

- Bootstrap installs protected-request invalidation before loading authentication, then settles UI persistence before the app shell replaces its splash state; failure becomes bootstrap state rather than preventing the shell from mounting.
- Advancing the authentication generation aborts session-bound work and rejects late status and logout completions.
- Preference writes update memory first; an IndexedDB failure leaves that value active and records the persistence error.
- A background transaction-page refresh replaces its snapshot only when it still matches the snapshot captured at refresh start and clears only the page error captured with that snapshot; other loaded pages remain stale until their owner refetches them. A refresh that changes the result's total or any row, and every successful date jump, marks every other cached page stale. The last loaded page key follows the page the mounted browser shows, including one restored from the cache.
- Recurring-definition invalidation replaces loaded page identities and marks them stale without discarding their transaction snapshots; an inline snapshot update always marks its page stale, so a locally patched row never stands in for a fresh list result until the owning resource refreshes.
- Transaction-page request failures attach to the requested page key, so retained rows cannot hide navigation errors. Retry marks retained data stale. Ordinary anchored loads clear the requested page error on success. An interactive date jump reports its own failure beside Go to day instead of as a page error, and its success clears only the destination page error.
- Automatic saved-filter prefill on a bare URL marks every cached offset matching the effective filter text and Member scope as stale. Only the mounted browser’s last displayed key supplies fallback rows. Member snapshots are keyed by the route's Member ID and current name, since a search can match the name, while fallback rows need only the same Member ID. Loads and refreshes key snapshots by requested offset and position rows by returned offset. Interactive date jumps own their pending state separately from list reads, request offset zero and cache the returned page by its effective offset. Transaction-page cache identity uses unambiguous structured request fields, including server sort, future date anchor, and whether the browser implicitly includes Expected transactions; relative-time filter snapshots become stale when their owning view changes or unmounts.
- Account, Category, Tag, and Member management snapshot identities and request state include normalized search, hidden visibility, and applicable typed filters; restoring a loaded key clears another key's transient request state, and request generations reject late results. The Accounts list's current request and the unfiltered chart are separate account charts, each with its own request key, loading flag, error, staleness and load generation. One chart invalidation stales both, and a chart load commits only if no chart invalidation happened since it started, so the chart stays stale instead of showing pre-mutation data.
- Entity picker candidates are request-scoped backend results and are not stored in Zustand; broader lookup snapshots remain available for record rendering and draft transformations.
- Template mutation versions advance even without a complete snapshot so mounted queried consumers can reload their independent result sets.
- Account headers and register pages keep separate generations, and each rejects only its own pending reads. A header invalidation, single or bulk, advances the header generation and releases every header loading flag; a register invalidation advances the register generation and releases every register page's loading flag. Register pages keep one loading flag per page key.
- Account transaction detail reads and retained mutation responses seed the disposable cache; register loading never fetches transaction detail, and mutation invalidation removes affected entries.
- Transaction-entry route results apply only to their exact requested entry. An entry launch waits for Edit-mode amount saves to succeed, and cancellation or any failed save discards the deferred launch; its optional opener, create-only initiated date, and resolved initial template are transient launch state, its captured Recent context may contain complete transactions or register presentation summaries, and a shape-changing inline conflict may carry its transient amount and matching record IDs into an Advanced edit launch.
- Template editor launches are route-independent; recurring-definition launches capture their origin page instance, and closing one releases the editor guard before the panel unmounts. Both retain their opener and source defaults or edited definition only in transient memory; an open recurring editor rejects replacement launches, and closing it clears its payload. The Recurring route owns fragment resolution for restored history entries.
- Widget snapshots and session state are keyed as the [page and widget contract](../../../docs/frontend-architecture.md#pages-and-widgets) states; each snapshot key carries its own load generation, loading flag, error and whether that error is a not-found, and a failed load keeps the retained snapshot. SQL snapshots use the page and widget IDs, with null for a removed widget, and refresh on every mount. A mounting widget reloads a `widgets.ts` resource snapshot loaded in an earlier local month; account charts follow their own invalidation instead.
- Shareable Status state stays in the route URL and has no Zustand persistence lifecycle.
- Featured balances survive shell remounts until a refresh or invalidation, including changes made while the strip is hidden.
- Page definition records are transient REST snapshots tagged with the visit that requested them. Ledger launch contexts read loaded records outside React. A missing page is recorded separately from a failed read so routes can offer Overview instead of Retry.
- The showing page instance is published by route screens in a layout effect, so mount-time passive effects and later handlers read the new page while render and child layout effects still see the previous one.

## Boundaries

- Owns browser-local state and the state-side of transient resource caching. Feature resource controllers own API loading and mutation invalidation fan-out; accounting data remains backend-owned. See [frontend architecture](../../../docs/frontend-architecture.md).
- The app shell owns `entry` URL/history synchronization and route fetching; this package represents the requested entry and guards its result.
- IndexedDB services own database opening, schema/versioning, and storage access; this package chooses only the UI state to hydrate or persist.
