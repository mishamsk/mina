# Lego pages: independent page header, controls and widgets (mina#6bcz, M12)

Design for owner decisions r:pj51.r1 and r:xhxq.r1, approved with option A (r:xhxq.r2). It replaces the "primary fills the header" contract merged in #62 and the approach of #66 and #67. Option B, one control driving several widgets, is milestone M18 (mina#01py).

## What changes for you

- A page is a header plus widgets. Every connection between blocks is a widget id written in configuration. Nothing is worked out from position, from being primary, or from what else is on the page.
- The page header is plain page configuration: title, optional eyebrow, optional help, and one optional button. You set the button's label and its target: open an app editor, press a named widget's add action, or follow a link.
- New block, the controls widget: a table's search and filter row drawn as its own widget. The table names the controls widget by id and its row appears there, in the header band or anywhere in the page, while the table fills the rest.
- A table that names no controls widget has no search and filter row. The `show_controls` switch from the first draft is gone: there is one way to get the row.
- A controls widget serves one table and the values stay the table's. One control shared by several tables, as in BI dashboards, is M18.
- Every widget keeps its own switches: show its heading, show its add button, and for tables "fill the screen".
- A detail page still shows the entity's name as its big title, read from the page's own scope.
- "Primary" stops affecting how anything looks. It names the one widget that owns what a page has one of: plain URL keys, the editor, and where the keyboard lands.
- Built-in pages look as they do today: the search row in the header band on Transactions and the six lists and above the table on Member, the New button in the header, the "Transactions" link in the Account header, the EDIT MODE bar, phones. Two differences:
  - A custom page shows an eyebrow and help only if its definition sets them, and a stored override of a built-in page carries its own.
  - The Account header's "Transactions" link also shows for a deleted account.
- Not built: Category, Tag, Member or name-only header widgets (decided, C1).

## Contract

### Page header (page config)

- `title`: unchanged plain text, also used by navigation and the palette.
- `header.eyebrow`, `header.help`: optional plain text. Built-in defaults carry today's strings.
- `header.entity_title`: optional boolean, needs a page `scope`. The heading shows the scope entity's name, and `title` until it resolves or when the entity is unknown.
- `header.action`: optional `{label, target}`. `target` is exactly one of:
  - `{"editor": "transaction" | "template" | "recurring"}`: open that app-shell editor for a new item, as `n` or the palette does. It needs nothing from the page, so it works on a page without a transaction list.
  - `{"widget": "<id>", "command": "create"}`: press that widget's add action. It does exactly what the widget's own add button does, the one-editor rule included. The six management lists have `create`. Save rejects an id that is not on the page and a kind without the command. The button is disabled until that widget has loaded.
  - `{"link": "<in-app path or https URL>"}`: a real link. `{id}` stands for the page scope's entity id, URL-encoded, and needs a page `scope`.
- Editor and widget targets draw as today's New button; a link draws as today's outline link.

### Controls widget

- Kind `controls`, with no `config`. It is the place where one table's search and filter row is drawn.
- A table names it in its own field `controls: "<widget id>"`. The six lists and the full transaction browser take the field.
- The table draws its row there unchanged: the same controls in the same order, the EDIT MODE bar, loading and error states.
- The row stays the table's. Its values, URL keys, shortcuts and focus work as today, so the controls widget holds no state and reads none.
- A table without `controls` has no row. It still follows its `config` and its URL keys, so a link that carries a filter keeps working.
- `area: "header"` on the controls widget draws it in the header band's toolbar row. Omitted, it sits in the page like any widget, at its natural height. Only `controls` takes `area`.
- A page may hold several controls widgets, one per table. Save rejects a `controls` id that is not a controls widget on the page, a controls widget named by no table or by more than one, and `controls` on a kind without a row.
- Pages are checked whole on save and on read, so none of these reaches the screen. A table's query never depends on its controls widget, so a broken reference cannot widen it.

### Widget switches (widget fields beside `width`, not inside `config`)

- `show_header`: the widget's own `h2`, drawn with the add button by one shared `WidgetFrame`. Every kind takes it.
- `show_add`: its own add button beside its heading, running the same `create`. The six lists and the full browser have one. An empty table's create action is separate and stays.
- `fill`: take the leftover screen height and scroll inside. Only full-width tables: the six lists, the full browser and `account_register`.
- Omitted means `show_header` and `show_add` on, `fill` off and no `controls`, for every kind on every page.
### Layout

- There is no page layout setting. The host reads `fill` and `area` as it reads `width`; widgets never read them.
- A page with a `fill` widget gets the screen-height frame in roomy shells. Each `fill` widget gets a real wrapper that shares the leftover equally and reserves 12rem for its table beyond its heading and notices. Other widgets keep their natural height, and the page scrolls when too little is left. A page without one scrolls as a document, and compact shells always do.
- While a built-in page's definition loads, its route still reserves the header's eyebrow line and toolbar row, so nothing jumps.
- The Account summary's height cap becomes viewport-relative, so it no longer depends on its parent.

### What "primary" still means

