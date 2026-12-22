# Plan: One page shell for every screen, proven on Overview, custom and list pages (mina#6bcz)

## Goal

This is group 1 of the six in mina#6bcz, the foundation the other five build on. One shared page shell renders the header, help, widget grid, page states and layout of every page. Overview, custom pages and the six list pages render through it. The [shell contract](#shell-contract) is complete enough that groups 2–6 convert their pages in parallel without changing the shell again.

- `PageShell` and `StoredPage` in `frontend/src/pages/page-shell.tsx`.
- The primary rule enforced once, in the widget host.
- Overview without its route-owned View all button.
- The contract stated in `docs/frontend-architecture.md`, `docs/webui-design.md` and the touched package docs.

## Constraints

- Frontend and docs only. No REST, OpenAPI, pages-service, generated-file or migration change. `sql` is already allowed on Overview and custom pages, and the flow report, balances, month pulse and recent Transactions already load independently.
- Pages look and behave as before, apart from the Overview header. Titles, eyebrows, help texts, skeletons, state copy, heading ids and heading focus stay as they are.
- Reuse `PageHeader`, `PageHeaderSlotsContext`, `MobileTableControls`, `WidgetHost`, `StoredPageWidgets`, `usePageDefinition` and `useBoundScope`. Add no widget kind, no frontend-only page definition and no layer between a route and the widget host other than the shell.
- A route keeps its definition read and read policy, eyebrow, help, layout choice and address validation. Eyebrow and help are not definition data.
- Leave these to their groups: `transactions-page.tsx`, `member-page.tsx`, the account, Category and Tag detail routes, `status-page.tsx`, `settings-page.tsx`, every feature context that carries a route's entity, and every widget's data loading. In widget files change only how actions and the toolbar reach the header.
- M10 lands first. Build on mina#6pde as merged: Overview and custom routes provide `UrlInputsContext`, and `useBoundScope` returns a `ResolvedScope`, a `MissingScope` or nothing. Keep that provider on the two routes. Do not edit `frontend/src/features/page-scope`, `transactions-widget.tsx` or `use-transaction-preview-resource.ts`. Stop and return to the PR owner if the merged shape differs.
- M11 (mina#kfnp) runs in parallel and neither blocks the other. Keep its shapes: `data-widget-id` on each hosted widget's wrapper and on the header slots, carrying the primary's id, and the page `h1` as the last focus fallback. Do not touch `app-shell.tsx`, shortcut or help routing, `features/overlay-focus`, editors or focus restoration. Whichever of this PR and mina#92j2 merges second keeps the other's lines in `widget-host.tsx` and on the slot elements.
- No users until the pages roadmap ends: no compatibility code and no tests for older behavior.
- Follow `docs/FRONTEND-TESTING.md`. No new browser test, because no user journey changes. No test for injected or delayed failures.

## Shell contract

### Route side

`StoredPage` renders a page from its definition read. `PageShell` is the same frame with children instead of a definition, for Status, Settings and a route that shows an invalid-address message. It offers its header slots to those children directly, so a static section places its header actions with `WidgetActions` and its `MobileTableControls` stay live.

| Input | Meaning |
| --- | --- |
| Page | The route's `usePageDefinition` result. The shell shows the existing loading skeleton or the route's own, the failed read with Retry, the deleted page with Back to Overview, or the widgets with their notices. |
| Title | The definition's title once loaded, the route's fallback before that and on a failed read, and the route's missing title for a deleted page. A stored override or custom title renders verbatim. The `h1` keeps the route's heading id and stays focusable. |
| Eyebrow and help | Route-owned. The help icon sits beside the title. |
| Layout | `document` grows with its content and scrolls the page. `fixed` is today's `browserPageClassName`: a viewport-height column in roomy shells that scrolls the page only when the header, controls or warnings leave the primary too little room. Compact shells always use document flow. |
| Toolbar reservation | A route whose default primary has a toolbar may reserve the roomy toolbar row while the definition loads. |
| Entity | A detail route passes the entity it validated from its address as a `ResolvedScope`. The shell hands it to the widget host as the shell scope in place of the definition's URL declaration. |
| Entity title | A detail route asks for it. Overview, custom and list pages do not, so they always show the definition's title. |

### Widget side

- **Primary.** `PageHeaderSlotsContext` is defined for the page's `primary_widget` and for no other widget. The host enforces this, so a widget never compares ids. A defined context means the page header names the widget, so it omits its own heading and inline control row.
- **Actions and toolbar.** A widget renders its header actions inside `WidgetActions` and its toolbar inside `WidgetToolbar`, both exported by `frontend/src/features/app-shell`. For the primary they render in the page header. For any other widget they render in place.
- **Compact Controls.** Only the primary's `MobileTableControls` register, for its toolbar and its pagination alike. Inside any other hosted widget `MobileTableControls` renders its children in place and registers nothing.
- **Empty slots.** The header draws no actions area and no toolbar row, and compact Controls has no entry, while the primary renders none. A page without a primary offers no slots.
- **Title slot.** `PageTitleSlotContext`, exported beside the header slots, is defined only for a widget bound `{"source":"shell"}` on a page whose route asks for an entity title. A header kind renders its entity's identity into it, replacing the definition's title while filled. Without the context the same kind renders that identity as its own heading. Each group that adds a header kind adds the save rule that keeps one shell-bound header per page.
- **Scope.** A kind that takes an entity resolves it with `useBoundScope(scope)` and nothing else. A `shell` binding resolves to a fixed shell scope, to the address key on Overview and custom pages, or to the entity the route passed. A missing input shows `MissingScopeNotice`. A widget never widens to its unscoped default.
- **Height.** Only the primary fills a `fixed` page and scrolls inside itself. Every other widget takes its natural height, as does every widget on a `document` page.
- **States.** The shell owns the definition read's states. A widget owns the states of its own reads, including a missing entity.
- **URL keys.** Unchanged: `useWidgetUrl` gives the primary bare keys and every other widget `<widget id>.<name>`.
- **Focus markers.** The header slots carry `data-widget-id` with the primary's id. The host's per-widget providers sit inside the `data-widget-id` wrapper mina#92j2 adds.

## Success Criteria

- [ ] Overview, custom pages, Accounts, Recurring, Categories, Tags, Members and Templates render through `StoredPage`. Their route files hold no header slot state and no page state switch.
- [ ] No widget file reads `PrimaryWidgetContext` to place controls or calls `createPortal` for header slots.
- [ ] The Overview header has no View all button. The recent Transactions preview keeps its own View all.
- [ ] Existing browser tests pass. An assertion changes only where it used the removed header button.
- [ ] `docs/frontend-architecture.md`, `docs/webui-design.md` and the package docs of `pages`, `features/app-shell`, `features/widget-host` and `components` state the contract above, written with the `write-package-docs` skill.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] One ready pull request titled `feat(shell): render pages through one shared page shell` states `UI impact: yes` and attaches the Overview header at 1440x900 from `just ui-evidence` plus the two variant screenshots from Tasks 2 and 3.
- [ ] Record the pull request on mina#6bcz and leave the issue open for the remaining groups.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Overview and custom pages render through the shell

