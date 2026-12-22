# Plan: Return focus to the widget that opened an overlay (mina#kfnp)

## Goal

Overlays, shortcuts and editors work per widget instead of per route, so pages that mix several launchers behave predictably. Every overlay closes back to the control that opened it, or to the nearest survivor in the same widget. Shortcuts and help follow the top overlay, then the focused widget, then the primary. One guard keeps a single editor open at a time, and one detail panel serves every source.

## Constraints

- Frontend and docs only: no REST, store, migration or page-contract change.
- Keep the current ownership. The app shell hosts the transaction entry, template and recurring-definition editors. Widgets own their inline edits and local panels.
- Built-in pages look and behave as before, except where a rule below changes which element receives focus or which widget a shortcut reaches.
- Shared hooks stay small and documented, because M12 (mina#6bcz) reuses them for every list widget. They are the widget identity marker, the row key marker, the opener record with its restore, and the help-group owner.
- Testing follows `docs/FRONTEND-TESTING.md`. Add at most one browser journey per pull request, and only for a real launch-and-close journey. Existing e2e assertions change only where a new rule moves the expected focus target.
- No users until the pages roadmap ends: no compatibility shims.

## Success Criteria

- [ ] The three child pull requests below merge, each with `just pre-commit`, `just test` and `just test-frontend-e2e` passing.
- [ ] `docs/frontend-architecture.md` and `docs/webui-design.md` state the opener, routing, guard and detail rules, and the touched package docs match.
- [ ] Each pull request is recorded on its child issue.
- [ ] After the last pull request converges, this plan moves to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Overlays close back to their opener (mina#92j2)

- The widget host marks each hosted widget with its id. A route's header slots carry the primary widget's id, so portaled actions and toolbars belong to the primary. Keyboard table rows carry a stable row key.
- Each launch records one opener: its pathname, widget, row key and index, and the control. This covers every launch of the transaction entry, template editor, recurring-definition editor, transaction detail, keyboard help and command palette. A palette launch records the control focused before the palette opened. Launches that pass no opener today (register and Member row actions, browser Edit and Duplicate) pass their row control.
- One restore follows this chain:
  1. the exact opener, while it is connected and visible;
  2. the same control in the live row of that widget;
  3. that live row;
  4. the replacement row at the same index in that widget;
  5. the widget's own restore target;
  6. the page heading.
- A changed pathname goes straight to the heading. The restore does nothing when focus has moved to another control outside the closing overlay. When the restored row is removed by the refresh that follows a save, it resolves once more.
- This replaces the per-overlay chains: the entry modal, the template modal, the shell's recurring-editor resolver, detail, help and the palette. Edit-mode inline edits and widget-local confirmations keep their row fallbacks inside their own widget.
- [ ] Browser journey on an Account page:
  - a palette launch from a register row returns to that row;
  - a detail Delete opened from a register row lands on the replacement row in the register.
- [ ] Commit as `feat(ui): return focus to the widget that opened an overlay`.

### Task 2: Shortcuts and help follow the top overlay, then the focused widget, then the primary (mina#bsn9)

- One resolver names the shortcut owner: the top visible overlay, else the widget holding focus, else the primary widget. A shortcut goes to the focused widget when it offers that shortcut, and otherwise to the primary.
- `/` and Mod+Shift+F focus the owner's list search instead of the first visible one.
- Escape keeps today's order: overlays first, then widget ladders such as Edit mode.
- Help groups carry their owner, either an overlay or a widget id, so two owners never overwrite or remove each other's group.
  - Help lists Global, then the top overlay's groups, then the focused-or-primary widget's groups.
  - Under a modal overlay, help lists only Global and that overlay.
- [ ] Commit as `feat(ui): route shortcuts and help to the active overlay and widget`.

### Task 3: One editor guard and one detail panel (mina#zh1g)

- The guard's editors are:
  - the transaction entry, template and recurring-definition editors;
  - widget-local create and edit panels.
- At most one editor is open. Launching another, from a row, the palette or `n`, opens nothing and moves focus to the open editor.
- A pathname change with a dirty editor asks that editor to confirm. This generalizes the recurring editor's prompt.
- Opening the transaction entry still exits Edit mode.
- Every detail-owning surface takes its detail key from `widget-url`. Opening detail from one source removes every other source's key in the same URL write, so a page shows one panel. Closing it returns to the source that opened it.
- [ ] Commit as `feat(ui): keep one editor and one detail panel across widgets`.
