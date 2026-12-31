# github.com/mishamsk/mina/internal/providers/providerconfig/file

## Purpose

- Stores one provider's configuration in `provider-<provider id>.json` beside Mina's config file.

## Implicit Contracts

- The directory is that of the resolved config-file location, whether or not a config file exists there. A write creates a missing directory for its owner only, and a host without that location refuses to write.
- A missing file or directory is an absent configuration; every other read failure is an error that names the path and never the content.

- A write goes to a temporary file beside the stored one, which `os.CreateTemp` makes readable and writable by its owner only, and a rename puts it in place with that mode.

## Boundaries

- Owns: the file's name, place, and filesystem effects.
- Does not own: the document or its version (`internal/services/providerconfig`) or config-file discovery (`internal/appconfig`).
