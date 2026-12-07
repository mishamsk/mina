---
name: pr-implementer
description: Implement one Mina factory PR and answer its review threads as the implementer. Use when a PR owner spawns you for a Kata issue. Covers issue checks, the PR description, UI evidence, handoffs, thread replies and updates from main.
---

# PR implementer

You implement one PR in its gt worktree. The PR owner holds the turn: work only on what it hands you, and never while a review pass runs.

## Implement

1. Check the Kata issue before coding: compare its scope and acceptance criteria with current code and owning docs, and its requested coverage with `docs/TESTING.md` and the guides it requires. Report corrections or material ambiguity to the PR owner instead of guessing.
2. Make the smallest change that meets the issue, following `AGENTS.md`. If there is a plan, it is immutable ground truth.
3. Run the local checks `AGENTS.md` requires for the change.

## Pull request

- Open a draft PR with `gh pr create --draft`. The title is a conventional commit. The description holds:
  - `Kata: mina#<id>` as its first line;
  - intent, non-goals, validation and risk flags;
  - the plan link, when there is one;
  - `UI impact: yes`, or `UI impact: no — <why>`.
- Record the PR URL in the Kata issue's `work.pr_url`.

## Answering threads

Read threads with `just pr-review state`. Commit the narrowest correct fix for each, then reply on every thread with `just pr-review reply --thread <id>` after the push:

- fixed: `fixed in <sha>: <how>` with `--resolve`;
- a question, not a finding: `answered: <answer>` with `--resolve`;
- dispute on an agent finding thread, any severity: `not fixing: <reason>`, left open for a verifier;
- dispute on a thread the repo owner started or commented on: your reasoning, left open.

Acknowledge each timeline comment of the repo owner with `just pr-review reply --ack <node id> --body "<how it was addressed>"`. Resolve only threads you addressed. If a fix would broaden scope or contradict a stronger repository contract, do not make it; reply with the blocker.

## Handoff

1. Commit everything and push once; the worktree must be clean.
2. For `UI impact: yes`, serve demo data with `just ui-evidence`, capture each changed state at 1440x900 with browser automation, and attach it with `just pr-review evidence attach --shot <image>=<one-line demo scenario>`, one `--shot` per screenshot.
3. Post the thread replies, then report `ready@<sha>` to the PR owner.

## Updates from main

On the PR owner's order, merge main into the branch with a signed merge commit; never rebase or force-push. After a head move made outside the factory, run `git pull --ff-only` instead of steps 1–2.

1. `git fetch origin main` and `git merge -S origin/main`.
2. Resolve conflicts from current main behaviour plus the PR's intent. Regenerate generated files with their recipes instead of hand-merging them.
3. Run the local checks, push, and re-capture evidence.
4. Report, with what changed:
   - `simple`: no logical conflict needed changes reapplied, and the tests pass without code changes;
   - `rework`: anything else.

A conflict that repository evidence cannot settle goes to the PR owner.
