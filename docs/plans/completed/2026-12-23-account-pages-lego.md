# Plan: Account pages compose plain summary and register widgets (mina#gyz0)

## Goal

Step 5 of the [lego pages design](2026-12-23-lego-pages.md). The Account and Account group routes render through `StoredPage`, and `account_summary` and `account_register` become plain widgets that resolve their entity only through their scope binding and own their reads, notices and control ids. This re-applies the widget half of #67's second commit (kept as 19aaf7f2 on local branch `gyz0-account-widgets-shell-step5`) on the merged contract, and closes the deferred review items in the mina#gyz0 comments and two of mina#3rpe's. Built-in Account and Account group pages look as today apart from the differences listed in Task 2.

## Constraints

- The design is approved and binding; implement only its step 5. Frontend and docs only: no change to `api/`, `internal/`, generated files, built-in defaults or migrations.
- Do not change the shell: `frontend/src/pages/page-shell.tsx`, `frontend/src/pages/stored-page-widgets.tsx`, `frontend/src/features/widget-host/*`, `frontend/src/features/widget-frame/*`, `frontend/src/features/app-shell/*` and `frontend/src/components/mobile-table-controls.tsx` belong to steps 2 to 4. If a step 5 outcome needs one of them, stop and tell the PR owner what and why.
- Re-apply from 19aaf7f2 only what fits the merged contract:
  - Keep: `useBoundScope` in both widgets with `MissingScopeNotice` for a missing URL input; each widget keyed by its account ID or prefix; the summary owning its header read and Feature toggle toast; each register owning its filter-warning and detail toasts; a per-instance `useId` page-size control; `AccountDetailContext` and `account-detail-context.ts` deleted.
  - Drop: title portals and `PageTitleSlotContext`; the boolean `heading` prop on `AccountHeader` (main's `WidgetFrame` render-prop placement stays); the `entryFocus` prop and the `PrimaryWidgetContext` read in the register, since `useTableEntryFocus` decides entry focus; `WidgetActions`, `useControlsInHeader` and the register's `useAccountHeaderView` read; route-passed eyebrow, help, `entityTitle`, `titleClassName` and `layout`.
- The Account header's Transactions link with `{id}`, its showing for a deleted account and the removal of the register's own header action land in step 3 (mina#2tm1). This PR changes none of them.
- No users until the pages roadmap ends: no compatibility code for older page documents, PUTs or links, and no tests for them.
- Follow `docs/FRONTEND-TESTING.md`: add no browser test, and no test for injected, delayed or concurrent failures. Prove layout and focus fixes with manual checks.
- Simplify and restructure rather than patch, keep one path per behavior, and write no temporal comments.
- Files this PR touches:
  - `frontend/src/pages/account-page.tsx`, `frontend/src/pages/account-group-page.tsx`
  - `frontend/src/features/accounts/`: `account-summary-widget.tsx`, `account-group-summary.tsx`, `account-register-widget.tsx`, `account-register-table.tsx`, `index.ts`, and `account-detail-context.ts` deleted
  - Docs, Account bullets and sentences only, through the `write-package-docs` skill and in the commit that changes what they state: `docs/frontend-architecture.md`, `frontend/src/pages/PACKAGE.md`, `frontend/src/features/accounts/PACKAGE.md`. Edit `docs/webui-design.md` and `frontend/src/store/PACKAGE.md` only if a statement there becomes untrue; none is expected.
- Overlap with step 4 (mina#1c6r), which runs beside this PR; the second to merge rebases:
  - `account-page.tsx`: if the route still holds `PageHeaderSlotsContext`, its actions slot state and the `data-widget-slot-for` element after step 3, step 4 deletes them only if it merges first. Otherwise this PR removes them by moving the route onto `StoredPage`.
  - `account-register-table.tsx`: step 4's labelled phone sheet may change the pagination `MobileTableControls` call. This PR changes the page-size id in that block and the table's roomy height classes. Neither PR removes the other's change.
  - `account-register-widget.tsx`: after step 3 it uses no header slot API, so step 4 should not need it. If it does, step 4 owns that removal.
  - Step 4 alone removes `InPlaceTableControlsContext`, `HostSlots`, `WidgetActions`, `useControlsInHeader` and the header slot props. Steps 3 or 4 remove `PageTitleSlotContext` and `StoredPage`'s `entityTitle`. This PR only stops depending on them.
  - Docs: the `docs/frontend-architecture.md` sentence listing pages rendered through the shell gains Transactions in step 4 and the Account pages here. The `frontend/src/pages/PACKAGE.md` screen-height bullet names Transactions and the account routes. Each PR edits only its own pages.

## Success Criteria

- [ ] Account and Account group render through `StoredPage` with their validated entity and their definition's header from step 3. Neither route holds slot state, a widget read, a toast or a frame class. An invalid ID or missing prefix shows today's message through `PageShell`.
- [ ] `account_summary` and `account_register` take `WidgetProps` and resolve their entity only through `useBoundScope`. `AccountDetailContext` is gone.
- [ ] Built-in Account and Account group pages match today at 1440x900 and 390x844 except for the Task 2 differences: title and its case, eyebrow, help, the Transactions link, summary cards and height caps, register scrolling, entry focus and compact pagination.
- [ ] `frontend/tests/e2e/accounts-page.spec.ts` and `frontend/tests/e2e/reference-drilldowns.spec.ts` pass unchanged. Neither asserts behavior the design removes; the deleted-account Transactions link has no assertion in them.
- [ ] The touched docs state the result, evergreen.
- [ ] Each passes as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-frontend-e2e`. Do not run `just test-integration`: no REST or CLI behavior changes.
- [ ] One ready pull request titled `feat(accounts): compose account pages from plain summary and register widgets`, stating `UI impact: yes`, the validation run, the manual checks and the Task 2 differences. It attaches screenshots served by `just ui-evidence 18093` (any port but 18083):
  - An Account page and an Account group page, each roomy at 1440x900 and compact at 390x844.
  - An Account group page at 1440x900 whose stored definition shows the summary's heading.
- [ ] Record the pull request on mina#gyz0 and mina#3rpe and leave both open. Whoever started the implementer closes them after the merge.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Start from main with step 3 merged

Once mina#2tm1 has merged, rebase this branch on `origin/main`. Confirm these shapes from the design, not exact lines:

- `header.eyebrow`, `header.help` and `header.entity_title` are definition fields, and `StoredPage` takes no route-passed eyebrow, help or `entityTitle`.
- With `entity_title`, the shell renders one `ScopeTitle` from the page scope: the account display label, or the group path with today's frame colors and case.
- The Account default carries eyebrow `Register`, today's help and a `Transactions` link with `{id}`. The Account group default carries eyebrow `Group register` and today's help, with no button. Both keep the widgets on main: the Account summary with `show_header` omitted, the Account group summary with `show_header: false`, register `show_header: false` and `fill`, register primary.
- The `{id}` link shows for a deleted account, and the register draws no header action and imports no `WidgetActions`.
- Note how a route gives `StoredPage` its validated entity and reserves the eyebrow line while the definition loads, and what step 3 left in the two account routes.

- [ ] The shapes hold. If any differs materially from the design, stop and report to the PR owner.
- [ ] Note whether step 4 has merged, which settles the overlap above.
- [ ] No commit.

### Task 2: Account widgets stand alone and the routes use `StoredPage`

- Each route validates its address as today and renders `StoredPage` with its entity, keyed by the account ID or prefix, so another account or group remounts the header and widgets. This closes open help on a keyboard switch, as mina#3rpe asks, and replaces today's keyed route content. Keep `titleId` `account-title` and `account-group-title` and today's skeletons.
- The page frame comes from `StoredPage`: a definition with a `fill` widget gets the screen-height frame, and one without scrolls as a document.
- The summary reads the account header itself and keeps main's `WidgetFrame` heading. A deleted account shows today's error without a heading. The group summary is unchanged here.
- The single-account register shows its category-filter warning in its own toast, as the group register does.

List these accepted differences in the pull request:

- On a first visit the title reads `Account` or `Account group` until the definition loads, because `entity_title` is definition data. The group path showed at once before.
- The account header read starts when the summary mounts.
- Each widget places its own toast. The register's detail toast no longer moves up for the summary's notice, so two toasts can overlap only when both fire within four seconds.

- [ ] `just test-frontend-e2e accounts-page.spec.ts reference-drilldowns.spec.ts` passes unchanged.
- [ ] Manual check: with Account help open, Shift+Tab to a featured account in the sidebar and press Enter. The help is closed and the register takes entry focus.
- [ ] Manual check: a stored Account definition, PUT on the evidence server, whose register has no `fill` scrolls as a document.
- [ ] Commit as `feat(accounts): resolve account widgets from their scope on the stored page`.

### Task 3: The register keeps its table height and the group heading matches the frame

- In roomy shells, the register's table area reserves the `--list-min-height` its `fill` wrapper sets, while loading and with rows, as its error state and the lists already do. Its pagination sits below that reservation.
- When the group summary shows its heading, the path uses the frame colors (ancestors `--frame-muted`, leaf `--frame-foreground`) in normal case, like the route title.

- [ ] Manual check at 1440x440 on the built-in Account and Account group pages: at least 12rem of register rows stays visible, the page scrolls to the pagination, and the summary's Retry stays reachable.
- [ ] Manual check: a stored Account definition with the register before the summary, at 1440x440. A fill wrapper with `roomy-shell:min-h-0` in `widget-host.tsx` should let the register's reservation spill over the summary below it. If it does, do not work around it in the widget. Report it to the PR owner as host work for mina#b580, which mina#3rpe already allows, and leave that case open.
- [ ] Capture the five screenshots listed above.
- [ ] Commit as `fix(accounts): keep the register's table height and frame the group heading`.
