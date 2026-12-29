# frontend/src/features/templates

## Purpose

- Owns transaction-template resource snapshots and management workflows.

## Implicit Contracts

- The management tree inherits shared roving row focus. A changed saved search renews entry focus once its results arrive. Only leaves in an editable list open the editor, with the row as its focus-recovery opener.

- The management content flexes within its `fill` wrapper, reserving room for refresh banners; tree layout follows the [reference package contract](../reference/PACKAGE.md).
- The editable tree renders no state toggles, so it declares no indicator slots and inherits the shared fixed action-column width; this keeps trailing actions at the standard inset without content-dependent shifts under the [table](../../../../docs/webui-design.md#tables-and-filtering) and [theme](../../../../docs/webui-theme-arcade-cabinet.md#component-notes) rules.
- The command palette and unfiltered lists share the complete template lookup. An unfiltered list refreshes it on mount unless it is loading. Entry selection and searches read independently.
- The snapshot consumes server-derived compatible shorthand types; transaction entry filters by active tab and mechanically copies matching raw record defaults without classifying them in the browser.
- Successful template mutations update an existing complete snapshot synchronously, refresh it, and refresh [management lists](../../store/PACKAGE.md); failed refreshes preserve previously loaded choices.
- Compatibility-changing account updates invalidate the snapshot so server-derived shorthand compatibility is reloaded before reuse.
- The `template_list` widget owns search and, when editable, deletion and move/rename; the move dialog and deletion return focus through [overlay-focus](../overlay-focus/PACKAGE.md). The app shell owns the route-independent editor, which registers with the [editor guard](../../../../docs/frontend-architecture.md#overlays-and-focus) only while open. Create and edit drafts are never persisted or URL-backed.
- The widget sends its search query through the list API without also loading the complete snapshot, follows every result page, and passes backend-filtered canonical leaves to the shared reference tree without local matching or reordering. Search rows retained across a template mutation stay inert until a read started after that mutation succeeds.
- Deferred initial focus yields to a control already used in the editor; lookup retries preserve that latest control across recovery.
- Template records are partial defaults: every field is independently optional; caller-retained selected options keep hidden current values displayable, while entity-specific ranked-search contexts exclude hidden fresh choices and tombstoned references.
- A failed broader lookup snapshot does not block saving reference IDs; existing per-entity detail reads resolve selected presentation independently, while ordinary mutation validation remains authoritative.
- Transaction capture maps active records in response order and copies only account, category, member, currency, native amount, tags, and memo; dates and transaction-only metadata never enter the draft.
- Create recurring copies each active template record's supplied defaults into a new definition draft without filling absent partial values.
- The editor's animations apply only while it is open, so closing never waits for one to end.
- The open editor registers modal help for Cmd/Ctrl+Enter. Save hints advertise the Control+Enter variant on hover only while eligible, preserving disabled reasons and the picker-first Escape ladder on Cancel.
- Edit preserves the FQN; hierarchy changes remain owned by restructure.

## Boundaries

- Owns template management UI, template-specific mutation refresh, and template summaries.
- Does not own the Templates route, the shared restructure dialog, transaction entry behavior, generated REST setup, or backend validation.
