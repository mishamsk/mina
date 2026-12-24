# github.com/mishamsk/mina/internal/services/shell

## Purpose

- Resolves household navigation, the root destination and the page roles, which map system links to household pages, against built-in and custom pages.

## Implicit Contracts

- The default marker follows shipped choices. A stored copy of the defaults freezes them. Hidden IDs compare as a set.
- Reads and writes share one lock so the choices remain stable while the page catalog is read. Writes check the revision before resolving proposed destinations and hold the lock through guarded replacement. Only submitted references must exist. Missing references produce notices and full validation warnings without repairing stored choices.
- Page eligibility comes from stable native IDs plus custom summaries. The catalog supplies titles when available.
- The `roles` table is the closed role list: a role is named after its built-in page and needs either a URL scope or an unscoped editor on a page that opens without an entity from its address. Adding a role is one row plus its property in the two role schemas.
- `page-roles` stores only remapped roles; an omitted role follows its built-in page as currently stored. A role whose page is missing or cannot serve it reads Mina's default of its built-in page with a notice and a full validation warning, and the stored map is kept. A missing landing page falls back to Overview, or to the page serving `transactions` when Overview is hidden.
- Role eligibility reads only a page's declared scope and editor from the pages service; whether a scoped page also uses its scope is page composition.

## Boundaries

- Household config owns revisions and storage. Pages owns definitions, composition and deletion. Only the browser knows its last location.
