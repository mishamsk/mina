# Plan: Portable accounting provider configuration

## Goal

Add provider configuration owned by the accounting database, separate from process configuration, so provider-dependent accounting choices travel with the household database and can be changed through REST, CLI, and MCP. This is the independently reviewable prerequisite for the category-CPI reporting plan on `cpi`; CPI geography is its first consumer, implemented by that dependent plan.

## Constraints

- Implement sequentially on `accounting-provider-config`, based on the committed planning state of `cpi`; use the worktree skill and `gt`, resolve the actual worktree path, and preserve existing branches and work. Do not implement CPI on this branch or merge either branch into trunk as part of this plan.
- Keep `internal/appconfig` and the existing runtime-settings API as the immutable operational configuration system. Do not move existing settings, add database overrides to its precedence rules, or implement the separate runtime-settings mutation backlog.
- Persist only provider settings that define portable accounting behavior. Credentials, endpoint overrides, schedules, timeouts, and local filesystem paths remain operational state; do not expose secrets in provider configuration, audit payloads, or settings responses.
- Keep the new boundary small: service-owned configuration records and reader/writer contracts, store-owned DuckDB persistence, and composition-owned registration of consumer definitions. Provider consumers own typed payload validation and defaults; no concrete-provider imports in services, arbitrary unvalidated settings bag, plugin framework, EAV store, or generic form builder.
- Follow [settings ownership](../settings-architecture.md), [compatibility](../compatibility.md), [generated files](../generated-files.md), and [testing](../TESTING.md). Preserve existing accounting state, use upgrade-only migrations, and use `write-package-docs` for every touched package. Do not change `VISION.md`, `SCOPE.md`, or `docs/architecture.md`.

## Success Criteria

- [ ] Provider configuration is namespaced by stable provider identity, stored in the accounting schema, and readable and replaceable through REST-backed CLI and MCP operations; there is one effective configuration per provider in a database.
- [ ] Consumer-defined validation rejects unknown fields, invalid values, and unsupported settings before persistence through every write surface. Missing/default configuration behavior is explicit, reads are non-mutating, and default changes cannot silently reinterpret previously stored accounting state.
- [ ] A material update is atomic and advances its revision; exact no-ops preserve it. Concurrent edits cannot silently overwrite a newer configuration. Consumers can obtain one coherent configuration snapshot for an operation without restarting the process.
- [ ] Configuration belongs to portable accounting state and participates in the existing backup path; two accounting databases retain independent values despite sharing process configuration. Existing runtime settings retain their present behavior. The dependent CPI plan proves reopen and backup/restore with the first production consumer.
- [ ] App tests prove the configuration contract through generated REST clients and a harness-registered consumer definition; no test-only provider ships in production. An archived pre-migration fixture proves forward upgrade and full database validation. A narrow testscript smoke proves schema startup and generated configuration discovery/read wiring; production-provider persistence and mutation journeys belong to the dependent CPI plan.
- [ ] Before the application-code commit, `just pre-commit`, `just test`, and `just test-integration` pass; also run `just test-frontend-e2e` if frontend-consumed JSON or browser behavior changes. Run `just prose-fmt` for documentation and regenerate affected contracts through their Justfile recipes.
- [ ] From a clean worktree, run `just review-loop --plan "docs/plans/2026-10-11-accounting-provider-config.md"` once, resolve its findings, and rerun affected validation. Do not run review-loop more than once; report any remaining findings.
- [ ] Move this plan to `docs/plans/completed/`, update the dependent plan's prerequisite link, commit the move, and leave the foundation branch clean and available as the CPI branch's parent.

## Tasks

### Task 1: Make accounting-owned provider settings a usable service capability

- Add the provider-configuration service, consuming contracts, accounting migration, repository, and full database-validation rules. A small provider-keyed document is appropriate; keep provider-specific payload semantics out of persistence and the generic settings owner.
- Expose read and guarded replacement through `api/openapi.yaml` and explicitly expose applicable operations in `api/client-surfaces.yaml`. Register known configuration definitions through `internal/runtime`; unknown provider writes fail rather than creating arbitrary namespaces.
- Document the separation from operational configuration in `docs/settings-architecture.md` and the affected package contracts. The CPI branch adds its real definition and browser editor; this prerequisite does not create a speculative settings UI.
- [ ] Contract, isolation, concurrency, persistence, and migration evidence in Success Criteria is complete.
- [ ] Commit as `feat(config): persist accounting provider configuration`.
