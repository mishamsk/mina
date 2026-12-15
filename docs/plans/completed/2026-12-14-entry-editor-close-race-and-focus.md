# Plan: Entry editor close race and lost-focus fixes (mina#xs8k)

## Goal

Three defects in the transaction entry editor stop happening: the editor no longer closes itself after a quick close then reopen, focus lands on the template picker after confirming Clear draft, and a click from one advanced record's Account picker to its Category picker keeps focus on Category. Each is fixed at its root cause in product code, in one pull request.

## Constraints

- Small, local, idiomatic product fixes at full product scrutiny. No sleeps, timers, retries, polling or weakened assertions, in product code or tests.
- Keep the current ownership model: the entry-panel store and the `entry` search parameter stay a two-way sync owned by the app shell. Do not add steering refs to that sync, restructure its effects, or change which side owns the open state. If a task cannot be met inside this model, stop and report options to the PR owner.
- Prefer what React, React Router and the dialog library already provide over hand-rolled machinery. Do not patch or replace the dialog focus trap.
- Nothing beyond these three defects. Other `requestAnimationFrame` focus helpers in the editor are not part of this work.
- Out of scope, different or unestablished causes; leave both issues open and untouched:
  - mina#5fav (search right after closing the editor): the search write reads the address bar, which the router updates synchronously on close, at least 300 ms later, so it cannot see a stale `entry`; React applies location updates in order, so the late close commit cannot drop the search. No code path links it to Task 1 and it has no reproduction.
  - mina#byzf (Edit mode switching off in the compact edit-dock test): that flow never opens the entry editor and issues no non-push navigation before Edit mode is clicked, so the late-commit candidate has no trigger there; 0 failures in 270 instrumented container runs.
- Tests: `frontend/tests/e2e/transactions/entry.spec.ts` already covers all three behaviors. Add an e2e test only for Task 1, and only if it drives the real close and relaunch controls, fakes no failure, fails on `main` every run and passes after the fix; otherwise add none.
- Pull request: ready for review, never draft, conventional-commit title, `UI impact:` stated per `AGENTS.md`; no visible state changes are expected, so attach screenshots only if one does. Pull request text follows the public-text rules in `AGENTS.md`.

## Success Criteria

- [ ] In a Linux container matching CI, "create drafts reopen only after explicit save and can be discarded or cleared" passes 100 of 100 on WebKit and 100 of 100 on Chromium with retries off, using the recipe below.
- [ ] CI is green on the pull request, and its frontend e2e job reports neither that test nor "advanced entry previews and saves a balanced spend" as flaky.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] The pull request description states each root cause, the validation run with its counts, and the `UI impact:` line.
- [ ] Package docs for touched packages state any changed implicit contract, written with the `write-package-docs` skill.
- [ ] The pull request is recorded on mina#xs8k, which stays open; whoever started the implementer closes it after merge.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

### Linux container recipe

CI-only flakes reproduce here, not on macOS. No `just` recipe owns this, so run it directly; it is evidence, not a gate recipe. Build the embedded frontend on the host first (`just build`). Image versions follow `go.mod` and the `@playwright/test` version in `frontend/package.json`. Keep the binary, the Go cache and Playwright `--output` outside the repository, and never commit a scratch spec.

```sh
docker run --rm --platform linux/arm64 -v "$PWD":/src:ro -v "$(go env GOMODCACHE)":/go/pkg/mod -v "$CACHE":/root/.cache/go-build -v "$BIN":/out -w /src -e CGO_ENABLED=1 -e GOFLAGS=-buildvcs=false golang:1.26 go build -o /out/mina ./cmd/mina
docker run --rm --platform linux/arm64 --ipc=host --cpus=2 -e CI=1 -e MINA_FRONTEND_E2E_WORKERS=2 -e TZ=UTC -v "$PWD":/work -v "$BIN":/work/bin -w /work/frontend mcr.microsoft.com/playwright:v1.61.1-noble node node_modules/@playwright/test/cli.js test --retries=0 --reporter=line --output=/tmp/pw-out tests/e2e/transactions/entry.spec.ts -g "create drafts reopen only after explicit save" --repeat-each=100
```

## Tasks

### Task 1: In-app close commits the store and the URL together

