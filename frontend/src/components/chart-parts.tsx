import type { ReactNode } from "react";
import { DefaultZIndexes, ZIndexLayer } from "recharts";

/** One series color: the ink form it fills with and the bright form of a lighter series beside it. */
export interface SeriesSlot {
  readonly ink: string;
  readonly bright: string;
}

const accentSlots: readonly SeriesSlot[] = [1, 2, 3, 4, 5].map((slot) => ({
  ink: `var(--chart-${slot})`,
  bright: `var(--chart-${slot}-bright)`,
}));

/** The sixth slot, which stands for no series in particular. */
export const neutralSlot: SeriesSlot = {
  ink: "var(--muted-foreground)",
  bright: "var(--hairline)",
};

const slots = [...accentSlots, neutralSlot];

/** The color of a chart's series by its position; a chart with more than six repeats them. */
export const seriesSlot = (index: number): SeriesSlot =>
  slots[index % slots.length] ?? neutralSlot;

export const BarSwatch = ({ slot }: { readonly slot: SeriesSlot }) => (
  <span
    aria-hidden="true"
    className="size-3 shrink-0 border border-[var(--border-ink)]"
    style={{ backgroundColor: slot.ink }}
  />
);

export const LineSwatch = ({
  dash,
  slot,
}: {
  readonly dash?: string;
  readonly slot: SeriesSlot;
}) => (
  <svg aria-hidden="true" width="24" height="12" className="shrink-0">
    <line
      y1="6"
      x2="24"
      y2="6"
      stroke={slot.ink}
      strokeWidth={2}
      strokeDasharray={dash}
    />
  </svg>
);

/** The names of a chart's series above its plot. */
export const ChartLegend = ({
  entries,
}: {
  readonly entries: readonly {
    readonly key: string;
    readonly name: string;
    readonly swatch: ReactNode;
  }[];
}) => (
  <ul className="mb-4 flex flex-wrap gap-x-4 gap-y-1.5 font-mono text-xs">
    {entries.map(({ key, name, swatch }) => (
      <li key={key} className="flex items-center gap-2 wrap-anywhere">
        {swatch}
        {name}
      </li>
    ))}
  </ul>
);

/**
 * The tooltip cursor of every chart over a category axis: a band behind the active category's marks. Recharts supplies
 * all but `count`, the number of categories. The stock cursor of a composed chart is a line, drawn above the bars.
 */
export const HoverBand = ({
  count,
  height = 0,
  left = 0,
  payloadIndex,
  top = 0,
  width = 0,
}: {
  readonly count: number;
  readonly height?: number;
  readonly left?: number;
  readonly payloadIndex?: number | string;
  readonly top?: number;
  readonly width?: number;
}) => (
  <ZIndexLayer zIndex={DefaultZIndexes.cursorRectangle}>
    <rect
      x={left + (Number(payloadIndex ?? 0) * width) / count}
      y={top}
      width={width / count}
      height={height}
      fill="var(--band)"
      pointerEvents="none"
    />
  </ZIndexLayer>
);
