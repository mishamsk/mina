import type { ReactElement } from "react";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  LabelList,
  XAxis,
  YAxis,
} from "recharts";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import {
  BarShape,
  BarSwatch,
  ChartLegend,
  ChartTip,
  type ChartTipRow,
  HoverBand,
  type SeriesSlot,
  seriesSlot,
} from "@/components/chart-parts";
import {
  ChartContainer,
  ChartTooltip,
  useChartSize,
} from "@/components/ui/chart";
import {
  formatFigure,
  type SeriesFormat,
  seriesFormat,
} from "@/features/page-figures";
import {
  barGap,
  barWidth,
  chartTextWidth,
  clipChartText,
  labelMode,
  longestTextWidth,
  niceTicks,
} from "@/utils/chart-layout";

import { ShareStrip } from "./share-strip";
import { endHoverOnArrowKey, useChartFocus } from "./use-chart-focus";

interface BarSeries {
  readonly format: SeriesFormat;
  readonly key: string;
  readonly light: boolean;
  readonly name: string;
  readonly slot: SeriesSlot;
}

/** One bar or segment. */
interface Mark {
  /** Its length on the value axis, in percent of its row for shares. Null has no bar and no label. */
  readonly drawn: number | null;
  readonly label: string;
}

interface Category {
  readonly marks: readonly Mark[];
  readonly name: string;
  readonly tip: readonly ChartTipRow[];
  /** The value label at the end of a stack. */
  readonly total: string;
}

interface BarModel {
  readonly categories: readonly Category[];
  readonly formatTick: (value: number) => string;
  readonly high: number;
  readonly low: number;
  readonly series: readonly BarSeries[];
  readonly shares: boolean;
  readonly stacked: boolean;
}

const sum = (values: readonly number[]) =>
  values.reduce((total, value) => total + value, 0);

const barSeries = (
  { chart, formats }: SqlWidgetConfig,
  { columns }: SqlWidgetResult,
): BarSeries[] => {
  let slots = 0;
  return columns.slice(1).map(({ name }, index) => {
    const light = index > 0 && (chart?.light?.includes(name) ?? false);
    if (!light) slots += 1;
    return {
      format: seriesFormat(formats?.[name]),
      key: `s${index}`,
      light,
      name,
      slot: seriesSlot(slots - 1),
    };
  });
};

const barModel = (
  config: SqlWidgetConfig,
  result: SqlWidgetResult,
): BarModel => {
  const series = barSeries(config, result);
  const { format } = series[0] ?? { format: seriesFormat() };
  const axis = result.columns[0] ?? { name: "", type: "text" };
  const { shares, totals } = result.chart ?? {};
  const stacked = totals !== undefined;
  const categories = result.rows.map((row, index): Category => {
    const total = totals?.[index] ?? null;
    const cells = series.map((one, column) => ({
      ...one,
      share: shares?.[index]?.[column] ?? null,
      value: row[column + 1] ?? null,
    }));
    return {
      marks: cells.map(({ format, share, value }) => {
        const drawn = shares ? share : value;
        if (drawn === null) return { drawn: stacked ? 0 : null, label: "" };
        return {
          drawn: Number(drawn),
          label: shares
            ? formatFigure(drawn, "decimal", "pct")
            : format.label(Number(drawn)),
        };
      }),
      name:
        row[0] == null
          ? "—"
          : formatFigure(row[0], axis.type, config.formats?.[axis.name]),
      tip: [
        ...cells.map(({ format, name, share, value }) => ({
          name,
          value:
            value === null
              ? "—"
              : share === null
                ? format.exact(value)
                : `${formatFigure(share, "decimal", "pct")} · ${format.exact(value)}`,
        })),
        ...(stacked && !shares && total !== null
          ? [{ name: "Total", value: format.exact(total) }]
          : []),
      ],
      total: total === null || shares ? "" : format.label(Number(total)),
    };
  });
  const ends = categories.flatMap(({ marks }) => {
    const drawn = marks.map((mark) => mark.drawn ?? 0);
    return stacked
      ? [
          sum(drawn.filter((value) => value < 0)),
          sum(drawn.filter((value) => value > 0)),
        ]
      : drawn;
  });
  return {
    categories,
    formatTick: shares ? (value) => `${value}%` : format.axis,
    high: shares ? 100 : Math.max(0, ...ends),
    low: Math.min(0, ...ends),
    series,
    shares: shares !== undefined,
    stacked,
  };
};

