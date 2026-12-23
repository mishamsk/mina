# frontend/src/features/templates

## Purpose

- Owns transaction-template resource snapshots and management workflows.

## Implicit Contracts

- The management tree inherits shared roving row focus. A changed saved search renews entry focus once its results arrive. Leaf activation opens the editor with the row as its focus-recovery opener, while ancestor rows do not activate.

- The list draws its heading and New action through [widget-frame](../widget-frame/PACKAGE.md), and its add action is the page's `create` command. Its content flexes within its `fill` wrapper, reserving room for refresh banners; tree layout follows the [reference package contract](../reference/PACKAGE.md).
- The management tree renders no state toggles, so it declares no indicator slots and inherits the shared fixed action-column width; this keeps trailing actions at the standard inset without content-dependent shifts under the [table](../../../../docs/webui-design.md#tables-and-filtering) and [theme](../../../../docs/webui-theme-arcade-cabinet.md#component-notes) rules.
- One transient complete template snapshot is shared by the command palette and the unfiltered template list; entry selection and queried management results use independent current reads.
- The snapshot consumes server-derived compatible shorthand types; transaction entry filters by active tab and mechanically copies matching raw record defaults without classifying them in the browser.
- Successful template mutations update an existing complete snapshot synchronously, refresh it, and reload the current queried management tree; failed refreshes preserve previously loaded choices.
- Compatibility-changing account updates invalidate the snapshot so server-derived shorthand compatibility is reloaded before reuse.
- The `template_list` widget owns search URL state, deletion, move/rename and focus recovery. The app shell owns the route-independent editor, which registers with the [editor guard](../../../../docs/frontend-architecture.md#overlays-and-focus) only while open. Create and edit drafts are never persisted or URL-backed.
- The widget sends its URL-owned query through the list API without also loading the complete snapshot, follows every result page, and passes backend-filtered canonical leaves to the shared reference tree without local matching or reordering; new-query loads stay independent from complete-snapshot identity and retain the last filtered tree while refetching, while retries and refresh failures also retain that tree. Rows retained across a successful mutation stay non-actionable until a matching filtered snapshot replaces them. A failed first query shows a load error without falling back to the complete snapshot, filtered Retry repeats the filtered request, and a removed focused row falls back to the visible search field or compact Controls trigger.
- Deferred initial focus yields to a control already used in the editor; lookup retries preserve that latest control across recovery.
- Template records are partial defaults: every field is independently optional; caller-retained selected options keep hidden current values displayable, while entity-specific ranked-search contexts exclude hidden fresh choices and tombstoned references.
- A failed broader lookup snapshot does not block saving reference IDs; existing per-entity detail reads resolve selected presentation independently, while ordinary mutation validation remains authoritative.
- Transaction capture maps active records in response order and copies only account, category, member, currency, native amount, tags, and memo; dates and transaction-only metadata never enter the draft.
- Create recurring copies each active template record's supplied defaults into a new definition draft without filling absent partial values.
- The open editor registers modal help for Cmd/Ctrl+Enter. Save hints advertise the Control+Enter variant on hover only while eligible, preserving disabled reasons and the picker-first Escape ladder on Cancel.
- Edit preserves the FQN; hierarchy changes remain owned by restructure.

## Boundaries

- Owns template management UI, template-specific mutation refresh, and template summaries.
- Does not own the Templates route, the shared restructure dialog, transaction entry behavior, generated REST setup, or backend validation.
