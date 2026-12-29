# github.com/mishamsk/mina/internal/apptest/runtime

## Purpose

- Verifies Mina behavior through the in-process generated REST client using isolated in-memory or test-owned file-backed accounting databases.

## Implicit Contracts

- Scenarios use `internal/apptest` fake time, schema allocation, REST-state waits, and controlled side-effect events; direct wall-clock waits, host-local time, random fixtures, and UUID fixtures are forbidden.
- Offline rotation exercises the runtime through the harness, checks file outcomes and reopens databases through normal startup for REST assertions.
- Household config scenarios register provider-related and provider-independent definitions through the harness.
- Page and shell scenarios use the harness's unreadable page fixture to exercise repair through REST.

## Boundaries

- Owns: REST and offline administration scenarios using `internal/apptest` composition.
- Does not own: reusable test harness machinery or store, service, router, and live database-catalog assertions.
