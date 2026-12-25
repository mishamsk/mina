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
- The shell remembers one return location in IndexedDB for this browser profile and origin, even when the household chooses a fixed landing page. It saves only a known route, its scope and supported list parameters, which may include searches. Only the root redirect may use the saved location.
- UI-only caches are disposable and must not contain accounting data copied from REST responses.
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
- Shareable table query state belongs in the URL: filters, search text, sort, page, and page size.
- Table screens must use backend-supported pagination, filtering, and sorting for unbounded accounting data.
- Do not fetch all accounting rows and paginate client-side except for deliberately bounded lookup lists.
- Report endpoints return complete, bounded presentation datasets. Frontend code must not reconstruct reports from transaction or journal-record lists.
- Page snapshots should be keyed by normalized request params. Re-visiting a loaded page may render from memory immediately.
- Mutations use explicit refresh rules: after create, update, delete, or bulk operations, refresh or invalidate affected resource snapshots.
- Prefer refetch-after-mutation over optimistic cache surgery unless the user experience clearly requires optimism.
- Feature code may expose small resource/controller APIs around generated operations, but those APIs must stay thin and must not duplicate backend domain validation.

## Pages and Widgets

- A page definition is plain JSON data with snake_case fields: `id`, `title`, optional `header`, optional `scope`, optional `primary_widget`, and ordered `widgets`; it holds no functions, components, or class instances. `internal/services/pages` owns the defaults for built-in pages in the REST catalog. The browser reads catalogued pages through the generated client.
- A widget is an `id` unique within its page (`^[a-z][a-z0-9_]*$`), a `kind`, a `config` object (`{}` when the kind has none), an optional `scope` binding, and an optional `width`: `full` (default) takes a row; adjacent `narrow` and `wide` widgets share a row 2:3 on wide viewports and stack below that.
- Switches sit beside `width`, outside `config`: `show_header` (every kind but `divider`) and `show_add` (the six management lists and the full browser) default on, and `fill` (those and `account_register`, full width only) defaults off. Beside them, every kind but `divider` takes an optional plain-text `title` that replaces its kind's own heading; `markdown`, `sql` and `controls` have none of their own.
- `header.action` is the page header's one button, `{label, target}` naming an app editor (`transaction`, `template` or `recurring`) opened as `n` or the palette does, a list's `create` command, which does what its own add button does and stays disabled until the list mounts, or an in-app or https link.
- The widget union must be expressible as plain `oneOf` branches told apart by a one-value `kind` enum, without an OpenAPI `discriminator` or `const`.
- `frontend/src/features/widget-host` renders a definition in order, lays it out from width hints, and knows kinds only through its registry.
- The feature that owns a product area owns its widget kinds: `account_list`, `account_summary` and `account_register` in `accounts`, `category_list` in `categories`, `tag_list` in `tags`, `member_list` in `members`, `template_list` in `templates`, `flow_report` in `entity-overviews`, `balances` and `month_pulse` in `overview`, `recurring_list` in `recurring`, `transactions` in `ledger`, `sql` in `sql-widget`, `markdown` and `divider` in `layout-widgets`, `controls` in `widget-frame`.
- Scope is declared data. Each of the seven detail templates declares the URL scope its route supplies, `{"source":"url","entity_kind":<account|category|tag|member>,"scope_kind":<leaf|group>}` with Member always `leaf`, and each widget it requires binds `{"source":"shell"}`, while a controls widget takes none. Overview and custom pages may fix one entity, `{"source":"fixed",...}` with a leaf or member `id` or a group `path`, or read it from the page address with `{"source":"url",...}`: a leaf ID from the standard key named by its entity kind (`account`, `category`, `tag`, `member`) and a group path from `prefix`, so a page's group URL inputs share one entity kind. There a preview of either style or an account widget inherits the page scope with `shell` or binds its own, and a compact preview narrows its configured filter by that ID or path, while a `table` preview takes no filter; a missing or invalid URL input stops only the widgets that need it, which show a notice naming the key. Every other page takes fixed bindings, as the [pages service](../internal/services/pages/PACKAGE.md) states by page. An omitted binding means the kind's default, and account widgets, which have none, always bind. A detail route supplies its URL entity, Overview and custom routes enable reading URL inputs, and the widget host supplies the effective shell scope, all through React context, separate from widget configuration. Only bound widgets read that context, and a bound widget without its entity never widens its read.
- Accounts use a stable ID or group prefix. A `read_only` account summary omits its Feature toggle, and a `read_only` register opens the shared detail panel with `readOnly`; each register pages under its own widget URL keys.
- A `flow_report` bound to a Category or Tag and a `table` preview read that entity's overview as a shared snapshot keyed by entity and query; each shows its own loading, error and Retry, and an entity the server does not know shows a not-found notice without Retry.
- A Member browser scopes transactions by the Member ID its shell binding resolves to and reads that Member itself, on mount and on each bare entry; prefill and its page read wait for that read, and an unknown ID shows its not-found notice.
- The `transactions` kind has two forms: `preview`, a read-only list of the newest lines whose `style` alone picks its presentation (`compact`, the default, its own read with an optional fixed filter that links into Transactions, or `table`, the shared transaction table with detail in place from its Category or Tag overview), and `full`, the browser with detail and Edit mode, configured by a filter, classes, search, and sort.
- A page holds at most one `full` transactions widget, and it is the page's `primary_widget`. Any number of previews may share a page. A `table` preview opens its rows in the page's one read-only detail panel under its own `transaction` key, so the primary's is unprefixed. Only a declared URL scope input changes preview rows; no other URL parameter does.
- When the full widget's location carries none of `filter`, `class`, `q`, `sort`, `sortDir`, `page`, `pageSize`, and `anchor_date` (present but empty or invalid ones count) and its configuration sets a filter, classes, search, or sort, the frontend adds the configured values to the URL with a history replace, keeping every other parameter. Otherwise the URL alone drives the widget and its configuration is ignored; for this widget that replaces the rules below on sending configured fields, session state starting from the configuration, per-parameter URL defaults, and `widget-url`.
- Overview, Transactions, custom pages, the six list pages and the seven detail pages render through the shared shell in `frontend/src/pages/page-shell.tsx`: one header with title, eyebrow, help, the definition's action and its header-area widgets in the toolbar row, above the definition's other widgets. `PageShell` frames a route's content without a definition, such as an invalid-address message. Status and Settings are fixed system pages outside page composition. Every route that reads a definition takes the header's eyebrow, help and action from its `header`, and a built-in route reserves the eyebrow line while it loads. `StoredPage` owns the definition read's skeleton, failed read with Retry and deleted page, and shows the definition's title once loaded.
- The host reads `fill` as it reads `width`; widgets never read it. A page with a `fill` widget takes the roomy screen-height frame: each `fill` widget's wrapper, marked `data-widget-fill`, shares the leftover height equally and never shrinks below its content's reservation, `--list-min-height` for its table, whose rows scroll inside a scroller that takes a zero flex basis within that wrapper; other widgets keep their natural height, and the page scrolls when too little is left. A page without one scrolls as a document, and compact shells always do.
- A `controls` widget holds no state: the one table that names it in `controls` draws its search and filter row there through `WidgetToolbar`, unchanged, and a table that names none draws no row but still follows its configuration and URL keys. The host places a controls widget by `area` as it places others by `width`, `header` in the header band's toolbar row through a second host and otherwise in the page.
- Only the page's `primary_widget` takes page-entry row focus, which `useTableEntryFocus` decides from the host's contexts. On compact shells every table's row and pagination open in the one Controls sheet, under each widget's heading when the sheet holds more than one.
- A detail route passes the entity it validated to the shell, which gives the widgets it as a fixed effective shell scope beside the stored URL declaration. With `header.entity_title` the shell titles the page with `ScopeTitle`, the effective scope entity's name from the shared ledger lookups, falling back to `title`; the page keeps one focusable `h1`. A link's `{id}` takes that entity's ID.
- A table's row carries `data-widget-slot-for` with the table's id wherever its controls widget sits, and the primary's wrapper carries `data-widget-primary`.
- A widget receives only its page id, widget id, declared `scope` binding, and configuration, loads its independent data through `frontend/src/api`, and renders its own skeleton, empty state, and content; it never reads or writes another widget's state.
- Every kind but `divider` draws its heading, trailing links or status and add button through `WidgetFrame` from `features/widget-frame`, which hides them per the host's `show_header` and `show_add`. The heading is the widget's `title`, else its kind's own, and its text names the widget even while hidden; a widget with neither has no heading, trailing links or status, or accessible name. A widget's add action is also its page's `create` command.
- A widget honors every configuration field; an omitted field means Mina's default. A configuration that mirrors a request derives from that request's generated type and is sent whole, overlaid by what the widget's controls changed. Send every configured field unless the current controls make it invalid, in which case omit it for that request only.
- Fetched data are snapshots keyed by normalized request params that widgets may share. Session state such as control selections is keyed by page id and widget id, starts from the configuration, and returns to it on reload; a report bound to its page's entity also returns to it when the page is left or shows another entity.
- After a mutation every loaded widget refreshes; a refresh never bootstraps a widget that has not loaded.
- Each widget owns loading and errors for every independent read. A failure appears in place beside any retained snapshot. Each widget offers Retry to repeat the failed read with its current parameters, subject to two exceptions. The full `transactions` widget omits Retry for ledger lookup failures on both `/transactions` and Member detail. It also omits Retry for transaction page failures on Member detail only. Tests do not mock one widget failing while others load.
- URL state: an absent parameter means the configured default and a present one wins; every parameter whose default a configuration can set has an explicit cleared value; a widget writes a parameter only while its state differs from its configured default, so a widget left at its configured default adds nothing to the URL.
- URL parameter names and value formats keep their meaning; a kind may add a value but never reinterprets one. The page's `primary_widget` uses unprefixed names, other widgets use `<widget id>.<name>`, and shell overlay parameters such as `entry` are never prefixed.
- `frontend/src/features/widget-url` divides URL work: the host supplies `primary_widget`, the helper scopes names and reads or writes one key against its defaults, and the kind owns parsing, normalization, and clear encodings.
- URL-owned state has no second copy: a widget derives it from the location on every change, keeps its screen's push-or-replace choice, and preserves parameters it does not own. State not in the URL stays session state.

