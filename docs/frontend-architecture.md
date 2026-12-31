# Mina Frontend Architecture

## What Mina Frontend Is

Mina frontend is the local web UI served by `mina serve`.

- TypeScript React app in `frontend/`.
- Built assets embedded by Go and served from `/`.
- Accounting behavior remains API-first through the backend.
- UI primitives use shadcn/ui with Tailwind CSS.

## Hard Rules

- REST API paths stay under `/api`; browser UI is served from `/`.
- Accounting state comes from the backend through generated REST client code.
- Report views are presentational: the backend supplies every metric, period, series, rank, total, and trend after applying report filters; the browser only selects configuration, formats, and renders the returned dataset.
- Review is presentational in the same way: the backend supplies match links with their kind, fit, and what approval would discard, category suggestions, and bank balance comparisons; the browser never pairs records or derives a suggestion.
- Phase 2 does not use a general server-state query library by default.
- Browser IndexedDB stores UI preferences, UI-only caches, and draft UI state only; [settings architecture](settings-architecture.md) owns where a setting lives.
- Authentication status is transient; frontend code never writes credentials or session material to IndexedDB, `localStorage`, or `sessionStorage`; the server-owned `HttpOnly` session cookie remains in the browser cookie jar.
- Do not persist accounting data copied from REST responses in IndexedDB.
- Store accessors must work inside and outside React components.
- Frontend imports must preserve the package boundaries listed below.

## Core Terms

- Frontend workspace: `frontend/`, the TypeScript app workspace.
- Embedded UI boundary: `internal/webui`, the Go-owned embedded asset and UI routing boundary.
- Generated REST client: `frontend/src/api/generated`, generated from `api/openapi.yaml`.
- UI state: browser-local preferences, UI-only caches, and draft screen state.

## Package Boundaries

Imports and runtime knowledge flow from reusable code toward route and feature code.

- `frontend/src/api/generated`: generated REST client code only.
- `frontend/src/api`: generated-client configuration and API entry points only.
- `frontend/src/components`: generic reusable UI components; if it could have come from npm and has no Mina accounting meaning, it belongs here.
- `frontend/src/components/ui`: shadcn/ui generated primitives owned as source.
- `frontend/src/pages`: top-level route screens; pages compose features and shared UI.
- `frontend/src/features`: Mina-specific product-area UI and behavior that implements a workflow but is not a top-level route.
- `frontend/src/hooks`: generic reusable React hooks; if it could be reused outside Mina, it belongs here.
- `frontend/src/lib`: frontend library support helpers such as shadcn utilities.
- `frontend/src/store`: Zustand UI-state modules, selectors, and persistence wiring.
- `frontend/src/services`: browser side-effect adapters such as IndexedDB.
- `frontend/src/models` owns frontend-only types, constants and view models.
- `frontend/src/utils`: pure shared helpers; subfolders should follow the feature or service they support.

Rules:

- Generated endpoint paths and DTOs must not be handwritten.
- Do not add TanStack Query, SWR, RTK Query, or equivalent without an architecture update.
- Page code may compose features, shared components, hooks, stores, services, and API operations.
- Features may own Mina-specific UI behavior, feature hooks, and feature helpers, but not generated API setup.
- Components must stay presentational unless feature-owned.
- shadcn/ui components stay in `components/ui`; app-specific wrappers stay in `components`.
- Charts use Recharts through the shadcn/ui Chart wrapper in `components/ui/chart.tsx`; feature charts compose Recharts primitives inside that wrapper and do not introduce another chart library without an architecture update.
- Markdown renders only through the Markdown widget's `markdown-to-jsx` setup in `features/layout-widgets`, with raw HTML parsing off, so household text never reaches the DOM as HTML.
- Models stay data-focused; product behavior belongs in features or backend services.
- Services own browser side effects such as IndexedDB.
- Utils must stay pure.

## Frontend Style Guide

- Source module filenames use lowercase kebab-case, e.g. `status-page.tsx`.
- React component, type, and enum identifiers use PascalCase.
- Hooks use `use-` filenames and `useThing` exported identifiers.
- Prefer named exports for app code.
- Use generated REST types for API data; add frontend models only for UI-owned shapes.
- Use shadcn/Tailwind semantic tokens such as `bg-background` and `text-muted-foreground`.
- Avoid hardcoded colors in components unless a domain visualization requires one.
- Use Tailwind for layout, spacing, and state styling; keep reusable variants in components.
- Keep route pages thin; move workflow-specific behavior into `features`.

