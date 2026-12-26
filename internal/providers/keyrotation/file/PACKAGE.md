# github.com/mishamsk/mina/internal/providers/keyrotation/file

## Purpose

- Discovers local files and installs verified copies for offline key rotation.

## Implicit Contracts

- Directories contribute regular files one level deep. DuckDB headers identify encrypted candidates. Pending write-ahead logs block replacement.
- Each batch tracks original file identities. After a rename, aliases of the replacement are skipped while distinct hard links to the old file still need rotation.
- A private staging directory beside the source keeps the rename on one filesystem. The provider checks the source again before replacement, preserves permission bits and syncs the copy and parent directory.

## Boundaries

- Owns path handling, staging, cleanup and atomic replacement.
- Delegates the encrypted copy to the [service's source](../../../services/keyrotation/PACKAGE.md). It never receives keys or opens a DuckDB connection.
