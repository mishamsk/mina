import { useRef } from "react";
import {
  CartesianGrid,
  Scatter as Marks,
  ScatterChart,
  XAxis,
  YAxis,
  ZAxis,
} from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import {
  ChartLegend,
  ChartMark,
  ChartTip,
  type ChartTipRow,
  MarkSwatch,
} from "@/components/chart-parts";
import {
  ChartContainer,
  ChartTooltip,
  useChartSize,
} from "@/components/ui/chart";
import { formatFigure, seriesFormat } from "@/features/page-figures";
import {
  axisTicks,
  clipChartText,
  longestTextWidth,
} from "@/utils/chart-layout";

type Row = SqlWidgetResult["rows"][number];

interface Mark {
  readonly size: number;
  readonly tip: readonly ChartTipRow[];
  readonly title?: string;
  readonly x: number;
  readonly y: number;
}

interface Axis {
  readonly formatTick: (value: number) => string;
  readonly high: number;
  readonly low: number;
  readonly title: string;
  readonly whole: boolean;
  readonly zero: boolean;
}

interface ScatterModel {
  /** The marks of each series by its name, or all under one empty name. */
  readonly series: readonly (readonly [string, readonly Mark[]])[];
  readonly sized: boolean;
  readonly x: Axis;
  readonly y: Axis;
}

/** Reads the column that one setting names; without the setting nothing reads. */
const namedColumn = (
  { formats }: SqlWidgetConfig,
  { columns }: SqlWidgetResult,
  name?: string,
) => {
  const index = columns.findIndex((column) => column.name === name);
  const type = columns[index]?.type ?? "text";
  const format = name === undefined ? undefined : formats?.[name];
  // A whole number without a format may be a year, which no unit shortens.
  const plain = type === "integer" && !format;
  const { axis, exact } = seriesFormat(format);
  const read =
    (words: (value: string) => string) =>
    (row: Row): string => {
      const value = row[index];
      return value == null ? "—" : words(value);
    };
  return {
    exact: read(plain ? (value) => value : exact),
    formatTick: plain ? String : axis,
    name: name ?? "",
    named: index >= 0,
    number: (row: Row) => (row[index] == null ? null : Number(row[index])),
    text: read((value) => formatFigure(value, type, format)),
    whole: type === "integer",
  };
};

const axisOf = (
  { formatTick, name, whole }: ReturnType<typeof namedColumn>,
  values: readonly number[],
): Axis => {
  const low = Math.min(...values);
  const high = Math.max(...values);
  return {
    formatTick,
    high,
    low,
    title: name,
    whole,
    // Values close together and far from zero, such as years, would crowd at one end of an axis from zero.
    zero:
      low * high <= 0 ||
      high - low > Math.max(Math.abs(low), Math.abs(high)) / 4,
  };
};

const scatterModel = (
  config: SqlWidgetConfig,
  result: SqlWidgetResult,
): ScatterModel => {
  const settings = config.chart ?? {};
  const x = namedColumn(config, result, settings.x);
  const y = namedColumn(config, result, settings.y);
  const size = namedColumn(config, result, settings.size);
  const kind = namedColumn(config, result, settings.series);
  const name = namedColumn(config, result, settings.name);
  const series = new Map<string, Mark[]>();
  for (const row of result.rows) {
    const [across, up] = [x.number(row), y.number(row)];
    if (across === null || up === null) continue;
    const group = kind.named ? kind.text(row) : "";
    const mark = {
      size: Math.max(0, size.number(row) ?? 0),
      tip: [x, y, ...(size.named ? [size] : [])].map((column) => ({
        name: column.name,
        value: column.exact(row),
      })),
      title: name.named ? name.text(row) : group,
      x: across,
      y: up,
    };
    series.set(group, [...(series.get(group) ?? []), mark]);
  }
  const marks = [...series.values()].flat();
  return {
    series: [...series],
    sized: size.named,
    x: axisOf(
      x,
      marks.map((mark) => mark.x),
    ),
    y: axisOf(
      y,
      marks.map((mark) => mark.y),
    ),
  };
};

