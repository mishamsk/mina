import { Pie, PieChart } from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import {
  BarSwatch,
  ChartTip,
  neutralSlot,
  type SeriesSlot,
  seriesSlot,
} from "@/components/chart-parts";
import { Tooltip } from "@/components/tooltip";
import { ChartContainer, ChartTooltip } from "@/components/ui/chart";
import { formatFigure, seriesFormat } from "@/features/page-figures";
import { clipChartText } from "@/utils/chart-layout";

interface Slice {
  readonly amount: string;
  readonly drawn: number;
  readonly exact: string;
  readonly fill?: string;
  readonly name: string;
  readonly share: string;
  /** Absent for an amount that is not drawn, which has no share. */
  readonly slot?: SeriesSlot;
}

const size = 176;

/** A donut display: a ring around its total, beside a legend with every amount and share. */
export const Donut = ({
  config: { formats },
  result: { chart, columns, rows },
}: {
  readonly config: SqlWidgetConfig;
  readonly result: SqlWidgetResult;
}) => {
  const names = columns[0] ?? { name: "", type: "text" };
  const title = columns[1]?.name ?? "";
  const format = seriesFormat(formats?.[title]);
  const slices = rows.map(([name, amount], index): Slice => {
    const share = chart?.shares?.[index]?.[0];
    // The server names the slice it folds the rest into.
    const folded = name === "Other";
    const slot =
      amount != null && share == null
        ? undefined
        : folded
          ? neutralSlot
          : seriesSlot(index);
    return {
      amount: amount == null ? "—" : format.compact(Number(amount)),
      drawn: Number(amount ?? 0),
      exact: amount == null ? "—" : format.exact(amount),
      fill: slot?.ink,
      name:
        name == null
          ? "—"
          : folded
            ? name
            : formatFigure(name, names.type, formats?.[names.name]),
      share: !slot
        ? ""
        : share == null
          ? "—"
          : formatFigure(share, "decimal", "pct"),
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
              // The column's name stands here whole, where the ring may have to cut it.
              return active && slice ? (
                <ChartTip
                  title={slice.name}
                  rows={[
                    { name: title, value: slice.exact },
                    { name: "Share", value: slice.share },
                  ]}
                />
              ) : null;
            }}
          />
          <Pie
            data={slices.filter(({ slot }) => slot)}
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
        {slices.map(({ amount, exact, name, share, slot }, index) => (
          <Tooltip
            key={index}
            asChild
            label={[name, `${title}: ${exact}`, share]
              .filter(Boolean)
              .join(" · ")}
          >
            <li
              className="grid grid-cols-[12px_minmax(0,1fr)_auto_3.2em] items-center gap-2 py-1.25 leading-[1.4]"
              tabIndex={0}
            >
              <BarSwatch slot={slot} />
              <span className="wrap-anywhere">{name}</span>
              <span className="text-right font-semibold tabular-nums">
                {amount}
              </span>
              <span className="text-muted-foreground text-right tabular-nums">
                {share}
              </span>
            </li>
          </Tooltip>
        ))}
      </ul>
    </div>
  );
};
