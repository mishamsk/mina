# Plan: Choose the household base currency at initialization

## Goal

Let households choose their base currency and inflation country once at setup. Upgrades preserve every stored amount and require no setup.

## Constraints

- Build on household initialization independently of Pages. No page work, validation or migration of saved filters, compatibility aliases or historical revaluation.
- Apply only the exact owner-approved wording to protected documents before implementing the affected screen changes.
- Keep native amounts authoritative. Preserve native balancing, currency constraints, valuation dates, decimal precision, rounding and missing-value semantics.

## Success Criteria

- [x] Use real schema states, generated clients and synthetic fixtures. No setup bypass or injected failures.
- [x] Regenerate with `just openapi`, `just frontend-openapi` and `just accounting-schema` as applicable. Align accounting, filter, inflation, flow-report and settings contracts, `README.md`, `PROJECT_STATE.md` and affected package docs using `write-package-docs`. Run `just prose-fmt`.
- [x] For application commits, `just pre-commit` and `just test` pass during development and before commit. Run `just test-integration` and `just test-frontend-e2e` before commits affecting their respective boundaries per `AGENTS.md`. Run `just test-docker` for the installer and lifecycle changes.
- [x] Attach 1440×900 evidence of changed states using `just ui-evidence` for demo views and an isolated fresh schema for first-run setup and non-USD views.
- [x] The PR owner records the PR on the issue and leaves it open. At the PR owner's request after convergence, move this plan to `docs/plans/completed/` in a docs-only commit.

## Tasks

### Task 1. Make valuation and reporting use an explicit base

- Rename USD-specific fields throughout services, REST, CLI, MCP, browser and help, including `amount_base`, `current_balance_base`, record bounds and the transaction filter DSL. Keep the physical column rename with the migration in Task 2. USD remains the effective unit until setup supplies the choice.
- Use the base for rate demand, direct Frankfurter requests, file and dense caches, source lookups, recurring valuations and backfill. Isolate caches by base. Copy a base-native amount or divide by the direct base-to-native quote, preserving bounded interpolation. Leave unresolved values null. Keep explicit pair CRUD and provider-only quote handling.
- Treat hand-entered equivalents as base amounts. Preserve retained valuations and backfill only missing values. Use stored equivalents for displays, balances, month totals, filters and reports.
- Services decide whether the base, inflation country, chosen index and coverage support real amounts. The BLS provider only loads observations. Unavailable CPI leaves affected adjusted amounts null and nominal reports usable.
- Use the actual base for browser defaults, filters, amount toggles, detail, totals and report labels. Render server-provided CPI availability and values.

- [x] Existing USD accounting and CPI scenarios retain their results under the renamed contracts. Old field and filter names are no longer accepted.
- [x] Commit as `refactor(accounting): express valuations in the household base`.

### Task 2. Initialize once and preserve every upgrade

- Before adding the migration, capture synthetic predecessor data per `internal/apptest/testdata/migrations/README.md`. Add one upgrade migration renaming `journal_record.amount_usd` to `amount_base`. Refresh the validation pin and schema artifact. Preserve amounts, nulls, identities, revisions, source rates, CPI observations and historical payloads.
- Distinguish upgrades by the selected schema's applied version before migration. Every previous Mina schema, including an empty one, receives USD and US automatically. A new schema stays uninitialized across migration and reopen. Ordinary household default insertion skips both setup sections.
- Infer initialization solely from base-currency presence. Validate and atomically store `base_currency` and `inflation_country` in the `base-currency` and `inflation-country` household config sections. Both are permanently read-only from setup onward. Reject generic replacement of either. Keep the U.S. CPI area editable through `inflation-index`.
- Default the base currency to USD and the inflation country to US in the protected form, REST, local and remote CLI JSON, both MCP transports and `MINA_INIT_JSON` on `serve`. Before submission explain permanence, possible manual conversion and the need for a matching CPI index. Show both codes in a separate read-only Household section in Settings.
- Resolve authentication first, including when disabled. Cache only a positive setup flag in IndexedDB after confirmed status or successful setup, including completion elsewhere. With that flag, open the shell directly on reload. Without it, check initialization. Read the codes into memory as needed through ordinary application reads. Never persist household settings in the browser or call `/api/initialization` just to fetch the codes.
- When an application request returns `initialization_required`, clear the cached confirmation and show setup. Resume the requested location after success. Preserve login handling for `401` and ordinary error handling for unrelated conflicts.
- On an uninitialized schema, `mina serve` treats an empty `MINA_INIT_JSON` as absent and starts for interactive setup. Invalid nonempty JSON fails startup. On rejection, stop background work and wait for pending audit writes before closing the database. Initialized schemas ignore startup input.
- Start base-dependent work only with the chosen unit. Keep demo startup usable and prevent USD demo valuations from being relabeled.
- Keep raw `/api/health` public. Verify the Docker installer's API key through protected initialization status so installation can finish before setup.

- [x] `apptest.NewFromMigrationFixture` proves full validation and exact preservation through REST. Cover both populated and empty upgrades and an uninitialized new schema in an existing file.
- [x] App tests prove authentication precedes the gate, reads and writes are blocked before setup, invalid setup leaves no partial state, concurrent attempts have one winner and repeats return `409`. Verify defaults, both generic write rejections, editable CPI area and preservation of both codes across reopen and backup.
- [x] With EUR as base, a signed −120 USD at 1.20 USD per EUR yields −100 EUR. Prove direct loading, cache isolation, missing and interpolated rates, overrides, recurring and backfill behavior, filters, aggregates and unavailable CPI even with stored US data.
- [x] Process tests prove CLI and MCP status, blocked application and health calls, successful initialization and immediate access. Verify MCP handshake and discovery, local administration, environment setup and ignored input on reopen.
- [x] Launch `mina serve` with ordinary invalid nonempty setup JSON against a fresh test database and verify startup fails. Reopen it with `MINA_INIT_JSON` empty, confirm setup is still required, complete setup and verify the rejected attempt through the audit API.
- [x] Playwright covers authenticated first-run defaults, non-USD setup, both read-only settings and reload. Confirm by review that cached startup skips the initialization request and stores only the positive flag.
- [x] Carry a real positive flag from completed setup to a fresh schema at the same browser origin. A real application request triggers setup again. Complete it and verify the requested view uses the new household's currency.
- [x] Commit as `feat(init): persist household currency and inflation country at setup`.