| Concern | Before (#62, #66, #67) | Now |
| --- | --- | --- |
| Bare URL keys | primary | primary, unchanged (G1) |
| The one editor, shortcut and help fallback | primary | primary, unchanged (r:w058.r1, M11) |
| Page-entry row focus | `primary` props threaded through eight files | primary, checked once inside `useTableEntryFocus` |
| Heading, add button | primary puts them in the header, others inline | `show_header`, `show_add`, always inside the widget |
| Search and filter row | primary's goes to a header slot, others inline | drawn in the controls widget the table names, none without one |
| Header button and title | slots offered to the primary or a shell-bound header | `header.action`, `header.entity_title` |
| Fill, and fixed versus document page | primary on a `fixed` route | `fill`, and derived from it |
| Compact Controls sheet | primary only | every table that names a controls widget, and every table's pagination |

### Phones

- The header button stays in the header. A widget's add button stays in place.
- A table's row opens in the one Controls sheet instead of its controls widget, with every table's pagination, each under its widget's label when the sheet holds more than one. `InPlaceTableControlsContext` goes away.

### Entity titles

- The shell resolves the page scope it already has and renders one `ScopeTitle` with today's labels: the account display label, the group path, the Category or Tag FQN, the Member name.
- Names come from the shared ledger lookups, which include hidden and deleted entities and refresh after any change made in this browser. A change made elsewhere shows after a reload.
- `account_summary` is a plain widget. With `show_header` a leaf shows its label in its card as today, and a group shows its path above its subtotals.

## Built-in defaults

H and A are `show_header` and `show_add`. "row in header" means a controls widget with `area: "header"` that the table names.

| Page | Eyebrow | Title | Header button | Widgets |
| --- | --- | --- | --- | --- |
| Overview | Household pulse | Overview | none | flow, balances, month pulse, recent: H on |
| Transactions | Ledger | Transactions | New transaction → editor `transaction` | browser: row in header, H off, A off, fill |
| Recurring | Ledger | Recurring | New definition → `list` `create` | list: row in header, H off, A off, fill |
| Accounts | Chart of accounts | Accounts | New account → `list` `create` | list: row in header, H off, A off, fill |
| Categories, Tags, Members, Templates | Reference data | page name | New … → `list` `create` | list: row in header, H off, A off, fill |
| Account | Register | entity | Transactions → link with `{id}` | summary: H on. register: H off, fill |
| Account group | Group register | entity | none | summary: H off. register: H off, fill |
| Category, Tag and their groups | Category or Tag overview | entity | none | report: as today. preview: table style |
| Member | Reference drill-down | entity | none | controls widget in the page, then browser: names it, H off, A off, fill |
| Custom page | only if set | saved title | only if set | as saved |

## Work

| Step | What | Size, lines added or rewritten |
| --- | --- | --- |
| 1 | #67, first commit only: summaries, registers and the group chart read on their own. No shell dependency, so it merges as it is. | written, about 1,000 touched |
| 2 · mina#nrbj | Contract: `show_header`, `show_add`, `fill`, `header.action` with its three targets, the `create` command, `WidgetFrame`, entry focus in the hook. Absorbs #66's wrapper and doc cleanup. | about 900 |
| 3 · mina#2tm1 | Contract: `header.eyebrow`, `help`, `entity_title`, `ScopeTitle`, the `{id}` link, route props removed. | about 350 |
| 4 · mina#1c6r | Contract: the `controls` kind, the `controls` field, `area`, rows drawn there, Transactions on `StoredPage`, header slots deleted, labelled phone sheet. Runs beside step 5. | about 500 |
| 5 · mina#gyz0 | #67, second commit re-applied on the new shell (mina#gyz0), frontend only: no title portals, `heading` prop or threaded focus; the header link replaces the register's header action. | about 350, mostly re-applied |
| 6 · mina#b580 | drop the one-header-kind rule and header-slot proofs; state "an editor is the primary" explicitly once placement relaxes. | 750 → about 700 |
| 7 · mina#55ma | no `entity_header` kind; the preview's own style flag; each widget shows its own loading, error and Retry for a shared read. | 1,100 → about 900 |
| 8 · mina#vzpg | no `member_header` kind; Member gets a controls widget in the page. | 900 → about 750 |
| 9 · mina#x4vd | Reword two items. The search row is its own widget, and there is no empty toolbar row to omit. | 200 |

- #66 (mina#zp2p) closes. What it built by primary status is covered by steps 2 and 4.
- Rework cost: about 2,100 new lines in steps 2 to 5, against about 400 saved in steps 6 to 8. The first draft said 1,150: the button targets and the controls widget add about 650, and the critique showed the per-kind API work was under-counted by about 300.
- Contract PRs merge one at a time, in the order above. No migration anywhere.

## Removed

- `page-header-slots.ts` (`PageHeaderSlotsContext`, `PageTitleSlotContext`), and `WidgetActions` and `useControlsInHeader` in `widget-header-controls.tsx`. `WidgetToolbar` stays and draws in the named controls widget.
- `ReferenceWidgetFrame`, and the header-or-inline branches in the account list, recurring list, browser and register.
- `InPlaceTableControlsContext`, `HostSlots`, and the `PageHeader` props `titleSlot`, `actionsSlot`, `toolbarSlot`, `slotsFor`.
- `PageLayout` as route data, `entityTitle`, route-passed eyebrow and help, and the slot state in `transactions-page.tsx` and `account-page.tsx`.
- The preview choosing its presentation from the page it is on. Never built: `show_controls`, `entity_header`, `member_header`, the one-header-kind rule, and "the first widget shows a shared read's error".
- Doc rules: "only the primary uses the header actions, toolbar row and compact Controls" and "omit empty toolbar rows".

## Step 2 delivery (mina#nrbj)

- Scope: `show_header`, `show_add`, `fill`, `header.action` with its three targets, the `create` command, `WidgetFrame`, entry focus in `useTableEntryFocus`, and #66's wrapper and doc cleanup. Toolbar slots, eyebrow and help props, the entity title and the `{id}` link stay until steps 3 and 4.
- Proof: Go app tests for the new fields and every save rejection; the existing browser suite passes unchanged except where it asserted removed behavior; screenshots of the built-in pages that change composition, at 1440x900 from `just ui-evidence`.
- Validation: `just frontend-check`, `just pre-commit`, `just test`, `just test-integration` and `just test-frontend-e2e`.
