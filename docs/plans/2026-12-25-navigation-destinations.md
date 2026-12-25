# Plan: Menus, palette, landing and last visit open role and page destinations (mina#1nce, M14.4)

## Goal

Last step of M14 in the pages program, on the [lego pages design](2026-12-23-lego-pages.md), after [role addresses](2026-12-25-role-addresses.md) (mina#qwr4) and [exact page addresses](2026-12-25-exact-page-addresses.md) (mina#5m5t). Navigation, the palette's page commands and the landing still name pages by id, so a remapped role needs a navigation write and an entity page cannot be listed at all.

After this step a navigation item is a destination: a role, which follows whichever page serves it, or a page that serves no role, each with the fixed parts its address takes, an entity and query inputs. Order, hiding, the active item, the palette and the landing all work on destinations. The last visit stays an address and learns which page it showed.

The work is in two task groups: [group A](#group-a-the-destination-model) gives the backend the destination model and its contract, and [group B](#group-b-the-browser-uses-destinations) makes the browser use it. It is one plan and one step.

## What changes on screen

- The default menu looks the same. Each of its eight entries now follows its role, so remapping a role changes where the entry leads with no navigation change.
- A household can list an entity page with its entity fixed, such as one account, and list one role several times for different entities. Such an entry is named after its entity.
- An entry that cannot open keeps its place as a warning that says why in words, with no id: its page or entity is gone, its page now serves several roles, or its page now needs an input the entry does not carry. Today a missing page prints its id.
- The active entry follows the page and entity on screen, so an exact `/pages/<id>` address lights the entry of the role its page serves. On an entity page with no entry of its own, its list's entry is active, as today.
- The palette offers a page command for every listed destination, and for every unlisted role and unlisted page that opens without an entity, unless hidden.
- The landing can be a role, a page with its inputs, or the last visit. The last visit restores exact `/pages/<id>` addresses of built-in pages too, and drops list parameters that belonged to another page.

## Constraints

- Owner decisions; do not reopen them.
  - r:qezy.r1: navigation links to role addresses, and to an exact `/pages/<id>` only for a page that serves no role. Any page reachable at a fixed address may be listed, an entity page with its entity fixed included. No blanket entries such as "all account pages". Entity search in the palette is separate and unchanged.
  - r:rkqe.r1 (4.1): a landing is a destination and may follow a role. The existing fallbacks stay: Overview, then Transactions when Overview is hidden; a chosen destination cannot be hidden. A last visit is kept as the address visited, and its list parameters are dropped when that address now resolves to another page.
  - r:kvpr.r1: fifteen roles, and role keys stay.
  - r:phq2.r1 and audit M8: the browser shows no page id, role key, backend notice text or raw JSON.
  - r:ewsc.r1 (E1): no "Manage" commands.
  - r:vr75.r1: Status and Settings stay fixed below the menu and are never destinations.
  - Audit S10: no id is derived from a title, and no eligible set is a list of names. S16: an unset landing follows the Overview role.
- No users until the pages roadmap ends: the `navigation` and `default-page` sections and the saved last visit change shape in place. No migration, no reader for the old shapes, no test for them. A database that stored either section in the old shape is not supported.
- No rule keyed by a page id or a pathname, no text derived from an id, no temporal comments, no second path beside the one a rule replaces.
- Generated code comes only from `just openapi` and `just frontend-openapi`.
- Package docs go through the `write-package-docs` skill. `docs/architecture.md`, `VISION.md` and `SCOPE.md` are not edited.

### Follow-ups this step settles

- **mina#b3ak** is carried whole: its two scenarios become app tests under [Tests](#tests).
- **mina#x9x0** is closed by this step. Two of its asks are carried in the rewritten `TestShellChoices`: a landing write naming a missing page answers 400 at its field with the landing's value and revision unchanged and a rejected audit outcome; and a navigation reset is checked accepted and rejected, the rejected one for a stale revision with navigation unchanged, with `deleteNavigation` counted among the audit outcomes. Three asks are not built: a second JSON document after a valid body and a `DELETE` that carries JSON are malformed requests the transport refuses before the shell service sees them, and a race of two real concurrent requests tests one mutex in a single-process, household-scale service.
- **mina#mnd5** is folded. In `Validate` in `internal/services/dbvalidation/dbvalidation.go`, the shell findings are followed by the three lines that follow the page findings: when the findings hold an error they are sorted and returned before classification, and warnings alone go on. In `internal/services/householdconfig/PACKAGE.md`, the sentence "Full validation reports a stored value only when the current validator rejects it" gains its other half: the shell service separately warns about a destination that cannot open in a value that is structurally valid. No test: no write can store a hidden landing.

### Confirm these shapes

Confirm each before writing code; if one is missing or materially different, stop and report to the PR owner.

- **[Role addresses](2026-12-25-role-addresses.md) (mina#qwr4):**
  - `frontend/src/models/page-routes.ts` holds one row per role with its address, how its entity is read and its list role, and builds an address from a role and an entity.
  - The resolver in `frontend/src/store/page-instance.ts` returns the page read, entity, key and matched row of any address, its module is the only reader of the published roles, and one pure function beside the route table reads an entity from a value.
  - The widget host returns the address owner's parameters for a definition and `features/page-scope` the URL inputs it declares.
  - The saved last visit is a canonical row's role and entity, or an exact page id, plus the query pairs under the keys of those two lists, held as one list and written when the showing page's definition is read. It holds no page read, and `restore` in `frontend/src/pages/landing.tsx` accepts a page visit for a custom page only and builds its address with `pagePath`.
  - Nothing beside `pageAddress` builds an exact address from a page id: `exactPagePath` is the route pattern only.
  - An id is read by value: `readEntity` takes `007` as 7, in a path and in a query key.
- **[Exact page addresses](2026-12-25-exact-page-addresses.md) (mina#5m5t):** `/pages/<id>` renders every page, and the session Transactions search holds the address owner's parameters only, remembered at the `transactions` role's address.
- **M13 part 4 ([previews, one read](2026-12-25-previews-one-read.md)):** `features/ledger` has one function that says whether the shared lookups know an entity, a group included, and `ScopeTitle` names an entity from them without printing an id. The function is `scopeEntity` in `scope-title.tsx`, which the feature's index does not export yet; a deleted entity is not known to it.
- **On the branch today:** `internal/services/shell` resolves navigation, landing and roles under one lock; `pages.Profile` carries a page's declared scope and editor; `References.check` in `internal/services/pages/references.go` resolves a fixed leaf by id and a group by path at or under.

### Files

- Group A:
  - `internal/services/shell/` (`shell.go`, `roles.go`, `PACKAGE.md`), `internal/services/pages/` (`profile.go`, `references.go` or `pages.go` for one exported check, `PACKAGE.md`).
  - `internal/services/dbvalidation/dbvalidation.go` and `internal/services/householdconfig/PACKAGE.md` for mina#mnd5, `internal/runtime/app.go` for one startup message.
  - `api/openapi.yaml`, `api/client-surfaces.yaml`, `internal/httpapi/strict_shell.go` and generated code.
  - `internal/apptest/runtime/` (`shell_test.go`, `page_roles_test.go`, `household_config_test.go` where it writes these sections), and the script fixtures that write them, `cmd/mina/testdata/script/mina_shell.txt` and `mina_mcp.txt`.
- Group B:
  - `frontend/src/features/app-shell/` (`shell-context.ts`, one new destinations module, `app-shell.tsx`, `index.ts`), `frontend/src/features/command-palette/command-palette.tsx`, `frontend/src/store/page-instance.ts` and `frontend/src/models/page-routes.ts` for one function each, `frontend/src/features/ledger/index.ts` for one export.
  - `frontend/src/pages/landing.tsx`, `frontend/src/services/indexeddb/` for the visit's shape.
  - Browser specs under `frontend/tests/e2e/` that write navigation or landing: `navigation.spec.ts`, `custom-pages.spec.ts` and any other that does.
- Do not change: the route table's rows, the resolver's rules, the page-roles section and its contract beyond the sentence under [Docs](#docs), `PageSummary` and `GET /api/pages`, entity search in the palette, the featured-balances strip, Status and Settings.

### Docs

- `docs/webui-design.md`:
  - Layout & Structure, the navigation bullet: "The household can replace the whole list with page links…" becomes destinations and separators, with what a destination is. "The page serving the `transactions` role must stay listed in navigation and not hidden." becomes: navigation must list the Transactions role. "A deleted page leaves an inline error in place of its link." becomes the [warning entry](#an-item-that-cannot-open). One sentence states the [active item](#the-active-item).
  - The bullet on omitting and hiding becomes the [palette rule](#palette-page-commands), and "Both menus use the page's configured title" gains the entity's name for an entity destination.
  - The root-path bullet states the [landing](#the-root-path): unset follows the Overview role, a destination resolves as a menu item does, and the fallbacks.
  - Command palette: "Page commands come first, sorted by configured name." names the destinations that have a command.
  - Shareable state: "Returning to the last location opens the underlying page with overlays closed." gains what goes with it and the remapped-page rule.
- `docs/frontend-architecture.md`, Browser storage: the return-location sentence states [the last visit](#the-last-visit).
- `api/openapi.yaml`: the schemas and operation descriptions under [the contract](#the-contract). `api/client-surfaces.yaml`: the `set-navigation` and `set-default-page` texts and examples.
- Every copy of the rule that the page serving the `transactions` role stays listed takes the new rule or goes: the `replaceNavigation` summary, the page-roles operation description and the `PageRoles` schema in `api/openapi.yaml`; `set-navigation` and `set-page-roles` in `api/client-surfaces.yaml`; the navigation bullet of `docs/webui-design.md`; and `internal/services/shell/PACKAGE.md`.
- Package docs: `internal/services/shell`, `internal/services/pages`, `internal/services/householdconfig`, `internal/runtime` if it states these sections' shapes, `frontend/src/features/app-shell`, `frontend/src/features/command-palette`, `frontend/src/pages`, `frontend/src/services/indexeddb`.
- `PROJECT_STATE.md`: its navigation and landing sentence says destinations, roles or pages with fixed inputs.

### Tests

- Follow `docs/TESTING.md`, `docs/BACKEND-TESTING.md` and `docs/FRONTEND-TESTING.md`. Go app tests carry the contract and every rejection; nothing for injected, delayed or unrealistic failures; no browser test per rule.
- Go app tests, in `internal/apptest/runtime/`:
  - `TestShellChoices` in `shell_test.go` is rewritten on destinations: the stock read (fifteen built-in pages with their address inputs, the default order as eight role destinations, landing unset and effective on the Overview role), one accepted navigation with a role item fixed to an account, a page item and a hidden destination, one row per rejection under [writes](#writes), an accepted and a rejected landing, the two mina#x9x0 asks under [follow-ups](#follow-ups-this-step-settles), and the audit outcomes it asserts today with `deleteNavigation` added.
  - One read-time scenario in the same test: list a custom page and choose it as the landing, then give that page a Tag URL scope. The item and the landing each get a notice at their field, the effective landing is the Overview role destination, and both stored values and revisions are unchanged.
  - mina#b3ak, first scenario, in `page_roles_test.go`: map `overview` to a custom page, give the built-in Overview a Tag URL scope, then `PUT` an empty map and `DELETE` on `/api/shell/page-roles`. Each answers 400 for `value.overview`, and the stored map and revision are unchanged.
  - mina#b3ak, second scenario, in `shell_test.go`: map `overview` to `custom_notes`, choose another custom page as the landing, delete that page. `default_page.effective` is the Overview role destination and its notice stays. Then hide the Overview role destination: the effective landing is the Transactions role destination.
  - The two rows in `page_roles_test.go` that expect a navigation write to be refused because a page "serves the transactions role" take the new rule and its message.
- One new browser journey, in `frontend/tests/e2e/navigation.spec.ts`: save a navigation that lists the Account role with one account as its `entity` beside the default roles. The entry is named after the account, opens its page and is active there, and the Accounts entry is active on another account. Map the `account` role to a custom page and reload: the same entry opens the custom page with no navigation write.
- Existing specs that write navigation or landing take the new shapes, and the one that expects "Missing page: <id>" takes the warning's words. Name each changed assertion and its rule in the final report.

### Size

About 1,050 handwritten lines new or rewritten, generated code excluded: about 650 in group A and 400 in group B. The issue says about 800 and calls it M14's least certain estimate; group A's share counts its Go tests, the contract text and the browser's move onto the new shapes.

| Group A | Lines |
| --- | --- |
| Destination types, checks, resolution, notices and the landing in `internal/services/shell` | 250 |
| `pages` profile and reference check, validation, startup message, REST mapping | 90 |
| `api/openapi.yaml` and `api/client-surfaces.yaml` | 80 |
| App tests and script fixtures | 150 |
| The browser's move onto the new shapes | 80 |

If group A heads past about 750 lines or group B past about 500, stop and tell the PR owner.

## Decisions

Design calls made in this plan, for the PR owner to copy into the pull request.

- **One plan in two task groups, split at the contract.** Group A ends with the tree green and the browser drawing destinations by address alone; group B adds every browser rule. Reason: the estimate is the least certain in M14, and the contract can be reviewed before the menu is rebuilt.
- **A destination holds the parts of its address: `entity` for the id in a leaf role's path, and `inputs` for its query keys**, the five standard ones, `account`, `category`, `tag` and `member` as ids and `prefix` as a path. Reason: mina#qwr4 keeps a path's entity and a query input of the same kind as two things, and r:qezy.r1 lets navigation list any page reachable at a fixed address; one object for both could not name `/accounts/7?account=8`. A group role's entity is its `prefix`, a query key already, so only leaf roles take `entity`.
- **The plain Transactions role destination must be listed.** One that carries inputs does not count. Reason: an entry with inputs can stop opening when its entity is deleted, and "listed and not hidden" must hold whatever happens to entities.
- **A destination whose page now requires an input it does not carry cannot open**, the fourth reason beside the issue's three. A page write can give a listed page a URL scope, and nothing rewrites navigation. Reason: refusing that page write would be a new guard between two sections; a warning in place is the rule the issue already has for a destination that stopped working.
- **The active item is matched on the page instance, not on the path.** The issue's rule is "the destination that matches the showing page and its entity". Reason: an exact address the last visit restores must still light the entry of the role its page serves, which a path test cannot do. The cost: when one page serves two listed roles, both entries are active at either address, and a plain entry stays active beside one that fixes more inputs of the same page.
- **A page item is accepted when its page currently serves a role.** It is stored as written and opens the role's address while the page serves exactly one. Reason: the issue resolves items when drawn and lets no write rewrite navigation, so refusing at write time would be a second rule that the next remap breaks.
- **"Navigation lists the Transactions role" is a rule of the navigation write**, and the role guard's `listed` requirement goes. Reason: a role destination follows the role, so no page write or remap can unlist it, and no navigation write can strand a role any more.
- **The landing document is a destination or `{"kind":"last"}`**, in place of `{"target": …}`. Reason: one shape, as the issue asks, and no field that is sometimes a word and sometimes an object.
- **A destination's entity is checked on write through the pages service's own reference check**: `entity` by its role's kind and an id input by its key's kind. A `prefix` is checked only as the destination's own entity, where the role or the page's scope gives its kind. Reason: services validate referenced ids before a write, and a fixed scope already has one check.
- **The backend resolves a destination for writes, notices and the landing fallback; the browser resolves it to draw the menu.** Both state one rule, and the browser reads no notice. Reason: the browser must name the entity from its own lookups and compose its own words (M8), and the server must answer the landing without a browser.
- **The shell read's page list takes its own schema with `address_inputs`, and lists all fifteen built-in pages.** `PageSummary` and `GET /api/pages` stay as they are. The browser reads a page's required input and, for a remapped last visit, its keys. Reason: the issue asks the shell read for the inputs a page needs, widget-owned included, and the list is the one source of titles; the pages list has no reader for them.
- **Warning words** are the four sentences under [an item that cannot open](#an-item-that-cannot-open). Reason: the issue asks for words composed in the browser that say why and name what can still be named.
- **An entity item shows its page's title until the shared lookups load**, and turns into a warning only once they have loaded without the entity. Reason: a slow lookup must not flash a warning, and an id is never text.
- **Two items that still read alike after full names stay alike.** Reason: that takes one entity listed twice, on two pages; a third naming rule for it is not worth a line.
- **An entity role's icon is its list role's**, through the route table's column. Reason: no second icon list.
- **mina#x9x0 is closed with two asks carried and three declined, and mina#mnd5 is folded**, as [above](#follow-ups-this-step-settles).
- **A role that falls back to Mina's default view gets nothing of its own here.** It is titled and described by its built-in page's entry like any other role. Reason: the guards refuse every write that would leave a role without a page, so no household reaches that state through Mina.

## The contract

### Destinations

- A destination holds the parts of one address. It is one of:
  - `{"kind": "role", "role": "<role>"}`: the role's canonical address, whichever page serves it.
  - `{"kind": "page", "page_id": "<id>"}`: the page's exact address, `/pages/<id>`.
- It may carry:
  - `entity`, a positive integer id: the path segment of a leaf role's address. Only a destination for the `account`, `category`, `tag` or `member` role takes it.
  - `inputs`, the address's query keys: an object with any of `account`, `category`, `tag`, `member` (positive integer ids) and `prefix` (a group path). An empty `inputs` is stored as none.
- Required, and a write without one is rejected at that field of the item:
  - a leaf role needs `entity`;
  - a group role needs `inputs.prefix`, which is its entity;
  - a page whose own scope comes from the address needs that scope's key in `inputs`.
- Every other input is optional: it fills a widget's own URL input. Without it that widget shows its missing-input notice, as at any address. So remapping a role never makes a listed item unusable.
- `{"kind": "role", "role": "account", "entity": 7, "inputs": {"account": 8}}` is `/accounts/7?account=8`: the page shows account 7, and a widget that reads its own `account` input shows account 8.
- A destination's entity is the one its address is about: a leaf role's `entity`, a group role's `prefix`, or the input a page's own scope reads. A destination without one has no entity, whatever optional inputs it carries.
- Two destinations are the same when their kind, their role or page id, their `entity` and their `inputs` are the same. One role may be listed more than once for different entities.
- There is no blanket destination: an entity role without its entity is rejected.

### Navigation

- `order` is a list of items: a destination, or `{"kind": "separator"}` with an optional `label`.
- `hidden` is a list of destinations. It compares as a set and is stored in one canonical order.
- No destination appears twice across `order` and `hidden`.
- `order` must hold the plain `transactions` role destination, the one with no inputs. A write without it is rejected at `value.order`. Since no destination is in both lists, it cannot be hidden. Others that carry inputs may be listed beside it.
- The default navigation is the eight roles that open without an entity, as role destinations in today's order with the "Reference" separator where it is today, nothing hidden.

```json
{
  "order": [
    {"kind": "role", "role": "overview"},
    {"kind": "role", "role": "transactions"},
    {"kind": "role", "role": "account", "entity": 7},
    {"kind": "separator", "label": "Reference"},
    {"kind": "role", "role": "accounts"},
    {"kind": "page", "page_id": "custom_review", "inputs": {"tag": 12}}
  ],
  "hidden": [{"kind": "role", "role": "templates"}],
  "show_featured_balances": true
}
```

### Landing

- The `default-page` value is the default marker, `{"kind": "last"}`, or a destination.
- `default_page.effective` is `{"kind": "last"}` or the destination the root opens: the Overview role destination when unset.

### The page list

- `pages` in `GET /api/shell` comes from the pages catalog: every built-in page, the seven detail templates included, then custom pages, each with `id`, `title`, `source` and `address_inputs`. The items take their own schema, `ShellPage`; `PageSummary` and `GET /api/pages` do not change.
- `address_inputs` lists the URL inputs the page's definition declares, each `{"key", "entity_kind", "scope_kind", "required"}`: `required` is true for the page's own URL scope and false for a widget's own input; one entry per key, the required one winning; an empty list when the page declares none.
- `pages.Profile` gains the widget-owned inputs beside the scope it already carries, filled where it is built in `profile.go`.
- The `menu` list of built-in ids in `defaults()` goes: nothing is eligible by name.

## Rules this step lands

### Group A: the backend

#### Writes

- A navigation or landing write is rejected, with 400 naming the item's field, when:
  - an item's `kind` is not one this section takes, or carries a field of another kind;
  - a role is not one of the fifteen, or a page id names no page;
  - a required `entity` or input is missing, or `entity` is on a destination that is not a leaf role's;
  - `entity` names no entity of its role's kind, an id input names no entity of its key's kind, or the destination's own `prefix` has no entity at or under it;
  - a destination repeats in `order` and `hidden`;
  - `order` lacks the plain `transactions` role destination;
  - the landing destination is in `hidden`, whichever of the two is being written. An unset landing is the Overview role destination for this test, as Overview cannot be hidden on reset today.
- Only submitted references must exist. A page item whose page serves a role is accepted.
- Entity inputs are checked by the pages service, which exports one method for it: it reads references once and hands its caller a check for a fixed scope, `References.check` underneath, and holds the shared reference lease for the caller's duration when the service has one, as `Store` holds it for a page write. The shell runs a write that names an entity inside it, through its commit, and resolves a read's entities through it. A navigation without an entity input never calls it.
- No role, page or navigation write rewrites a stored destination.
- The role guard keeps its rules for page and role writes. Its `listed` requirement, the navigation argument of `lacks`, the clause in `needs` and the `stranded` check in `SetNavigation` go.

#### Reads

- A destination cannot open when its page is gone, when its page serves several roles, when its page now requires an input it does not carry, or when its `entity`, an id input or its own `prefix` no longer resolves. A page serves a role when the role's effective read is that page's stored definition.
- Required inputs are asked of the page as it is now, on every read: a page write may give a listed page a URL scope, and no write rewrites a destination.
- Each such destination in `order`, `hidden` or the landing gets a notice at its field. Notices are for agents; the browser reads none.
- The effective landing: the configured destination when it can open; otherwise the Overview role destination, or the Transactions role destination when navigation hides the first. The saved choice and its notice stay.
- Full validation reports the same notices as warnings and a hidden landing as an error, and stops after the shell findings when they hold an error.
- The startup message for a shell warning says "unusable destination" in place of "unusable page reference".

### Group B: the browser

#### One resolver

- One module in `frontend/src/features/app-shell` turns a destination into what a link needs, or into why it cannot open. The menu, the palette and the landing all call it; `pagePath`, `pageDestination` and the icon map keyed by page id go.
- A role destination opens the role's address, built by the route table from the role and its entity, with its `inputs` as query keys.
- A page destination is resolved when it is drawn:
  - While its page serves no role it opens `/pages/<id>` with its inputs as query keys. One function beside `pageAddress` in `frontend/src/models/page-routes.ts` builds that address from `exactPagePath`, and nothing else spells it.
  - While its page serves exactly one role it opens that role's address. The input its page's own scope reads becomes the role's entity, in the path for a leaf role, and the other inputs stay query keys.
  - While its page serves several roles it cannot open. Mina never picks one.
- A page serves a role when `page_roles.effective` names it for that role with no `view`. One function beside the resolver in `frontend/src/store/page-instance.ts` answers which roles a page serves, from the roles published there; the module reads no other copy of the role map.
- Two items that resolve to one address are both drawn, each with its own place and hidden state.
- Titles come from the shell read's page list, the one source of a page's title: the page serving the role for a role destination, the page itself for a page destination. A stored title is shown as typed, as today.
- A destination with an entity is labelled with that entity's name from the shared lookups, the name `ScopeTitle` shows: in full, as its path, where two listed items would otherwise read alike, and never an id. Until the lookups load it shows its page's title. A destination without an entity is labelled with its page's title, whatever optional inputs it carries. The menu starts the lookups' load only when a listed destination or the landing names an entity.
- Icons and palette keywords come from the role: the icon map and `pageAliases` are keyed by role, an entity role takes its list role's icon through the route table, and a page destination that opens `/pages/<id>` takes the generic icon and no keywords.
- A destination that opens the `transactions` role's address carries the session Transactions search, whichever page serves the role.

#### An item that cannot open

- It keeps its place in the menu as the warning entry a missing page shows today: not a link, in the same frame, and as the warning icon with a tooltip on the collapsed rail.
- Its words are composed in the browser:
  - Its page is gone: "A page listed here no longer exists."
  - Its page serves several roles: "<page title> serves several roles. Navigation must name one."
  - Its page now requires an input it does not carry, by the page's `address_inputs`: "<page title> now needs a <kind>. Navigation must name one.", with "group" added for a path.
  - Its entity or an id input is gone: "<Kind> <name> no longer exists." when the lookups still hold the name, otherwise "<A kind> listed here no longer exists.", with the kind words `features/page-scope` holds and "group" for a path.
- It shows no page id, role key, backend notice text or raw JSON, and it has no palette command.
- An entity counts as gone only once the shared lookups have loaded without it.

#### The active item

- An item is active when its address shows the page instance on screen, by the resolver's key of page id, view and entity, and the address on screen carries each query key of the item's address. Every such item is active.
- The query keys compared are the ones the destination's `inputs` put there, never the session Transactions search, and an id compares by value through `readEntity`, so `?tag=007` carries `tag=7`.
- So an exact `/pages/<id>` address lights the item of the role its page serves, two listed roles served by one page are both active at either address, and a plain item is active beside one that fixes more inputs of the same page where the address carries those inputs.
- When none is active and the address on screen is an entity row of the route table, the plain role destination for that row's list role is active.
- The menu marks the active item itself with `aria-current`; it does not use the router's prefix match.

#### Palette page commands

- A page command exists for:
  - every listed destination that can open and is not hidden;
  - every role that opens without an entity and is not listed, unless hidden;
  - every page that serves no role, has no required input and is not listed, unless hidden.
- "Listed" and "hidden" compare destinations, so a role listed only with an input still has its plain command.
- A page that needs an entity has a command only where a listed destination fixes one.
- Commands keep their group and their order by title. Entity search, Status and Settings are unchanged.

#### The root path

- `Landing` in `frontend/src/pages/landing.tsx` reads `default_page.effective`: `last` restores the last visit, and a destination opens the address the resolver gives.
- A destination the resolver cannot open, and a failed shell read, open the Overview address, as today.
- `last` may restore a hidden destination's address, and opens the Overview address when there is nothing to restore.

#### The last visit

- A visit is kept as the address visited and is never turned into a destination. An exact `/pages/<id>` visit stays exact when its page later comes to serve a role.
- It is saved for every canonical address with a valid entity, for `/pages/<id>` of every page, and for Status and Settings.
- With the address go the URL inputs the showing page declares and the address owner's parameters, kept as two lists, and the page read that showed, its id and view. Nothing else is kept, so overlays stay out. The one list the visit holds today becomes those two, which is what lets a restore drop one and keep the other.
- An exact visit restores to the exact address, built by the function beside `pageAddress` and never through the destination resolver, for any page the shell read lists: the custom-page test in `restore` goes.
- Restoring:
  - A `/pages/<id>` whose page the shell read no longer lists opens the Overview address.
  - When the saved address now resolves to another page read than the one saved, a role remapped in between, the address owner's parameters are dropped, and of the saved inputs only those the page now showing declares are restored, by its `address_inputs` in the shell read. The address itself stays, a canonical path's entity included. Two primaries may both own a `q`, so the test is the page, not a parameter's name.
  - Otherwise the path, the inputs and the parameters are restored.

## Success Criteria

- [ ] A navigation or landing write is accepted or rejected exactly as [the contract](#the-contract) and [writes](#writes) say, and the stock read is the default above.
- [ ] Remapping any role, `transactions` included, needs no navigation write, and no role, page or navigation write changes a stored destination.
- [ ] `internal/services/shell` holds no list of page ids, and `roles.go` reads navigation for no role.
- [ ] The menu, the palette and the landing read destinations through one resolver; `grep` finds no `pagePath`, `pageDestination` or `page.id === "transactions"` under `frontend/src`.
- [ ] No menu entry, warning or palette command prints a page id, a role key or notice text.
- [ ] The last visit restores as [above](#the-last-visit), an exact address of a built-in page included.
- [ ] Both mina#b3ak scenarios pass as app tests.
- [ ] Docs and package docs state the new rules within the [doc boundaries](#docs).
- [ ] These pass, each recipe run as its own command: `just frontend-fmt`, `just prose-fmt`, `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.

## Tasks

### Group A: the destination model

#### Task A1: Navigation and landing store destinations

Land [the contract](#the-contract) and [group A's rules](#group-a-the-backend) in one commit, so the contract never accepts what the service cannot resolve: the service, `api/openapi.yaml`, `api/client-surfaces.yaml`, `strict_shell.go`, and the Go app tests under [Tests](#tests). Regenerate with `just openapi` and `just frontend-openapi`.

In the same commit the browser moves onto the new shapes through the module group B completes. Create the destinations module with the address rules of [one resolver](#one-resolver), a role's address and a page's by its three cases, and point the menu, the palette's page commands and the landing at it, so each opens the address it opens before this commit and existing browser specs pass with the new request shapes. `pagePath` and `pageDestination` go here, so the exact-address function beside `pageAddress` lands here too, and `restore` in `landing.tsx` takes a page visit's address from it. Nothing in it is temporary: group B adds entity names, warnings, the active item, the palette's rule and the last visit to the same module and its callers. Until B1 an item that cannot open shows today's missing-page entry.

Update the `shell`, `pages`, `householdconfig` and `runtime` package docs, the contract texts, and the navigation and root-path bullets of `docs/webui-design.md` as far as the contract changes them.

- [ ] Every rejection under [writes](#writes) has one row, and no row tests two rules.
- [ ] `just pre-commit`, `just frontend-check`, `just test`, `just test-integration` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(shell): store navigation and landing as role and page destinations`.

### Group B: the browser uses destinations

#### Task B1: The menu draws destinations

Land the rest of [one resolver](#one-resolver), [an item that cannot open](#an-item-that-cannot-open) and [the active item](#the-active-item), with the browser journey under [Tests](#tests). Update the `app-shell` package doc and the navigation bullets of `docs/webui-design.md`.

- [ ] The default menu at 1440x900 and on the collapsed rail looks as it does before this task.
- [ ] `just pre-commit`, `just frontend-check`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): draw the menu from role and page destinations`.

#### Task B2: Palette commands, landing and the last visit

Land [palette page commands](#palette-page-commands), [landing](#the-root-path) and [the last visit](#the-last-visit). Update the `command-palette`, `pages` and `indexeddb` package docs, the remaining sentences under [Docs](#docs) and `PROJECT_STATE.md`.

- [ ] The palette lists no command for a detail template without a listed entity, and one for each listed entity destination.
- [ ] `just pre-commit`, `just frontend-check`, `just prose-fmt`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `feat(ui): open palette commands, the landing and the last visit by destination`.

### Task C: Prove M14

The full M14 demonstration, over all three steps. Serve demo data with `just ui-evidence <free port>`. Scratch pages, role maps and navigation saved through its REST API are evidence, never committed.

Manual checks, recorded with their results for the PR owner and not automated:

- Save Mina's default Account definition under a custom id and map the `account` role to it. Every account link opens it, and the menu needs no change.
- Save a navigation that lists: the default roles, the Account role fixed to one account twice for two accounts, a custom page that serves no role, and a custom page with a Tag URL scope fixed to one tag. Each entry is named as [the resolver](#one-resolver) says, opens its address and is active there. On a third account, Accounts is active.
- Map `overview` to the listed custom page that served no role: its entry now opens `/overview`, and both it and the Overview entry are active there. Unmap: it opens `/pages/<id>` again.
- Map two roles to one listed page: its entry becomes the several-roles warning, at the same place, expanded and on the collapsed rail.
- Delete a listed custom page, and delete a listed account: each entry becomes its warning with no id, and neither has a palette command.
- Give a listed custom page a Tag URL scope: its entry becomes the warning that the page now needs a tag. Name a tag in the navigation item: it opens again.
- List the Account role with one account as its entity and another as its `account` input, on a page with a widget that reads its own `account` input: the entry opens `/accounts/<a>?account=<b>` and the widget shows the second account.
- Try to save a navigation without the plain Transactions role, one with the Account role and no account, and one that hides the landing: each is refused with its field named.
- Palette: Templates unlisted still has a command, hidden has none; a detail template has none; each listed entity destination has one, named after its entity.
- Landing: unset opens the page serving Overview after a remap; a role destination fixed to an account opens that account; a landing whose page was deleted opens Overview and keeps its notice in `GET /api/shell`; with Overview hidden it opens Transactions.
- Last visit: visit `/pages/transactions` with a filter and a detail open, then the root with the landing on `last`: the exact address and filter return with no detail. Visit `/overview` showing a custom page with a primary browse table, a search and a widget's own `tag` input in the address, remap `overview` back, open the root: `/overview` opens without the search and without the tag.
- On Transactions with a filter, go elsewhere and back by the menu: the filter returns, on whichever page serves the role.
- At 390x844: the navigation sheet shows the same entries, warnings and active item.

Screenshots, each at 1440x900 unless said:

- The menu with the entries of the second check, expanded and collapsed.
- The four warnings, expanded and collapsed.
- The palette's page commands for that navigation.
- The custom page serving the Account role, opened from the menu entry fixed to an account.
- The navigation sheet at 390x844.

- [ ] Screenshots are captured and show no overlap, no missing heading and no id or role key.
- [ ] Report to the PR owner: the commits, the checks run, each manual check with its result, the screenshot files, every existing assertion changed with the rule that changed it, and that mina#b3ak, mina#x9x0 and mina#mnd5 can close with this step.
- [ ] No commit.
