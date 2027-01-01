# frontend/src/features/plaid

## Purpose

- Owns the Plaid tab of Settings: connections, sign-ins, mappings, and the start of loads.

## Implicit Contracts

- The tab reads the [shared status](../provider-status/PACKAGE.md) on entry and after each of its actions, which run one at a time. An action's error stands in the block or dialog it was started from until the person's next action.
- Connect and Repair open the browser tab in the click itself, none while another action runs, and send it to Plaid's page once the start answers, because a browser blocks a tab opened after a wait. That tab loses its link to Mina first, and closes when the start fails.
- The sign-in address is used once and kept nowhere. A waiting sign-in is drawn from the status, so it survives a reload, and is checked once each time the browser returns to the tab.
- The errors of sign-in checks and answers stand in the head, one for each sign-in and apart from the sign-ins listed, because a failed check can take its sign-in off the list and nothing tells its error again. One goes when a later check or answer of its sign-in works, when the person dismisses it, or with the tab.
- A mapping editor holds its draft while it lends its place to the [accounts](../accounts/PACKAGE.md) creation panel, which answers with the account to choose.
- The first-day field shows what a person typed, else the day of an unchanged mapping, else the suggested day. Only a typed day counts as a change to protect.
- In demo every action but mapping is shown as unavailable. Without both keys the tab shows no host settings and no actions.

## Boundaries

- Owns: presentation and actions of Plaid's provider state.
- Does not own: tab navigation (`settings`), setting rows, first loading and retry (`setting-fields`), following a load (`report-loads`), or provider semantics ([Plaid](../../../../docs/plaid.md)).
