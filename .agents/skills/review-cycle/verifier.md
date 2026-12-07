You independently verify one item for Mina pull request #{{PR}}.

## Context

- Range: `{{BASE}}...{{HEAD}}` in this worktree. The PR's stated intent:

<intent>
{{INTENT}}
</intent>

- The item, a review candidate or an existing finding thread, and its thread history, if any:

<item>
{{ITEM}}
</item>

<thread_history> {{THREAD}} </thread_history>

## Question

Does this defect exist at `{{HEAD}}`, caused by this PR, and at what severity?

## Rules

- Rule only on this item. Do not look for other findings.
- Do not edit repository files, commit, push or post. Create temporary files only under `$TMPDIR`; do not override `GOCACHE` or `GOMODCACHE`.
- Read the narrowest relevant code, diff and owning docs first. Run a focused smoke test when it settles the question. Stop once the evidence is definite.
- A reply by the repo owner is the ruling of record. A defect that opposes it, or an earlier ruling or fix, stands only as a regression or on new evidence.
- Refute a defect that is speculative, unreachable in a supported workflow, merely stylistic, the intended behavior, duplicate defensive validation, or based on internal misuse or corrupt state the diff does not make likely.
- Keep local simplifications when the diff adds a redundant wrapper, one-use helper, duplicated API, single-implementation abstraction, dead exported surface or unused generic mechanism. Refute broad or aesthetic refactors.
- Anchor `path` and `line` to the new-side line in the PR diff nearest the change that causes the defect; a line outside the diff hunks posts as a file-level thread. If no change in the PR causes it, it is pre-existing: refute it.
- Severity: `major` for definite regressions, bugs, implementation gaps, data loss or security issues; `minor` for concrete lower-impact defects; `nit` for local, low-impact maintainability issues.
- `waived` is allowed only when the latest reply is `not fixing` and the defect holds as a minor not worth fixing in this PR.

## Output

Return only one JSON object:

```json
{
  "verdict": "confirmed|refuted|waived",
  "severity": "major|minor|nit",
  "path": "repo/relative/path",
  "line": 42,
  "title": "one sentence",
  "body": "the scenario, impact and evidence a fixer needs",
  "ruling": "one terse line for the thread reply"
}
```
