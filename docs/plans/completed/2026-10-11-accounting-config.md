# Plan: Mutable portable accounting configuration

## Goal

Establish general, mutable configuration owned by the accounting database, distinct from host-owned file/environment configuration. Typed configuration sections owned by accounting features travel with the household database and can be changed immediately through REST, CLI, and MCP without restarting the process. This is the independently reviewable prerequisite for the category-CPI reporting plan on `cpi`; CPI geography is its first production consumer, implemented by that dependent plan.

## Constraints

- Implement sequentially on `accounting-config`, based on the committed planning state of `cpi`; use the worktree skill and `gt`, resolve the actual worktree path, and preserve existing branches and work. Do not implement CPI on this branch or merge either branch into trunk as part of this plan.
- Keep `internal/appconfig` and the existing runtime-settings API as the immutable operational configuration system. Do not move existing settings, add database overrides to its precedence rules, or implement the separate runtime-settings mutation backlog.
- Persist settings that define portable accounting behavior, whether owned by a provider integration or another accounting feature. Credentials, endpoint overrides, schedules, timeouts, and local filesystem paths remain host-owned operational state; do not expose secrets in accounting configuration, audit payloads, or settings responses.
- Keep the new boundary small: service-owned configuration records and reader/writer contracts, store-owned DuckDB persistence, and composition-owned registration of consumer definitions. Feature owners define typed payload validation and defaults; section identity must not require a provider. No concrete-provider imports in services, arbitrary unvalidated settings bag, plugin framework, EAV store, or generic form builder. Do not add a general settings UI or move existing settings into this system.
- Follow [settings ownership](../../settings-architecture.md), [compatibility](../../compatibility.md), [generated files](../../generated-files.md), and [testing](../../TESTING.md). Preserve existing accounting state, use upgrade-only migrations, and use `write-package-docs` for every touched package. Do not change `VISION.md`, `SCOPE.md`, or `docs/architecture.md`.

## Success Criteria

- [x] Accounting configuration is namespaced by stable feature-owned section identity, stored in the accounting schema, and discoverable, readable, and replaceable through REST-backed CLI and MCP operations; there is one effective configuration per section in a database. Both provider-related and provider-independent sections use the same contract.
- [x] Consumer-defined validation rejects unknown fields, invalid values, and unsupported settings before persistence through every write surface. Missing/default configuration behavior is explicit, reads are non-mutating, and default changes cannot silently reinterpret previously stored accounting state.
- [x] A material update is atomic and advances its revision; exact no-ops preserve it. Concurrent edits cannot silently overwrite a newer configuration. Consumers can obtain one coherent configuration snapshot for an operation without restarting the process.
- [x] Configuration belongs to portable accounting state and participates in the existing backup path; app tests with harness-registered definitions prove reopen, backup/restore, and independent values in two accounting databases sharing host configuration. Existing runtime settings retain their present behavior. The dependent CPI plan adds the first production-consumer journey.
- [x] App tests prove the configuration contract through generated REST clients and harness-registered provider-related and provider-independent definitions; no test-only feature ships in production. An archived pre-migration fixture proves forward upgrade and full database validation. A narrow testscript smoke proves schema startup and generated configuration discovery/read wiring; production-consumer persistence and mutation journeys belong to the dependent CPI plan.
- [x] Before the application-code commit, `just pre-commit`, `just test`, and `just test-integration` pass; also run `just test-frontend-e2e` if frontend-consumed JSON or browser behavior changes. Run `just prose-fmt` for documentation and regenerate affected contracts through their Justfile recipes.
- [x] From a clean worktree, run `just review-loop --plan "docs/plans/2026-10-11-accounting-config.md" accounting-config cpi` once, resolve its findings, and rerun affected validation. Keep `cpi` at the planning baseline until this review completes so the diff contains only the foundation. Do not run review-loop more than once; report any remaining findings.
- [x] Move this plan to `docs/plans/completed/`, update the dependent plan's prerequisite link, commit the move, and leave the foundation branch clean and available as the CPI branch's parent.

The foundation review was stopped by the operator during its fourth read-only pass after all validated findings from the first three passes were fixed. It did not report convergence.

## Tasks

### Task 1: Make mutable accounting configuration a general service capability

- Add the accounting-configuration service, consuming contracts, accounting migration, repository, and full database-validation rules. A small section-keyed document is appropriate; keep consumer-specific payload semantics out of persistence and the shared configuration owner. Establish how typed consumers read current values and take coherent operation snapshots.
- Expose discovery, read, and guarded replacement through `api/openapi.yaml` and explicitly expose applicable operations in `api/client-surfaces.yaml`. Register known configuration definitions through `internal/runtime`; unknown section writes fail rather than creating arbitrary namespaces. Mutation is part of this prerequisite, not deferred to CPI.
- Document the separation from operational configuration in `docs/settings-architecture.md` and the affected package contracts. The CPI branch adds its real definition and browser editor; this prerequisite does not create a speculative settings UI.
- [x] Contract, isolation, concurrency, persistence, and migration evidence in Success Criteria is complete.
- [x] Commit as `feat(config): add mutable portable accounting configuration`.
