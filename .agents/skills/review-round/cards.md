# Role cards

Each card is a reviewer focus; its file is under [`docs/agents/review/`](../../../docs/agents/review/) unless the path starts with `cards/`, which is next to this file. The PR owner picks cards per round; each picked card runs in its own session with [the card session brief](card-session.md).

| Card | File | Pick when the diff touches |
| --- | --- | --- |
| `implementation` | `reviewer-prompts/implementation.md` | Backend application code: does it achieve the stated intent |
| `quality` | `reviewer-prompts/quality.md` | Backend application code: bugs, security, error handling, concurrency |
| `simplification` | `reviewer-prompts/simplification.md` | Backend application code: over-engineering, needless layers, fallbacks |
| `testing` | `reviewer-prompts/testing.md` | Backend application code or its tests |
| `compatibility` | `reviewer-prompts/compatibility.md` | Migrations, or code that reads, calculates from or validates persisted accounting values |
| `docs` | `reviewer-prompts/docs.md` | Any docs-tier file |
| `dev-tooling` | `reviewer-prompts/dev-tooling.md` | Any dev-tooling-tier file |
| `ci` | `reviewer-prompts/ci.md` | `.github/workflows/` or `.github/actions/` |
| `ui-evidence` | `cards/ui-evidence.md` | Anything, when the description says `UI impact: yes` or the impact is doubtful |
| `frontend/implementation` | `frontend-reviewer-prompts/implementation.md` | `frontend/` source: does it achieve the stated intent |
| `frontend/quality` | `frontend-reviewer-prompts/quality.md` | `frontend/` source: React correctness, async races, security |
| `frontend/simplification` | `frontend-reviewer-prompts/simplification.md` | `frontend/` source: over-engineering |
| `frontend/interaction` | `frontend-reviewer-prompts/interaction.md` | Keyboard, focus, overlays or async UI data flow |
| `frontend/design-fidelity` | `frontend-reviewer-prompts/design-fidelity.md` | Rendering, layout or styling |
| `frontend/testing` | `frontend-reviewer-prompts/testing.md` | `frontend/tests/e2e` |

The tiers are defined in [tiers.md](tiers.md).