/** Where one orientation puts everything. Along runs with the bars' length and across with the categories. */
interface BarLayout {
  readonly bar: number;
  readonly drawName: (
    across: number,
    name: string,
    index: number,
  ) => ReactElement | null;
  /** Draws the value label past the end of a bar or a stack, centered on `across`. */
  readonly drawValue: (
    across: number,
    end: number,
    text: string,
  ) => ReactElement | null;
  readonly margin: {
    readonly bottom: number;
    readonly left: number;
    readonly right: number;
    readonly top: number;
  };
  /** The room of the category names: a width sideways and a height upright. */
  readonly nameRoom: number;
  /** The place of a value along the bars. */
  readonly place: (value: number) => number;
  /** Whether a segment has room for its own value inside. */
  readonly segmentFits: (
    width: number,
    height: number,
    text: string,
  ) => boolean;
  readonly sideways: boolean;
  readonly ticks: readonly number[];
  readonly tickRoom: number;
}

const valueLabel = "fill-foreground font-semibold";
const tickLabel = "fill-muted-foreground";
const shareTicks = [0, 25, 50, 75, 100];

/** The bars of an upright chart and how their value labels stand, which its width decides. */
const uprightBars = (model: BarModel, width: number) => {
  const { categories, series, shares, stacked } = model;
  const ticks = shares ? shareTicks : niceTicks(model.low, model.high);
  const tickRoom = longestTextWidth(ticks.map(model.formatTick)) + 12;
  const right = 8;
  const band = (width - tickRoom - right) / categories.length;
  const bar = barWidth(band, stacked ? 1 : series.length);
  const longest = longestTextWidth(
    categories.flatMap(({ marks, total }) =>
      stacked ? [total] : marks.map(({ label }) => label),
    ),
  );
  const mode = shares
    ? "none"
    : stacked
      ? labelMode(longest, band - 8, band)
      : labelMode(longest, bar + 1, bar + barGap);
  return { band, bar, longest, mode, right, tickRoom, ticks } as const;
};

const uprightLayout = (
  model: BarModel,
  width: number,
  height: number,
): BarLayout => {
  const { categories } = model;
  const { band, bar, longest, mode, right, tickRoom, ticks } = uprightBars(
    model,
    width,
  );
  // Short names such as months thin out. Longer ones wrap once and clip, and thin only when they could not be read.
  const names = categories.map(({ name }) => name);
  const longestName = longestTextWidth(names);
  const short = names.every((name) => name.length <= 5);
  const every = Math.max(
    1,
    Math.ceil((short ? longestName + 6 : Math.min(longestName + 6, 40)) / band),
  );
  const nameWidth = band * every - 4;
  const wraps = (name: string) =>
    chartTextWidth(name) > nameWidth && name.includes(" ");
  const nameRoom = !short && names.some(wraps) ? 40 : 26;
  const top = { level: 24, none: 10, upright: longest + 14 }[mode];
  const [first = 0, last = 1] = [ticks[0], ticks.at(-1)];
  return {
    bar,
    drawName: (across, name, index) => {
      if (index % every !== 0) return null;
      const cut = wraps(name) ? name.indexOf(" ") : name.length;
      return (
        <text
          className={tickLabel}
          textAnchor="middle"
          y={height - nameRoom + 18}
        >
          {[name.slice(0, cut), name.slice(cut + 1)]
            .filter(Boolean)
            .map((line, row) => (
              <tspan key={row} x={across} dy={row * 14}>
                {short ? line : clipChartText(line, nameWidth)}
              </tspan>
            ))}
        </text>
      );
    },
    drawValue: (across, end, text) =>
      mode === "none" ? null : mode === "level" ? (
        <text className={valueLabel} textAnchor="middle" x={across} y={end - 6}>
          {text}
        </text>
      ) : (
        <text
          className={valueLabel}
          transform={`translate(${across + 4} ${end - 6}) rotate(-90)`}
        >
          {text}
        </text>
      ),
    margin: { bottom: 0, left: 0, right, top },
    nameRoom,
    place: (value) =>
      top + ((last - value) / (last - first)) * (height - top - nameRoom),
    segmentFits: (_, height, text) =>
      height >= 16 && chartTextWidth(text) <= bar - 4,
    sideways: false,
    tickRoom,
    ticks,
  };
};

