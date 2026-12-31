# frontend

## Purpose

- Boots the TypeScript React browser app served at `/` by `mina serve`.
- Builds its assets into `internal/webui/dist` for the Go embed boundary.

## Implicit Contracts

- The authenticated application mounts the shared browser data router inside the application error boundary and tooltip provider. The DOM RouterProvider enables synchronous navigation for [entry closure](src/features/app-shell/PACKAGE.md).
- The shell stays behind the bootstrap splash until the authentication-status request and persisted UI-state hydration complete; bootstrap failures remain outside the shell.
- Authentication state is in memory only. A `401` from the current authentication generation returns the browser to login, while stale request results cannot overwrite a newer login or logout.
- Global initial heading focus waits for bootstrap and yields to any focused element, including an SVG chart.
- Global focus rings apply to native controls, editable content, keyboard-tab stops, and interactive ARIA roles; programmatic focus on passive headings and surfaces stays unstyled.
- Frontend lint rejects handwritten `fetch`, `XMLHttpRequest`, and `sendBeacon` throughout `src`.
- Outside `src/api`, frontend code imports generated REST runtime operations through configured API entry points; handwritten modules inside `src/api` import them through `generated-access`.
- Global styles keep Markdown headings at or below the widget heading size of a page on screen, not of a group's inner titles or of paper, and suppress list markers for read-only task boxes.
- The `wide-tree` variant measures the nearest container inside `editable-tree` and the viewport elsewhere. The scroller and loading card supply the same breakpoint for [narrow lists](../docs/webui-design.md#stored-list-and-detail-pages).
- Global styles define the `paper` variant and complementary compact/roomy shell variants, of which paper takes the roomy one, fix compact Popover and Select surfaces above the app toolbar, keep transaction action columns bounded, coordinate direct controls with fit-driven and permanent overflow states, and compose phone transaction rows into two visual tiers without changing table semantics.

## Boundaries

- Owns the application entrypoint and frontend build/toolchain configuration.
- Does not own Go asset serving, REST or backend domain behavior, generated API setup, browser-persistence adapters, or route and feature workflows. See [frontend architecture](../docs/frontend-architecture.md).
