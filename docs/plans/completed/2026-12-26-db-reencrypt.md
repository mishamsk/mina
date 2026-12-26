# Plan: Rotate the encryption key of Mina database files in place

## Goal

`mina db rotate-key <path>...` re-encrypts every encrypted Mina database among its arguments from the key in `MINA_DATABASE_ENCRYPTION_KEY` to a new key, in place, at any schema version and without migrating. It exists so a household can recover from an exposed key across the live database and its backups in one run.

- A `rotate-key` command beside `validate` under `mina db`.
- User and package docs that describe it.

## Evidence

Checked against DuckDB v1.5.5, which `github.com/duckdb/duckdb-go/v2 v2.10505.0` in `go.mod` bundles (driver README), using the 1.5 docs and the `v1.5.5` source tag.

- The key belongs to a database file, set per `ATTACH`; there is no re-key statement and a schema cannot carry its own key. DuckDB's documented rotation is two attaches and `COPY FROM DATABASE old TO new` ([DuckDB encryption guide](https://duckdb.org/2025/11/19/encryption-in-duckdb)). The request's "copy to a new schema, drop, rename" is therefore done one level up: copy to a new file, then rename it over the old one.
- `COPY FROM DATABASE` copies every schema with its tables, constraints, indexes, sequences, macros, types and data (`COPY` docs; `bind_copy_database.cpp`). It reads the catalog, so it needs no schema name and no schema version. Sequences keep their position (`SequenceCatalogEntry::GetInfo` sets `start_value` to the counter). Mina's migrations create only tables, types, indexes and two sequences, and `internal/store/backups.go` already ships this statement for backups that then pass full validation.
- The main header is plaintext: magic `DUCK` at byte offset 8, an encrypted flag, and a canary that proves the key. A wrong key, a missing key and a key given for a plaintext file each fail at `ATTACH` before any data is read (`single_file_block_manager.cpp`).
- Writing an encrypted file needs OpenSSL from `httpfs`; the built-in Mbed TLS mode is read-only since 1.4.1. `internal/store/encrypted_writes.go` already loads it, bundled in container builds.
- A read-only attach replays a write-ahead log in memory and leaves `.wal`, `.wal.checkpoint` and `.wal.recovery` on disk (`wal_replay.cpp`). Those sidecars are encrypted with the old key and would sit beside the new file after a swap.
- Creating a new database file removes a stale `.wal` at that path (`storage_manager.cpp`).

The integration script verifies three details of the pinned driver.

- One connection copies from a read-only source under one key into a new target under another.
- A read-only attach fails while another process holds the file read-write.
- After `CHECKPOINT` and `DETACH`, the target leaves no sidecar.

## Behavior

Inputs:

- One or more positional paths, no upper bound. A file is a candidate; a directory contributes its direct regular files only, without recursion or following symlinks. A path that does not exist is a failure.
- The command takes no `--db` or `--schema` and loads no config file: paths are positional and the copy is schema-agnostic.
- The current key comes only from `MINA_DATABASE_ENCRYPTION_KEY`; without it the command fails.
- `--new-key-env NAME` reads the new key from that variable, which must be set, non-empty and different from the current key. Without the flag the command generates 256 bits from `crypto/rand` as printable, env-safe text.

Each candidate is classified before anything is written, by what opens it and never by its name or extension:

- No `DUCK` magic: skipped, not a DuckDB database.
- Opens read-only with the current key and holds a recognized `schema_version` table alongside Mina's `account`, `transaction`, `journal_record` and `primary_key_gen_seq` in one schema: rotate. Without that table: skipped, not a Mina database.
- Plaintext header: skipped, not encrypted.
- With `--new-key-env`, opens only with the new key: skipped, already rotated.
- Opens with none of them, or DuckDB reports the file locked: failure. That covers a wrong current key, a file rotated to a key not supplied, and a running Mina.
- A file to rotate that has a write-ahead-log sidecar: failure, asking to start Mina once with the current key.

Run:

