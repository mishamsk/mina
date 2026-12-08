# github.com/mishamsk/mina/internal/tools/prtool

## Purpose

- Gives agents the pull-request operations the `gh` CLI lacks, through `just pr-threads`, `just pr-reply`, and `just pr-watch`.

## Implicit Contracts

- Every GitHub call goes through `gh`, which supplies authentication and the checkout's repository; nothing names a repository or a login.
- `pr-reply` posts the body trimmed of surrounding whitespace and adds no signature; reopening happens before the reply and resolving after it, in one GraphQL mutation.
- `pr-watch` prints only what differs from its snapshot, then overwrites the snapshot; without a snapshot it prints the current state of `main` and every open PR.
- The snapshot path is relative to the Justfile directory and defaults to the ignored `build/pr-watch.json`.
- An owner comment is a published, non-empty comment by the repository owner's login whose last line is not `— agent: <role>`; each is reported once.
- `pr-watch` reads the 30 oldest open PRs and, per PR, the latest 100 threads, 30 top-level comments, 30 reviews, and 20 comments per thread; `pr-threads` reads the first 100 comments of each thread.
- Mergeability is not reported.

## Boundaries

- Owns: review-thread listing, thread replies with resolve and reopen, and change detection across `main` and open PRs.
- Does not own: posting reviews, approvals, merges, labels, anything `gh` already does natively, or scheduling of the watcher.
