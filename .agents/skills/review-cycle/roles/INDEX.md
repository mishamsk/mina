# Mina role cards

The PR owner selects cards per round by complexity and risk and states why it left out any card whose hint matches the diff. Each selected card runs in its own headless session with [the card session brief](../card-session.md); cards are never bundled. The phase provider's native review always runs and needs no card.

| Card | Hint: select when the diff touches |
| --- | --- |
| `implementation` | Backend application code: does it achieve the stated intent. |
| `quality` | Backend application code: bugs, security, error handling, concurrency. |
| `simplification` | Backend application code: over-engineering, needless layers, fallbacks. |
| `testing` | Backend application code or `app-tests` / `e2e-tests`. |
| `compatibility` | Migrations, or code that reads, calculates from, or validates persisted accounting values. |
| `architecture` | New packages, dependencies, cross-package contracts, or layer and side-effect boundaries. |
| `docs` | Markdown, package docs, or `docs/`, except plans. |
| `dev-tooling` | `Justfile`, hooks, lint config, `mise.toml`, `internal/tools/`, frontend tooling config, or agent config and skills. |
| `ci` | `.github/workflows/` or `.github/actions/`. |
| `ui-evidence` | Anything with `UI impact: yes` or a doubtful UI impact. |
| `frontend/implementation` | `frontend/` source: does it achieve the stated intent. |
| `frontend/quality` | `frontend/` source: React correctness, async races, security. |
| `frontend/simplification` | `frontend/` source: over-engineering. |
| `frontend/interaction` | Keyboard, focus, overlays, or async UI data flow. |
| `frontend/design-fidelity` | Rendering, layout, or styling. |
| `frontend/testing` | `frontend/tests/e2e`. |
