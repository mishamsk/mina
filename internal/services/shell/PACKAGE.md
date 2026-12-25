# github.com/mishamsk/mina/internal/services/shell

## Purpose

- Resolves household navigation, the root destination and the page roles, which map system links to household pages, against built-in and custom pages.
- Guards every page, role and navigation write so no role loses a page that serves it.

## Implicit Contracts

- The default marker follows shipped choices. A stored copy of the defaults freezes them. Hidden IDs compare as a set.
- Reads and writes share one lock so the choices remain stable while the page catalog is read. Writes check the revision before resolving proposed destinations and hold the lock through guarded replacement. Only submitted references must exist. Missing references produce notices and full validation warnings without repairing stored choices.
- The default menu lists built-in page IDs in display order. Those pages and custom pages are eligible, with titles from the pages catalog.
- The `roles` table gives each role a default built-in page. A detail role needs its URL scope. Any other role needs a page that opens without an entity from its address and, except `overview`, holds the role's editor without a scope binding. The page serving `transactions` must also stay listed in navigation and not hidden. A page may serve several roles. Adding a role is one row here plus, in `api/openapi.yaml`, its property in `PageRoles` and `PageRolesEffective` (`required` included) and the role descriptions of `PageRoles` and `replacePageRoles`, and `set_page_roles` in `api/client-surfaces.yaml`.
- `page-roles` stores only remapped roles; an omitted role follows its built-in page as currently stored. A role whose page is missing or cannot serve it reads Mina's default of its built-in page with a notice and a full validation warning, and the stored map is kept. A missing landing page falls back to the page serving `overview`, or to the page serving `transactions` when navigation hides the first.
- Role eligibility reads only a page's declared scope and editor from the pages service; whether a scoped page also uses its scope is page composition.
- One guard compares the stored state with the state a write would leave and rejects a role that is sound now and not after: page writes with 409, role and navigation writes with 400 naming the field. Default-page writes never consult it.
- Page `PUT` and `DELETE` run through this service: the pages service prepares the document outside the lock, then the guard and the pages service's store or delete run under it; their errors pass through unchanged.

## Boundaries

- Household config owns revisions and storage. Pages owns definitions, composition and their validation, and never calls back into the shell. Only the browser knows its last location.
