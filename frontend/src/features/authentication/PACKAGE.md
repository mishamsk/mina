# frontend/src/features/authentication

## Purpose

- Renders login and household setup before the shell opens.

## Implicit Contracts

- Read credentials from native form controls, clear the password immediately after dispatch, and never retain credentials in component state or browser storage.
- Show missing values inline on blur without moving focus. Submit focuses the first missing field. A rejected login remains inline, clears the password, and returns focus to it.
- Disable the form while a login request is pending so one submission owns its result.

- Preserve text and selection during edits. Uppercase both codes on submission and keep the inputs read-only while it runs. Associate field-specific service errors with their inputs and focus the rejected field. Reserve the shared alert for general failures.

## Boundaries

- Owns: login and setup presentation, validation, and submission feedback.
- Does not own: authentication status, session and cookie lifecycle, shell gating, or browser persistence.
