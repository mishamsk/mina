# frontend/src/hooks

## Purpose

- Owns generic reusable React hooks for layout observation and input boundaries.

## Implicit Contracts

- Roving rows share one row Tab stop, expose a caller-supplied stable row key as `data-focus-row`, clamp movement and shrinking lists, adopt focused rows, including a focused row that moved, and clear sticky table headers and scroll before focusing without browser scrolling, a clearance `scrollRowIntoView` shares with callers; an opt-in entry contract consumes one identity-keyed focus attempt when its initial result settles, can select a caller-restored initial row, and delegates live eligibility to its caller. Only the active row's nested controls enter the Tab sequence, with explicit indexes preserving WebKit access to native links and buttons. Controls with changing eligibility can declare their current Tab index with `data-roving-tab-index`. Reconciliation observes only the rows' parent container and rebinds when it changes. Activation, movement, and custom row-key side effects belong to callers behind the hook's interactive-target guard, and nested controls retain their own keys. Active-row fill is scoped to focus within the row.

- Accelerator observation listens only while enabled, clears on blur or visibility changes, and supports Meta-only picker presentation; activation decisions belong to event handlers.

- Shortcut registration passes the same group to both callbacks so cleanup can identify its owner. Keep the group and callbacks stable until registration changes.

- `useElementOverflow` tracks the attached element through layout, child, and content changes; a detached ref is not overflowing. The default tolerance is one pixel. Pass zero to detect single-pixel clipping.
- `useElementSize` measures synchronously in a layout effect, so what depends on it paints once at its size. It measures again in the turn that lays the page out for paper.
- `watchPrinting` puts the root's `paper` class on before it redraws synchronously and takes it off after printing; `usePaper` is for what CSS cannot size. App startup registers it once.
- `useOutsidePointerClose` closes on capture-phase outside `pointerdown` but treats the referenced panel, dialogs, alert dialogs, modal backdrops, popovers, pickers, selects, tooltips and toasts as inside. Callers add selectors for anything else that leaves the panel open, such as rows, page help or a working panel without a dialog role.

## Boundaries

- Owns generic hooks reusable outside a Mina-specific feature.
- Does not own feature dismissal policy, focus recovery, route state, stores, API access, or persistence.
