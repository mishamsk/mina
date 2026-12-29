# frontend/src/features/hierarchy

## Purpose

- Owns the reusable side panel for moving or renaming FQN-prefix paths in accounts, categories, tags, and templates.

## Implicit Contracts

- The panel trims the destination and rejects an empty or unchanged path locally; it passes the source path unchanged to the caller. Services remain the authority for FQN validity, subtree rules, and conflicts; callers display their failures through `errorMessage`.
- Initial render focuses and selects the destination input. While a submit is pending, the panel cannot close or submit again. Callers own close state, post-success refresh fan-out and notices, and pass the control that asked for the move, which gets focus back through [overlay-focus](../overlay-focus/PACKAGE.md).
- This is a non-modal dialog that blocks app-shell global shortcuts through its overlay marker, with two exceptions while focus is outside its text field: `?` opens keyboard help, and an [entry chord](../app-shell/PACKAGE.md) reaches the editor guard, which refuses it and returns focus to the dialog. It registers with the [editor guard](../../../../docs/frontend-architecture.md#overlays-and-focus) under an id of its own, apart from its list's edit panel, and `useRestructureTarget` asks the guard before it opens. The registration carries the pending submit, which holds leaving the page, but no draft, so leaving never asks about an unsent path.

## Boundaries

- Owns: shared restructure-panel input, local validation, pending state, and accessible labeling.
- Does not own: route or URL state, REST calls, hierarchy semantics, entity-specific refresh/cache lifecycle, or notices.
