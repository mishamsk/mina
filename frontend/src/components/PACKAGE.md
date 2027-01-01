# frontend/src/components

## Purpose

- Provides shared presentational components and UI-wide interaction primitives.

## Implicit Contracts

- `chart-parts` supplies the series colors by position, swatches, bar shapes, scatter marks, the lines drawn over bars, the hover band and the usual legend and tooltip, so no feature keeps a palette. A feature whose legend or tooltip does more, such as one that carries amounts, draws its own from these parts. `HoverBand` needs the number of categories and one equal band for each.
- Row keyboard and pointer handlers share the interactive-target guard with link activation so nested controls retain their own behavior.

- `fixedPageClassName` and `fillScrollerClassName` in `reference-table-frame` let go of height and scrolling on paper, and no table control prints but the checkboxes of Edit mode.
- `fixedPageClassName` in `reference-table-frame` bounds roomy pages to the canvas, establishes the containing block for absolute descendants, and clips overflow with physical padding for pixel shadows/focus outlines; compensating margins preserve the content inset, and compact pages retain document flow. Flexing content slots reserve space for headers and banners.
- `fillScrollerClassName` is the only statement of how a table behaves in a `fill` widget: it goes on the one element that holds the rows, beneath sticky headers, and on the one that holds loading, error or empty content; `fillStateClassName` adds compensated padding for the shadow of a card inside it. Every element up to the widget's wrapper passes the height down, or the content grows the page. Outside a `fill` widget it reserves nothing.
- `ActionButton` is held but stays focusable while an action runs, so focus survives it, and hands its handler the control to return focus to.
- Navigable rows mark their primary anchor with `data-row-link`; shared row activation delegates to it and yields to nested controls and native gestures. Navigation side-effect callbacks run only for plain primary activation, following the [web UI link rule](../../../docs/webui-design.md#navigation-links).
- Tooltip Escape dismisses the tooltip, then forwards one Escape to the original target so the active overlay's Escape ladder can continue. It ignores an Escape another overlay has already handled.
- Persistent forced tooltips ignore hover-close transitions but retain ordinary Escape dismissal and forwarding.
- Focusable tooltip wrapper triggers must supply an accessible trigger label. A focused wrapper that stops being focusable hands focus to the control it wraps.
- Shortcut tooltips opt into `hoverOnly`; this suppresses focus opening without changing native button semantics, refs, or tab order, while unrelated tooltip focus behavior stays unchanged.
- Use `focusWithoutTooltip` for programmatic focus recovery when a focus tooltip must not flash.
- Confirmation dialogs default to cancelling on Escape while idle; `escapeAction="confirm"` invokes the enabled confirm action instead; pending actions keep the dialog open, while an independently disabled confirm action never disables Cancel or the default cancel-on-Escape behavior and can expose its caller-supplied reason through the shared tooltip. They suppress automatic close-focus restoration, so callers recover focus, and keep their title and actions visible while oversized body content scrolls; actions wrap when their labels exceed the available row width. Their action row exposes only its two buttons as tab stops; pending or disabled buttons with tooltips stay focusable with guarded activation. Initial focus defaults to Cancel, supports a confirm-first opt-in, and gives an explicit `initialFocusRef` precedence.
- `useOutsidePointerClose` ignores presses on toasts (`[data-slot='toast']`), confirmations (`role="alertdialog"`) and modal backdrops (`data-modal-overlay`) so the panel underneath stays open.
- Focus restoration identifies a closing confirmation by `[data-slot='confirmation-dialog-content']`.
- The confirmation backdrop prevents the default `onMouseDown` action to keep focus in the dialog.
- `sidePanelClassName` is the frame of every edit panel and move dialog; it clears the compact toolbar. `sidePanelHeaderClassName` is its header, which stays put because only the body below it scrolls.
- The compact actions column follows the [tree breakpoint](../../PACKAGE.md) so Tags can fold by table width and Members by viewport width.
- Foldable `RowActions` keeps designated low-frequency buttons in persistent overflow and switches that menu to the complete action set when the direct cluster folds for fit, including while the menu is open; `alwaysOverflow` requires `foldable`, and if unfolding removes the focused action, focus moves to the first remaining action after render.
- The `RowActions` overflow menu closes before it runs the selected action, so an overlay the action opens can take focus at once. Closing restores the overflow trigger only while focus remains in the closing menu; a selected action that moved focus to another surface retains it.
- `MobileTableControls` keeps each control source mounted while moving it between its roomy inline slot and the app-shell compact Controls sheet, exposes a source-aware trigger for the shared bottom toolbar with an explanatory tooltip when unavailable, closes when that trigger leaves the rendered layout, and hands focus between the trigger and visible inline controls whenever the shell mode changes. Compact nested popovers and selects overlay without dismissing their parent Controls or Edit sheet, retain the parent combobox and its draft, reveal the parent on dismissal, and keep iOS form text at 16px to avoid focus zoom. The transaction Edit dock uses the same registered-source contract for its conditional compact toolbar action, closes its compact sheet when returning to the roomy shell, and restores the dock in layout without losing focus. Global toasts clear the compact toolbar. Sources group under the `TableControlsGroupContext` around them, and the sheet labels each group when it holds more than one.

## Boundaries

- Owns: shared presentation, responsive full-page table frames and controls, and app-specific wrappers around `components/ui` primitives.
- Does not own: route behavior, Mina-specific workflows, API access, URL state, or browser persistence.