## Browser Storage

- IndexedDB is browser-local operational UI state only.
- Backend database files remain the only accounting state source.
- The shell remembers one return location in IndexedDB for this browser profile and origin, even when the household chooses a fixed landing page. It saves a system path alone, or a role and entity or exact page address with the page read (id and view), declared URL inputs and separate primary control parameters. Only the root redirect restores the address. On a different page read it drops control parameters and keeps only inputs the destination declares.
- UI-only caches are disposable and must not contain accounting data copied from REST responses.
- Bank sign-in addresses, sign-in handles, and provider status stay in memory for the open tab; they are never written to IndexedDB, `localStorage`, or `sessionStorage`.
- Authentication cookies are server-owned and `HttpOnly`; the frontend keeps only the current status and user in memory.

## Authentication Lifecycle

- The public authentication-status request resolves before browser UI state hydrates or the app shell renders.
- Disabled authentication preserves the existing app-shell startup path; enabled authentication gates the shell behind login.
- Any protected REST `401` clears in-memory authentication state and returns the browser to login.
- Login passwords stay in the native form only until request dispatch and are never copied into Zustand or IndexedDB.

## REST Data Access

- Frontend accounting data is read and written only through configured API entry points from `frontend/src/api`, backed by generated REST client operations.
- REST response data cached in the frontend is a disposable in-memory view snapshot, not an accounting source of truth.
- Zustand may hold UI state, draft state, preferences, and transient in-memory resource snapshots needed by screens.
- IndexedDB must not store accounting data copied from REST responses. It may store UI preferences, draft UI state, and disposable UI-only caches.
- Shareable table query state is filters, search text, sort, page, and page size, and [only the page's `primary_widget`](#pages-and-widgets) keeps it in the URL.
- Table screens must use backend-supported pagination, filtering, and sorting for unbounded accounting data.
- Do not fetch all accounting rows and paginate client-side except for deliberately bounded lookup lists.
- Report endpoints return complete, bounded presentation datasets. Frontend code must not reconstruct reports from transaction or journal-record lists.
- Page snapshots should be keyed by normalized request params. Re-visiting a loaded page may render from memory immediately.
- Mutations use explicit refresh rules: after create, update, delete, or bulk operations, refresh or invalidate affected resource snapshots.
- Prefer refetch-after-mutation over optimistic cache surgery unless the user experience clearly requires optimism.
- Feature code may expose small resource/controller APIs around generated operations, but those APIs must stay thin and must not duplicate backend domain validation.

## Pages and Widgets

- A page definition is plain JSON data with snake_case fields: `id`, `title`, optional `header`, optional `scope`, optional `primary_widget`, optional [`variables`](report-pages.md), and ordered `widgets`; it holds no functions, components, or class instances. `internal/services/pages` owns the defaults for built-in pages in the REST catalog. The browser reads catalogued pages through the generated client.
- A widget is an `id` unique within its page (`^[a-z][a-z0-9_]*$`), a `kind`, a `config` object (`{}` when the kind has none), an optional `scope` binding, and an optional `width`: `full` (default) takes a row; adjacent `narrow` and `wide` widgets share a row 2:3 on wide viewports and stack below that. `group` on a `markdown`, `sql` or `stat` widget names the `group` widget whose card holds it, one level deep.
- Switches sit beside `width`, outside `config`: `show_header` (every kind but `divider`) and `show_add` (editors only) default on, and `fill` (all management lists, both paged transaction forms and `account_register`, full width only) defaults off. Beside them, every kind but `divider` takes an optional plain-text `title` that replaces its kind's own heading; `group`, `markdown`, `sql`, `stat`, `input`, `controls` and `period_control` have none of their own.
- `header.action` is the page header's one button, `{label, target}` naming an app editor (`transaction`, `template` or `recurring`) opened as `n` or the palette does, an editable list's `create` command, which does what its own add button does and stays disabled until the list mounts, or an in-app or https link.
- The widget union must be expressible as plain `oneOf` branches told apart by a one-value `kind` enum, without an OpenAPI `discriminator` or `const`.
- `frontend/src/features/widget-host` renders a definition in order, lays it out from width hints, and knows kinds only through its registry, `group` excepted: it lays out a group's widgets by its `split` inside the group's card and hosts them like any other.
- The paper layout is a `paper` class on the root, on only while the browser prints. The `paper:` variant and `.paper` rules read no viewport, and paper takes the roomy shell's content at any window size. The class goes on in `beforeprint` and everything measured redraws in the same turn, because the browser prints the document as it stands then.
- `ChartContainer` measures its holder and hands a chart its size as numbers, on screen and on paper; `paperHeight` gives a chart its own height there.
- The feature that owns a product area owns its widget kinds: `account_list`, `account_summary` and `account_register` in `accounts`, `category_list` in `categories`, `tag_list` in `tags`, `member_list` in `members`, `template_list` in `templates`, `flow_report` in `entity-overviews`, `balances` and `month_pulse` in `overview`, `recurring_list` in `recurring`, `transactions` in `ledger`, `sql` in `sql-widget`, `stat` in `page-figures`, `markdown`, `divider` and `group` in `layout-widgets`, `controls` in `widget-frame`, `period_control` in `period-control`, `match_links` in `match-links`, `input` in `input-control`.
- The shell resolves scope once for the title, `{id}` links and both widget hosts, which pass it through React context under the [widget binding and placement rules](../internal/services/pages/PACKAGE.md#widget-binding-and-placement) so a widget missing its entity never widens its read.
- A page read identifies a definition by page id and optional `default` view. The store resolves an address to the effective role target or, at `/pages/<id>`, to that exact page, built-in or custom, and keys the instance by that read and the entity from the route or declared URL scope. Addresses showing no page use their path. Navigation leaves the instance exactly when the resolved keys differ.
- Accounts use a stable ID or group prefix. A `read_only` account summary omits its Feature toggle, and a `read_only` register opens the shared detail panel with `readOnly`. Each register pages independently.
- A `flow_report` bound to a Category or Tag reads that entity's overview keyed by entity and query. The server decides whether the group exists. A missing entity shows a not-found notice without Retry.
- One component serves the full browser, bound or not. A bound one joins its entity outside its filter through the one request function, asks the one known-entity function, and is one instance per bound entity.
- The `transactions` kind has two paged forms with search, classes, filter rows and sort. `full` adds go to day, Edit mode and writes. `browse` is read-only. The `preview` form reads the newest matches by binding, filter and limit. Of the address only its declared URL scope input affects its rows, and of the session only the page inputs that its filter reads.
- Compact previews link into Transactions. Table previews and browse tables open read-only detail under the widget's own transaction key. Both use the shared lookups and [keyed list read](../frontend/src/store/PACKAGE.md).
- Paged transactions prefill configured values together only when none of their list keys is present, even empty or invalid. Both own `filter`, `class`, `q`, `sort`, `sortDir`, `page` and `pageSize`. Only `full` owns `anchor_date`. Prefill replaces the primary's address once its page's defaults are fresh, or initializes the widget's session. Otherwise those parameters alone drive the list, overriding the per-parameter defaults rule below. Clearing leaves `page` explicit.
- One `PageScreen` stays mounted across page addresses. Its `StoredPage` keys the whole frame by instance, with the definition’s title, eyebrow, help, action and header-area widgets above the other widgets. Loading placeholders follow the page read. Status and Settings are fixed system pages outside page composition. Settings takes its tabs from a registry keyed by provider id: `settings` owns the registry and the Mina tab, and a provider's own feature, such as `plaid`, owns its tab and calls only that provider's operations.
- The widget registry declares, per kind and form, a primary’s address parameters and when its defaults wait for a fresh definition: the management lists on mount, both paged transaction forms on each bare visit. An address is bare without any of those parameters, whatever else it carries. A visit starts when the address becomes bare, when a pushed navigation carries nothing but the page’s declared URL inputs, or when a bare address changes page instance. No other widget waits.
- The host reads `fill` as it reads `width`; widgets never read it. A page with a `fill` widget takes the roomy screen-height frame: each `fill` widget's wrapper, marked `data-widget-fill`, shares the leftover height equally and never shrinks below its content's reservation. The wrapper states the table's minimum as `--list-min-height`, and `fillScrollerClassName` is the one class that reserves it and scrolls a table's rows, loading, error or empty content inside the wrapper, so none of them grows the page; other widgets keep their natural height, and the page scrolls when too little is left. A page without one scrolls as a document, and compact shells always do.
- A `controls` widget holds no state. The one table that names it in `controls` draws its search and filter row there through `WidgetToolbar`, and a table that names none draws no row but still follows its configuration and control parameters. The host places controls and period controls by `area` as it places others by `width`, `header` in the header band's toolbar row through a second host and otherwise in the page.
- Only the page's `primary_widget` takes page-entry row focus, which `useTableEntryFocus` decides from the host's contexts. On compact shells every table's row and pagination open in the one Controls sheet, under each widget's heading when the sheet holds more than one.
- Read-only transaction widgets, `ScopeTitle` and the shell's destinations ask the one [known-entity hook](../frontend/src/features/ledger/PACKAGE.md) whether an entity exists, and none fetches one itself. It resolves entities through the shared ledger lookups, including hidden leaves and excluding deleted ones, and starts a fresh read for each question; only that read or a newer one can say that an entity is gone. Paths match at or below the path. With `header.entity_title` the shell uses the resolved name or falls back to `title`; the page keeps one focusable `h1`. A link's `{id}` takes that entity's ID.
- A table's row carries `data-widget-slot-for` with the table's id wherever its controls widget sits, and the primary's wrapper carries `data-widget-primary`.
- The host supplies page id, view, widget id, scope binding, configuration and explicit references. Only a `reads.period` reference shares a window. The named control owns the session even when primary, independently of the page entity and address. A flow report overlays the [resolved window](../frontend/src/features/period-control/PACKAGE.md) on every request. A browse table applies its inclusive initiated dates outside the list parameters, resetting only the page number when a resolved window changes. In a paged list a changed input or variable that the filter reads is a changed filter, applied as an edited one is.
- Every kind but `divider` draws its heading, trailing links or status and add button through `WidgetFrame` from `features/widget-frame`, which hides them per the host's `show_header` and `show_add`. The heading is the widget's `title`, else its kind's own, and its text names the widget even while hidden; a widget with neither has no heading, trailing links or status, or accessible name. An editable management list registers its add action as a `create` command. Each list widget supplies its content with editor callbacks only when editable.
- A widget honors every configuration field; an omitted field means Mina's default. A configuration that mirrors a request is sent whole, overlaid by what the widget's controls changed. Send every configured field unless the current controls make it invalid, in which case omit it for that request only.
- Widgets may share snapshots keyed by normalized request parameters. Session state belongs to a page id, view and widget id and starts from configuration on reload. An input control's value belongs to its page read and variable instead, so every widget reads the same one, and it lasts while the page takes it: its variable keeps its type and one of its controls offers the value. Session parameters survive leaving the page and reset only when the widget's own definition entry changes or disappears, it becomes primary, or its bound entity changes. A report bound to its page's entity also resets its report selections on leaving the page.
- After a mutation, management lists, transaction previews, browse tables, the full transactions browser, SQL reports and page figures refresh [mounted requests](../frontend/src/store/PACKAGE.md) with their results still visible, even when empty, and discard unmounted requests. Flow reports refresh requested selections, including failed reads. Other widgets refresh loaded snapshots without bootstrapping unloaded ones. SQL reports and the figures of live text share one read path, [page reads](../frontend/src/features/page-reads/PACKAGE.md): they also read again when the version of their stored page or a session input they read changes and when the server's date their read used ends. An answer stays in view only for the definition it answered, the widget's configuration and the variables it reads: another definition shows loading. What the browser itself knows of a page's names is in [page names](../frontend/src/features/page-names/PACKAGE.md): a transaction list whose filter reads names, and a flow report narrowed by a filter variable, carry in their request what that filter reads, directly or through other variables, so a change of it is another request and any other change is none.
- Each widget owns loading and errors for every independent read. A failure appears in place beside any retained snapshot. Each widget offers Retry to repeat the failed read with its current parameters, and one for the shared lookups starts a newer read that answers every reader. Tests do not mock one widget failing while others load.
- An absent control parameter means the configured default and a present one wins. Every configurable default has an explicit cleared value. Writes omit values equal to known defaults.
- URL parameter names and value formats keep their meaning. A kind may add a value but never reinterprets one. Only the page's `primary_widget` uses the URL for controls, with unprefixed names. Other widgets keep control parameters in memory without changing history. Only their transaction detail uses `<widget id>.transaction`. Shell overlay parameters such as `entry` are never prefixed.
- `frontend/src/features/widget-url` selects the address or session, reads and writes each key against its defaults, and owns what an address write does to history: the push, the replace and the entry behind an open overlay. The kind owns parsing, normalization and clear encodings.
- URL-owned state has no second copy: a widget derives it from the location on every change, keeps its screen's push-or-replace choice, and preserves parameters it does not own. State not in the URL stays session state.

## Overlays and Focus

- The widget host wraps each widget in one element carrying `data-widget-id`, and a table's row, Edit mode's header and dock, and every button pressing a widget's create command, its own or the header's, carry that widget's id in `data-widget-slot-for`. Keyboard table rows that open overlays carry a `data-focus-row` key naming their entity, or their path for a group, and transaction detail names the row that opened it, or else its transaction's rows, in `data-focus-row-source`.
- `frontend/src/features/overlay-focus` records each overlay's opener at launch and returns focus to it on close, by the one restore order in [webui-design](webui-design.md#layout--structure). The opener is its page instance, widget, row and control, and every launch passes its control; only an address launch has none. An overlay adds no fallback of its own. Dialogs opened inside another overlay and inline edits restore their own opener there.
- `overlay-focus` resolves shortcuts from the nearest widget wrapper or `data-widget-slot-for` element, then the marked primary. The shell routes list search from current focus and help from the recorded help opener.
- The host supplies each widget id through React context, including across portals. The shortcut store keys groups by owner and id. The shell orders and filters them per the [keyboard rules](webui-design.md#keyboard).
- The transient Zustand editor guard tracks the open editor's id and focus callback. Every launch, from a control or the address, checks it before changing state, and a refused address launch removes its own parameter or fragment with a history replace. The app shell holds a navigation that leaves the page instance while an editor saves, and for a dirty editor shows the one discard prompt, titled with that editor's label.
- Detail owners take `transaction` from `useWidgetUrl(widgetId).key("transaction")`. Opening detail clears all other widget detail keys in the same URL write, keeping the source's history and focus rules.
- A widget with something better than its add button to focus marks it with `data-widget-restore-target` while it shows no rows.

## Zustand Stores

- Store modules export a `useXStore` hook, narrow selector hooks, snapshot getters, and named action helpers.
- Selector hooks that return object, array, `Map`, or `Set` values use `useShallow`.
- Action helpers must be usable inside and outside React components.
- Action helpers mutate with `useXStore.setState(...)`; do not hide mutations inside React-only hooks.
- Devtools action names use `StoreName/actionName`, e.g. `TransactionsStore/setLedgerLookups`.
- Getters use `getXSnapshot` names for outside-React reads.
- Mutations use Redux-devtools-compatible helper names such as `setX`, `updateX`, `clearX`, `resetX`, `hydrateX`, and `invalidateX`.

## Config

- Generated client base URL comes from the current browser origin.
- Frontend build output base path is `/`.
- Tailwind CSS v4 is wired through the Vite plugin and `src/styles.css`.
- shadcn/ui registry settings live in `frontend/components.json`.
- Vite dev server proxies `/api` to a running Mina backend.
- Local app config remains owned by `internal/appconfig` and `internal/runtime`.

## REST API

- Frontend calls go through generated operations from `api/openapi.yaml`.
- `internal/httpapi` owns REST handlers, transport mapping, and JSON errors.
- `internal/webui` does not own REST behavior or domain behavior.

## Testing

- Frontend checks run through Justfile recipes.
- Browser end-to-end tests exercise the embedded UI through `mina serve`.
- Playwright config owns frontend e2e browser projects and server startup.

## Boundary Linting

- `just frontend-lint` runs general TypeScript and ESLint checks and ignores generated output.
- Package-boundary imports from the Package Boundaries section are enforced by `no-restricted-imports` rules in `frontend/eslint.config.js`.
- `just frontend-lint` runs Stylelint for CSS.
- `just frontend-fmt` uses Prettier with Tailwind class sorting.
- Frontend lint rules live in `frontend/eslint.config.js` and `frontend/stylelint.config.js`; Justfile recipes own when they run.

## If Editing This File

- Keep this file short.
- Keep rules evergreen.
- Link to owning docs instead of repeating details.
