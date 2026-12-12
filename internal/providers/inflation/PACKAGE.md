# github.com/mishamsk/mina/internal/providers/inflation

## Purpose

- Groups concrete price-index provider packages.

## Implicit Contracts

- No implicit contracts.

## Boundaries

- Does not own: the provider contract, load-window planning, observation persistence, or runtime composition; these belong to `internal/services/inflationloading`, `internal/services/inflation`, and `internal/runtime`.
