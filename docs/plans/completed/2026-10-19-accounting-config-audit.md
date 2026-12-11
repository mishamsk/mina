# Plan: Keep accounting configuration payloads out of audit history

## Goal

Complete the privacy constraint in the [portable accounting configuration plan](2026-10-11-accounting-config.md): accounting-configuration mutations retain useful audit metadata without persisting submitted configuration bodies or response bodies, including rejected requests with credentials outside the expected `value` field.

## Constraints

- Work on `accounting-config` after its foundation implementation; keep `cpi` at the planning baseline until both plans are verified. Do not implement CPI, add a settings UI, migrate stored data, or change host configuration.
- Limit the change to `replaceAccountingConfig` audit payload policy, relevant app tests, and owning documentation. Preserve API responses, validation, revision semantics, and other operations' audit behavior, including login-password redaction.
- Reuse the existing HTTP-owned audit policy; whole-body omission is appropriate. Keep operation ID, method, URI, status, timing, and client surface. Do not introduce a separate audit framework or retain an arbitrary request-field allowlist.
- This change prevents new payload capture; do not rewrite or delete existing audit history. Do not use household data or credentials in tests. Follow `docs/TESTING.md`, its backend/frontend guides, and `write-package-docs` for touched packages.

## Success Criteria

- [x] Successful and rejected configuration mutations have absent request and response audit bodies while retaining operation metadata and unchanged public responses.
- [x] App-boundary regression cases cover ordinary valid configuration, a secret inside `value`, a rejected unexpected top-level secret, and a rejected non-object body; assertions inspect the audit API's body-presence flags and metadata. Existing non-configuration audit capture and login redaction remain covered.
- [x] `just pre-commit`, `just test`, and `just test-integration` pass before the application-code commit. Run `just test-frontend-e2e status-page.spec.ts --project=chromium` because Status consumes audit records; reuse existing browser coverage without adding backend-only browser tests. WebKit verification is blocked: both the original run and a single-worker, no-retry reproduction timed out in `browserType.launch` after 180000 ms before any test body. Record this limitation; do not claim WebKit coverage or expand this backend fix into OS/browser repair. Run `just prose-fmt` for documentation.
- [x] Commit as `fix(audit): omit accounting configuration payloads`.
- [x] From a clean worktree, run `just review-loop --plan "docs/plans/2026-10-19-accounting-config-audit.md" accounting-config 134bd864` once, resolve findings, and rerun affected checks. Do not invoke it more than once; report remaining findings. The explicit base limits review to this follow-up.
- [x] Archive this plan and the completed foundation plan to `docs/plans/completed/`, repair their relative links and the active CPI prerequisite link, commit the moves, and leave the branch clean for the operator to fast-forward `cpi`.
