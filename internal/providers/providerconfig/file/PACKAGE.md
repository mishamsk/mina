# github.com/mishamsk/mina/internal/providers/providerconfig/file

## Purpose

- Stores one provider's configuration in `provider-<provider id>.json` beside Mina's config file.

## Implicit Contracts

- The directory is that of the resolved config-file location, whether or not a config file exists there. A host without that location stores nothing.
- A missing file or directory is an absent configuration; every other read failure is an error that names the path and never the content.

## Boundaries

- Owns: the file's name, place, and filesystem effects.
- Does not own: the document or its version (`internal/services/providerconfig`) or config-file discovery (`internal/appconfig`).
