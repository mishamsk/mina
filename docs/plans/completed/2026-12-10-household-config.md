# Plan: Household config

## Goal

Land this branch's section-keyed configuration store as household config: renamed, with corrected promises about stored values, a narrower audit exception, and the written rules for where a setting lives. The mechanism stays as built: one table, one service with a closed registry, and discovery, read, and guarded replacement through REST, CLI, and MCP. No production section is registered by this work.

- A renamed table, package, API, CLI, and MCP surface, with migration `00020` reshaped in place.
- Full validation that accepts any stored value the section's current validator accepts.
- Audit entries that keep the bodies of accepted replacements and drop those of rejected ones.
- `docs/settings-architecture.md` owning two placement tests and the household config contracts, reachable from `AGENTS.md` and `docs/architecture.md`.

## Constraints

- One pull request from this branch. Delete no branch.
- Migration `00020` is edited and renamed in place, which is allowed only because it is not on `main`. Edit no migration that is on `main` and add no other migration. If `main` contains a migration numbered 20 when this branch is rebased, stop and report.
- Migrate or repair no existing database. A database already migrated by an earlier build of this branch is unsupported.
- Startup order is unchanged: migrate, validate, insert missing defaults, serve. The store's replace is unchanged: it compares the quoted revision, then bytes.
- Out of scope: a production section, a typed read helper or change signal, any web UI, storage for many authored items, Go migrations, a version stamp per row, and a history table.
- Do not change `VISION.md`, `SCOPE.md`, or anything under `docs/plans/completed/`. The only edit to `docs/architecture.md` is the bullet in Task 4.
- Use exactly the names below. "Portable" stays wherever `main` already uses it for the database as a whole.
- Follow [testing](../../TESTING.md) and the guides it requires, [generated files](../../generated-files.md), and `write-package-docs` for every touched package; package docs change in the commit that changes their contract.

Names:

| From | To |
| --- | --- |
| Term in prose: accounting configuration, portable accounting configuration | household config; one unit in the table is a section |
| Table `accounting_config` | `household_config(section TEXT PRIMARY KEY, value JSON NOT NULL, revision BIGINT NOT NULL)` |
| `internal/store/migrations/00020_create_accounting_config.sql` | `00020_create_household_config.sql` |
| `internal/services/accountingconfig` | `internal/services/householdconfig` (types `Definition`, `Record`, `Repository`, `Service`) |
| `internal/store/accounting_config.go`, `AccountingConfigStore`, `NewAccountingConfigStore` | `household_config.go`, `HouseholdConfigStore`, `NewHouseholdConfigStore` |
| `dbvalidation.AccountingConfigValidator` | `HouseholdConfigValidator` |
| `newAccountingConfigService`, `Dependencies.AccountingConfigDefinitions` | `newHouseholdConfigService`, `Dependencies.HouseholdConfigDefinitions` |
| `apptest.WithAccountingConfigDefinitions`, `WithAccountingConfigFixture`, `AssertAccountingConfigValue` | `WithHouseholdConfigDefinitions`, `WithHouseholdConfigFixture`, `AssertHouseholdConfigValue` |
| `/api/accounting-config`, `/api/accounting-config/{section}` | `/api/household-config`, `/api/household-config/{section}` |
| `listAccountingConfig`, `getAccountingConfig`, `replaceAccountingConfig` | `listHouseholdConfig`, `getHouseholdConfig`, `replaceHouseholdConfig` |
| OpenAPI tag `accounting-config`; schemas `AccountingConfig…` | `household-config`; `HouseholdConfigValue`, `HouseholdConfigRecord`, `HouseholdConfigListResponse`, `HouseholdConfigReplaceRequest` |
| CLI `accounting-config list`, `get`, `replace` | `household-config list`, `get`, `replace` |
| MCP group `accounting_config` | `household_config`, tools `list`, `get`, `replace` |
| `internal/httpapi/strict_accounting_config.go`, `cmd/mina/testdata/script/mina_accounting_config.txt` | `strict_household_config.go`, `mina_household_config.txt` |

## Success Criteria

- [x] Outside `docs/plans/`, no tracked file contains `accounting_config`, `accounting-config`, `accountingconfig`, or `AccountingConfig`.
- [x] A fresh database and the archived `v00019` fixture both reach a schema with `household_config`; the fixture's ledger data is preserved and full validation passes.
- [x] The behavior in Task 2 is proven by app tests through the generated REST client, and the launched-process smoke passes under the new CLI name.
- [x] The documents in Tasks 3 and 4 carry the quoted text, and `docs/plans/2026-10-11-category-cpi-reports.md` is gone.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass on the final branch. The browser suite applies because the audit rule changes JSON that the Status audit log renders and the frontend client is regenerated.
- [x] The pull request is open and ready for review with a conventional title such as `feat(config): add household config`, the validation run, and this line: `UI impact: no — no household config section is registered, so every household config write is rejected and its audit bodies stay absent in the Status audit log; the frontend change is the regenerated client only.`
- [x] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Rename to household config and reshape migration 00020

