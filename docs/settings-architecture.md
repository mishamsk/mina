# Settings Architecture

## Where a Setting Lives

Picture a read-only replica: a second Mina serving the same accounting database for reading only. Mina has no such mode; the picture is the test.

- **Household config** lives in the accounting database: the accounting data does not make sense without it, or every read-only replica should share it.
- **Host config** lives in the config file, environment, and flags: secrets, provider details, schedules, and other configuration that makes sense only for the primary, writing copy, plus what each instance sets for itself, such as its database location and listener.
- **Browser-local preferences** live in the browser: they change only how one browser looks or behaves, and an agent, the CLI, or the same person on another device may rightly see something else.
- No setting lives in two places, and no place overrides another.
- Secrets never enter the accounting database; provider credentials and tokens stay on the host like every other secret.
- A feature may span places: the choice that the data or every replica depends on is household config; the credentials, provider details, and schedule that serve it are host config. A host without its part leaves the feature unavailable and the household's choice in place.
- A browser may choose among household choices; it never holds the only copy of something a person or agent authored, drafts excepted.

Examples:

- Base currency and inflation country are household config. They define the unit of stored equivalents and the country used for inflation adjustment.
- Pages, navigation, and the default page: household config; an agent authors them and every replica should show the same ones.
- API keys, provider credentials and tokens, the database encryption key: host config; they are secrets.
- Provider endpoints, load, backup, and compaction schedules, retention, and whether automatic work runs: host config; only the writing copy acts on them.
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
- Discovery and reads are available through REST, CLI and MCP. Writable sections support guarded replacement with immediate effect. Initialization writes the base currency and inflation country once, and both are read-only afterwards.
- The generic replace handles only a section it can validate and commit by itself; a change that must be checked against, or applied together with, other stored data goes through an operation its feature owns.
- A replacement quotes the revision it read; a stale revision fails. A replacement whose normalized bytes equal the stored bytes keeps the revision; any other advances it.
- Before requests begin, runtime inserts missing registered defaults except for sections required at initialization. A new household receives those values together when setup succeeds. Initialization inputs from a command or environment never override stored choices.
- A section's default has one meaning: the behavior Mina had before the section existed. Its format follows the section's current format.
- After migrations, every stored value of a registered section is accepted by its current validator and means what it meant when written; a change that cannot keep that true ships a numbered migration.
- A migration that changes a section's value or name advances its revision, preserves everything the earlier validator accepted, and never assumes the row exists.
- A row whose section the running binary does not register is kept and never served; only a migration renames, transforms, or deletes it.
- A section name names the household decision, is lowercase kebab-case, and is never reused for a different meaning.
- A value is a JSON object that holds the household's choices, not a copy of what Mina ships; exact decimals and dates are strings; every optional field has a documented meaning when absent.
- A stored choice to follow Mina's built-in behavior follows it as it changes; a setting that changes computed accounting results always has a fixed meaning.
- The API audit log records the request and response of an accepted replacement and only the metadata of a rejected one.

## Layers

- Household config is a separate system in the accounting database, independent of startup settings.
- Appconfig owns loading, precedence, source-backed attribution, config-file discovery, and settings presentation metadata.
- Runtime resolves mode-specific defaults and their effective attribution, then composes one immutable settings snapshot at startup.
- The settings service owns the application read use case and exposes service-shaped types.
- HTTP maps the service contract to the REST contract; it does not access appconfig or stores directly.
- The browser renders server-provided groups and fields without knowing concrete setting keys.

## Boundaries

- Server settings and browser-local preferences are separate systems.
- Appconfig is the only layer that interprets source configuration structure, discovery, or precedence.
- Runtime is the only layer that connects appconfig to the settings service.
- The settings service retains the immutable startup snapshot and has no filesystem or database behavior.
- Transport contracts define representation, not configuration behavior.

## Contracts

- A settings read is observational and returns the running process's resolved startup values, their effective sources, and the resolved config-file location.
- Values cross service and transport boundaries as canonical strings with typed presentation metadata.
- The resolved `auth_file` path is ordinary operational metadata; authentication-file contents and `MINA_API_KEY` never enter the settings snapshot.
