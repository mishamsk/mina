# frontend/src/store

## Purpose

- Owns Zustand UI state, transient resource snapshots, and browser-state bootstrap.

## Implicit Contracts

- After access is granted, restore confirmed setup or check it through REST. A cached start uses the household codes from authentication status or login before mounting the shell. Only a cached confirmation without codes needs a protected config read to recover from stale browser state. A current-generation initialization-required error invalidates outstanding authentication checks, clears confirmation and gates the shell again. Setup completion and signing in again after a household has loaded reload the requested location to discard previous household snapshots.
- After switching between already initialized databases at the same origin, reload every open Mina tab before viewing or entering amounts. This is especially important when authentication is disabled. An open tab can still use the previous household’s currency for amount labels and new entries.
- Generic transaction-entry launches carry no tab; ledger selects the saved draft tab or Spend. Entry tabs belong to saved drafts, not UI preferences.

- Shortcut groups and help launches stay transient; closing help retains the launch opener for close-time focus restoration.

- Bootstrap installs protected-request invalidation before loading authentication, then settles UI persistence before the app shell replaces its splash state; failure becomes bootstrap state rather than preventing the shell from mounting.
- After logout, disabled authentication keeps the shell only when both household codes still match. Changed or missing codes trigger a clean bootstrap. Authentication generation rejects late status and logout completions so an older request cannot restore a superseded session state.
- Preference writes update memory first; an IndexedDB failure leaves that value active and records the persistence error.
- A background transaction-page refresh replaces its snapshot only when it still matches the snapshot captured at refresh start and clears only the page error captured with that snapshot; other loaded pages remain stale until their owner refetches them.
- Recurring-definition invalidation replaces loaded page identities and marks them stale without discarding their transaction snapshots; inline snapshot updates preserve that staleness until the owning resource refreshes.
- Transaction-page request failures attach to the visible page key even when an anchored request has a distinct loading identity, so retained rows cannot hide navigation errors; Retry marks a retained page stale before reloading it, and successful anchored loads clear that source-page error even when they land on another page.
- Transaction-page cache identity uses unambiguous structured request fields, including server sort, future date anchor, and whether the browser implicitly includes Expected transactions; relative-time filter snapshots become stale when their owning view changes or unmounts.
- Account, Category, Tag, and Member management snapshot identities and request state include normalized search, hidden visibility, and applicable typed filters; restoring a loaded key clears another key's transient request state, and request generations reject late results. An account chart load commits only if no chart invalidation happened since it started, so the chart stays stale instead of showing pre-mutation data.
- Entity picker candidates are request-scoped backend results and are not stored in Zustand; broader lookup snapshots remain available for record rendering and draft transformations.
- Template mutation versions advance even without a complete snapshot so mounted queried consumers can reload their independent result sets.
- Both single-account and bulk header invalidations advance the shared header generation and release all loading flags from that generation.
- Account transaction detail reads and retained mutation responses seed the disposable cache; register loading never fetches transaction detail, and mutation invalidation removes affected entries.
- Transaction-entry route results apply only to their exact requested entry. An entry launch waits for Edit-mode amount saves to succeed, and cancellation or any failed save discards the deferred launch; its optional opener, create-only initiated date, and resolved initial template are transient launch state, its captured Recent context may contain complete transactions or register presentation summaries, and a shape-changing inline conflict may carry its transient amount and matching record IDs into an Advanced edit launch.
- Template editor launches are route-independent; recurring-definition launches capture their origin pathname. Both retain their opener and source defaults or edited definition only in transient memory; an open recurring editor rejects replacement launches, and closing it clears its payload. The Recurring route owns fragment resolution for restored history entries.
- Widget snapshots and session state are keyed as the [page and widget contract](../../../docs/frontend-architecture.md#pages-and-widgets) states; each snapshot key carries its own load generation, loading flag and error, and a failed load keeps the retained snapshot. A mounting widget reloads a `widgets.ts` resource snapshot loaded in an earlier local month; account charts follow their own invalidation instead.
- Shareable Status state stays in the route URL and has no Zustand persistence lifecycle.
- Page definition records are transient REST snapshots. Ledger launch contexts read loaded records outside React. A missing page is recorded separately from a failed read so routes can offer Overview instead of Retry.

## Boundaries

- Owns browser-local state and the state-side of transient resource caching. Feature resource controllers own API loading and mutation invalidation fan-out; accounting data remains backend-owned. See [frontend architecture](../../../docs/frontend-architecture.md).
- The app shell owns `entry` URL/history synchronization and route fetching; this package represents the requested entry and guards its result.
- IndexedDB services own database opening, schema/versioning, and storage access; this package chooses only the UI state to hydrate or persist.
