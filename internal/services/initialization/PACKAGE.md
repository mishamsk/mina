# github.com/mishamsk/mina/internal/services/initialization

## Purpose

- Decide whether a household needs setup and enforce one-time initialization.

## Implicit Contracts

- Setup and demo validation accept assigned ISO 3166-1 alpha-2 codes only. Some reserved codes still have region and numeric identifiers in `x/text`.
- The base-currency section establishes readiness. A partial pair is invalid. Publish both immutable codes after the atomic insert and notify runtime once.

## Boundaries

- Owns household readiness. REST owns route exemptions and runtime owns startup submission.
