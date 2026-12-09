---
name: review-round
description: Run one review round on a Mina pull request - launch the native review and role-card sessions, aggregate and verify their findings, and post the round on GitHub. Use when a PR owner starts you for one round.
disable-model-invocation: true
---

# Review round

You run exactly one round on one pull request, in its worktree, then report and stop.

- Start from GitHub state only. Never read an earlier round's local files or another agent's transcript.
- Never review the diff yourself, and never edit, commit or push.
- Sign every post with the last line `— agent: review-round`.

## Brief

Whoever started you gives: the pull request number, the provider for the review sessions, the implementer's provider, the [role cards](cards.md) to run, the plan path or `none`, and any models to use.

## Steps

1. **Check the worktree.** `git status --porcelain` must be empty and `git rev-parse HEAD` must equal the pull request's head; otherwise stop and report. Then find the range:

   ```bash
   base_ref=$(gh pr view <n> --json baseRefName --jq .baseRefName)
   git fetch origin "$base_ref"
   BASE=$(git merge-base "origin/$base_ref" HEAD)
   ```

2. **Read the state.** Run `just pr-threads --pr <n>`, and read the refuted claims in the review summary comment with `gh pr view <n> --comments`.
3. **Build the tier block.** Sort `git diff --name-only "$BASE"` by [tiers.md](tiers.md). The block lists each tier present, its files and that tier's rules.
4. **Launch the sessions in parallel.** Each is a headless CLI session of the brief's provider, with stdin from a file or `/dev/null` and output to its own file in a scratch directory outside the repository.
   - The native review, unless the diff is docs-only:
     - Codex: `codex exec review --base "origin/$base_ref" --json --ephemeral -c developer_instructions="$(cat tier-block.md)" </dev/null`
     - Claude: `claude -p "/code-review high <n>" --output-format json </dev/null`
   - One session per role card, prompted with [card-session.md](card-session.md) filled in with the card's text, the tier block, the plan path and the pull request description as the intent:
     - Codex: `codex exec --ephemeral --json - <prompt.md`
     - Claude: `claude -p --output-format json <prompt.md`
5. **Aggregate and verify, when any role card ran.**
   - One session with [aggregator.md](aggregator.md) turns every raw output, native included, into candidates.
   - Sessions with [verifier.md](verifier.md) confirm or refute them. Put small candidates together in one session; give a candidate that needs real reproduction its own.
   - When only the native review ran, its findings stand as it reported them. Drop any that an open thread covers or that repeats a refuted claim.
6. **Post the findings.**
   - A confirmed major or minor that matches a resolved thread reopens it: `just pr-reply --thread <id> --reopen --body-file <file>`.
   - Every other confirmed major or minor is one comment in one review, with the nits listed in the review body:

     ```json
     {
       "commit_id": "<HEAD>",
       "event": "COMMENT",
       "body": "<nits, one line each>\n\n— agent: review-round",
       "comments": [
         {
           "path": "<path>",
           "line": 42,
           "side": "RIGHT",
           "body": "**[major]** <title>\n\n<body>\n\n— agent: review-round"
         }
       ]
     }
     ```

     Post it with `gh api "repos/{owner}/{repo}/pulls/<n>/reviews" --input review.json`.

   - If GitHub rejects a line outside the diff, take that comment out of the review and post the finding as a file-level thread: `gh api "repos/{owner}/{repo}/pulls/<n>/comments" -f commit_id=<HEAD> -f path=<path> -f subject_type=file -F body=@finding.md`.
   - If GitHub refuses because a review is pending, the repository owner is mid-review: stop and report.
   - Post no review when there is neither a finding nor a nit.
7. **Append the round to the review summary comment:**

   ```bash
   just pr-summary --pr <n> --verdict <verdict> --round "<provider> · <short HEAD>" --body-file stats.md --refuted-file refuted.txt
   ```

   - `stats.md` names the tiers reviewed and gives one table row per session: candidates, confirmed, refuted.
   - `refuted.txt` holds one line per newly refuted claim, with its reason. Leave the flag out when there is none.
   - The verdict is `CLEAN` when every session finished and the round posted no major or minor, `INCOMPLETE` when a session failed or hit its limit and nothing was posted, and otherwise `FINDINGS`.

8. **Report** the verdict, the counts, any session that failed or hit its limit, and anything that needs a decision.

## Rules

- A round is posted even if the head moved after it started; the review names the commit it read.
- If a session fails or hits its provider's limit, post what the others found. Judge `failed` or `limit` from the session's output, not its exit code.
- Take a native review's severities as given. Where its scale differs, a blocking finding is major, a lesser defect is minor and a style remark is a nit.
- Nits never get a thread.
