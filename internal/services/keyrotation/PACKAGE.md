# github.com/mishamsk/mina/internal/services/keyrotation

## Purpose

- Coordinates one offline batch of encrypted Mina databases.

## Implicit Contracts

- Preflight checks all candidates before any replacement. Only a batch with work and no supplied key requests publication of a generated key.
- Each source stays open through replacement to hold its read lock. A failure stops the batch and reports unattempted files. Retrying with the same replacement key skips completed files.

## Boundaries

- Owns batch policy, progress reporting and the database and file provider interfaces.
- Runtime resolves credentials. The [store](../../store/PACKAGE.md) inspects and copies catalogs. The [file provider](../../providers/keyrotation/file/PACKAGE.md) manages filesystem changes.