## Overlays and Focus

- The widget host wraps each widget in one element carrying `data-widget-id`, and a table's row and a header button pressing a widget's create command carry that widget's id in `data-widget-slot-for`. Keyboard table rows that open overlays carry a stable `data-focus-row` key, and transaction detail carries the key of the row that opened it, or else its own transaction's, in `data-focus-row-source`.
- `frontend/src/features/overlay-focus` records each overlay's opener at launch and returns focus to it on close. The opener is its pathname, widget, row and control. Transaction entry, the template and recurring-definition editors, transaction detail, keyboard help and the command palette use it. Widget-local confirmations, panels and inline edits restore their own opener or a fallback inside the widget.
- `overlay-focus` resolves shortcuts from the nearest widget wrapper or `data-widget-slot-for` element, then the marked primary. The shell routes list search from current focus and help from the recorded help opener.
- The host supplies each widget id through React context, including across portals. The shortcut store keys groups by owner and id. The shell orders and filters them per the [keyboard rules](webui-design.md#keyboard).
- The transient Zustand editor guard tracks the open editor's id and focus callback. User launches check it before changing state. URL launches take precedence, and the app shell blocks pathname changes for dirty panels.
- Detail owners take `transaction` from `useWidgetUrl(widgetId).key("transaction")`. Opening detail clears all other widget detail keys in the same URL write, keeping the source's history and focus rules.
- A widget marks its no-row fallback with `data-widget-restore-target`, and an overlay may add a last fallback before the page heading.

## Zustand Stores

- Store modules export a `useXStore` hook, narrow selector hooks, snapshot getters, and named action helpers.
- Selector hooks that return object, array, `Map`, or `Set` values use `useShallow`.
- Action helpers must be usable inside and outside React components.
- Action helpers mutate with `useXStore.setState(...)`; do not hide mutations inside React-only hooks.
- Devtools action names use `StoreName/actionName`, e.g. `TransactionsStore/setTransactionPage`.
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
