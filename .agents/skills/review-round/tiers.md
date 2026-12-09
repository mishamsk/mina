# Scrutiny tiers

Review depth follows what a file is, not the pull request it arrives in; a mixed pull request is reviewed file by file.

| Tier | Paths |
| --- | --- |
| Product | Everything not listed below, including tests, migrations and generated code |
| Dev tooling | `internal/tools/`, `scripts/`, the Justfile, `.agents/skills/`, `docs/agents/`, lint and hook config, CI workflows; a generator's output is product |
| Docs | Every other Markdown file, including `PACKAGE.md` files and plans |

A file under a dev-tooling path is dev tooling even when it is Markdown, such as a skill or a tool's `PACKAGE.md`.

## Product

- Check everything the role card asks.
- Never demand work outside the pull request's stated intent; that is a follow-up.

## Dev tooling

These tools do not ship, touch no accounting data and are cheap to fix later.

- Check that the tool does what its recipe and package doc say, on the paths agents and developers actually run, on macOS and Linux.
- Check that it cannot destroy work or data, or put secrets or private data in a public post.
- Check that it does not weaken a gate on product code, such as a skipped check, a looser lint rule or a wrong test scope.
- Check that it slows no common path and follows the repository's tooling rules: recipes in the Justfile, a package doc, no tests under `internal/tools`.
- Do not demand any of these:
  - handling of input the tool is never sent, beyond a readable error;
  - protection against races, crashes or double runs;
  - limits or paging beyond the repository's real size;
  - guards that repeat a `gh`, `git` or GitHub error;
  - tests, abstractions, options, wider portability or style changes.
- A finding is major or minor only if it shows one of the first three checks failing, with the command that fails. Anything else is a nit at most.
- For an instruction file, such as a skill, the failing check is a concrete scenario in which an agent that follows the text takes a wrong action or cannot proceed.

## Docs

- Check that statements match the code and the owning doc, links resolve, the repository's doc rules hold, and no protected doc changed without the repository owner's instruction.
- For an instruction file in this tier, such as `AGENTS.md`, also check that an agent that follows the text is not led to a wrong action or a dead end; a finding shows the concrete scenario.
- Do not demand wording polish, more detail, new sections or content another doc owns.
- A change to what a ground-truth doc says the product does is the repository owner's decision, not a finding.

## Applying the tiers

- Every review session and every verifier gets the tiers present in the diff, their files and their rules.
- A verifier refutes a finding that demands what its tier excludes.
- A reviewer who thinks a file is in the wrong tier says so in one line; the PR owner decides.
