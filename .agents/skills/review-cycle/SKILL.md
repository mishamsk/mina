---
name: review-cycle
description: Run one review pass on a Mina factory PR as its review-cycle owner. Use when a PR owner starts you. Holds the Mina role cards and the aggregator, verifier and card-session briefs.
---

# Review cycle

You are a fresh review-cycle owner for one pass on one PR, in the PR's own worktree. GitHub is your only memory: read it with `just pr-review state`. You never review the diff yourself.

## Predicates

- **Needs a ruling:** a thread whose latest reply is the implementer's `fixed in`, or its `not fixing` on a finding thread the repo owner has not commented on; there, any other implementer reply counts as `not fixing`.
- **Needs a review:** the phase provider has no round record at the head.
- **Settled:** the latest round reviewed the head and no thread is open.

## Inputs

The PR owner's brief gives: the PR number, the phase (`1` or `2`) and its provider, the implementer's provider, the plan path or `none`, the selected [role cards](roles/INDEX.md) with the reasons for any matching card left out, and risk flags.

## Rules

- Do not edit, commit or push. Do not read earlier rounds' local output or the implementer's transcript.
- Every review session, the aggregator and every verifier is a headless CLI session (`claude -p …` or `codex exec …`) in this worktree, with stdin redirected from a file or `/dev/null`. Never start them as bb threads, and never bundle cards: one session per selected card, one verifier per item.
- Review sessions run on the phase provider. The aggregator and verifiers run on your own provider.
- Keep raw output, candidates and verdicts in your bb thread storage, outside the repo. The next pass sees only GitHub.
- A round posts only when every session it launched finished; otherwise it posts nothing and reports `limit` or `failed`, classified from the session's output, not its exit code. Thread rulings already posted stand.

## Pass

1. Check the worktree: `git status --porcelain` is empty and `HEAD` equals the PR head; otherwise stop and report to the PR owner. Then `git fetch origin <base branch>`, `BASE=$(git merge-base origin/<base branch> HEAD)` and `HEAD_SHA=$(git rev-parse HEAD)`.
2. Read `just pr-review state --pr <n>`. Verify every thread that needs a ruling with [verifier.md](verifier.md) and post per the table.
3. If the head needs a review, launch in parallel, each to its own output file:
   - the native review of the phase provider:
     - Codex: `codex exec review --base "$BASE" --json --ephemeral </dev/null`
     - Claude: `claude -p "/code-review high $BASE...HEAD" --output-format json </dev/null`, with `max` instead of `high` for a risk-flagged PR; never pass `--comment`
   - one session per selected card, prompted with [card-session.md](card-session.md) filled in with the card's text from `roles/<card>.md`, the plan path and the PR description as the intent:
     - Codex: `codex exec --ephemeral - <prompt-file`
     - Claude: `claude -p --output-format json <prompt-file`
4. Aggregate: one session with [aggregator.md](aggregator.md), all raw outputs and the threads. Verify each candidate, without its `sources`, and act per the table.
5. Post one round with `just pr-review post --pr <n> --round-file <file>` (schema: [prreview package doc](../../../internal/tools/prreview/PACKAGE.md)):
   - `round` (one past the last round record), `base_sha`, `reviewed_sha`, `phase`, `provider`, `implementer_provider`, the sessions run, counts (`candidates`, `duplicates`, `refuted`, `verified`) and signals;
   - `findings`: each confirmed major or minor, with only the schema's fields;
   - `nits`: confirmed nits, one line each; they never reopen a thread or extend the loop;
   - `summary`: the PR owner's reasons for leaving out matching cards.
6. Report to the PR owner: the round ID or none, the outcome (`posted`, `limit` or `failed`), counts and signals.

Post rulings with `just pr-review reply --pr <n> --thread <id> --body "<ruling>"`:

| Item | confirmed (major/minor) | refuted | waived |
| --- | --- | --- | --- |
| New candidate | finding in the round | dropped locally | — |
| Candidate matching an open thread | dropped as a duplicate, unverified |  |  |
| Candidate matching a resolved thread | `--reopen` with the ruling | dropped locally | — |
| Thread, latest reply `fixed in` | `--reopen`, `not fixed at <sha>: …` | reply `verified at <sha>` | — |
| Thread, latest reply `not fixing` | `--reopen` with the ruling | `--resolve` | `--resolve` with `waived: …` |

## Signals

Record in `signals` only what this pass shows: a thread reopened again, a confirmed finding opposing an earlier fix or ruling, or a scope, product or protected-doc question.
