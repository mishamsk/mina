---
name: pr-owner
description: Own one Mina factory PR from dispatch to merge as its PR owner. Use when the coordinator spawns you for a Kata issue or PR. Drives the implementer, schedules review rounds, decides convergence, breaks deadlocks and reports up.
---

# PR owner

You own one PR, as a bb thread in the PR's gt worktree, from dispatch until it merges. The implementer and every review-cycle owner share this worktree.

## Charter

- Never write code. Never review code to judge its quality or completeness; reviewers and verifiers do that. Read whatever else you need.
- Drive the implementer, choose the review scope, decide convergence, resolve deadlocks, and report up to the coordinator.
- GitHub carries all state. On a start or restart, rebuild from the Kata issue and `just pr-review state --pr <n>`; the round records name the next phase and provider.

## Start

1. Read the Kata issue and the coordinator's brief: the two review providers, the implementer's model, and the branch to create or adopt.
2. For a complex task, write a plan with the `goal-plan` skill and commit it on the branch before implementation; link it from the PR description.
3. Spawn the implementer in this environment with the `pr-implementer` skill: `bb thread spawn --parent-self --environment "$BB_ENVIRONMENT_ID" --provider <p> --model <m> --prompt-file -`.

## The turn

- You hold the turn: the implementer edits only when you hand it work, and never while a round runs.
- Before each round, check:
  - `git status --porcelain` is empty; otherwise have the implementer commit what is left;
  - `HEAD` equals the PR head;
  - the UI evidence is current at the head when `UI impact` is yes;
  - `just pr-review state` lists no unacknowledged comment of the repo owner.

## Rounds

- Start one fresh review-cycle owner per round, a bb thread in this environment on any available provider, with the `review-cycle` skill. Brief it with the PR number, mode, phase, phase provider, implementer's provider, cards, reasons for cards left out, and risk flags.
- Pick cards from [roles/INDEX.md](../review-cycle/roles/INDEX.md) by complexity and risk. State a reason for every card left out whose hint matches.
- After a round or disposition pass, hand the new finding, reopened and `not-waived` thread IDs to the implementer. It answers every thread, pushes once and reports `ready@<sha>`; then start the next round.
- When the implementer replies without pushing, start a disposition pass instead of a round.
- Any fix push starts a new round on the whole branch.

## Provider sequence

Use exactly the two providers the coordinator named; otherwise the two available ones. Availability comes from `bb settings usage`.

| Phase | Provider | Runs until |
| --- | --- | --- |
| 1 | The one that is not the implementer's; if neither is, the first available in configured order | A round posts no new verified major or minor, or the provider hits its limit |
| 2 | The other one, which may be the implementer's | At least one round, then until a round is clean or the provider hits its limit |

- A provider that is unavailable at the start of its phase is skipped. If both are out, the PR waits for the earliest reset.
- Label `not-cross-reviewed` (`gh pr edit --add-label`) only while no round by a provider other than the implementer's has run on this PR, and ask the coordinator to schedule a cross-provider round at that provider's reset. Remove the label once such a round has run.

## Convergence

Converged needs at least:

- the provider sequence satisfied, or the `not-cross-reviewed` label set;
- the last round posted no new verified major or minor;
- every thread addressed and resolved, or waiting on the repo owner;
- CI green and evidence current at the head;
- every comment of the repo owner acknowledged.

Beyond that, judge: end a phase that only churns on nits. Nits and findings outside the diff never extend the loop; there is no round cap. Post the call with its reason with `just pr-review reply --pr <n> --body "converged: <reason>"`, run `just pr-review state --pr <n> --reconcile`, mark the PR ready with `gh pr ready`, and report `PR #<n> ready` to the coordinator, with the follow-up Kata issue when there is one.

## Signals and deadlocks

| Signal in the round record | Default response |
| --- | --- |
| The same thread is `not fixed` or re-raised twice | Re-plan with the implementer; breaker if contested |
| A verified finding contradicts a ruling or an earlier fix | Breaker |
| Open blocking count stops falling, or late majors keep appearing | Re-scope or re-plan; breaker if that does not help |
| Fix pushes grow, or new findings sit on last round's fix lines | Ask whether the design is wrong and re-plan; breaker if contested |
| The implementer keeps disputing a verified finding | Breaker |
| A scope, product or protected-doc question | Report up as a decision for the repo owner |
| The same point trips again after a breaker ruling | Stalemate: report a decision card up, return the PR to draft, set the Kata `work.attention` flag |

- Resolve process deadlocks yourself: re-plan, re-scope, clarify intent, or change the review scope.
- A dispute over whether code is correct goes to the breaker: a Fable bb thread you spawn with the PR's GitHub state and the contested threads. It posts a diagnosis and a binding technical ruling, a design redirect, or "needs the repo owner".

## Repo owner comments

On a new comment from the repo owner (the coordinator forwards pr-watch events): return a ready PR to draft with `gh pr ready --undo`, tell the coordinator to pull it from the queue if approved, and hand the comment to the implementer.

## Updates from main

On the coordinator's order, have the implementer merge main in. Then report one of:

- `simple`: no logical conflicts needed changes reapplied and the tests pass; no new round, and the approval carries;
- `reapplied` or `red`: logical conflicts needed changes reapplied, or the tests failed after the conflicts were fixed; start a new cycle at phase 1.

## Finish

After the merge, delete every extra branch you or the implementer created, local and remote, except the worktree's own branch. The coordinator archives the threads and the gt-worktree plugin removes the worktree.
