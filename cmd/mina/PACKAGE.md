# github.com/mishamsk/mina/cmd/mina

## Purpose

- Composes Mina's process commands, flags, I/O, signals, and product-package entry points into one binary.

## Implicit Contracts

- `db rotate-key` writes only a generated key to stdout before replacement and reports file outcomes on stderr. The flag accepts a variable name, never the key itself.
- `mina db schema` prints the embedded current target DDL without loading configuration or opening a database.
- `mina --version` and `mina version` render runtime-owned build metadata without loading configuration or opening an application.
- Serve binds its listener before opening the database. Serve, migrate and local sessions refuse demo seeding or ask about pending migrations through the runtime's before-migrate hook.
- Serve and migrate route startup diagnostics to stderr. Local client sessions route REST adapter diagnostics there before closing their one-shot runtime.

## Boundaries

- Owns: top-level Cobra composition, build-metadata presentation, process I/O, signal handling, and command exit behavior.
- Does not own: application behavior, persistence, REST mapping, generated client catalogs, or runtime lifecycle implementation.
