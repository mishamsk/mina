import { useCallback, useRef } from "react";
import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import { ChartLegend, LineSwatch, seriesSlot } from "@/components/chart-parts";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
} from "@/components/ui/chart";
import { formatFigure, seriesFormat } from "@/features/page-figures";
import { chartTextWidth } from "@/utils/chart-text";

const strokes = [undefined, "6 3", "2 3"];
export const Trend = ({
  formats = {},
  result: { columns, rows },
}: {
  readonly formats?: SqlWidgetConfig["formats"];
  readonly result: SqlWidgetResult;
}) => {
  // Recharts retains cursor coordinates when the periods move. Reset the
  // chart on a new timeline, keeping focus only if it was on the old SVG.
  const restoreFocus = useRef(false);
  const chartRef = useCallback((svg: SVGSVGElement | null) => {
    if (!svg) return;
    if (restoreFocus.current) {
      // Let the automatic Y axis width settle before focus places the cursor.
      requestAnimationFrame(() => {
        if (document.activeElement === document.body) {
          svg.focus({ preventScroll: true });
        }
      });
    }
    return () => {
      restoreFocus.current = document.activeElement === svg;
    };
  }, []);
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
  const points = rows.map((row, index) => ({
    index,
    period: row[0]
      ? formatFigure(row[0], "date", formats[columns[0]?.name ?? ""])
      : "",
    ...Object.fromEntries(
      series.map(({ key }, i) => [
        key,
        row[i + 1] == null ? null : Number(row[i + 1]),
      ]),
    ),
  }));
  const lastTickOverhang = chartTextWidth(points.at(-1)?.period ?? "") / 2;
  return (
    <div className="p-4">
      <ChartLegend
        entries={series.map(({ dash, key, name, slot }) => ({
          key,
          name,
          swatch: <LineSwatch dash={dash} slot={slot} />,
        }))}
      />
      <ChartContainer
        onKeyDownCapture={(event) => {
          // Recharts gives an active hover priority over keyboard navigation.
          if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
            event.target.dispatchEvent(
              new MouseEvent("mouseout", { bubbles: true }),
            );
          }
        }}
        config={config}
        className="aspect-auto h-64 w-full"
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
            tickFormatter={(i) => points[Number(i)]?.period ?? ""}
            minTickGap={12}
          />
          <YAxis
            tickLine={false}
            axisLine={false}
            width="auto"
            tickFormatter={series[0]?.format.axis}
          />
          <ChartTooltip
            isAnimationActive={false}
            filterNull={false}
            content={({ active, label }) => {
              const row = rows[Number(label)];
              if (!active || !row) return null;
              return (
                <div
                  role="status"
                  className="max-w-[75cqw] bg-[var(--border-ink)] p-2 font-mono text-xs wrap-anywhere whitespace-normal text-[var(--frame-foreground)]"
                >
                  {points[Number(label)]?.period}
                  {series.map(({ format, name, key }, i) => {
                    const value = row[i + 1];
                    return (
                      <div key={key}>
                        {name} · {value == null ? "—" : format.exact(value)}
                      </div>
                    );
                  })}
                </div>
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
              isAnimationActive={false}
              connectNulls={false}
            />
          ))}
        </LineChart>
      </ChartContainer>
    </div>
  );
};
