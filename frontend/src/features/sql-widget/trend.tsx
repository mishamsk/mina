import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import {
  ChartLegend,
  ChartTip,
  LineSwatch,
  seriesSlot,
} from "@/components/chart-parts";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
} from "@/components/ui/chart";
import {
  formatFigure,
  numberText,
  seriesFormat,
} from "@/features/page-figures";
import { axisTicks, chartTextWidth, clipChartText } from "@/utils/chart-layout";

import { endHoverOnArrowKey, useChartFocus } from "./use-chart-focus";

const strokes = [undefined, "6 3", "2 3"];
// The room of a label under the axis; the tooltip has the full one.
const longestTick = 120;
export const Trend = ({
  formats = {},
  result: { columns, rows },
}: {
  readonly formats?: SqlWidgetConfig["formats"];
  readonly result: SqlWidgetResult;
}) => {
  const chartRef = useChartFocus();
  const config: ChartConfig = {};
  const series = columns.slice(1).map(({ name }, i) => {
    const key = "s" + String(i);
    const slot = seriesSlot(i);
    config[key] = { label: name, color: slot.ink };
    return {
      name,
      key,
      slot,
      dash: strokes[i % strokes.length],
      format: seriesFormat(formats[name]),
    };
  });
  const axis = columns[0] ?? { name: "", type: "text" };
  const points = rows.map((row, index) => ({
    index,
    period:
      row[0] == null
        ? "—"
        : formatFigure(row[0], axis.type, formats[axis.name]),
    ...Object.fromEntries(
      series.map(({ key }, i) => [
        key,
        row[i + 1] == null ? null : Number(row[i + 1]),
      ]),
    ),
  }));
  const first = series[0];
  const formatTick =
    first && formats[first.name]
      ? first.format.axis
      : (value: number) => numberText(String(value));
  const values = rows.flatMap((row) =>
    row.slice(1).flatMap((value) => (value === null ? [] : [Number(value)])),
  );
  const ticks = axisTicks(
    Math.min(...values),
    Math.max(...values),
    formatTick,
    { zero: false },
  );
  // The axis has room for one line, and Recharts breaks a label at any space but this one.
  const nameTick = (index: number) =>
    clipChartText(points[index]?.period ?? "", longestTick).replaceAll(
      " ",
      "\u00a0",
    );
  const lastTickOverhang = chartTextWidth(nameTick(points.length - 1)) / 2;
  return (
    <>
      <ChartLegend
        entries={series.map(({ dash, key, name, slot }) => ({
          key,
          name,
          swatch: <LineSwatch dash={dash} slot={slot} />,
        }))}
      />
      <ChartContainer
        onKeyDownCapture={endHoverOnArrowKey}
        config={config}
        className="aspect-auto h-64 w-full"
        paperHeight={() => 136}
      >
        <LineChart
          key={rows.map((row) => row[0]).join(",")}
          ref={chartRef}
          data={points}
          accessibilityLayer
          margin={{ right: Math.max(16, lastTickOverhang), top: 8 }}
        >
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey="index"
            tickLine={false}
            axisLine={false}
            tickFormatter={(i) => nameTick(Number(i))}
            minTickGap={12}
            tickMargin={6}
          />
          <YAxis
            tickLine={false}
            axisLine={false}
            interval={0}
            width="auto"
            domain={[ticks[0] ?? 0, ticks.at(-1) ?? 1]}
            tickFormatter={formatTick}
            ticks={ticks}
          />
          <ChartTooltip
            isAnimationActive={false}
            filterNull={false}
            content={({ active, label }) => {
              const row = rows[Number(label)];
              if (!active || !row) return null;
              return (
                <ChartTip
                  title={points[Number(label)]?.period ?? ""}
                  rows={series.map(({ format, name }, i) => {
                    const value = row[i + 1];
                    return {
                      name,
                      value: value == null ? "—" : format.exact(value),
                    };
                  })}
                />
              );
            }}
          />
          {series.map(({ key, name, dash }) => (
            <Line
              key={key}
              name={name}
              dataKey={key}
              stroke={"var(--color-" + key + ")"}
              strokeWidth={2}
              strokeDasharray={dash}
              dot={{ strokeDasharray: "none" }}
              isAnimationActive={false}
              connectNulls={false}
            />
          ))}
        </LineChart>
      </ChartContainer>
    </>
  );
};
