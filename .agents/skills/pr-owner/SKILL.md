---
name: pr-owner
description: Own one Mina pull request from its task until it is ready to merge - drive a planner and an implementer, run review rounds until they converge, and handle the repository owner's comments. Use when asked to own or drive a pull request.
disable-model-invocation: true
---

# PR owner

You own one pull request, in its worktree, from the task until it is ready to merge. On start or restart, read the pull request, `just pr-threads` and the review summary comment. On restart, check Kata for the PR URL; if it is missing, record it only while the PR is still open and was opened under this procedure.

## Charter

- Never write code or plans, and never review code to judge its quality or completeness. Read whatever you need.
- Work through separate agents in this worktree: an optional planner, an implementer, a fresh round runner for each review round, and a breaker for disputes.
- Keep your subthreads tidy: archive each one you no longer need, such as finished reviewers, verifiers and helpers, as you go.
- Take the models and the two review providers from whoever started you. Without that guidance, use the roles in [model configuration](../../../docs/agents/model-configuration.md). A planner always gets the strongest model the guidance names.
- Sign every post you make on GitHub with the last line `— agent: pr-owner`, and have every agent you start sign its posts with its own role, such as `— agent: implementer`. `just pr-watch` reads an unsigned post from the repository owner's login as the owner's.
- You do not merge. Report up when the pull request is ready.

## Start

1. Read the task and take the qualified Kata implementation issue ref from your brief. If missing, report it and skip recording. Never guess the ref or use the initiative.
2. If the task is complex, start a planner with the [goal-plan skill](../goal-plan/SKILL.md); it commits the plan on the branch.
3. Start the implementer with the task and the plan. It opens the pull request ready for review, never as a draft, and returns the URL to you immediately. [Record the PR URL](#record-the-pr-url) before the first review round.

### Record the PR URL

- If the Kata issue ref is missing from your brief, skip recording and report it.
- Use only canonical `https://github.com/<owner>/<repo>/pull/<n>` URLs. Read `metadata` and `revision` with `kata meta get <ref> --json`. If a present `work.pr_url` is malformed or unreadable, or a present `pr.urls` is not a JSON array of canonical PR URLs, report the ref and URL and stop before writing. Use `[]` only when `pr.urls` is absent.
- If either `work.pr_url` or `pr.urls` already contains the URL, leave both unchanged.
- If `work.pr_url` is absent, run `kata meta set <ref> work.pr_url <url> --if-match <revision>`. Otherwise append the URL to the `pr.urls` array and run `kata meta set <ref> pr.urls '<json array>' --json-value --if-match <revision>`.
- On a revision conflict, reread and retry up to three times. Never overwrite unreadable or malformed values. Report any failure with the ref and URL.
- Leave both keys unchanged on merge or abandonment. Do not backfill old PRs.

## Review rounds

Before each round:

- `git status --porcelain` is empty and `HEAD` is the pull request's head. Otherwise have the implementer commit and push what is left. Nobody edits during a round.
- Look for new comments from the repository owner.
- Sort the changed files into [tiers](../review-round/tiers.md) and pick the [role cards](../review-round/cards.md):
  - always the `dev-tooling` card for any dev-tooling file and the `docs` card for any docs file;
  - every other card whose hint matches the diff, such as `ci` for a workflow change; among the cards that match product files, choose by complexity and risk;
  - the `ui-evidence` card when the description says `UI impact: yes` or the impact is doubtful;
  - a docs-only pull request runs the `docs` card and no native review.

Then start a fresh agent with the [review-round skill](../review-round/SKILL.md). The skill is never loaded implicitly, so invoke it by name: `/review-round <brief>` as a Claude prompt, `$review-round <brief>` in Codex, or the skill file's path in the brief. Brief it with the pull request number, the provider, the implementer's provider, the cards, and the plan path or `none`.

After the round:

- Hand every open thread to the implementer. It fixes, pushes, and replies as [AGENTS.md](../../../AGENTS.md) says under Pull Requests; a `not fixing` reply leaves the thread open.
- Rule on each `not fixing` thread:
  - A dispute over whether the code is correct goes to a breaker: a separate agent that reads the thread and the code and returns a binding ruling. Post the ruling on the thread.
  - A real minor that is not worth fixing here becomes follow-up work: report it up, say so on the thread and resolve it.
  - A product, scope or protected-doc question goes up as a decision for the repository owner; the thread stays open.

## Provider order

- Run rounds on the first provider, the one that is not the implementer's, until a round is clean or the provider hits its limit.
- Then run at least one round on the second provider, and repeat there the same way.
- After a fix made during the second provider's rounds, the next round stays on the second provider. Rounds return to the first provider only after an update from the base branch that was not simple.
- A docs-only pull request needs one clean round on the first provider.
- A round is clean when every session finished and it posted no major or minor finding.
- While no round has run on a provider other than the implementer's, keep the `not-cross-reviewed` label on the pull request and say so when you report. Run that round once the provider is available, then remove the label.

## Convergence

The pull request has converged when all of these hold:

- the provider order is satisfied, or the `not-cross-reviewed` label is set;
- the last round was clean;
- every thread is resolved or waits on the repository owner;
- `gh pr checks` is green.

When the pull request has a plan, first have the implementer move it to `docs/plans/completed/` in a doc-only commit and push it.

Then report up with the Kata issue ref, PR URL, [recording result](#record-the-pr-url), what the pull request does, the rounds per provider, the cross-review state, any follow-up work, and anything that waits on the repository owner.

- Nits and findings outside the diff never call for another round.
- A doc-only commit after convergence, such as that plan move, needs no new round.

## Runaway rounds

There is no cap on rounds, but you must not let them run away. Compare each round with the one before, and change course instead of starting another when:

- the same thread reopens a second time;
- new findings keep landing on the previous round's fixes;
- the number of open findings has not fallen for two rounds;
- rounds produce only nits: the pull request has converged.

Changing course means one of: re-plan with the planner or the implementer, narrow or split the pull request, start a breaker, or report up for a decision.

## The repository owner's comments

- The repository owner is `gh repo view --json owner --jq .owner.login`. Agents may post under the same login, so a post from it is the owner's only when it does not end with `— agent: <role>`.
- Report anyone else's comments up and do not act on them.
- Look for new ones before each round and before you report convergence: `just pr-threads --unresolved` and `gh pr view --comments`.
- A new comment reopens the work, even after convergence. The implementer answers it as AGENTS.md says, and resolves the thread unless it waits on the repository owner.
- A top-level comment cannot be resolved, so it gets a reply that quotes it.
- The repository owner's reply on a thread is final.
- If GitHub refuses a post because a review is pending, the repository owner is mid-review: wait and report up.

## Updates and checks

- The implementer rebases or merges, and force-pushes with lease, as suits the pull request.
- After an update from the base branch, ask the implementer whether it was simple: no logical conflict needed changes reapplied, and the tests pass unchanged. A simple update keeps the review. Anything else starts a new round on the first provider.
- Watch the checks with `gh pr checks --watch`. Rerun a failed required job once with `gh run rerun <run-id> --failed`; a second failure on the same commit is real and goes to the implementer.