const sidewaysBar = (model: BarModel) =>
  model.stacked || model.series.length === 1 ? 18 : 14;
const sidewaysGap = 2;

/** Sideways rows keep one height, so the chart grows with them. */
const sidewaysHeight = (model: BarModel) => {
  const bars = model.stacked ? 1 : model.series.length;
  const row = bars * sidewaysBar(model) + (bars - 1) * sidewaysGap + 14;
  return 4 + model.categories.length * row + 26;
};

const sidewaysLayout = (model: BarModel, width: number): BarLayout => {
  const { categories, shares, stacked } = model;
  const nameRoom = Math.min(
    width * 0.42,
    longestTextWidth(categories.map(({ name }) => name)) + 14,
  );
  const labels = categories.flatMap(({ marks, total }) =>
    stacked ? [total] : marks.map(({ label }) => label),
  );
  const right = shares ? 20 : longestTextWidth(labels) + 14;
  const plot = width - nameRoom - right;
  let ticks = shares ? shareTicks : niceTicks(model.low, model.high);
  for (let steps = 3; steps > 0; steps -= 1) {
    const longest = longestTextWidth(ticks.map(model.formatTick));
    if (longest + 10 <= plot / (ticks.length - 1)) break;
    ticks = shares
      ? shareTicks.filter((tick) => tick % 50 === 0)
      : niceTicks(model.low, model.high, steps);
  }
  const [first = 0, last = 1] = [ticks[0], ticks.at(-1)];
  return {
    bar: sidewaysBar(model),
    drawName: (across, name) => (
      <text
        className="fill-foreground"
        textAnchor="end"
        x={nameRoom - 8}
        y={across + 4}
      >
        {clipChartText(name, nameRoom - 12)}
      </text>
    ),
    drawValue: (across, end, text) => (
      <text className={valueLabel} x={end + 6} y={across + 4}>
        {text}
      </text>
    ),
    margin: { bottom: 0, left: 0, right, top: 4 },
    nameRoom,
    place: (value) => nameRoom + ((value - first) / (last - first)) * plot,
    segmentFits: (width, _, text) => chartTextWidth(text) <= width - 8,
    sideways: true,
    tickRoom: 26,
    ticks,
  };
};

