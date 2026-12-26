# frontend/src/features

## Purpose

- Owns Mina-specific product workflows and workflow-local UI behavior composed by route pages.

## Implicit Contracts

- Mutations invalidate or refresh every affected feature snapshot and lookup consumer; browser snapshots are disposable views, never accounting truth.
- URL-owned workflow state preserves unrelated query parameters so independently composed route and feature interactions coexist.
- Closing or mutating an overlay restores focus to its opener or a surviving fallback; shell overlays and transaction detail use [overlay-focus](overlay-focus/PACKAGE.md).
- Entry closes after the [shell’s refresh](app-shell/PACKAGE.md), so focus returns against the refreshed rows.

## Boundaries

- Owns: feature components, feature hooks, and feature helpers for one workflow area.
- Does not own: route registration (`pages`), resolving an address to its page and entity (`store`), shared API setup, global store wiring, persistence, or generic reusable UI.
