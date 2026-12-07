# github.com/mishamsk/mina/internal/tools/prreview

## Purpose

- Gives factory agents one mechanical GitHub interface for PR review state, round and reply posting, UI evidence, approval records, guarded merges, and change detection through `just pr-review`; it makes no review, convergence, or scheduling judgment.

## Implicit Contracts

- Every GitHub call goes through the `gh` CLI under the gh viewer's account; CI reads UNKNOWN when the last listed PR commit is not the head; GitHub is the only carried state and the tool keeps none besides the posting lock and the caller-owned `watch --state` snapshot. Threads over 100 comments fail closed.
- The human authority is the base repository's owner read at runtime when the owner is a user; organization-owned repositories fail closed and have no authority. No login is configured anywhere.
- Every post carries a hidden `<!-- mina-pr-review {json} -->` marker on its last line (earlier quoted markers are ignored); only marked posts by the gh viewer count as agent records, unmarked authority posts count as the authority's comments, and everything else is only counted in the digest.
- An authority comment is acknowledged by a later agent reply in its thread, or by an agent `ack` comment naming its node ID created after its latest edit; edits make it unacknowledged again.
- `post` reads a JSON round: `round`, `base_sha`, `reviewed_sha`, `phase`, `provider`, `implementer_provider`, optional `sessions`, `counts`, `signals`, `nits`, `summary`, and `findings` of `severity` (`major`/`minor`), `path`, `line`, optional `start_line`, `title`, `body`. Finding IDs are `R<round>-F<n>` in input order.
- Rounds post as one COMMENT review on `reviewed_sha`; findings outside diff hunks become file-level threads, and findings on files outside the diff are rejected. Posting is idempotent per round and finding ID and serialized per PR by a `flock` under the git common dir.
- Replies are idempotent per `--key`, defaulting to a hash of target, its latest non-agent edit, and text; the authority's threads cannot be resolved with a "not fixing" reply. Posting refuses while the shared account has a pending draft review.
- Every rendered agent post and key passes a privacy lint for local paths, private hosts and addresses, and the machine name before anything is posted; acknowledgement quotes of authority text are exempt.
- The diff fingerprint hashes the exact base...head compare diff of the fetched commits; an update from main that touches none of the PR's files keeps it, any other diff change renews it, and GitHub's diff size limit bounds it.
- Evidence lives in one marked block in the PR description holding the capture SHA and scenario-titled images uploaded with `gh pr edit --attach`; reconcile requires a current, fully fetchable block when the block exists or the description says `UI impact: yes`.
- `merge` squash-merges only on the latest approval record whose fingerprint matches, with green CI, a mergeable branch not behind its base, no unresolved thread, no unacknowledged authority comment, and no `not-cross-reviewed` label; it posts a merge-intent record first, and `watch` counts a merge as the factory's only when that intent matches the merged head and the gh viewer merged it.
- `watch` prints events only when main or a same-repository PR changed since the snapshot; a head commit made through GitHub's web flow counts as an external head move, unresolved-thread count changes are reported, and the first run only records the snapshot. More than 100 open PRs fail closed.

## Boundaries

- Owns: GitHub reads and writes for factory PRs, markers, the digest and reconcile checks, privacy lint, evidence upload and verification, approval records, and merge guards.
- Does not own: review sessions, aggregation, verification, convergence, queue order, labels other than `approved`, repository settings, or screenshot capture (`just ui-evidence` serves the demo data).
