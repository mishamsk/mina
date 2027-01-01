# frontend/src/features/setting-fields

## Purpose

- Owns what every Settings tab shares: setting cards with their source indicators, and the read behind a tab.

## Implicit Contracts

- Treat setting keys, labels, help, ordering, values, and sources as server-owned metadata; dispatch value presentation only on generated `SettingControlKind`.
- `SettingsRead` fetches on entry and explicit retry only, and keeps the result in component state; the failure stays in place until retry.
- On retry, focus goes to the content's first heading or back to Retry after the result, unless the command palette owns focus.

## Boundaries

- Owns: setting row presentation, a tab's loading, failure and retry, and focus recovery after it.
- Does not own: which settings or reads a tab shows, tab navigation, mutations, persistence, or handwritten REST types.
