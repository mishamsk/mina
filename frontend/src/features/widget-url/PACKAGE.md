# frontend/src/features/widget-url

## Purpose

- Selects the address or widget session for controls under the [page and widget contract](../../../../docs/frontend-architecture.md#pages-and-widgets).

## Implicit Contracts

- The host supplies `PrimaryWidgetContext` for detail keys. Bound controls take the resolved entity from `useBoundScope`, including a missing input.
- Kinds pass canonical values and defaults, element order included, and own normalization and clear encodings, such as one empty value for a cleared selection or search; there is no universal empty-value rule.
- During a native list definition refresh, `WidgetDefaultsPendingContext` keeps control edits explicit, even clears matching the cached default. Once fresh, writes omit defaults as usual.
- Controls on the address report `defaultsPending` while their page waits for a fresh definition, and a kind that prefills holds on that alone. Session controls never report it, because a changed definition retires the session.
- Updaters and delayed handlers read live parameters. Address writes preserve the fragment. Pass `flushSync: true` to commit the address before the next interaction reads the controls. Session writes are synchronous and belong to the captured session even when another session reuses its widget id and entity.
- A control write pushes, or replaces when asked. While the address holds an overlay key, `entry` or any transaction detail key, either kind rewrites the current entry without the overlay and pushes the overlay above it, so Back closes the overlay onto the new list. `setParamsInPlace` is the one write that leaves an open overlay in its entry, for changes no control asked for. Callers name their write and hold no history code.
- Definition publication retires sessions even for removed widgets that cannot observe the change themselves. Unmounting alone leaves the session intact.

## Boundaries

- Owns control parameter reads and writes against defaults, the history entries those writes leave, and detail key naming. The router owns detail navigation.
- Does not own: parsing or encoding a kind's values (kind features), built-in definitions ([pages service](../../../../internal/services/pages/defaults.go)), definition types (generated client), or rendering widgets (widget-host).
