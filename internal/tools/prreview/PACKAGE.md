# github.com/mishamsk/mina/internal/tools/prreview

## Purpose

- Gives factory agents one mechanical GitHub interface for PR review state, posting, UI evidence, approvals, guarded merges, and change detection through `just pr-review`.
- Makes no review, convergence, or scheduling judgment.

## Implicit Contracts

- Every GitHub call goes through the `gh` CLI under the gh viewer's account.
- GitHub is the only carried state; the tool keeps only the posting lock and the caller-owned `watch --state` snapshot.
- The human authority is the base repository's user owner, read at runtime; organization-owned repositories fail closed and no login is configured anywhere.
- Every post ends with a hidden `<!-- mina-pr-review {json} -->` marker line; markers quoted earlier in a body are ignored.
- Only marked posts by the gh viewer are agent records; unmarked authority posts are the authority's comments; everything else is only counted.
- An authority comment is acknowledged by a later agent reply in its thread, or by a later agent `ack` comment naming its node ID; edits and late publication from a draft review reopen it.
- `post` reads a JSON round with `round`, `base_sha`, `reviewed_sha`, `phase`, `provider`, `implementer_provider`, and optional `sessions`, `counts`, `signals`, `nits`, `summary`, `findings`.
- Each finding has `severity` (`major`/`minor`), `path`, `line`, optional `start_line`, `title`, and `body`; IDs are `R<round>-F<n>` in input order.
- A round posts as one COMMENT review on `reviewed_sha`; findings are placed against the PR diff, off-hunk lines become file-level threads, and files outside the PR diff are rejected.
- Posting is idempotent per round and finding ID, serialized per PR by a `flock` under the git common dir, so write commands run from a checkout, and refused while the shared account has a pending draft review.
- A posted round is immutable; a rerun must match its SHAs, phase and provider, and cannot add inline findings.
- Replies are idempotent per `--key`, defaulting to a hash of target (the head for PR notes), its latest non-agent edit, and text.
- Threads with authority comments resolve only with a reply starting `fixed in <sha>` or `answered`.
- Every rendered agent post and key passes a privacy lint for local paths, private hosts and addresses, and the machine name; acknowledgement quotes are exempt and their mentions are neutralized.
- Thread comments, labels, and open PRs past 100 fail closed; CI comes from the head ref's commit and reads `UNKNOWN` when that is unavailable.
- The diff fingerprint hashes the exact base...head compare diff of the fetched commits; updates from main that touch none of the PR's files keep it. Diffs past GitHub's render limit cannot be fingerprinted; `state` reports the error and `merge` refuses.
- Evidence checks fetch only GitHub attachment URLs.
- Evidence is one marked PR-description block with scenario-titled images uploaded by `gh pr edit --attach`; `attach` requires the capture SHA to be the PR head. It rewrites the whole description, so concurrent web edits to it are lost.
- Reconcile requires the head to be the last reviewed SHA or simply updated from it, and a current, fully fetchable evidence block when one exists or a description line says `UI impact: yes`.
- `approve` requires `--head` to equal the PR head, so an approval never pins a later push; the `approved` label is advisory and merge never reads it.
- A simple update from main (no logical conflicts reapplied, tests pass) is the caller's judgment; `update --from --head` records it, `approve --carry` also re-records the latest approval, and reconcile and merge accept a head reached from the last reviewed SHA or the approved head through such records.
- `merge` needs the latest approval record to match the diff fingerprint or reach the head through simple updates, green CI, a mergeable branch not behind its base, no unresolved thread or unacknowledged authority comment, and no `not-cross-reviewed` label.
- `merge` posts a merge-intent record first; it deletes the record only after a clear 4xx refusal; `watch` attributes a merge to the factory only when that intent matches the merged head and the gh viewer merged.
- `watch` ignores transient `UNKNOWN` mergeability.
- `watch` prints events only on change and before saving its snapshot; the first run only records it, though load failures always yield `pr_error` and keep the PR's last snapshot.
- `watch` sees only PRs open at some run, so a PR opened and closed between runs shows up only as `main_moved`.
- A head commit made through GitHub's web flow counts as an external head move.

## Boundaries

- Owns: GitHub reads and writes for factory PRs, markers, digest and reconcile checks, privacy lint, evidence upload and verification, approval records, and merge guards.
- Does not own: review sessions, aggregation, verification, convergence, queue order, labels other than `approved`, repository settings, or screenshot capture (`just ui-evidence` serves the demo data).
