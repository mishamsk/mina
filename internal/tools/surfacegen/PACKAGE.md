# github.com/mishamsk/mina/internal/tools/surfacegen

## Purpose

- Validates OpenAPI client-surface decisions and generates the CLI and MCP operation catalogs.

## Implicit Contracts

- Generated surfaces preserve supported path, query, and header parameters; required conditional-write headers remain explicit caller inputs.
- The `putPage` MCP input leaves each widget configuration, including its form alternatives, open to unknown keys so they reach REST, whose page decoder names the indexed field; every named property and constraint stays advertised.

## Boundaries

- Owns: build-time client-surface contract validation and deterministic catalog generation.
- Does not own: REST behavior, runtime composition, CLI session execution, or MCP protocol behavior.
