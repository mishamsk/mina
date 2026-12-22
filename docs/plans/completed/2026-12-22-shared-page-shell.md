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
- Reuse `PageHeader`, `PageHeaderSlotsContext`, `PrimaryWidgetContext`, `MobileTableControls`, `WidgetHost`, `StoredPageWidgets`, `usePageDefinition` and `useBoundScope`. Add no widget kind, no frontend-only page definition and no layer between a route and the widget host other than the shell.
- A route keeps its definition read and read policy, eyebrow, help, layout choice and address validation. Eyebrow and help are not definition data.
- Leave these to their groups: `transactions-page.tsx`, `member-page.tsx`, the account, Category and Tag detail routes, `status-page.tsx`, `settings-page.tsx`, every feature context that carries a route's entity, and every widget's data loading. In widget files change only how actions and the toolbar reach the header.
- M10 lands first. Build on mina#6pde as merged: Overview and custom routes provide `UrlInputsContext`, and `useBoundScope` returns a `ResolvedScope`, a `MissingScope` or nothing. Keep that provider on the two routes. Do not edit `frontend/src/features/page-scope`, `transactions-widget.tsx` or `use-transaction-preview-resource.ts`. Stop and return to the PR owner if the merged shape differs.
- M11 (mina#kfnp) may be prepared in parallel, and this PR waits for none of it. Hand over the markers of mina#92j2 at merge:
  - If mina#92j2 merged first, move its `data-widget-slot-for` from each converted route's slot elements into the shell and keep its wrapper in `widget-host.tsx`.
  - If this PR merges first, it already sets `data-widget-slot-for` on the shell's slots, and mina#92j2 marks only the routes not yet converted.
  - Do not touch `app-shell.tsx`, shortcut or help routing, `features/overlay-focus`, editors or focus restoration.
- No users until the pages roadmap ends: no compatibility code and no tests for older behavior.
- Follow `docs/FRONTEND-TESTING.md`. No new browser test, because no user journey changes. No test for injected or delayed failures.

## Shell contract

### Route side

`StoredPage` renders a page from its definition read. `PageShell` is the same frame with children instead of a definition, for Status, Settings and a route that shows an invalid-address message.

| Input | Meaning |
| --- | --- |
| Page | The route's `usePageDefinition` result. The shell shows the existing loading skeleton or the route's own, the failed read with Retry, the deleted page with Back to Overview, or the widgets with their notices. |
| Title | The definition's title once loaded, the route's fallback before that and on a failed read, and the route's missing title for a deleted page. A stored override or custom title renders verbatim. The page has one `h1`. It keeps the route's heading id, stays focusable and hands its ref to the route. |
| Eyebrow and help | Route-owned. The help icon sits beside the title. |
| Layout | `document` grows with its content and scrolls the page. `fixed` is today's `browserPageClassName`. Compact shells always use document flow. A route that needs its own scroller, as Settings does, wraps a `document` shell in it. |
| Toolbar reservation | A route whose default primary has a toolbar may reserve the roomy toolbar row while the definition loads. |
| Entity | A detail route passes the entity it validated from its address. The shell turns it into a fixed scope in memory, `{"source":"fixed",...}`, and gives the widget host that as the effective shell scope. The stored definition keeps its URL declaration. |
| Entity title | A detail route asks for it. Overview, custom and list pages do not, so they always show the definition's title. |
| Static primary | A `PageShell` route with controls names a local primary id. Its children are that primary: they get the header slots, their `MobileTableControls` stay live, its header slots carry `data-widget-slot-for` and its content wrapper carries `data-widget-id` and `data-widget-primary` with that id. |

### Widget side

Three facts are separate: whether a widget is the primary, whether the page offers header slots, and whether the widget renders anything into them.

- **Primary.** A widget is the primary when its id equals `PrimaryWidgetContext`, as today. The primary owns the bare URL keys, may fill a `fixed` page, keeps live compact Controls and omits its own heading. In M12 a primary sits only on its home page, whose title names it. M15 revisits the heading when a primary can sit elsewhere.
- **Slots.** The host passes `PageHeaderSlotsContext` to the primary only, and only when the shell or route offers slots. A widget renders its header actions inside `WidgetActions` and its toolbar inside `WidgetToolbar`, both exported by `frontend/src/features/app-shell`. They render in the page header when slots are offered and in place otherwise. A primary may also keep a control in place, as the Member browser keeps its toolbar.
- **Content.** The header draws an actions area or a toolbar row only while something is rendered into it. An offered but unused slot adds no spacing. Compact Controls gets an entry only from a mounted `MobileTableControls`, never from a slot.
- **Compact Controls.** Only the primary's `MobileTableControls` register, for a toolbar in the header, a toolbar kept in place and pagination alike. Inside any other hosted widget `MobileTableControls` renders its children in place and registers nothing.
- **Height.** The host keeps full-width wrappers `display: contents`, so a full-width widget's root is a direct child of the shell's column. Only the primary flexes to fill it and scrolls inside itself. The `fixed` layout reserves the primary's minimum height with `--list-min-height` and scrolls the page when the header, controls, warnings and other widgets leave less than that. Every other widget keeps its natural height or the cap it already sets for itself, as the account summaries do. On a `document` page the primary's fill classes have no effect, so a widget needs no layout signal.
- **Title slot.** `PageTitleSlotContext`, exported beside the header slots, is defined only for a widget bound `{"source":"shell"}` on a page whose route asks for an entity title. A header kind renders its entity's identity into it. The `h1` shows the definition's title until the slot is filled and again whenever it empties: while the entity loads, when it is missing, and on a page without a header. Without the context the same kind renders that identity as its own heading. The group that adds a header kind keeps one shell-bound header per page in its save rule.
- **Scope.** A kind that takes an entity resolves it with `useBoundScope(scope)` and nothing else. A `shell` binding resolves to the effective shell scope: a fixed scope, the route's entity, or the address key on Overview and custom pages. Widget `url` bindings stay on Overview and custom pages, the only routes that provide `UrlInputsContext`. A missing input shows `MissingScopeNotice`. A widget never widens to its unscoped default.
- **States.** The shell owns the definition read's states. A widget owns the states of its own reads, including a missing entity.
- **Focus markers.** The header slots carry `data-widget-slot-for` with the primary's id, never `data-widget-id`, which only a widget's own wrapper carries. The host marks the primary's wrapper with `data-widget-primary`. The host's per-widget providers sit inside the `data-widget-id` wrapper of mina#92j2.

## Success Criteria

- [ ] Overview, custom pages, Accounts, Recurring, Categories, Tags, Members and Templates render through `StoredPage`. Their route files hold no header slot state and no page state switch.
- [ ] No widget file calls `createPortal` for a header slot or reads `PageHeaderSlotsContext` to place controls.
- [ ] The Overview header has no View all button. The recent Transactions preview keeps its own View all.
- [ ] Existing browser tests pass. An assertion changes only where it used the removed header button.
- [ ] `docs/frontend-architecture.md`, `docs/webui-design.md` and the package docs of `pages`, `features/app-shell`, `features/widget-host` and `components` state the contract above, written with the `write-package-docs` skill.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] One ready pull request titled `feat(shell): render pages through one shared page shell` states `UI impact: yes` and attaches the Overview header at 1440x900 from `just ui-evidence` plus the variant screenshots from Tasks 2 and 3.
- [ ] Record the pull request on mina#6bcz and leave the issue open for the remaining groups.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Overview and custom pages render through the shell