- Any failure during classification stops the run before any file changes and before a key is generated or printed.
- A generated key is written to stdout, alone on one line, after classification passes and before the first file is replaced; if that write fails, nothing is replaced. Stdout carries nothing else. Per-file results go to stderr and never include a key.
- Each file is copied to a fresh private staging directory in the same directory under the new key with GCM, checkpointed and detached. The copy is then reopened read-only with the new key and must show the same tables and exact row counts as the source. It takes the original's permission bits and is renamed over the original.
- A hard kill may leave a private staging directory. Scans ignore subdirectories. Never reuse or delete a pre-existing staging path.
- A failure or interrupt after classification removes the temporary file and stops; files already replaced stay rotated, and the report says which are done and which are not. Rerunning with `--new-key-env` set to the same new key finishes the rest.
- Exit status is 0 when every candidate was rotated or skipped, 1 otherwise.

## Decisions

- New file plus atomic rename, not a schema swap: the key is per file, and a rename leaves each path either fully old or fully new at every instant, so an interruption cannot lose or half-write a database.
- Read-only source: the original bytes are untouched until the rename. The cost is refusing a file with an unrecovered log instead of recovering it, which a normal start fixes.
- All-or-nothing classification: one new key must cover the whole set. A partial run in generate mode would otherwise mint a second key on retry and leave files under different keys.
- Key printed before the first replacement: no file can end up under a key the household never saw.
- A version table by itself could belong to another application using Goose. Require Mina's core tables and sequence in the same schema, independent of version.
- Plaintext databases are skipped, not encrypted: first-time encryption is a different request, and an exposed key does not affect them.
- Verification before the swap: the command replaces the only copy of household data, so a cheap table and row-count comparison is warranted; nothing heavier, and no validation, which is version-bound.
- No extra locking beyond DuckDB's file lock, and no secure erase of the old file: both are beyond household scale. The docs say to stop Mina first and that copies kept elsewhere stay readable with the old key.

## Constraints

- No migration, no `store.Migrate`, no database validation, and no dependence on the schema version or accounting schema name.
- No key in a flag value, config, log, error text or report; the generated key on stdout is the only exception.
- `cmd/mina` owns the Cobra command, process I/O and exit status; `internal/runtime` resolves the current key and bundled `httpfs` path and generates the new key; `internal/store` owns detection, copy, verification and the file swap. No service, REST, MCP or OpenAPI change.
- Tests are `e2e-tests` only, in `cmd/mina/testdata/script`; there is no REST behavior for an app-test. Tests generate disposable keys and capture generated output privately. The archived fixtures in `internal/apptest/testdata/migrations` are plaintext, so the old-schema case encrypts a copy through a test helper first.
- `VISION.md`, `SCOPE.md` and `docs/architecture.md` are not edited.

## Success Criteria

- [x] One run over an offline primary, a directory of database copies and stray files rotates every encrypted Mina database: the new key opens them, the old key does not, `mina db validate` passes with the new key, earlier data reads back, and no temporary or sidecar file remains.
- [x] Non-DuckDB files, a non-Mina DuckDB database and a plaintext Mina database in the same run are reported as skipped and stay byte-identical.
- [x] A database encrypted at an old schema version rotates without migrating: afterwards `mina db validate` still reports pending migrations, and `mina migrate` then `mina db validate` succeed with the new key.
- [x] `--new-key-env` rotates to the supplied key, and repeating the same command exits 0 and changes nothing.
- [x] A wrong current key, a database held by a running `mina serve`, and a leftover `.wal` sidecar each exit non-zero with empty stdout and every input unchanged, including inputs that would otherwise have rotated.
- [x] No test output or command output contains a key other than the generated one on stdout.
- [x] `README.md` describes rotation beside the existing key guidance, `PROJECT_STATE.md` states the command exists, the help testscript lists it, and `PACKAGE.md` for `cmd/mina`, `internal/runtime` and `internal/store` state the new contracts.
- [x] `just prose-fmt`, `just pre-commit`, `just test` and `just test-integration` pass.
- [x] The pull request states `UI impact: no` with the reason and explains why rotation requires offline CLI access.
- [x] When the PR owner calls for it before the final same-head reviews, move this plan to `docs/plans/completed/` in a doc-only commit.
