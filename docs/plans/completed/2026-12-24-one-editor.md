# Plan: One launch rule and one discard path for editors (mina#y1f8)

## Goal

An address launch obeys the one-editor rule exactly as a click does, so no editor is ever hidden with its draft. The recurring-definition editor registers like every other editor, so one prompt guards unsaved drafts on navigation. Help opens from every editor alike. This carries design-audit findings M4 (owner decision A1), S13 and S14 (owner decision 1a). It is frontend and docs only.

| Audit ledger requirement, Fix PR B | Where |
| --- | --- |
| One launch rule for user and URL launches | Task 1 |
| No "suspended" editor state remains | Task 1 |
| One navigation-discard path | Task 2 |
| Docs state the rule once | Task 1, one clause in Task 2 |
| Help in every editor; attribute exemptions gone | Task 3 |

## Constraints

- Build exactly what is written here. A behaviour this plan does not state is a design question for the PR owner, not an implementation choice.
- Delete paths; add no check beside the existing guard. No pending or deferred launch, no hidden-but-mounted editor, no record of a held navigation outside the router's blocker, no save wait for the widget-local panels, no compatibility code.
- An editor's `id` is never drawn. Its `label` is the only guard value that reaches the screen.
- No rule added here reads a page id, widget position, primary status or sibling widget, or names a route. The definition editor's existing launch-pathname comparison is reused as it is.
- Out of scope: opener capture and restore (`frontend/src/features/overlay-focus/overlay-opener.ts` and per-overlay fallbacks, Fix PR E), and every shortcut rule but help and `n` in `frontend/src/features/app-shell/global-shortcuts.ts`.
- Docs: touch only lines 72, 398 and 419 of `docs/webui-design.md` and line 143 of `docs/frontend-architecture.md`; Fix PR A edits other lines of both. Replace sentences, add none, keep them evergreen, run `just prose-fmt`.
- Package docs of every touched package follow the `write-package-docs` skill.
- Tests follow `docs/FRONTEND-TESTING.md`: no new browser test and nothing for injected failures or timing. An existing assertion changes only where a rule below moves it.

## Success Criteria

- [ ] A launch refused because an editor is open opens nothing and removes its own `entry` parameter or definition fragment, and focus is in the open editor with its draft intact.
- [ ] No feature outside the store reads `useTransactionEntryPanelStore`, no editor is wrapped in `Activity`, and no editor's `open` depends on another editor.
- [ ] `DefinitionNavigationGuard` is gone. The shell's `useBlocker` reads only the guard store, and one `ConfirmationDialog` asks about unsaved drafts on navigation.
- [ ] Each of `docs/webui-design.md` and `docs/frontend-architecture.md` states the launch rule once. No doc or package doc mentions suspension, URL precedence or an editor-owned navigation guard.
- [ ] `?` opens help from the entry, template and recurring-definition editors alike, and `global-shortcuts.ts` holds no attribute exemption.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass. `just test-integration` is not needed: no CLI, REST or startup change.
- [ ] The pull request states `UI impact: yes` and shows, on `just ui-evidence` data, browser Forward onto `/members?entry=new` with an unsaved member draft open.
- [ ] Record the pull request on mina#y1f8 and leave it open.
- [ ] Comment on mina#nvhn that its template-discard-dialog, resumed-focus and hidden-prompt items are moot and its journey item stays, and on mina#ty9q that its deferred-fragment and suspended-save items are moot and the other two stay.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: An address launch is a launch (M4)

Today's exception, on `main` at `8ec4b0c2`:

- URL opens skip the guard. `frontend/src/features/app-shell/app-shell.tsx:726-791` calls `openTransactionEntryRoute` and `loadTransactionEntryRoute`, which never call `canLaunchEditor` (`frontend/src/store/transaction-entry.ts:150,207`; the user launches at `:104,130,235` do).
- `frontend/src/features/recurring/recurring-list-widget.tsx:178` opens a linked definition the same way, and `frontend/src/store/editor-guard.ts:31` documents the exemption.
- Seven conditions then hide the editor that was open: an `Activity` wrapper in `accounts/accounts-side-panel.tsx:1387,1402`, `categories/categories-side-panel.tsx:580,595`, `tags/tags-side-panel.tsx:479,493` and `members/members-side-panel.tsx:516,531`; `app-shell.tsx:1225,1236`; and `recurring-list-widget.tsx:73,133,229`.

