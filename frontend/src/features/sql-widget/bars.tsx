import type { ReactElement } from "react";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  LabelList,
  Line,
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
  overlayLine,
  OverlayLineSwatch,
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
  axisTicks,
  barGap,
  barWidth,
  chartTextWidth,
  labelMode,
  longestTextWidth,
  wrapChartText,
} from "@/utils/chart-layout";

import { ShareStrip } from "./share-strip";
import { endHoverOnArrowKey, useChartFocus } from "./use-chart-focus";

interface Series {
  /** Its place among the columns the query returns. */
  readonly column: number;
  readonly format: SeriesFormat;
  readonly key: string;
  readonly name: string;
}

interface BarSeries extends Series {
  readonly light: boolean;
  readonly slot: SeriesSlot;
}

/** One bar or segment. */
interface Mark {
  /** Its length on the value axis, in percent of its row for shares. Null has no bar and no label. */
  readonly drawn: number | null;
  readonly label: string;
}

interface Category {
  /** The place of each line over the bars. */
  readonly line: readonly (number | null)[];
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
  readonly lines: readonly Series[];
  readonly low: number;
  readonly series: readonly BarSeries[];
  readonly shares: boolean;
  readonly stacked: boolean;
}

const sum = (values: readonly number[]) =>
  values.reduce((total, value) => total + value, 0);

/** The numeric columns in their order, those drawn as lines apart from the bars. */
const chartSeries = (
  { chart, formats }: SqlWidgetConfig,
  { columns, display }: SqlWidgetResult,
): { readonly lines: Series[]; readonly series: BarSeries[] } => {
  const lines: Series[] = [];
  const series: BarSeries[] = [];
  let slots = 0;
  columns.forEach(({ name }, column) => {
    if (column === 0) return;
    const one = {
      column,
      format: seriesFormat(formats?.[name]),
      key: `s${column}`,
      name,
    };
    if (display === "combo" && chart?.lines?.includes(name)) {
      lines.push(one);
      return;
    }
    const light = series.length > 0 && (chart?.light?.includes(name) ?? false);
    if (!light) slots += 1;
    series.push({ ...one, light, slot: seriesSlot(slots - 1) });
  });
  return { lines, series };
};

