# github.com/mishamsk/mina/internal/services/shell

## Purpose

- Resolves household navigation and the root destination against standalone and custom pages.

## Implicit Contracts

- The default marker follows shipped choices. A stored copy of the defaults freezes them. Hidden IDs compare as a set.
- Reads and writes share one lock so the choices remain stable while the page catalog is read. Writes check the revision before resolving proposed destinations and hold the lock through guarded replacement. Only submitted references must exist. Missing references produce notices and full validation warnings without repairing stored choices.
- Page eligibility comes from stable native IDs plus custom summaries. The catalog supplies titles when available.

## Boundaries

- Household config owns revisions and storage. Pages owns definitions and deletion. Only the browser knows its last location.
