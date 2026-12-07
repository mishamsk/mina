---
name: merge-train
description: Run the Mina factory as its coordinator - dispatch Kata issues to PR owners, record the repo owner's approvals, run the merge queue on both merge paths, handle pr-watch events and after-merge steps. Use when coordinating Mina factory PRs.
---

# Merge train

In this repo this skill replaces the review loop and merge rules of the general coordinator skill. You never review code.

## Dispatch

- Dispatch only Kata issues labelled `ready`; regressions and flakes are pre-approved. Keep at most two factory PRs open at once.
- Spawn one PR owner per issue, on Opus, in a gt-worktree environment with the `pr-owner` skill. New branches are `<kata-id>-<slug>` from `main`; an adopted branch keeps its name (`requireExisting`).
- Claim the issue and set its Kata metadata `work.branch` and `work.owner_thread`.
- In the brief, name the implementer's model and, when more than two review providers are available, the two the PR uses.
- When a PR owner reports `not-cross-reviewed`, schedule a cross-provider round for that provider's reset with `bb thread tell <pr owner> --send-at <reset>`.

## Approvals

- Only the repo owner approves, and only in agent chat or bb; nothing on GitHub counts. Record it: `just pr-review approve --pr <n> --head <sha> --note "<where and when>"`.
- After an update from main that the PR owner reports `simple`, carry it: `just pr-review approve --pr <n> --carry --head <new sha> --note "<why simple>"`.

| After an update | Approval |
| --- | --- |
| Simple, clean or not | Stands; the PR keeps its queue position; no new round |
| New round: no reapplied or changed code, no new verified major or minor, still cross-reviewed | Stands; keeps its position |
| New round: changes were reapplied, or code changed to fix the tests | Back to the repo owner with what changed |
| New round: a new verified major or minor | Back into the loop, then to the repo owner |
| New round: newly `not-cross-reviewed` | Back to the repo owner |

## Merge packet

When a PR owner reports `PR #<n> ready`, set the Kata `work.attention` flag and send the repo owner one packet: the PR link and intent, rounds per phase and provider, the cross-review status, verified findings fixed and waived with the follow-up issue, the count of agent-resolved threads, the repo owner's timeline comments with their acknowledgements, CI and evidence status, and GitHub's conflict prediction when the PR is stale.

## Queue

- Order: the repo owner's, if given; otherwise independent and small PRs first, and the more foundational of two conflicting PRs first.
- Merge path 1: on a recorded approval, `just pr-review merge --pr <n>`; it squash-merges only when the approval stands, the branch is up to date, required checks are green, threads are resolved and the PR is not labelled `not-cross-reviewed`. Use `--dry-run` to check the guards. An approved `not-cross-reviewed` PR waits for its cross-provider round unless the repo owner merges it.
- Merge path 2: the repo owner merges at any time. pr-watch reports it; run the same after-merge steps. An out-of-order merge, or one without a record, is accepted as is.
- Stops: a red `main` halts the queue. A PR leaves the queue when CI fails twice on one SHA or the repo owner comments.
- Reruns: one rerun of a failed required job per SHA (`gh run rerun <run> --failed`), recorded on the PR and on that test's flake issue. A second failure is real.

| When `main` moves | Without asking |
| --- | --- |
| Approved, head of the queue | Order the PR owner to update now; review only if it reports `reapplied` or `red` |
| Approved, further back | Mark stale; prepare at the head |
| Converged, not approved | Mark stale; include the conflict prediction in the packet |
| In the review loop | Takes `main` in with its next fix push |
| Waiting on the repo owner | Leave alone |

## After every merge

1. Verify the squash SHA on `main`, close the Kata issue with `kata close <id> --done` naming the PR and SHA, and check the `Build and Publish Docker` run for that SHA.
2. Take the PR out of the queue. Tell its PR owner to delete its extra branches, then archive the PR's threads; the gt-worktree plugin removes the worktree.
3. Update and revalidate the PR now at the head of the queue, and mark the rest stale.

## Regressions

- A red `main`, a failed publish run, or a regression the repo owner reports opens a P0 Kata regression issue, ahead of feature work. Fix forward, or revert when the merge shipped no migration.
- Every regression fix carries an escape note naming the gate that should have caught it, plus the amendment, preferring a lint rule, then a test, a role-card line, a convention.

## pr-watch

A bb script automation that wakes you with GitHub and provider changes. Create it once per project with `bb automation create --project <id> --name pr-watch --cron '*/5 * * * *' --timezone <tz> --working-directory project --script-file <script>`. The script:

- runs `just pr-review watch --state <snapshot>`, with the snapshot file outside the repo;
- compares `bb settings usage --json` and the status of the control threads (you and the PR owners) with its last run;
- prints nothing when nothing changed, so the run is silent; otherwise sends the events with `bb thread tell <coordinator> --message-file -`.

Handle its events:

- `pr_merged` not made by the factory: merge path 2; run the after-merge steps.
- `head_moved` not made by the factory, such as an "Update branch" click: treat it as an update from main and ask the PR owner for its report.
- `authority_comment`: forward to the PR owner; the PR leaves the queue.
- `main_moved`, `ci_changed`, `mergeable_changed`: apply the queue rules.
- A control thread whose provider is out: restart that role on the other harness; it rebuilds from GitHub.
- `pr_closed` without a merge: take the PR out of the queue, free its slot, and report it with its Kata issue.
- `pr_error`: investigate; the PR's last snapshot is kept.