// The last x label stands centered on the end of its axis, so half of one such as "$112.5k" needs room beside it.
const margin = { bottom: 0, left: 0, right: 26, top: 26 };
const axisTitle = "fill-muted-foreground font-medium";
const itemId = "data-recharts-item-id";

const ScatterPlot = ({
  model: { series, sized, x, y },
}: {
  readonly model: ScatterModel;
}) => {
  const { height, width } = useChartSize();
  const yTicks = axisTicks(y.low, y.high, y.formatTick, y);
  const yRoom = longestTextWidth(yTicks.map(y.formatTick)) + 12;
  const plot = width - yRoom - margin.right;
  const xTicks = axisTicks(x.low, x.high, x.formatTick, {
    ...x,
    steps: 5,
    width: plot,
  });
  const axis = (ticks: readonly number[], { formatTick }: Axis) =>
    ({
      axisLine: false,
      domain: [ticks[0] ?? 0, ticks.at(-1) ?? 1],
      interval: 0,
      tickFormatter: formatTick,
      tickLine: false,
      ticks,
      type: "number",
    }) as const;
  return (
    <ScatterChart
      accessibilityLayer={false}
      margin={margin}
      role="application"
      tabIndex={0}
    >
      <CartesianGrid />
      <XAxis dataKey="x" height={44} {...axis(xTicks, x)} />
      <YAxis dataKey="y" width={yRoom} {...axis(yTicks, y)} />
      <ZAxis
        dataKey={sized ? "size" : undefined}
        domain={[0, "dataMax"]}
        range={sized ? [49, 484] : [81, 81]}
      />
      <text className={axisTitle} x={0} y={12}>
        {clipChartText(y.title, width)}
      </text>
      <text
        className={axisTitle}
        textAnchor="end"
        x={width - margin.right}
        y={height - 6}
      >
        {clipChartText(x.title, plot)}
      </text>
      <ChartTooltip
        cursor={false}
        isAnimationActive={false}
        content={({ active, payload }) => {
          const mark = payload[0]?.payload as Mark | undefined;
          return active && mark ? (
            <ChartTip title={mark.title} rows={mark.tip} />
          ) : null;
        }}
      />
      {series.map(([name, marks], index) => (
        <Marks
          key={name}
          data={marks}
          isAnimationActive={false}
          name={name}
          shape={({ cx, cy, index: place, size, [itemId]: id }) => (
            <ChartMark
              cx={cx}
              cy={cy}
              index={index}
              item={{ [itemId]: id, "data-recharts-item-index": place }}
              size={size}
            />
          )}
        />
      ))}
    </ScatterChart>
  );
};

/** A scatter display: one mark for each row over two titled axes. */
export const Scatter = ({
  config,
  result,
}: {
  readonly config: SqlWidgetConfig;
  readonly result: SqlWidgetResult;
}) => {
  const model = scatterModel(config, result);
  const walked = useRef(0);
  // Recharts moves its keyboard cursor over category axes only, so here a key points at a mark instead.
  const point = (holder: Element, type: "mouseover" | "mouseout", step = 0) => {
    const marks = holder.querySelectorAll(".recharts-scatter-symbol");
    walked.current = Math.min(
      marks.length - 1,
      Math.max(0, walked.current + step),
    );
    marks[walked.current]?.dispatchEvent(
      new MouseEvent(type, { bubbles: true }),
    );
  };
  return (
    <>
      {model.series.length > 1 && (
        <ChartLegend
          entries={model.series.map(([name], index) => ({
            key: name,
            name,
            swatch: <MarkSwatch index={index} />,
          }))}
        />
      )}
      <ChartContainer
        className="aspect-auto h-64 w-full"
        config={{}}
        onBlur={(event) => {
          point(event.currentTarget, "mouseout");
        }}
        onFocus={(event) => {
          if (event.target.matches(":focus-visible"))
            point(event.currentTarget, "mouseover");
        }}
        onKeyDown={(event) => {
          const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
          if (step) point(event.currentTarget, "mouseover", step);
        }}
        paperHeight={() => 200}
      >
        <ScatterPlot model={model} />
      </ChartContainer>
    </>
  );
};
