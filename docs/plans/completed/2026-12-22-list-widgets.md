# Plan: Six management lists render as independent list widgets (mina#zp2p)

## Goal

This is group 5 of mina#6bcz. Accounts, Categories, Tags, Members, Templates and Recurring become independent list widgets, each with its own filters, actions and toolbar. As its page's primary a list uses the header slots, fills a `fixed` page and takes page-entry focus. Otherwise it shows its own heading above an inline control row, keeps its natural height and leaves page-entry focus alone. As primaries on their home pages, the six list pages look and behave exactly as today.

- One list frame, `ReferenceWidgetFrame` in `features/reference`, for all six lists.
- Fill and page-entry focus only for the primary list.
- Package docs that describe each list by whether it is primary, not by its route.

Expected size: about 150 to 220 non-generated lines, under the 300-line review threshold. The foundation already reduced the six routes to one `StoredPage` each and moved list controls to `WidgetActions` and `WidgetToolbar`. M11 already registers each list's editor guard, help and list search. Most of the original estimate is done.

## Constraints

- Start only after all of M11 has merged: #60 (mina#92j2), #61 (mina#bsn9) and #63 (mina#zh1g). This plan names M11's hooks as they stand on those branches; Task 1 reconciles them with what merged.
- Frontend and package docs only. No contract change, no migration, nothing under `api/`, `internal/` or generated files. The one exception is the scratch edit in Task 4, which is reverted and never committed.
- Owns `frontend/src/features/{categories,tags,templates,recurring,reference}/*`, `frontend/src/features/members/*` and `frontend/src/features/accounts/{account-list-widget.tsx,account-list-filters.ts,accounts-tree.tsx,accounts-toolbar.tsx,accounts-side-panel.tsx}`. Do not create a member header file; group 4 adds it.
- Do not change `features/accounts/use-accounts-resource.ts`, `store/accounts.ts`, the account summary, register, header and detail-context files (mina#gyz0 changes them in parallel), `features/widget-url`, or the Boundaries bullet of `features/categories/PACKAGE.md` and `features/tags/PACKAGE.md`.
- Do not change `frontend/src/pages/page-shell.tsx`, `frontend/src/features/widget-host/widget-host.tsx`, `frontend/src/features/app-shell/*` or `frontend/src/components/mobile-table-controls.tsx`. If the work needs a change there, stop and tell the PR owner what and why.
- Leave the route files alone. The foundation left the six list routes holding only what the shell contract gives a route: the definition read, eyebrow, help, the `fixed` layout, the toolbar reservation and the loading skeleton. No route-owned list setup remains.
- Adopt M11 as merged and add no second registration: launch checks through `canLaunchEditor`, local panels through `useEditor`, help through `useWidgetShortcutGroup` under `WidgetIdContext`, list search through `data-list-search-input`, and row keys through `data-focus-row`.
- Keep local panels, dialogs and toasts in the widget's own subtree, outside `WidgetActions` and `WidgetToolbar`. `useEditor` names a panel's editor by its nearest `data-widget-id`, which header slots do not carry.
- Primary is the host's fact: the widget's id equals `PrimaryWidgetContext`, as `useWidgetUrl` already decides. `WidgetActions` and `WidgetToolbar` keep deciding header placement. If mina#gyz0 has merged a helper for this fact, use it. Otherwise compare in the list's own files.
- Leave Recurring's backlink and `#definition-<id>` fragment handling, its fragment-preserving search writer, and the fixed `recurring-search` and side-panel form ids as they are. M15 owns the fragment policy, and mina#c57y (M13) owns per-instance ids for repeated lists.
- Keep file and component names, including the `*-page-content.tsx` files; only their page-sized framing changes.
- Editors stay on their home page as the required primary until M15. This PR enables no placement; mina#b580 and later contract PRs enable read-only widgets beside a list.
- No users until the pages roadmap ends: no compatibility code and no tests for older behavior. Status and Settings are out of scope.
- Follow `docs/FRONTEND-TESTING.md` and add no browser test. `accounts-page.spec.ts`, `categories-page.spec.ts`, `tags-page.spec.ts`, `members-page.spec.ts`, `templates-page.spec.ts`, `recurring-page.spec.ts` and `reference-table-layout.spec.ts` pass unchanged.
- Update the package docs of every touched package with the `write-package-docs` skill, replacing bullets rather than adding. In `features/accounts/PACKAGE.md`, edit only list bullets and leave the bullets shared with registers to mina#gyz0.
- `docs/webui-design.md` (Layout & Structure), `docs/frontend-architecture.md` (Pages and Widgets) and `frontend/src/pages/PACKAGE.md` already state the rule. In those files, edit only the Accounts, Recurring or Reference data list bullets, or the list family's bullet, and only if this work changes what they say.

## Success Criteria

- [ ] The six list pages show the same header, toolbar, compact Controls, scrolling, row focus and URL keys as before, in roomy and compact shells.
- [ ] The uncommitted variant shows a non-primary list at work. Its heading is the default page title, with its toolbar and create action in one inline row below. It keeps its natural height on a `fixed` page, writes prefixed URL keys and takes no page-entry focus.
- [ ] No list widget wraps its body in a second page-filling frame.
- [ ] The seven listed specs pass unchanged; `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] One ready pull request titled `feat(pages): render the six management lists as independent widgets` states the intent, the validation run and `UI impact: yes`, with the screenshots from Task 4 attached.
- [ ] Record the pull request on mina#zp2p and leave the issue open.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Rebase on merged M11 and reconcile this plan

After mina#zh1g merges, rebase this branch on main. Compare the plan with what merged:

- hook names and call sites: `canLaunchEditor`, `useEditor`, `useWidgetShortcutGroup`, `WidgetIdContext`;
- markers: `data-widget-id`, `data-widget-primary`, `data-widget-slot-for`, `data-focus-row`;
- which list files M11 changed.

Also note whether mina#gyz0 and mina#b580 have merged.

- [ ] On main, every list's create and edit launch is guarded, its panel registered, and its help and search owned by its widget. A difference that changes scope, such as a list M11 left unregistered, goes to the PR owner before Task 2.
- [ ] Fix differences that affect only wording or names in this plan. Only if the plan changed, commit as `docs(plans): reconcile the list widgets plan with merged M11`.

### Task 2: One frame for all six lists, filling only as primary

`ReferenceWidgetFrame` frames all six lists. `AccountListWidget` and `RecurringListWidget` replace their own header-or-inline branches with it and keep their actions, toolbars and bodies.

- As primary, the frame places the create action and toolbar through `WidgetActions` and `WidgetToolbar`. The list body fills a `fixed` page as today, with its inner scroller and `--list-min-height` reservation unchanged.
- Otherwise the frame renders one block:
  - an `h2` with the list's default page title: Accounts, Categories, Tags, Members, Templates or Recurring;
  - one wrapping row with the toolbar and create action;
  - the body.

  The block has no fill or shrink classes, so it keeps its natural height and the page scrolls.
- Remove the extra `flex min-h-0 flex-1 flex-col` wrapper each widget puts around its body, so one wrapper chain runs from the page column to each list's scroller. The content components keep their banners, trees and dialogs.
- Rewrite the package-doc bullets that tie list layout to the route:
  - Categories, Tags, Templates and Members: "flexes within the route's fixed-page slot".
  - Recurring: the definitions-list layout bullet and its "`/recurring` route's sole mounted" wording.
  - Reference: the full-page tree and compact-shell bullets, plus one bullet for the frame.
  - Members: "full-page member list" and "Pages own route registration and header slots".
  - Accounts: the "When offered the header slots" placement bullet.
- [ ] With the Task 4 scratch variant applied, the non-primary list follows the rule above.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): frame each management list by whether it is primary`.

### Task 3: Only the primary list takes page-entry focus

`AccountsTree`, `ReferenceTree` (Categories, Tags and Templates), the member list and the recurring definitions table make a page-entry focus attempt only when their widget is primary. A non-primary list keeps roving row focus. A primary keeps its entry identity, including saved defaults, and keeps waiting for the matching result. This matches mina#gyz0's rule for registers.

- Update the entry-focus bullets of `features/reference`, `features/members`, `features/recurring` and `features/templates`. For Accounts, put the rule in the list placement bullet and leave the bullet shared with registers untouched.
- [ ] With the Task 4 scratch variant applied, entering the page from navigation leaves focus off the non-primary list's rows.
- [ ] `just frontend-fmt`, `just prose-fmt`, `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(pages): leave page-entry focus to the primary list`.

### Task 4: Evidence and pull request

Serve demo data with `just ui-evidence`, which rebuilds the binary, and capture at 1440x900 unless stated otherwise.

- Capture the six list pages, each as its page's primary.
- Uncommitted variant:
  1. In `internal/services/pages/defaults.go`, change the `tags` default to a `month_pulse` widget followed by the tag list, with no `primary_widget`.
  2. Capture `/tags`: the `Tags` heading above one row with search, Include hidden and New tag, no header toolbar row, and the page scrolling past the list. Typing a search writes `list.q`.
  3. Revert the edit and confirm `git status` shows nothing under `internal/`.

  If the service refuses the scratch default, instead drop `primary_widget` from the loaded definition in `frontend/src/pages/reference-list-page.tsx` for the capture, then revert that.
- If mina#b580 has merged by convergence:
  1. Rebase on main.
  2. Save Accounts with `PUT /api/pages/accounts`: the list as primary plus a fixed read-only `account_summary` and `account_register`, as b580's contract allows.
  3. Capture it in a roomy shell at 1440x900 and in a compact shell at a narrow viewport.

  Otherwise, say in the pull request that the mina#x4vd verification PR proves that mix.
- [ ] Open the pull request named in the Success Criteria, ready for review. Attach each screenshot with `gh pr edit --attach '<file>#<scenario>'`, keeping the text free of local paths and hostnames.
- [ ] Record the pull request on mina#zp2p.
