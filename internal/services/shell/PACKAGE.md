# github.com/mishamsk/mina/internal/services/shell

## Purpose

- Resolves household navigation, the root destination and the page roles, which map system links to household pages, against built-in and custom pages.
- Guards every page and role write so no role loses a page that serves it.

## Implicit Contracts

- The default marker follows shipped choices. A stored copy of the defaults freezes them. Hidden destinations compare as a set.
- Reads and writes take the shared reference lease, then the exclusive shell lease wired by runtime, to keep choices, the page catalog and references stable. Writes check the revision before resolving proposed destinations and hold both leases through guarded replacement. Only submitted references must exist. Full validation takes no leases. Unusable destinations produce notices and full validation warnings without repairing stored choices.
- Navigation and landing share destinations. Roles follow remaps. Page links follow a sole role, or open the page itself when it serves none. A write accepts one whose page serves several, and reads give it a notice. Each name, entity and query input participates in identity. Navigation must list the plain Transactions role.
- Resolution loads a reference snapshot only when a choice names an entity. Reads check both choices against the same snapshot. A page's own URL scope requires an input, while widget inputs are optional.
- The `roles` table gives each role a default built-in page and is the one statement of what any page must hold to serve it. A detail role needs its URL scope. Any other role needs a page that opens without an entity from its address and, except `overview` and `review`, holds the role's editor without a scope binding. A page may serve several roles. Adding a role is one row here plus, in `api/openapi.yaml`, its property in `PageRoles` and `PageRolesEffective` (`required` included) and the role descriptions of `PageRoles` and `replacePageRoles`, `set_page_roles` in `api/client-surfaces.yaml`, and its route in `frontend/src/models/page-routes.ts`, without which its navigation entry warns of a missing page.
- `page-roles` stores only remapped roles; an omitted role follows its built-in page as currently stored. A role whose page is missing or cannot serve it reads Mina's default of its built-in page with a notice and a full validation warning, and the stored map is kept. An unusable landing falls back to the Overview role, or to Transactions when navigation hides the first.
- Role eligibility reads only a page's declared scope and editor from the pages service; whether a scoped page also uses its scope is page composition.
- One guard compares the stored state with the state a write would leave and rejects a role that is sound now and not after: page writes with 409, role writes with 400 naming the field. Navigation and landing writes never consult it.
- For page `PUT` and `DELETE`, the pages service prepares the document or looks up the built-in profile outside the leases. The guard and the pages service's store or delete run under them. Their errors pass through unchanged.

## Boundaries

- Household config owns revisions and storage. Pages owns definitions, composition and their validation, and never calls back into the shell. Only the browser knows its last location.
