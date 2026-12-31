import { useState } from "react";
import { Pie, PieChart } from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import {
  BarSwatch,
  ChartTip,
  neutralSlot,
  type SeriesSlot,
  seriesSlot,
} from "@/components/chart-parts";
import { ChartContainer, ChartTooltip } from "@/components/ui/chart";
import { formatFigure, seriesFormat } from "@/features/page-figures";
import { clipChartText } from "@/utils/chart-layout";

interface Slice {
  readonly amount: string;
  readonly drawn: number;
  readonly exact: string;
  readonly fill: string;
  readonly name: string;
  readonly share: string;
  readonly slot: SeriesSlot;
}

const size = 176;

/** A slice's exact amount under its column's whole name, which the ring may have to cut, and its share. */
const SliceTip = ({
  column,
  slice: { exact, name, share },
}: {
  readonly column: string;
  readonly slice: Slice;
}) => (
  <ChartTip
    title={name}
    rows={[
      { name: column, value: exact },
      { name: "Share", value: share },
    ]}
  />
);

/** A donut display: a ring around its total, beside a legend with every amount and share. */
export const Donut = ({
  config: { formats },
  result: { chart, columns, rows },
}: {
  readonly config: SqlWidgetConfig;
  readonly result: SqlWidgetResult;
}) => {
  const [pointed, setPointed] = useState<number>();
  const title = columns[1]?.name ?? "";
  const format = seriesFormat(formats?.[title]);
  const slices = rows.map(([name, amount], index): Slice => {
    const share = chart?.shares?.[index]?.[0];
    // The server names the slice it folds the rest into.
    const slot = name === "Other" ? neutralSlot : seriesSlot(index);
    return {
      amount: amount == null ? "—" : format.compact(Number(amount)),
      drawn: Number(amount ?? 0),
      exact: amount == null ? "—" : format.exact(amount),
      fill: slot.ink,
      name: name ?? "—",
      share: share == null ? "—" : formatFigure(share, "decimal", "pct"),
      slot,
    };
  });
  return (
    <div className="flex flex-col items-center gap-4 font-mono text-xs @min-[28rem]:flex-row @min-[28rem]:gap-6">
      <ChartContainer
        className="aspect-square shrink-0"
        config={{}}
        style={{ width: size }}
      >
        <PieChart accessibilityLayer={false} margin={{}}>
          <ChartTooltip
            isAnimationActive={false}
            content={({ active, payload }) => {
              const slice = payload[0]?.payload as Slice | undefined;
              return active && slice ? (
                <SliceTip column={title} slice={slice} />
              ) : null;
            }}
          />
          <Pie
            data={slices}
            dataKey="drawn"
            endAngle={-270}
            innerRadius="60%"
            isAnimationActive={false}
            outerRadius="100%"
            rootTabIndex={-1}
            startAngle={90}
            stroke="var(--card)"
            strokeWidth={2}
          />
          <text textAnchor="middle" x={size / 2} y={size / 2 + 2}>
            <tspan className="fill-foreground text-xl font-bold">
              {chart?.total == null ? "—" : format.compact(Number(chart.total))}
            </tspan>
            <tspan className="fill-muted-foreground" dy={18} x={size / 2}>
              {clipChartText(title, size * 0.6 - 8)}
            </tspan>
          </text>
        </PieChart>
      </ChartContainer>
      <ul className="w-full min-w-0 divide-y divide-[var(--hairline)]">
        {slices.map((slice, index) => (
          <li
            key={index}
            className="relative grid grid-cols-[12px_minmax(0,1fr)_auto_3.2em] items-center gap-2 py-1.25 leading-[1.4]"
            onBlur={() => {
              setPointed(undefined);
            }}
            onFocus={() => {
              setPointed(index);
            }}
            onKeyDown={({ key }) => {
              if (key === "Escape") setPointed(undefined);
            }}
            onMouseEnter={() => {
              setPointed(index);
            }}
            onMouseLeave={() => {
              setPointed(undefined);
            }}
            tabIndex={0}
          >
            <BarSwatch slot={slice.slot} />
            <span className="wrap-anywhere">{slice.name}</span>
            <span className="text-right font-semibold tabular-nums">
              {slice.amount}
            </span>
            <span className="text-muted-foreground text-right tabular-nums">
              {slice.share}
            </span>
            {pointed === index && (
              <div className="paper:hidden pointer-events-none absolute right-0 bottom-full z-10">
                <SliceTip column={title} slice={slice} />
              </div>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
};