const barModel = (
  config: SqlWidgetConfig,
  result: SqlWidgetResult,
): BarModel => {
  const { lines, series } = chartSeries(config, result);
  const inOrder = [...series, ...lines].sort((a, b) => a.column - b.column);
  const { format } = series[0] ?? lines[0] ?? { format: seriesFormat() };
  const axis = result.columns[0] ?? { name: "", type: "text" };
  const { shares, totals } = result.chart ?? {};
  const stacked = totals !== undefined;
  const categories = result.rows.map((row, index): Category => {
    const total = totals?.[index] ?? null;
    const cell = <T extends Series>(one: T) => ({
      ...one,
      share: shares?.[index]?.[one.column - 1] ?? null,
      value: row[one.column] ?? null,
    });
    return {
      line: lines.map(({ column }) =>
        row[column] == null ? null : Number(row[column]),
      ),
      marks: series.map(cell).map(({ format, share, value }) => {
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
        ...inOrder.map(cell).map(({ format, name, share, value }) => ({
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
  const ends = categories.flatMap(({ line, marks }) => {
    const drawn = [...marks.map((mark) => mark.drawn), ...line].map(
      (value) => value ?? 0,
    );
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
    lines,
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
  /** Draws a value label from `end` on, centered on `across`. An upright chart's may hang down from there. */
  readonly drawValue: (
    across: number,
    end: number,
    text: string,
    className?: string,
    hanging?: boolean,
  ) => ReactElement | null;
  /** The length a bar needs to hold a value label inside its foot. */
  readonly footNeeds: (text: string) => number;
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
  readonly ticks: readonly number[];
  readonly tickRoom: number;
}

const nameLineHeight = 14;

const NameLines = ({
  lines,
  x,
}: {
  readonly lines: readonly string[];
  readonly x: number;
}) =>
  lines.map((line, row) => (
    <tspan key={row} x={x} dy={row && nameLineHeight}>
      {line}
    </tspan>
  ));

const valueLabel = "fill-foreground font-semibold";
const valueLabelOnInk = "fill-white font-semibold";
const tickLabel = "fill-muted-foreground";
const shareTicks = [0, 25, 50, 75, 100];
const longestShareTick = chartTextWidth("100%") + 10;

/** The bars of an upright chart and how their value labels stand, which its width decides. */
const uprightBars = (model: BarModel, width: number) => {
  const { categories, series, shares, stacked } = model;
  const ticks = shares
    ? shareTicks
    : axisTicks(model.low, model.high, model.formatTick);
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
      : labelMode(
          longest,
          bar + 1,
          // The next bar is in the same group or starts the next one, whichever is closer.
          Math.min(bar + barGap, band - (series.length - 1) * (bar + barGap)),
        );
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
  const linesOf = (name: string) =>
    short ? [name] : wrapChartText(name, band * every - 4);
  const nameRoom = names.some((name) => linesOf(name).length > 1) ? 40 : 26;
  // Lines cross the bars' ends, so a chart with lines labels its bars inside their foot.
  const top = model.lines.length
    ? 12
    : { level: 24, none: 10, upright: longest + 14 }[mode];
  const [first = 0, last = 1] = [ticks[0], ticks.at(-1)];
  return {
    bar,
    drawName: (across, name, index) =>
      index % every === 0 ? (
        <text
          className={tickLabel}
          textAnchor="middle"
          y={height - nameRoom + 18}
        >
          <NameLines lines={linesOf(name)} x={across} />
        </text>
      ) : null,
    drawValue: (across, end, text, className = valueLabel, hanging = false) =>
      mode === "none" ? null : mode === "level" ? (
        <text
          className={className}
          textAnchor="middle"
          x={across}
          y={hanging ? end + 15 : end - 6}
        >
          {text}
        </text>
      ) : (
        <text
          className={className}
          textAnchor={hanging ? "end" : "start"}
          transform={`translate(${across + 4} ${hanging ? end + 6 : end - 6}) rotate(-90)`}
        >
          {text}
        </text>
      ),
    footNeeds: (text) => (mode === "level" ? 20 : chartTextWidth(text) + 8),
    margin: { bottom: 0, left: 0, right, top },
    nameRoom,
    place: (value) =>
      top + ((last - value) / (last - first)) * (height - top - nameRoom),
    segmentFits: (_, height, text) =>
      height >= 16 && chartTextWidth(text) <= bar - 4,
    tickRoom,
    ticks,
  };
};

const sidewaysBar = (model: BarModel) =>
  model.stacked || model.series.length === 1 ? 18 : 14;

/** Sideways rows keep one height, so the chart grows with them. */
const sidewaysHeight = (model: BarModel) => {
  const bars = model.stacked ? 1 : model.series.length;
  const row = bars * sidewaysBar(model) + (bars - 1) * barGap + 14;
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
  const ticks = shares
    ? shareTicks.filter(
        (tick) => plot >= 4 * longestShareTick || tick % 50 === 0,
      )
    : axisTicks(model.low, model.high, model.formatTick, { width: plot });
  const [first = 0, last = 1] = [ticks[0], ticks.at(-1)];
  return {
    bar: sidewaysBar(model),
    drawName: (across, name) => {
      const lines = wrapChartText(name, nameRoom - 12);
      return (
        <text
          className="fill-foreground"
          textAnchor="end"
          y={across + 4 - ((lines.length - 1) * nameLineHeight) / 2}
        >
          <NameLines lines={lines} x={nameRoom - 8} />
        </text>
      );
    },
    drawValue: (across, end, text) => (
      <text className={valueLabel} x={end + 6} y={across + 4}>
        {text}
      </text>
    ),
    footNeeds: () => Infinity,
    margin: { bottom: 0, left: 0, right, top: 4 },
    nameRoom,
    place: (value) => nameRoom + ((value - first) / (last - first)) * plot,
    segmentFits: (width, _, text) => chartTextWidth(text) <= width - 8,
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
  const { categories, formatTick, lines, series, shares, stacked } = model;
  const timeline = categories.map(({ name }) => name).join(",");
  const chartRef = useChartFocus();
  const layout = (sideways ? sidewaysLayout : uprightLayout)(
    model,
    width,
    height,
  );
  // Only bars make Recharts center each category in its band. Lines alone need this room for it.
  const edge = series.length
    ? 0
    : (width - layout.tickRoom - layout.margin.right) / categories.length / 2;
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
      barGap={barGap}
      data={categories.map(({ line, marks }, index) => ({
        index,
        ...Object.fromEntries(
          series.map(({ key }, bar) => [key, marks[bar]?.drawn ?? null]),
        ),
        ...Object.fromEntries(lines.map(({ key }, over) => [key, line[over]])),
      }))}
      layout={sideways ? "vertical" : "horizontal"}
      margin={layout.margin}
      stackOffset="sign"
    >
      <CartesianGrid horizontal={!sideways} vertical={sideways} />
      <XAxis
        {...(sideways ? valueAxis : nameAxis)}
        height={sideways ? layout.tickRoom : layout.nameRoom}
        padding={{ left: edge, right: edge }}
      />
      <YAxis
        {...(sideways ? nameAxis : valueAxis)}
        width={sideways ? layout.nameRoom : layout.tickRoom}
      />
      <ChartTooltip
        cursor={<HoverBand count={categories.length} sideways={sideways} />}
        filterNull={false}
        isAnimationActive={false}
        content={({ active, label }) => {
          const category = categories[Number(label)];
          return active && category ? (
            <ChartTip title={category.name} rows={category.tip} />
          ) : null;
        }}
      />
      {series.map(({ key, light, name, slot }, bar) => (
        <Bar
          key={key}
          barSize={layout.bar}
          dataKey={key}
          isAnimationActive={false}
          name={name}
          shape={(shape) => <BarShape {...shape} light={light} slot={slot} />}
          stackId={stacked ? "stack" : undefined}
        >
          <LabelList
            dataKey="index"
            content={({ value, viewBox }) => {
              const category = categories[Number(value)];
              const mark = category?.marks[bar];
              if (!mark || !viewBox || !("width" in viewBox)) return null;
              const { height = 0, width = 0, x = 0, y = 0 } = viewBox;
              const across = sideways ? y + height / 2 : x + width / 2;
              if (!stacked) {
                if (mark.drawn === null) return null;
                // Beside lines a label stands in its bar's foot, or past the end of a bar too short to hold it. There is
                // room above zero only for an axis that reaches above it.
                if (lines.length) {
                  const inFoot =
                    Math.abs(height) >= layout.footNeeds(mark.label);
                  return layout.drawValue(
                    across,
                    layout.place(inFoot ? 0 : mark.drawn),
                    mark.label,
                    inFoot && !light ? valueLabelOnInk : valueLabel,
                    mark.drawn < 0 || layout.ticks.at(-1) === 0,
                  );
                }
                return layout.drawValue(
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
                        className={light ? valueLabel : valueLabelOnInk}
                        textAnchor="middle"
                        x={x + width / 2}
                        y={y + height / 2 + 4}
                      >
                        {mark.label}
                      </text>
                    )}
                  {bar === series.length - 1 &&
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
      {lines.map(({ key, name }, index) => (
        <Line key={key} dataKey={key} name={name} {...overlayLine(index)} />
      ))}
    </ComposedChart>
  );
};

/** A bar display, grouped, stacked or shares, upright or sideways, or a combined one with lines over its bars. */
export const Bars = ({
  config,
  result,
}: {
  readonly config: SqlWidgetConfig;
  readonly result: SqlWidgetResult;
}) => {
  const model = barModel(config, result);
  const { categories, lines, series } = model;
  const sideways =
    result.display === "bar" && config.chart?.orientation === "sideways";
  if (sideways && model.shares && categories.length === 1) {
    return (
      <ShareStrip
        entries={series.map(({ column, format, key, name, slot, light }, i) => {
          const amount = result.rows[0]?.[column];
          const share = result.chart?.shares?.[0]?.[column - 1];
          return {
            amount: amount == null ? "—" : format.compact(Number(amount)),
            exact: categories[0]?.tip[i]?.value ?? "",
            key,
            light,
            name,
            percent: categories[0]?.marks[i]?.drawn ?? 0,
            share: categories[0]?.marks[i]?.label ?? "",
            slot: amount != null && share == null ? undefined : slot,
          };
        })}
      />
    );
  }
  return (
    <>
      {series.length + lines.length > 1 && (
        <ChartLegend
          entries={[
            ...series.map(({ key, light, name, slot }) => ({
              key,
              name,
              swatch: <BarSwatch light={light} slot={slot} />,
            })),
            ...lines.map(({ key, name }, index) => ({
              key,
              name,
              swatch: <OverlayLineSwatch index={index} />,
            })),
          ]}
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