Add `PageShell` and `StoredPage` and convert `overview-page.tsx` and `custom-page.tsx`, both with the `document` layout. Keep the Overview help text that differs between the default and a stored layout, the custom page's heading focus on mount and its `Page` and `Page not found` titles. Remove the Overview header's View all button.

- [ ] Both routes are a definition read plus one `StoredPage`, wrapped in mina#6pde's `UrlInputsContext`.
- [ ] `overview-page.spec.ts` and `custom-pages.spec.ts` pass.
- [ ] Commit as `feat(shell): render Overview and custom pages through one page shell`.

### Task 2: Only the primary owns the header slots and compact Controls

Move the primary rule into the widget host and `features/app-shell`, add the `fixed` layout and the toolbar reservation, and convert `accounts-page.tsx`, `recurring-page.tsx` and `reference-list-page.tsx`. Switch the five places that portal into slots to `WidgetActions` and `WidgetToolbar`: `reference-widget-frame.tsx`, `account-list-widget.tsx`, `account-register-widget.tsx`, `recurring-list-widget.tsx` and `transactions-browser-widget.tsx`. Routes not yet converted keep offering their slots through `PageHeaderSlotsContext`, and their primary must keep working unchanged.

- [ ] The six list pages, Transactions, Member and the Account pages show the same header, toolbar, compact Controls and scrolling as before, in roomy and compact shells.
- [ ] Uncommitted variant: with the host scratch-edited to treat the Accounts list as not primary, its toolbar and New account render inline, the header has no toolbar row and compact Controls reports no table controls. Attach the screenshot.
- [ ] `just test-frontend-e2e` passes.
- [ ] Commit as `refactor(shell): enforce the primary rule in the widget host`.

### Task 3: Entity pages can plug in, and the docs state the contract

Add the title slot and the route entity to the shell and host. No committed page uses them yet. Mina#6bcz group 2 is their first consumer and may adjust their shape before groups 3 and 4 start.

- In `docs/frontend-architecture.md`, replace the route-screen and header-slot bullet of Pages and Widgets with the contract. Split the scope bullet into the shared rule plus one bullet each for Account, Category and Tag, and Member, without changing their meaning.
- In `docs/webui-design.md`, state the composition once under Layout & Structure: every page is the shell, its header and widgets, only the primary uses the header actions, toolbar row and compact Controls, and an empty toolbar row is omitted. Split the template bullet of Stored list and detail pages into one bullet per page family.
- In `frontend/src/pages/PACKAGE.md`, keep one bullet per page family, so each later group edits only its own.

- [ ] Uncommitted variant: a scratch widget on a route that passes an entity and asks for an entity title replaces the page title and reads that entity through `useBoundScope({"source":"shell"})`. Attach the screenshot.
- [ ] The docs and package docs match the contract.
- [ ] Commit as `feat(shell): let a header widget title its page and bind the route's entity`.