A mechanical rename with no behavior change, kept apart so it can be reviewed as one. Apply the names table to the migration, its table comment, the store, the service package, runtime wiring, the validation hook and its finding text, the OpenAPI contract and client-surface entries, the handler, test support, tests, the test script, and package docs.

- Regenerate through recipes only: `just accounting-schema`, `just openapi`, `just frontend-openapi`. Re-pin `internal/store.PinnedMigrationContentHash`. The `v00019` fixture is not regenerated: it is `main`'s schema 19.
- [x] `just accounting-schema-check`, `just openapi-check`, `just frontend-openapi-check`, and `just surface-check` pass.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `refactor(config): rename accounting configuration to household config`.

### Task 2: Settle validation, naming, and audit behavior

Five outcomes, each with app-test evidence through REST. Update the affected package docs in this commit.

- **Validation accepts what the validator accepts.** Full database validation reports a registered section only when its current validator rejects the stored value. It no longer requires stored bytes to equal the validator's normalized output. Values are still normalized on write.
- **Rows of unknown sections are kept and never served.** This is the current behavior and must stay: discovery omits them, reads and replacements answer 404, startup and validation leave them untouched and report nothing, and a later registration of the same section finds the stored value and revision. The row-shape check still applies to every row.
- **Section names are lowercase kebab-case**: `[a-z0-9]+(-[a-z0-9]+)*`, enforced identically by the registry check and the row-shape check.
- **`Label` is removed** from `Definition`, `Record`, and `HouseholdConfigRecord`.
- **The audit exception covers rejected replacements only.** For `replaceHouseholdConfig`, an entry records request and response JSON when the response status is 2xx and neither body otherwise; operation, method, URI, status, timing, and client surface are always recorded. Audit capture for every other operation, including login password redaction, is unchanged.

- [x] A value stored under one definition passes startup at full validation after the definition gains an optional field; a value the current validator rejects still fails it.
- [x] The reopen-and-backup scenario still shows a section hidden without its definition and restored, value and revision unchanged, with it.
- [x] A definition whose name contains `_` or an uppercase letter is refused at composition.
- [x] An accepted replacement's audit entry has both bodies; entries for a rejected value containing a synthetic secret, a rejected unexpected top-level secret, a non-object body, an unknown section, and a stale revision have neither, with metadata intact and public responses unchanged.
- [x] `just pre-commit`, `just test`, `just test-integration`, and `just test-frontend-e2e` pass.
- [x] Commit as `feat(config): settle household config validation and audit rules`.

### Task 3: Write the placement tests and household config contracts

Documentation only. Copy the quoted text as written; keep each bullet on one physical line.

**`docs/settings-architecture.md`.** Remove every bullet about accounting configuration or portable sections. Make the first bullet under "Layers": "Household config is a separate system in the accounting database, independent of startup settings." Add these three sections before "Layers":