const BarPlot = ({
  model,
  sideways,
}: {
  readonly model: BarModel;
  readonly sideways: boolean;
}) => {
  const { height, width } = useChartSize();
  const { categories, formatTick, series, shares, stacked } = model;
  const timeline = categories.map(({ name }) => name).join(",");
  const chartRef = useChartFocus();
  const layout = (sideways ? sidewaysLayout : uprightLayout)(
    model,
    width,
    height,
  );
  const nameAxis = {
    axisLine: false,
    dataKey: "index",
    interval: 0,
    tick: ({
      payload,
      x,
      y,
    }: {
      payload: { value: number };
      x: number | string;
      y: number | string;
    }) => (
      <g>
        {layout.drawName(
          Number(sideways ? y : x),
          categories[payload.value]?.name ?? "",
          payload.value,
        )}
      </g>
    ),
    tickLine: false,
    type: "category",
  } as const;
  const valueAxis = {
    axisLine: false,
    domain: [layout.ticks[0] ?? 0, layout.ticks.at(-1) ?? 1],
    interval: 0,
    tickFormatter: formatTick,
    tickLine: false,
    ticks: layout.ticks,
    type: "number",
  } as const;
  return (
    <ComposedChart
      key={timeline}
      ref={chartRef}
      accessibilityLayer
      barGap={sideways ? sidewaysGap : barGap}
      data={categories.map(({ marks }, index) => ({
        index,
        ...Object.fromEntries(
          series.map(({ key }, column) => [key, marks[column]?.drawn ?? null]),
        ),
      }))}
      layout={sideways ? "vertical" : "horizontal"}
      margin={layout.margin}
      stackOffset="sign"
    >
      <CartesianGrid horizontal={!sideways} vertical={sideways} />
      <XAxis
        {...(sideways ? valueAxis : nameAxis)}
        height={sideways ? layout.tickRoom : layout.nameRoom}
      />
      <YAxis
        {...(sideways ? nameAxis : valueAxis)}
        width={sideways ? layout.nameRoom : layout.tickRoom}
      />
      <ChartTooltip
        cursor={<HoverBand count={categories.length} sideways={sideways} />}
        isAnimationActive={false}
        content={({ active, label }) => {
          const category = categories[Number(label)];
          return active && category ? (
            <ChartTip title={category.name} rows={category.tip} />
          ) : null;
        }}
      />
      {series.map(({ key, light, name, slot }, column) => (
        <Bar
          key={key}
          barSize={layout.bar}
          dataKey={key}
          isAnimationActive={false}
          name={name}
          shape={(bar) => <BarShape {...bar} light={light} slot={slot} />}
          stackId={stacked ? "stack" : undefined}
        >
          <LabelList
            dataKey="index"
            content={({ value, viewBox }) => {
              const category = categories[Number(value)];
              const mark = category?.marks[column];
              if (!mark || !viewBox || !("width" in viewBox)) return null;
              const { height = 0, width = 0, x = 0, y = 0 } = viewBox;
              const across = sideways ? y + height / 2 : x + width / 2;
              if (!stacked) {
                return mark.drawn === null
                  ? null
                  : layout.drawValue(
                      across,
                      layout.place(Math.max(0, mark.drawn)),
                      mark.label,
                    );
              }
              return (
                <>
                  {mark.drawn !== 0 &&
                    layout.segmentFits(
                      Math.abs(width),
                      Math.abs(height),
                      mark.label,
                    ) && (
                      <text
                        className={
                          light ? valueLabel : "fill-white font-semibold"
                        }
                        textAnchor="middle"
                        x={x + width / 2}
                        y={y + height / 2 + 4}
                      >
                        {mark.label}
                      </text>
                    )}
                  {column === series.length - 1 &&
                    !shares &&
                    layout.drawValue(
                      across,
                      layout.place(
                        sum(
                          category.marks.map(({ drawn }) =>
                            Math.max(0, drawn ?? 0),
                          ),
                        ),
                      ),
                      category.total,
                    )}
                </>
              );
            }}
          />
        </Bar>
      ))}
    </ComposedChart>
  );
};

/** A bar display: grouped, stacked or shares, upright or sideways. */
export const Bars = ({
  config,
  result,
}: {
  readonly config: SqlWidgetConfig;
  readonly result: SqlWidgetResult;
}) => {
  const model = barModel(config, result);
  const { categories, series } = model;
  const sideways = config.chart?.orientation === "sideways";
  if (sideways && model.shares && categories.length === 1) {
    return (
      <ShareStrip
        entries={series.map(({ format, key, name, slot, light }, column) => ({
          amount: format.compact(Number(result.rows[0]?.[column + 1] ?? 0)),
          exact: categories[0]?.tip[column]?.value ?? "",
          key,
          light,
          name,
          percent: categories[0]?.marks[column]?.drawn ?? 0,
          share: categories[0]?.marks[column]?.label ?? "",
          slot,
        }))}
      />
    );
  }
  return (
    <>
      {series.length > 1 && (
        <ChartLegend
          entries={series.map(({ key, light, name, slot }) => ({
            key,
            name,
            swatch: <BarSwatch light={light} slot={slot} />,
          }))}
        />
      )}
      <ChartContainer
        className="aspect-auto w-full"
        config={{}}
        onKeyDownCapture={endHoverOnArrowKey}
        paperHeight={(width) =>
          sideways
            ? sidewaysHeight(model)
            : uprightBars(model, width).mode === "upright"
              ? 170
              : 150
        }
        style={{ height: sideways ? sidewaysHeight(model) : 256 }}
      >
        <BarPlot model={model} sideways={sideways} />
      </ChartContainer>
    </>
  );
};