Add `PageShell` and `StoredPage` and convert `overview-page.tsx` and `custom-page.tsx`, both with the `document` layout. Keep the Overview help text that differs between the default and a stored layout, the custom page's heading focus on mount and its `Page` and `Page not found` titles. Remove the Overview header's View all button.

- [ ] Both routes are a definition read plus one `StoredPage`, wrapped in mina#6pde's `UrlInputsContext`.
- [ ] `overview-page.spec.ts` and `custom-pages.spec.ts` pass.
- [ ] Commit as `feat(shell): render Overview and custom pages through one page shell`.

### Task 2: Only the primary owns the header slots and compact Controls

Move the primary rule into the widget host and `features/app-shell`, add the `fixed` layout, the toolbar reservation and the static primary, and convert `accounts-page.tsx`, `recurring-page.tsx` and `reference-list-page.tsx`. Switch the five places that portal into slots to `WidgetActions` and `WidgetToolbar`: `reference-widget-frame.tsx`, `account-list-widget.tsx`, `account-register-widget.tsx`, `recurring-list-widget.tsx` and `transactions-browser-widget.tsx`. `PageHeader` stops registering a toolbar slot with compact Controls itself. Routes not yet converted keep offering their slots through `PageHeaderSlotsContext`, or none, and their primary must keep working unchanged.

- [ ] The six list pages, Transactions, Member and the Account pages show the same header, toolbar, compact Controls and scrolling as before, in roomy and compact shells. The Account group register, a primary without slots, keeps its compact pagination.
- [ ] Uncommitted variant: with the host scratch-edited to treat the Accounts list as not primary, its toolbar and New account render inline, the header has no toolbar row and compact Controls reports no table controls. Attach the screenshot.
- [ ] Uncommitted variant: with the Account route scratch-edited to offer a toolbar slot, its register, which has actions and no toolbar, leaves no toolbar row, and compact Controls holds only its pagination. Attach the screenshot.
- [ ] `just test-frontend-e2e` passes.
- [ ] Commit as `refactor(shell): enforce the primary rule in the widget host`.

### Task 3: Entity pages can plug in, and the docs state the contract

Add the title slot and the route entity to the shell and host. No committed page uses them yet. The first group to convert a detail route is their first consumer and may adjust their shape before the next group starts.

- In `docs/frontend-architecture.md`, replace the route-screen and header-slot bullet of Pages and Widgets with the contract. Split the scope bullet into the shared rule plus one bullet each for Account, Category and Tag, and Member, without changing their meaning.
- In `docs/webui-design.md`, state the composition once under Layout & Structure: every page is the shell, its header and widgets, only the primary uses the header actions, toolbar row and compact Controls, and an empty toolbar row is omitted. Split the template bullet of Stored list and detail pages into one bullet per page family.
- In `frontend/src/pages/PACKAGE.md`, keep one bullet per page family, so each later group edits only its own.

- [ ] Uncommitted variant: a scratch widget on a route that passes an entity and asks for an entity title replaces the page title, reads that entity through `useBoundScope({"source":"shell"})`, and the definition's title returns when the scratch widget renders nothing. Attach the screenshot.
- [ ] The docs and package docs match the contract.
- [ ] Commit as `feat(shell): let a header widget title its page and bind the route's entity`.
