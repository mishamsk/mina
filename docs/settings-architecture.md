# Settings Architecture

## Configuration, Data, and Runtime State

Before asking where a setting lives, ask whether the value is a setting at all.

- **Configuration** is a choice someone made. It is static until someone changes it and is never a place for data that grows.
- **Data** is what accumulates or changes through use and must outlast a restart. It lives in the accounting database, however opaque or external it is: a provider's id of an imported record and the position a feed was read to are data.
- **Runtime state** is what a running process observed and can observe again, such as provider health, bank balances, and sign-ins in progress. It lives in memory, is gone after a restart, and is never written to configuration.

## Where a Setting Lives

Picture a read-only replica: a second Mina serving the same accounting database for reading only. Mina has no such mode; the picture is the test.

- **Household config** lives in the accounting database: the accounting data does not make sense without it, or every read-only replica should share it.
- **Host config** lives on the host: secrets, provider details, schedules, and other configuration that makes sense only for the primary, writing copy, plus what each instance sets for itself, such as its database location and listener. It has two parts:
  - **App config** is the config file, environment, and flags. It is read once at startup and fixed while Mina runs.
  - **[Provider configuration](#provider-configuration)** belongs to one provider, which reads and writes it while Mina runs.
- **Browser-local preferences** live in the browser: they change only how one browser looks or behaves, and an agent, the CLI, or the same person on another device may rightly see something else.
- No setting lives in two places, and no place overrides another.
- Secrets never enter the accounting database; provider credentials and tokens stay on the host like every other secret.
- A feature may span places: the choice that the data or every replica depends on is household config; the credentials, provider details, and schedule that serve it are host config. A host without its part leaves the feature unavailable and the household's choice in place.
- A choice that only the writing copy acts on is host config even when it names accounting entities, as a mapping of bank accounts to Mina accounts does.
- A browser may choose among household choices; it never holds the only copy of something a person or agent authored, drafts excepted.

Examples:

- The base currency, if stored amounts were kept in a base currency instead of USD: household config; the amounts mean nothing without it.
- Pages, navigation, the default page, and the page roles that map system links to pages: household config; an agent authors them and every replica should show the same ones.
- API keys, provider credentials and tokens, the database encryption key: host config; they are secrets.
- Provider endpoints, load, backup, and compaction schedules, retention, and whether automatic work runs: host config; only the writing copy acts on them.
- A bank connection's access token, its identity at the provider, and the mapping of its bank accounts: provider configuration; someone chose them, and only the writing copy uses them.
- The provider's id of an imported bank line and the position a feed was read to: data, kept in the accounting database; not settings.
- A connection's health, the bank's balance, a sign-in in progress: runtime state; not settings.
- Database location, schema, listener, startup validation: host config; each instance sets its own.
- Theme, table density, the last open location, drafts: browser-local.

## Household Config or a Dedicated Table

Household config is stored either as a section in `household_config` or in tables of the feature that owns it.

- **Dedicated tables** fit a feature that is always on and whose data is homogeneous: many rows of structured data.
- **A `household_config` section** fits a single value, even when that value is a complex document, and the settings of opt-in features such as optional providers.
- Many independently edited items are never packed into one section.
- Being read, joined, or referred to by a report or another definition does not change the answer.

Examples:

- Featured and hidden flags and display labels: columns on every account, category, tag, and member row.
- Transaction templates, recurring definitions, budgets, pages: tables.
- The base currency; an optional provider's household choice, such as an inflation geography: a section each.

## Household Config Sections

- A section is one named JSON document per database, registered in code with a default and a validator; `household_config` stores it with a revision.
- Sections hold single household-wide values; they are not a store for many items.
- Each production section publishes a typed API contract together with its consumer.
- Discovery, reads, and guarded replacement are available through REST, CLI, and MCP; a replacement takes effect immediately.
- The generic replace handles only a section it can validate and commit by itself; a change that must be checked against, or applied together with, other stored data goes through an operation its feature owns.
- A replacement quotes the revision it read; a stale revision fails. A replacement whose normalized bytes equal the stored bytes keeps the revision; any other advances it.
- Before requests begin, runtime inserts the default of every registered section that has no row.
- A section's default has one meaning: the behavior Mina had before the section existed. Its format follows the section's current format.
- After migrations, every stored value of a registered section is accepted by its current validator and means what it meant when written; a change that cannot keep that true ships a numbered migration.
- A migration that changes a section's value or name advances its revision, preserves everything the earlier validator accepted, and never assumes the row exists.
- A row whose section the running binary does not register is kept and never served; only a migration renames, transforms, or deletes it.
- A section name names the household decision, is lowercase kebab-case, and is never reused for a different meaning.
- A value is a JSON object that holds the household's choices, not a copy of what Mina ships; exact decimals and dates are strings; every optional field has a documented meaning when absent.
- A stored choice to follow Mina's built-in behavior follows it as it changes; a setting that changes computed accounting results always has a fixed meaning.
- The API audit log records the request and response of an accepted replacement and only the metadata of a rejected one.

## Provider Configuration

- Provider configuration holds what one provider needs to reach its source and what someone chose there: tokens, connection identities, and mappings.
- It changes only when that configuration changes, as on connecting, repairing, mapping, or disconnecting. Routine work such as loading never writes it.
- Services own the contract: a provider declares one versioned document, loads it, and saves it. The provider layer implements the contract on the filesystem, and runtime gives each provider its own store.
- The contract reaches nothing else: a provider cannot read or change app config and cannot reload or restart Mina.
- Each provider has one file, `provider-<provider id>.json`, in the directory of the resolved config-file location, whether or not a config file exists there. No setting moves it.
- The file is readable and writable by its owner only and is replaced whole, by writing a temporary file beside it and renaming.
- A file that cannot be read, or whose version the running binary does not know, leaves that provider off with the reason shown and the file untouched. Mina never discards or rewrites it on its own.
- A host without a config-file location, or whose config directory cannot be written, leaves the provider unable to save; the provider says so before it creates anything at its source.
- Provider configuration is not part of the accounting database or its backups; it is backed up with the config directory.
- A one-shot local session reads and writes it as the server does. Demo mode never reads it.
- Provider configuration never appears in a settings read; the provider's own operations expose what a client may see and never return secrets.
- In the web UI app config is read-only, and a provider's Settings tab manages that provider's configuration through those operations; [web UI design](webui-design.md#status-and-settings) owns the screen.

## Layers

- Household config is a separate system in the accounting database, independent of startup settings.
- Appconfig owns loading, precedence, source-backed attribution, config-file discovery, and settings presentation metadata.
- Runtime resolves mode-specific defaults and their effective attribution, then composes one immutable settings snapshot at startup.
- Provider configuration is outside that snapshot: each provider owns its document through the provider-configuration contract.
- The settings service owns the application read use case and exposes service-shaped types.
- HTTP maps the service contract to the REST contract; it does not access appconfig or stores directly.
- The browser renders server-provided groups and fields without knowing concrete setting keys.

## Boundaries

- Server settings and browser-local preferences are separate systems.
- App config and provider configuration are separate systems: neither reads, overrides, or reloads the other.
- Appconfig is the only layer that interprets source configuration structure, discovery, or precedence.
- Runtime is the only layer that connects appconfig to the settings service.
- The settings service retains the immutable startup snapshot and has no filesystem or database behavior.
- Transport contracts define representation, not configuration behavior.

## Contracts

- A settings read is observational and returns the running process's resolved startup values, their effective sources, and the resolved config-file location.
- Values cross service and transport boundaries as canonical strings with typed presentation metadata.
- The resolved `auth_file` path is ordinary operational metadata; authentication-file contents and `MINA_API_KEY` never enter the settings snapshot.
