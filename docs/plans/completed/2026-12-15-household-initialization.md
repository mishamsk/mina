# Plan: Initialize a household through Mina's application interfaces

## Goal

Give people and agents one way to check and initialize the selected accounting schema. An internal service owns both the decision and the operation. In this PR it always reports initialized, so every schema stays usable without setup.

## Constraints

- No migration, stored flag, currency settings, simulated uninitialized state or injected failures. Keep this independent of the Pages work.
- Implement the initialization screen only after the owner supplies exact approved wording for the protected documents. Apply only that wording. The service and client work can proceed independently.

## Success Criteria

- [x] The [OpenAPI contract](../../../api/openapi.yaml) and [surface declarations](../../../api/client-surfaces.yaml) agree with the generated clients. Regenerate with `just openapi` and `just frontend-openapi`.
- [x] Describe the available setup operations in `README.md` and `PROJECT_STATE.md`. Update affected package contracts with `write-package-docs` and run `just prose-fmt`.
- [x] For application commits, `just pre-commit` and `just test` pass during development and before commit. Run `just test-integration` and `just test-frontend-e2e` before commits affecting their respective boundaries per `AGENTS.md`.
- [x] The PR owner records the PR on the issue and leaves it open. At the PR owner's request after convergence, move this plan to `docs/plans/completed/` in a docs-only commit.

## Tasks

### Task 1. Expose initialization and gate application operations

- Protect `GET /api/initialization` and `POST /api/initialization` under the normal REST authentication, origin and audit rules. GET returns `initialized: true`. A valid explicit POST with `{}` returns `409` because setup is complete.
- Expose both operations through local and remote `mina client initialization status` and `mina client initialization initialize --json '{}'`, plus `initialization_status` and `initialization_initialize` on both MCP transports. Keep clients REST-backed.
- On `mina serve`, use `MINA_INIT_JSON` as one-time input to the same initialization operation only when setup is needed. Ignore it entirely on initialized schemas. Keep it out of host settings.
- After authentication, apply one service decision to external and in-process REST application operations. When setup is required, return a stable machine-readable error before dispatch. CLI commands fail with the error on stderr and MCP tools report it as a tool error. Include `client health status` and `health_status`, while raw `GET /api/health` stays public for Docker liveness.
- Preserve authentication, initialization status and submission, API discovery, MCP handshake and tool discovery, local administration and process startup.

- [x] REST app tests prove protection, initialized status and repeat initialization conflict. Process smoke tests cover JSON and environment wiring, MCP exposure and ordinary initialized use.
- [x] Commit as `feat(init): expose household setup and gate application operations`.

### Task 2. Check initialization before opening the browser shell

Once authenticated or when authentication is disabled, check protected status before mounting the shell. Show the approved setup screen only when required, submit through the generated client and enter the requested location on success. A protected `401` still returns the browser to login.

- [x] Existing browser journeys still reach the shell directly or after login, including reload and session loss. Defer evidence for the unreachable setup state to the base-currency PR.
- [x] Commit as `feat(ui): check household initialization before opening the shell`.

## Handoff to PR 2

One migration preserves USD and US for every upgraded schema, including empty ones. New schemas infer initialization from base-currency presence. Add both household settings and setup fields, lock the base, rename USD-specific contracts without aliases, fetch direct rates, decide CPI availability in services and cover the complete initialization flow.
