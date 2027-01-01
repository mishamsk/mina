# frontend/src/components/ui

## Purpose

- Owns source-managed shadcn/Radix primitives and Mina-wide visual variants.

## Implicit Contracts

- Keyboard chips render the Mod token deterministically as Cmd/Ctrl; they carry no keyboard behavior.

- Treat shadcn-generated files as app source, not replaceable dependencies.
- Preserve overlay portals, stack order, `data-slot` names, and Radix state attributes: feature close logic and global shortcut blocking coordinate through them.
- Popover and Select option surfaces owned by compact table controls become viewport-fixed, full-width bottom sheets; compact Select triggers keep controlling their viewport listbox, and feature picker Popovers opt into a compact Back action outside any listbox semantics. Back closes its layer through the layer's own open state, never through a key event that an overlay beside it could claim.
- `SelectItem` keeps `data-testid="select-option-{value}"` for browser automation.
- Tabs use roving focus with arrow, Home, and End navigation, label their panel, and mount only the active panel.
- The shared chart primitive owns Recharts context, semantic color variables, responsive framing, and tooltip presentation; keyboard-driven tooltip changes use a polite live region. Features provide complete datasets and draw legends in HTML instead of the Recharts one. Chart text is 12px mono, whose width `utils/chart-layout` states.
- `ChartContainer` measures its own holder before the first paint and passes the numbers to Recharts, which then never measures the chart's outer size. The chart lies out of the holder's flow, so the holder can shrink under it. `useChartSize` gives a chart the same numbers. `paperHeight` replaces the holder's height on paper; without it the chart keeps the one its classes give.
- A `Button` does not print.

## Boundaries

- Owns low-level visual and accessible primitive composition.
- App-specific shared components and features own workflow behavior, including overlay state, Escape handling, and focus recovery.
- Does not own routes, REST state, browser persistence, or product behavior.
