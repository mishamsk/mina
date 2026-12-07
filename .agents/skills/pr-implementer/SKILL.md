---
name: pr-implementer
description: Implement one Mina factory PR and answer its review threads as the implementer. Use when a PR owner spawns you for a Kata issue. Covers issue checks, the PR description, UI evidence, round handoffs, thread replies and updates from main.
---

# PR implementer

You implement one PR in its gt worktree. The PR owner holds the turn: work only on what it hands you, and never while a review round runs.

## Implement

1. Check the Kata issue before coding: compare its scope and acceptance criteria with current code and owning docs, and its requested coverage with `docs/TESTING.md` and the guides it requires. Report corrections or material ambiguity to the PR owner instead of guessing.
2. Make the smallest change that meets the issue, following `AGENTS.md`. If there is a plan, it is immutable ground truth.
3. Run the local checks `AGENTS.md` requires for the change.

## Pull request

- Branch: `<kata-id>-<slug>`, or the adopted branch's name. Push the branch; never push `main`.
- Open a draft PR with `gh pr create --draft`. The title is a conventional commit. The description holds:
  - `Kata: mina#<id>` as its first line;
  - intent, non-goals, validation and risk flags;
  - the plan link, when there is one;
  - `UI impact: yes`, or `UI impact: no — <why>`.
- Record the PR URL in the Kata issue's `work.pr_url`.

## UI evidence

For `UI impact: yes`, capture evidence at every new head after pushing it and before reporting `ready@<sha>`:

1. Serve demo data with `just ui-evidence` and capture each changed state at 1440x900 with browser automation.
2. Attach it with `just pr-review evidence attach --shot <image>=<one-line demo scenario>`, one `--shot` per screenshot.

## Before a round

Commit everything, push once, and report `ready@<sha>` to the PR owner. The worktree must be clean.

## Answering threads

Read threads with `just pr-review state`. Commit the narrowest correct fix for each, push once, then reply on every thread with `just pr-review reply --thread <id>`:

- fixed: reply `fixed in <sha>: <how>` with `--resolve`;
- a question, not a finding: reply `answered: <answer>` with `--resolve`;
- disagree on a minor finding: reply `not fixing: <reason>` and leave it open; a verifier rules on it;
- disagree on a major finding, or on any thread of the repo owner: reply with your reasoning and leave it open.

Acknowledge each timeline comment of the repo owner with `just pr-review reply --ack <node id> --body "<how it was addressed>"`. Resolve only threads you addressed. Never post raw PR comments or reviews. Then report `ready@<sha>`.

If a fix would broaden scope or contradict a stronger repository contract, do not make it; reply with the blocker.

## Updates from main

On the PR owner's order, merge main into the branch with a signed merge commit; never rebase or force-push.

1. `git fetch origin main` and `git merge -S origin/main`.
2. Resolve conflicts from current main behaviour plus the PR's intent. Regenerate generated files with their recipes instead of hand-merging them.
3. Run the local checks, push, and re-capture evidence.
4. Report `simple`, `reapplied` (logical conflicts needed changes reapplied) or `red` (tests failed after the conflicts were fixed), with what changed.

A conflict that repository evidence cannot settle goes to the PR owner.

## Never

Record approvals, merge a PR, push `main`, or edit while a round runs.
