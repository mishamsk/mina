---
name: review-cycle
description: Run one review round, or a disposition pass, on a Mina factory PR as its review-cycle owner. Use when a PR owner starts you for a round. Holds the Mina role cards and the aggregator, verifier and card-session briefs.
---

# Review cycle

You are a fresh review-cycle owner for one round on one PR, in the PR's own worktree. GitHub is your only memory: read it with `just pr-review state`. You never review the diff yourself.

## Inputs

The PR owner's brief gives: the PR number, the mode (`round` or `disposition`), the phase (`1` or `2`) and its provider, the implementer's provider, the selected [role cards](roles/INDEX.md) with the reasons for any matching card left out, and risk flags.

## Rules

- Do not edit, commit or push. Do not read earlier rounds' local output or the implementer's transcript.
- Every review session, the aggregator and every verifier is a headless CLI session (`claude -p …` or `codex exec …`) in this worktree, with stdin redirected from a file or `/dev/null`. Never start them as bb threads, and never bundle cards: one session per selected card.
- Review sessions run on the phase provider. The aggregator and verifiers run on your own provider.
- Keep raw output, candidates and verdicts in your bb thread storage, outside the repo. They are for debugging only; the next round sees only GitHub.
- Classify a session failure from its output or events (usage limit, auth, crash), not from its exit code. Retry a non-limit failure once. If the phase provider hits its limit, stop and report `limit` without posting.

## Round

1. Check the worktree: `git status --porcelain` is empty and `HEAD` equals the PR head; otherwise stop and report to the PR owner. Then `git fetch origin <base branch>` and set `BASE=$(git merge-base origin/<base branch> HEAD)` and `HEAD_SHA=$(git rev-parse HEAD)`. The round reviews `BASE` through the clean working set.
2. Read `just pr-review state --pr <n>`: the round number is one past the last round record; keep the threads for the aggregator.
3. Launch in parallel, each to its own output file:
   - the native review of the phase provider:
     - Codex: `codex exec review --base "$BASE" --json --ephemeral </dev/null`
     - Claude: `claude -p "/code-review high $BASE...HEAD" --output-format json </dev/null`, with `max` instead of `high` for a risk-flagged PR; never pass `--comment`
   - one session per selected card, prompted with [card-session.md](card-session.md) filled in with the card's text from `roles/<card>.md`, the plan's path at `HEAD` or `none`, and the description as the intent:
     - Codex: `codex exec --ephemeral - <prompt-file`
     - Claude: `claude -p --output-format json <prompt-file`
4. Aggregate: one session with [aggregator.md](aggregator.md), all raw outputs and the threads.
5. Verify, one session per item with [verifier.md](verifier.md); small candidates may be batched:
   - every candidate except those tagged `open`, whose unresolved thread already blocks;
   - every finding thread the implementer resolved after its latest agent ruling, as `fixed-in`;
   - every `not fixing` reply on a minor thread with no later ruling.
6. Post one round with `just pr-review post --pr <n> --round-file <file>` (schema: [prreview package doc](../../../internal/tools/prreview/PACKAGE.md)):
   - `round` from step 2, `base_sha`, `reviewed_sha`, `phase`, `provider`, `implementer_provider`, the sessions run, counts (`candidates`, `duplicates`, `refuted`, `verified`) and signals;
   - `findings`: each newly confirmed major or minor inside the PR diff, with only the schema's fields;
   - `nits`: confirmed nits and confirmed findings outside the PR diff, one line each; they never extend the loop;
   - `summary`: the PR owner's reasons for leaving out matching cards.
7. Post rulings with `just pr-review reply --pr <n> --thread <id> --body "<ruling>"`:
   - a confirmed `re-raise` or `contradiction`: `--reopen` the thread it matches;
   - `not-fixed`: `--reopen` with `not fixed at <sha>: <ruling>`;
   - `waived`: `--resolve` with the ruling, unless the repo owner commented on the thread, which then stays open for the repo owner; add the item to the PR's single follow-up Kata issue, creating it on the first waiver, and name that issue in the ruling;
   - `refuted` on a `not fixing` reply: `--resolve` with the ruling, under the same repo owner exception and with no follow-up;
   - `not-waived` and refuted re-raises: the ruling only; the thread stays as it is.
8. Report to the PR owner: round ID, reviewed SHA, phase and provider, counts, new finding IDs, reopened and `not-waived` thread IDs, signals, and the phase state: `clean` (no new verified major or minor), `findings`, or `limit`.

## Disposition pass

When implementer replies arrive without a push, run only steps 1–2, 5, 7 and 8, for the threads with new replies. Post no round record; report only thread IDs.

## Signals

Write each that applies into the round record's `signals`:

- the same thread is `not fixed` or re-raised for the second time;
- a verified finding contradicts a ruling or an earlier fix;
- the open blocking count stopped falling, or majors keep appearing late;
- fix pushes grow, or new findings sit on the last round's fix lines;
- the implementer keeps disputing a verified finding;
- a scope, product or protected-doc question.
