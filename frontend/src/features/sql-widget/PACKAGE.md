# frontend/src/features/sql-widget

## Purpose

- Displays a stored SQL report by page and widget ID.

## Implicit Contracts

- [Page reads](../page-reads/PACKAGE.md) owns the request. Retry moves focus to the widget's section before the button unmounts.
- The widget has no heading of its own: only its `title` heads and names it, and its "Refreshing report…" status, a trailing item, shows only beside that heading. The table and chart carry no label of their own.
- Only ordinal keys enter chart styles. Trend tooltips move with the active period without animation. Labels stay plain text. Cells and tooltips keep every digit unless a column's format rounds, an amount to cents or a cell to a compact amount or a percent, and only chart positions use approximate numbers. [Page figures](../page-figures/PACKAGE.md) words every figure.
- A bar chart lays itself out by arithmetic from its container's size, because the room for its labels decides its margins and its margins the bars. Recharts receives explicit ticks, margins, axis sizes and bar widths, so its own sizing never disagrees with the label fit.
- `axisTicks` in `utils/chart-layout` picks the round values of every value axis here but that of shares, which stands on quarters or halves. It takes only values that the axis label writes without rounding. An axis reaches zero unless its chart opts out: the trend does, and a scatter whose values lie far from zero.
- A combined chart is a bar chart with lines, whose labels stand inside the foot of each bar with room for them, because the lines cross its end.
- Recharts walks only category axes by keyboard, so a scatter's arrow keys point at one mark after another, and its tooltip has the one path of a pointer.
- Totals and shares come from the server. The browser sums only positions, and an answer without them draws plain bars.
- A chart whose rows give no mark says `No values to draw.` An amount without a share is one that a chart of shares does not draw, and the answer counts these for the one line under the card's chart.

## Boundaries

- The server selects and executes the saved query and validates the display. This feature owns presentation.
