# Plan: Overview is a page of widgets

## Goal

Task 1 of the program plan, [Agent-arranged pages of widgets](2026-12-12-agent-arranged-pages.md): Overview renders from one page definition held as data in the frontend, through a widget host that every later task reuses. Overview looks and behaves as before, and this plan fixes the page and widget contract the later tasks inherit. Below, "program Task N" names a task of the program plan.

- Page definition and widget types, and Mina's default Overview definition.
- A widget host: a registry of kinds, layout from width hints, and failures contained per widget.
- Four widget kinds: `flow_report`, `balances`, `month_pulse` and `transactions` in preview form.
- The contract, stated in `docs/frontend-architecture.md`.

## Constraints

- Pure refactor: no stored data, no migration, no REST, CLI or MCP change, no `api/openapi.yaml` or generated-client change, and no new dependency.
- Overview keeps its content, layout at every breakpoint, copy, controls, links, keyboard and focus behavior, test ids, loading skeletons, and its refresh after mutations. The one intended difference is failure presentation, under [Errors](#errors).
- A definition is plain JSON data: snake_case fields, strings, numbers, booleans, arrays and objects only; no functions, components or class instances. Program Task 6 must be able to store it and serve it over REST without reshaping it.
- The widget union needs neither an OpenAPI `discriminator` nor `const`; the MCP generator rejects both. Plain `oneOf` branches told apart by a one-value `kind` enum must be able to express it.
- The flow-report widget's configuration is the flow report's own request configuration, whole. This work must not depend on the open inflation-adjustment change (#30): no code here names `inflation_adjustment` or `inflation_base_period`, and both become widget fields with no widget change once the report accepts them.
- Build only what Overview needs. Out of scope: a URL-state helper, page parameters taken from the route, fixed-height page layouts, the `transactions` full form, configuration fields Overview does not use, and any page, widget or navigation editor.
- Add no browser-local persisted state.
- Do not change `docs/webui-design.md` or `PROJECT_STATE.md`; the program plan gives Overview's wording there to its Task 6.

## Contract

`docs/frontend-architecture.md` becomes the lasting owner of this contract; later program tasks amend it there, not here.

### Page definition

Mina's default Overview:

```json
{
  "id": "overview",
  "title": "Overview",
  "widgets": [
    { "id": "flow", "kind": "flow_report", "config": {} },
    { "id": "balances", "kind": "balances", "config": {} },
    { "id": "month_pulse", "kind": "month_pulse", "width": "narrow", "config": {} },
    { "id": "recent_activity", "kind": "transactions", "width": "wide", "config": { "form": "preview", "limit": 8 } }
  ]
}
```

- `id`: the page's identity. `overview` is the built-in identity a stored page will override.
- `title`: the page heading. Eyebrow, help text and header actions are not definition data; the route screen keeps them.
- `primary_widget`: optional id of the widget that owns the page's unprefixed URL parameters, under [URL rules](#url-rules). Overview names none.
- `widgets`: rendered in this order.
- Widget `id`: required, unique within the page, matching `^[a-z][a-z0-9_]*$`. It keys the widget's state, its URL parameters and its errors.
- Widget `kind` and `config`: both required; `config` is an object whose fields belong to the kind, `{}` when the kind has none.
- Widget `width`: optional coarse hint, `full` (default), `wide` or `narrow`. A `full` widget takes a whole row. Adjacent widgets that are not `full` share one row on wide viewports in proportion to their hints (`narrow` 2, `wide` 3) and stack in definition order below that.

### Kinds

| Kind | Configuration | Owning feature |
| --- | --- | --- |
| `flow_report` | The household flow report's request configuration, every field optional, named as the request names them | `entity-overviews` |
| `balances` | None | `overview` |
| `month_pulse` | None | `overview` |
| `transactions` | `form`: `preview`; `limit`: number of rows | `ledger` |

- The `flow_report` configuration type derives from the generated request type of the household flow report, so a field the report gains becomes a widget field when the client is regenerated.
- The widget sends every configured field on every request, overlaid by what its controls changed. A configured field that has no control is never dropped.
- `transactions` in preview form is Overview's recent activity as it is today: the compact line list, its View all link and its row links into Transactions. Program Task 3 adds the full form to this kind; program Task 5 decides how the kind expresses the Category and Tag transaction preview, which looks different today.

### Widgets and the host

- A widget receives its page id, its widget id and its configuration, and nothing else.
- A widget loads its own data through `frontend/src/api` entry points and renders its own heading, skeleton, empty state and content.
- A widget honors every field of its configuration. An omitted field means Mina's default for that field; a field the widget ignores is a defect.
- A widget never reads or writes another widget's state.
- After a mutation, every loaded widget refreshes as Overview's blocks do today. A refresh never bootstraps a widget that has not loaded.
- The host renders the widgets in order, lays them out from `width`, and knows kinds only through the registry.

### State

- Fetched data: disposable snapshots keyed by normalized request parameters, as `docs/frontend-architecture.md` already rules. Widgets may share them.
- Session state, such as the flow report's control selections: keyed by page id and widget id, so two widgets of one kind never share it. It starts from the configuration, the person's changes override it while the app stays open, and a reload returns to the configuration. This is how Overview's flow controls behave today.
- URL state: under the rules below.

### Errors

- Each widget loads and fails alone. Its error renders where the widget sits; the other widgets load and stay usable.
- One shared presentation serves every kind and follows the error-state rule in `docs/webui-design.md`: a plain-language message, the machine-readable error expandable beneath it, and Retry.
- A widget that already has a snapshot keeps it visible and shows the error with it, as the flow report does today.
- A kind missing from the registry and a render failure inside a widget show the same error in place; a render failure is logged.
- This replaces Overview's page-wide "could not be loaded" alert and its all-or-nothing first load. It shows only when a read fails.

### URL rules

No Overview widget owns URL state, so this work builds no URL helper. Program Task 2 builds the first one against these rules.

- An absent parameter means the widget's configured default. A present parameter wins over the configuration.
- Every parameter whose default a configuration can set has an explicit value meaning "cleared", defined by its kind, so a filter the person cleared stays cleared.
- A widget writes a parameter only while its state differs from its configured default and removes it otherwise. Under Mina's default definitions, URLs are exactly today's.
- Existing parameter names and value formats keep their meaning. A kind may add a value; it never reinterprets one.
- The page's `primary_widget` uses unprefixed parameter names. Every other widget's parameters are named `<widget id>.<name>`. A built-in page names the widget that owns its existing parameters.
- Parameters owned by shell overlays, such as `entry`, belong to no widget and are never prefixed.
- URL-owned state has no second copy: a widget derives it from the location on every change, so reload, Back and Forward restore it. A write keeps the push-or-replace choice its screen makes today and preserves every parameter the widget does not own.
- State that is not in the URL today stays session state. Moving it into the URL is a behavior change that needs its own decision.

### Where things live

- `frontend/src/models`: the page definition and widget types, and Mina's default page definitions as data.
- `frontend/src/features/widget-host`: the host, the kind registry and per-widget failure containment.
- The feature that owns a product area owns its widget kinds, as in the table above.
- `frontend/src/components`: the shared in-place error presentation.
- `frontend/src/pages`: a route screen renders the page header and hands a definition to the host.

## Success Criteria

- [ ] Overview renders only from Mina's default Overview definition through the widget host: removing, reordering or reconfiguring an entry in that definition changes the screen with no other code change.
- [ ] Before-and-after Overview screenshots match. Both sets come from `just ui-evidence` demo data at a 1440x900 viewport, cover the whole page, are captured on the same day, and set the flow report's final period to May 2026 through its range control. Before is this branch's base; after is its head.
- [ ] A screenshot from the same setup shows one uncommitted variant of the definition: a single `flow_report` widget with `{ "grain": "month", "period_count": 6, "named_series_count": 10, "anchor_date": "2026-05-31" }`. It shows only the flow report, six monthly periods ending May 2026 and ten named series. The variant is discarded, never committed.
- [ ] `just test-frontend-e2e` passes with no existing test under `frontend/tests/e2e/` changed.
- [ ] One added end-to-end test fails a single widget's read and shows that widget's error in place while the other three widgets render.
- [ ] No code names the inflation fields, and the flow-report request is built from the whole configuration, not from a list of named fields.
- [ ] `docs/frontend-architecture.md` states the page and widget contract and where widgets and page definitions live; the package docs of every touched package state the new ownership.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] The pull request carries the three screenshot sets, attached as `AGENTS.md` describes.
- [ ] Program Task 1's two checkboxes in the [program plan](2026-12-12-agent-arranged-pages.md) are ticked.
- [ ] When the PR owner calls for it after the pull request converges, move this plan to `docs/plans/completed/` in a doc-only commit.

## Tasks

### Task 1: Overview's four blocks load, refresh and fail independently

Capture the before screenshots first, from the branch's base. Then split Overview's combined snapshot: the flow report, balances, month pulse and recent activity each own their load, refresh and error state in the owning feature named under [Kinds](#kinds), and show errors as [Errors](#errors) describes. The existing dashboard still composes them.

- [ ] The before screenshots exist, captured as Success Criteria describes.
- [ ] The combined Overview snapshot and its page-wide loading and error state are gone, and every mutation that refreshed Overview still refreshes each loaded block.
- [ ] The added end-to-end test passes and no existing test changed.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(frontend): load Overview blocks independently`.

### Task 2: Overview renders from its page definition

Add the definition and widget types, Mina's default Overview definition, the widget host and the registry of four kinds, placed as [Where things live](#where-things-live) says. The Overview route screen hands the definition to the host, and the dashboard composition is removed. Write the contract into `docs/frontend-architecture.md` in that document's short, evergreen style.

- [ ] Overview renders from the definition, and the flow report sends its whole configuration.
- [ ] `docs/frontend-architecture.md` and the touched package docs are updated in this commit.
- [ ] `just pre-commit`, `just test` and `just test-frontend-e2e` pass.
- [ ] Commit as `refactor(frontend): render Overview from a page definition`.

### Task 3: Evidence

Capture the after screenshots and the variant screenshot, attach all three sets to the pull request, and tick program Task 1's checkboxes.

- [ ] After matches before, and the variant shows what Success Criteria describes.
- [ ] The working tree holds no trace of the variant.
- [ ] Commit as `docs(plans): tick Overview as a page of widgets`.