> ## Where a Setting Lives
>
> Picture a read-only replica: a second Mina serving the same accounting database for reading only. Mina has no such mode; the picture is the test.
>
> - **Household config** lives in the accounting database: the accounting data does not make sense without it, or every read-only replica should share it.
> - **Host config** lives in the config file, environment, and flags: secrets, provider details, schedules, and other configuration that makes sense only for the primary, writing copy, plus what each instance sets for itself, such as its database location and listener.
> - **Browser-local preferences** live in the browser: they change only how one browser looks or behaves, and an agent, the CLI, or the same person on another device may rightly see something else.
> - No setting lives in two places, and no place overrides another.
> - Secrets never enter the accounting database; provider credentials and tokens stay on the host like every other secret.
> - A feature may span places: the choice that the data or every replica depends on is household config; the credentials, provider details, and schedule that serve it are host config. A host without its part leaves the feature unavailable and the household's choice in place.
> - A browser may choose among household choices; it never holds the only copy of something a person or agent authored, drafts excepted.
>
> Examples:
>
> - The base currency, if stored amounts were kept in a base currency instead of USD: household config; the amounts mean nothing without it.
> - Favorites and preferred reports: household config; every replica should show the same ones.
> - API keys, provider credentials and tokens, the database encryption key: host config; they are secrets.
> - Provider endpoints, load, backup, and compaction schedules, retention, and whether automatic work runs: host config; only the writing copy acts on them.
> - Database location, schema, listener, startup validation: host config; each instance sets its own.
> - Theme, table density, default landing screen, drafts: browser-local.
>
> ## Household Config or a Dedicated Table
>
> Household config is stored either as a section in `household_config` or in tables of the feature that owns it.
>
> - **Dedicated tables** fit a feature that is always on and whose data is homogeneous: many rows of structured data.
> - **A `household_config` section** fits a single value, even when that value is a complex document, and the settings of opt-in features such as optional providers.
> - Many independently edited items are never packed into one section.
> - Being read, joined, or referred to by a report or another definition does not change the answer.
>
> Examples:
>
> - Featured and hidden flags and display labels: columns on every account, category, tag, and member row.
> - Transaction templates, recurring definitions, budgets: tables.
> - The base currency; an optional provider's household choice, such as an inflation geography: a section each.
>
> ## Household Config Sections
>
> - A section is one named JSON document per database, registered in code with a default and a validator; `household_config` stores it with a revision.
> - Sections hold single household-wide values; they are not a store for many items.
> - Each production section publishes a typed API contract together with its consumer.
> - Discovery, reads, and guarded replacement are available through REST, CLI, and MCP; a replacement takes effect immediately.
> - The generic replace handles only a section it can validate and commit by itself; a change that must be checked against, or applied together with, other stored data goes through an operation its feature owns.
> - A replacement quotes the revision it read; a stale revision fails. A replacement whose normalized bytes equal the stored bytes keeps the revision; any other advances it.
> - Before requests begin, runtime inserts the default of every registered section that has no row.
> - A section's default has one meaning: the behavior Mina had before the section existed. Its format follows the section's current format.
> - After migrations, every stored value of a registered section is accepted by its current validator and means what it meant when written; a change that cannot keep that true ships a numbered migration.
> - A migration that changes a section's value or name advances its revision, preserves everything the earlier validator accepted, and never assumes the row exists.
> - A row whose section the running binary does not register is kept and never served; only a migration renames, transforms, or deletes it.
> - A section name names the household decision, is lowercase kebab-case, and is never reused for a different meaning.
> - A value is a JSON object that holds the household's choices, not a copy of what Mina ships; exact decimals and dates are strings; every optional field has a documented meaning when absent.
> - A stored choice to follow Mina's built-in behavior follows it as it changes; a setting that changes computed accounting results always has a fixed meaning.
> - The API audit log records the request and response of an accepted replacement and only the metadata of a rejected one.

**`docs/compatibility.md`, "Supported Boundary".** In the second bullet, "configuration" becomes "host configuration". Add after it:

> - Household config is accounting data. What the household stored keeps its meaning across upgrades; a stored choice to follow Mina's built-in behavior follows that behavior as it changes.

**`AGENTS.md`, "Project Documentation".** Add after the domain semantics bullet:

> - `docs/settings-architecture.md`: ground truth for where a setting lives (host config, household config, or browser-local state), when household config is a `household_config` section or a dedicated table, and household config's contracts. Mandatory read before adding, moving or reshaping any setting.

**`docs/frontend-architecture.md`, "Hard Rules".** The IndexedDB bullet becomes: "Browser IndexedDB stores UI preferences, UI-only caches, and draft UI state only; [settings architecture](settings-architecture.md) owns where a setting lives."

**`internal/apptest/testdata/migrations/README.md`.** Add to the opening list:

> - A migration that changes a `household_config` section archives values chosen for risk: the untouched default row, a replaced value, a value lacking each optional field, and nulls, nested objects, arrays, and exact quantities where the section allows them. Its app-test asserts the migrated value, its unchanged meaning, and an advanced revision through REST.
> - Archives older than a section cover a database without its row: after upgrade it holds the section's current default.
> - Develop SQL that rewrites a section value against the DuckDB version pinned in `go.mod`; `json_merge_patch` deletes every key whose patch value is null and may rewrite a number's text.

**`PROJECT_STATE.md`.** The accounting-configuration bullet becomes: "Household config infrastructure supports revisioned section documents, feature-owned validation and introduction defaults, and REST, CLI, and MCP discovery, reads, and replacement. No production sections are registered yet. Operational startup settings remain host-owned and immutable for a running process."

**`docs/plans/2026-10-11-category-cpi-reports.md`.** Delete it. It plans a different feature against a workflow that no longer exists.

- [x] Package docs say the same as the contracts above; none still says a stored value must be canonical or carries a label.
- [x] `just prose-fmt` leaves the tree unchanged.
- [x] Commit as `docs(config): define household config placement and contracts`.

### Task 4: Point the architecture document to the placement tests

A separate commit so it can be held or reworded without touching Tasks 1 to 3, which do not depend on it. In `docs/architecture.md`, "Config", add exactly one bullet after "Config must not be required to interpret the accounting database." and change nothing else in the file:

> - Configuration that travels with the database is household config in the accounting schema; `docs/settings-architecture.md` owns the tests for where a setting lives (host config, household config, or browser-local state) and for when household config is a `household_config` section or a dedicated table.

- [x] The diff of `docs/architecture.md` against `main` is that one added line.
- [x] Commit as `docs(architecture): point to the household config placement tests`.