Root cause: `closeEntryModal` in `frontend/src/features/app-shell/app-shell.tsx` closes the entry store urgently, while React Router commits the `entry` removal as a React transition (the address bar itself changes at once). Until that commit, React renders a closed editor beside the old `entry`. An editor opened in that window is mistaken by the URL-sync effects for the old URL's editor; when the `entry`-less location commits they close it (`new` reopened as `new`), or leave it open with no `entry` in the URL (`edit:<id>` reopened as `new`). The same late non-push commit reaches every other location consumer, such as the transaction browser switching Edit mode off.

Outcome: an in-app close commits the store close and the `entry` removal in one synchronous render, so no render shows a closed editor with a stale `entry` and the existing sync effects never see the interleaving.

- Expected approach: React Router's `flushSync` navigation option on the close's URL write. The option only takes effect with `RouterProvider` from `react-router/dom`; `frontend/src/app.tsx` imports the core one today.
- Order matters: the store must be closed before the flushed URL write. Flushing the URL first renders an open editor without `entry`, and the first sync effect then writes `entry` back.
- `closeEntryModal` is called only from event handlers and promise continuations today; it must stay that way, because a synchronous flush cannot run during render or an effect.
- Closing still replaces history, restores the composed `transaction` parameter and restores focus as before; Back, deep links and dirty-close confirmation are unchanged.

- [ ] A scratch spec, not committed, opens the editor on `/transactions`, clicks the close button and then the "New transaction" launcher inside one `page.evaluate` (once in the same task, once a macrotask later), then samples for one second: the editor stays open and the URL holds `entry=new`. It fails on `main` (about 1 in 6 for the macrotask form) and passes 40 of 40 across both browsers after the fix.
- [ ] The same check after closing an Edit launch leaves the reopened editor open with `entry=new` in the URL.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(frontend): commit entry editor close and URL removal together`.

### Task 2: Clear draft focuses the new template picker

Root cause: `resetCreateDraft` in `frontend/src/features/ledger/entry-panel.tsx` sets the reset state after an `await` and then asks for focus in one animation frame. After an `await` React commits in a later task, so the frame can run first and reach the old picker, which is still disabled and about to be remounted; that focus call fails and nothing asks again, so focus stays on the dialog.

Outcome: after confirming Clear draft, focus is on the remounted "Start from a template" picker every time.

- The focus request must follow the reset commit by construction, through React's commit ordering (an effect tied to the reset, or a synchronous commit before focusing), not through frame timing.
- Other callers of the template-picker focus helper keep their current behavior.

- [ ] `just test-frontend-e2e tests/e2e/transactions/entry.spec.ts -g "create drafts reopen only after explicit save" --project=webkit --repeat-each=100 --workers=8` passes 100 of 100 locally (baseline on `main`: 5 failures in 48 at 8 workers, all at the Clear-draft focus assertion).
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(frontend): focus the template picker after the cleared draft commits`.

### Task 3: The attention strip never steals a focus move

Root cause: the footer's "N fields need attention" button in `entry-panel.tsx` unmounts when its measured off-screen error count reaches zero. The dialog's focus trap refocuses the dialog whenever a node is removed while nothing has focus, which is the state between blur and focus of a pointer-driven focus move. When the strip's removal renders inside that blur, the dialog takes focus and the clicked control never receives it. Traces show the strip as the only node removed in that window; what schedules the count change inside the blur was not captured, and the fix must not depend on it.

Outcome: the strip appearing or disappearing never removes a node from the dialog subtree, so a click between pickers keeps focus on the clicked control whenever the count changes.

- Expected approach: keep the strip's element mounted and hide it while the count is zero. A hidden strip must not be focusable, announced, or take layout space; its visible look and its click behavior are unchanged.

- [ ] In the Linux container with 3 CPUs and 3 workers, `tests/e2e/transactions/entry.spec.ts -g "advanced entry previews and saves a balanced spend" --project=chromium --repeat-each=450` passes 450 of 450 with retries off (baseline on `main`: 2 failures in 150).
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `fix(frontend): keep the entry attention strip mounted during focus moves`.

### Task 4: Completion evidence and pull request

- [ ] Run the Linux container recipe for the Success Criteria on the final head and record the counts.
- [ ] Push the branch and open the pull request ready for review; confirm CI is green with neither test reported flaky, and record the pull request on mina#xs8k.
