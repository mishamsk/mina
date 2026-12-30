# frontend/src/features/settings

## Purpose

- Owns the Settings tabs and the Mina tab, the read-only viewer for the server's startup settings snapshot.

## Implicit Contracts

- The Mina tab comes first and is the default; an unknown tab shows it.
- The provider tab registry is keyed by the generated provider ID union, so a new provider fails the type check until its tab exists.
- Treat setting groups and their order as server-owned metadata.

## Boundaries

- Owns: the tab list, the provider tab registry, the Mina tab, and page-entry focus.
- Does not own: the `/settings` route and its `tab` parameter (`pages`), provider tabs' content, setting rows and loading (`setting-fields`), setting definitions or source resolution, mutations, persistence, or UI-only preferences.
- See `../../../../docs/settings-architecture.md` for the backend-owned settings contract.
