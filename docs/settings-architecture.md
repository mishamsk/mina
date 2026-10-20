# Settings Architecture

## Layers

- Portable accounting configuration is a separate feature-owned system in the accounting database, independent of startup settings.
- Appconfig owns loading, precedence, source-backed attribution, config-file discovery, and settings presentation metadata.
- Runtime resolves mode-specific defaults and their effective attribution, then composes one immutable settings snapshot at startup.
- The settings service owns the application read use case and exposes service-shaped types.
- HTTP maps the service contract to the REST contract; it does not access appconfig or stores directly.
- The browser renders server-provided groups and fields without knowing concrete setting keys.

## Boundaries

- Accounting features register stable section identities, complete-payload validators, and introduction defaults; the accounting-configuration service validates writes and the store persists revisioned JSON documents in the accounting schema.
- Runtime initializes only absent registered sections before requests begin. Existing rows, including currently unregistered sections, survive upgrades; a new section that must preserve older accounting meaning requires an explicit migration backfill.
- Portable sections contain accounting behavior only. Credentials, endpoints, schedules, timeouts, and local paths belong to host-owned operational settings.
- Server settings and browser-local preferences are separate systems.
- Appconfig is the only layer that interprets source configuration structure, discovery, or precedence.
- Runtime is the only layer that connects appconfig to the settings service.
- The settings service retains the immutable startup snapshot and has no filesystem or database behavior.
- Transport contracts define representation, not configuration behavior.

## Contracts

- Accounting-configuration discovery and reads are observational; guarded complete replacement takes effect immediately through REST, CLI, and MCP. A stale revision fails, a canonical no-op preserves the revision, and operation snapshots read all sections coherently.
- A section's introduction default is compatibility-sensitive. Changing a registered default does not alter an existing database row; changes to stored accounting meaning require a migration.
- A settings read is observational and returns the running process's resolved startup values, their effective sources, and the resolved config-file location.
- Values cross service and transport boundaries as canonical strings with typed presentation metadata.
- The resolved `auth_file` path is ordinary operational metadata; authentication-file contents and `MINA_API_KEY` never enter the settings snapshot.
