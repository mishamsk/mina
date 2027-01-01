import type { CSSProperties, ReactNode } from "react";
import { DefaultZIndexes, ZIndexLayer } from "recharts";

import { cn } from "@/lib/utils";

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

/** The fill of a block in a series color; a lighter series is the bright form inside an outline of the ink form. */
export const slotStyle = (
  slot?: SeriesSlot,
  light = false,
): CSSProperties | undefined =>
  slot &&
  (light
    ? { backgroundColor: slot.bright, border: `2px solid ${slot.ink}` }
    : { backgroundColor: slot.ink });

/** The square of a series in a legend. Without a slot its cell stays empty. */
export const BarSwatch = ({
  light,
  slot,
}: {
  readonly light?: boolean;
  readonly slot?: SeriesSlot;
}) => (
  <span
    aria-hidden="true"
    className={cn(
      "size-3 shrink-0",
      slot && "border border-[var(--border-ink)]",
    )}
    style={slotStyle(slot, light)}
  />
);

/** A square bar. It draws nothing at zero, where Recharts drops a bar without a shape of its own, label included. */
export const BarShape = ({
  height = 0,
  light,
  slot,
  width = 0,
  x = 0,
  y = 0,
}: {
  readonly height?: number;
  readonly light: boolean;
  readonly slot: SeriesSlot;
  readonly width?: number;
  readonly x?: number;
  readonly y?: number;
}) => {
  // Recharts gives a negative bar a negative length. The outline lies inside the bar, which keeps its width, and is left
  // out where it would leave no bright fill to see.
  const outlined = light && Math.min(Math.abs(width), Math.abs(height)) >= 6;
  const inset = outlined ? 1 : 0;
  const rectangle = {
    height: Math.max(0, Math.abs(height) - 2 * inset),
    width: Math.max(0, Math.abs(width) - 2 * inset),
    x: Math.min(x, x + width) + inset,
    y: Math.min(y, y + height) + inset,
  };
  if (!width || !height) return <g />;
  return outlined ? (
    <rect {...rectangle} fill={slot.bright} stroke={slot.ink} strokeWidth={2} />
  ) : (
    <rect
      {...rectangle}
      fill={light ? slot.bright : slot.ink}
      shapeRendering="crispEdges"
    />
  );
};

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

const overlayLines = [
  { dash: "8 4", dot: "var(--color-class-adjustment-bright)" },
  { dash: "2 8", dot: "var(--card)" },
] as const;

/** How the first and the second line over bars are drawn, for a Recharts `Line`. */
export const overlayLine = (index: number) => {
  const { dash, dot } = overlayLines[index % 2 ? 1 : 0];
  const ring = { fill: dot, stroke: "var(--border-ink)", strokeWidth: 2 };
  return {
    activeDot: { ...ring, r: 6 },
    dot: { ...ring, r: 4, strokeDasharray: "none" },
    isAnimationActive: false,
    stroke: "var(--border-ink)",
    strokeDasharray: dash,
    strokeWidth: 4,
    type: "linear",
  } as const;
};

export const OverlayLineSwatch = ({ index }: { readonly index: number }) => {
  const { dot, stroke, strokeDasharray, strokeWidth } = overlayLine(index);
  return (
    <svg aria-hidden="true" width="28" height="12" className="shrink-0">
      <line
        x2="28"
        y1="6"
        y2="6"
        {...{ stroke, strokeDasharray, strokeWidth }}
      />
      <circle cx="14" cy="6" {...dot} />
    </svg>
  );
};

/** The corners of a square, a diamond and an even triangle around their center, in halves of the width they share. */
const markCorners = [
  "-1,-1 1,-1 1,1 -1,1",
  "0,-1 1,0 0,1 -1,0",
  "0,-0.87 1,0.87 -1,0.87",
] as const;

/**
 * One mark of a scatter's series, by its position. Recharts gives a size as the area of the square as wide, and finds the
 * mark under a finger by the `item` attributes of what it touches.
 */
export const ChartMark = ({
  cx = 0,
  cy = 0,
  index,
  item,
  size = 81,
}: {
  readonly cx?: number;
  readonly cy?: number;
  readonly index: number;
  readonly item?: Readonly<Record<`data-${string}`, number | string>>;
  readonly size?: number;
}) => {
  const { ink } = seriesSlot(index);
  return (
    <polygon
      {...item}
      fill={ink}
      fillOpacity={0.65}
      points={markCorners[index % markCorners.length]}
      stroke={ink}
      strokeWidth={1.5}
      transform={`translate(${cx} ${cy}) scale(${Math.sqrt(size) / 2})`}
      vectorEffect="non-scaling-stroke"
    />
  );
};

export const MarkSwatch = ({ index }: { readonly index: number }) => (
  <svg
    aria-hidden="true"
    width="14"
    height="14"
    className="shrink-0 overflow-visible"
  >
    <ChartMark cx={7} cy={7} index={index} />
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
  <ul className="paper:mb-1.5 mb-4 flex flex-wrap gap-x-4 gap-y-1.5 font-mono text-xs">
    {entries.map(({ key, name, swatch }) => (
      <li key={key} className="flex items-center gap-2 wrap-anywhere">
        {swatch}
        {name}
      </li>
    ))}
  </ul>
);

export interface ChartTipRow {
  readonly name: string;
  readonly value: string;
}

/** The one tooltip of a report chart: the active category or mark, then its values. */
export const ChartTip = ({
  rows,
  title,
}: {
  readonly rows: readonly ChartTipRow[];
  readonly title?: string;
}) => (
  <div
    role="status"
    className="max-w-[75cqw] bg-[var(--border-ink)] p-2 text-xs/normal wrap-anywhere whitespace-normal text-[var(--frame-foreground)]"
  >
    {title && <div className="font-semibold">{title}</div>}
    {rows.map(({ name, value }, index) => (
      <div key={index} className="flex justify-between gap-4">
        <span>{name}</span>
        <span className="shrink-0 whitespace-nowrap tabular-nums">{value}</span>
      </div>
    ))}
  </div>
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
  sideways = false,
  top = 0,
  width = 0,
}: {
  readonly count: number;
  readonly height?: number;
  readonly left?: number;
  readonly payloadIndex?: number | string;
  readonly sideways?: boolean;
  readonly top?: number;
  readonly width?: number;
}) => {
  const index = Number(payloadIndex ?? 0);
  return (
    <ZIndexLayer zIndex={DefaultZIndexes.cursorRectangle}>
      <rect
        className="paper:hidden"
        x={sideways ? left : left + (index * width) / count}
        y={sideways ? top + (index * height) / count : top}
        width={sideways ? width : width / count}
        height={sideways ? height / count : height}
        fill="var(--band)"
        pointerEvents="none"
      />
    </ZIndexLayer>
  );
};
