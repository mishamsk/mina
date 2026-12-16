# github.com/mishamsk/mina/internal/services/initialization

## Purpose

- Decide whether a household needs setup and enforce one-time initialization.

## Implicit Contracts

- Every schema is ready without stored initialization state. Startup and request dispatch share this decision.

## Boundaries

- Owns household readiness. REST owns route exemptions and runtime owns startup submission.