What must be true:

- The shell's entry-parameter effect asks the guard before any URL open. Refused, it removes only the `entry` parameter with a history replace, as its invalid-value branch already does (`app-shell.tsx:746-757`), and the guard focuses the open editor.
- Entry's own relaunch is unchanged: with entry open, a different `entry` value arriving through history still returns the address to the open entry (`app-shell.tsx:662-689`).
- A `#definition-<id>` launch asks the guard as row Edit does (`recurring-list-widget.tsx:324`). A refused one, with another editor open or the definition editor already open, removes its fragment with a history replace. The guard lets the same id through (`frontend/src/store/editor-guard.ts:34`), so the already-open case needs its own check. The backlink that opened the current editor is already handled and keeps its fragment.
- The fragment launch still waits for the command palette, which is not an editor. The widget stops reading the entry and template stores.
- The definition editor is mounted only on its launch pathname, so it unmounts with the navigation that leaves that pathname and a stale registration never refuses a launch arriving with the new page. Its mount condition and the existing closing effect (`app-shell.tsx:492-506`) use one comparison, and leaving still clears the launch from the store.
- The four `Activity` wrappers and their `entryOpen` reads are deleted, as is `&& !entryModal.open` on both shell editors. `DefinitionEditorPanel`'s `open` prop is then always true: delete it with its `if (!open)` branches.
- The comment at `editor-guard.ts:31` states the one rule.
- `docs/webui-design.md:72`: replace "Deep links and history can still open editors." with "A deep link or history entry is a launch too: a refused one opens nothing and removes its own `entry` parameter or definition fragment from the address."
- `docs/webui-design.md:398`: replace "The linked editor waits behind the command palette and an already-open recurring, transaction or template editor." with "The linked editor waits behind the command palette."
- `docs/frontend-architecture.md:143`: replace "User launches check it before changing state. URL launches take precedence, and the app shell blocks pathname changes for dirty panels." with "Every launch, from a control or the address, checks it before changing state, and a refused address launch removes its own parameter or fragment with a history replace. The app shell blocks pathname changes for dirty panels."
- Package docs: drop "History can suspend the panel for transaction entry without losing the draft." from `PACKAGE.md:9` of accounts, categories, tags and members; restate `recurring/PACKAGE.md:19`, `store/PACKAGE.md:9` and `app-shell/PACKAGE.md:26` without the wait for shell editors or the URL bypass, and with the editor's pathname binding as built.

- [ ] No browser test asserts the suspended behaviour (`frontend/tests/e2e` has no history step onto an `entry` address with an editor open), so none changes. `transactions/transaction-actions.spec.ts:139` keeps covering a refused launch.
- [ ] Commit as `fix(ui): hold address launches to the one-editor rule`.

### Task 2: One editor registration and one navigation-discard path (S13)

Today's second path:

- `frontend/src/features/overlay-focus/use-editor.ts:7,19-24`: `name` is the guard id without a draft and the prompt's words with one, the widget id comes from a DOM lookup, and "has a draft" doubles as "is widget-local".
- The definition editor registers without a draft (`frontend/src/features/recurring/definition-editor-panel.tsx:254`) and keeps its own path: `DefinitionNavigationGuard` (`:92-100`), its baseline, discard state and ref (`:258-292`), navigation deferred until a save ends (`:662-669`) and its own dialog (`:1103-1134`).
- The shell holds that ref and branches on it (`app-shell.tsx:437-439,469-490,1195`) beside the shared dialog (`:1166-1190`).

What must be true:

- `useEditor` takes the guard `id` and the prompt `label` as separate inputs. A widget-local panel passes no id: the hook builds it from `WidgetIdContext` (`frontend/src/features/widget-host/widget-host.tsx:145`), the same `widget:<id>` its list passes to `canLaunchEditor` (`members/member-list-widget.tsx:79`).
- A draft, not where the id came from, makes an editor dirty-tracked. The guard store names its prompt text as a label.
- The definition editor registers id `definition`, label `definition` and its draft, so the shared prompt reads exactly as its own does today: "Discard definition changes?" and "Your unsaved definition changes will be lost."
- Its draft keeps today's baseline: after a write succeeds and the follow-up pause or resume fails, it is dirty only against the saved values (`definition-editor-panel.tsx:630-655`), not the opening values that `use-editor.ts:13-15` compares with today.
- There is one dirty computation: the hook alone decides dirty for the guard and takes the saved baseline from the caller that moves it. The panel's own `dirty` (`definition-editor-panel.tsx:261`) goes.
- `DefinitionNavigationGuard` is deleted with its export (`recurring/index.ts:3`), the `navigationGuardRef` prop and ref, the panel's own discard state, deferred-navigation callback and dialog, and the shell's branches on the ref.
- "Keep editing" follows one rule for every editor, per `docs/webui-design.md:76`: focus returns to the surviving control inside the editor that had it when the prompt opened, and otherwise to the editor's focus target. The remembered control moves from the definition panel (`definition-editor-panel.tsx:267,280-285`) into the one shared prompt. Nothing new goes into `overlay-opener.ts`.
- A pathname change during a definition save behaves as today, through the shared blocker on the editor's existing `saving` signal: it waits without a prompt, and a failed save then prompts. The four widget-local panels are unchanged.
- When a save succeeds while the router holds a pathname change, the shell continues that navigation in place of the editor's own close. Leaving then closes the editor, and the fragment stays on the history entry. The router's blocker is the only holder: no ref, callback or store field records the navigation.
- `docs/frontend-architecture.md:143`: replace "The app shell blocks pathname changes for dirty panels." with "The app shell holds a pathname change while an editor saves, and for a dirty editor shows the one discard prompt, titled with that editor's label."
- Package docs: restate `overlay-focus/PACKAGE.md:9`, `store/PACKAGE.md:9`, `app-shell/PACKAGE.md:17` and `recurring/PACKAGE.md:14` for the one path.

- [ ] `frontend/tests/e2e/recurring-page.spec.ts:223` and `:268` pass against the shared prompt. One assertion moves: `:259` expects the Definition FQN field instead of the panel. `:289` holds.
- [ ] Commit as `refactor(ui): register the recurring editor through the shared editor guard`.

### Task 3: Help works in every editor (S14)

Today's exception, on `main` at `8ec4b0c2`:

- `frontend/src/features/app-shell/global-shortcuts.ts:10-23`: `hasActiveOverlay("entry")` exempts `data-recurring-definition-editor`, so `n` reaches the guard, and `hasHelpBlockingOverlay` exempts `data-transaction-entry-modal`, so `?` works in entry alone. The template editor's help group (`templates/template-editor-modal.tsx:47-53,212-217`) never shows.

What must be true:

- The guard knows the open editor's registered root element.
- For `?`, the overlay check skips only that root element itself, by identity, not containment: other overlays, including popovers and confirmations inside the editor, still block help (`docs/webui-design.md:190-192`).
- For `n`, the overlay check skips the open editor's root only when `n` targets a different editor than the open one. With entry open, its modal still blocks `n` as today.
- The guard is not asked before the overlay check. Once no other overlay blocks, the existing chord path and launch run (`app-shell.tsx:925-972`, `transaction-entry.ts:104`), and the guard refuses and refocuses, as `docs/webui-design.md:72` states, the template editor included.
- The palette, `/` list search and table-entry focus keep the full blocking selector. No attribute exemption remains in `global-shortcuts.ts`.
- `docs/webui-design.md:419`: state the editor-independent help rule and drop both obsolete exclusions; `:188` and `:192` stay consistent.
- Package docs: restate the help and entry-chord overlay rules in `app-shell/PACKAGE.md` and the guard's retained fields in `store/PACKAGE.md`.

- [ ] No browser test asserts the old suppression, so none changes.
- [ ] Commit as `fix(ui): open keyboard help from every editor`.
