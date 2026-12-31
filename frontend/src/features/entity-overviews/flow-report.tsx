/* eslint-disable @typescript-eslint/no-unsafe-member-access */
import { Eye, EyeOff, Minus, Plus } from "pixelarticons/react";
import { useId, useMemo } from "react";
import { Link } from "react-router";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Line,
  XAxis,
  YAxis,
} from "recharts";

import type {
  AccountingHistoryRange,
  HouseholdFlowBreakdownSeries,
  HouseholdFlowDataset,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import { householdFlowSelectionFromDataset } from "@/api";
import {
  BarSwatch,
  HoverBand,
  overlayLine,
  seriesSlot,
} from "@/components/chart-parts";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@/components/ui/chart";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { UnconvertedDisclosure } from "@/components/unconverted-disclosure";
import { formatDecimalAmount } from "@/features/ledger";
import { seriesFormat } from "@/features/page-figures";
import {
  anchorDateFromPeriod,
  FlowWindowControl,
  monthLabel,
  periodLabel,
  useHistoryRange,
} from "@/features/period-control";
import { axisTicks } from "@/utils/chart-layout";

import { FlowReportDetails } from "./flow-report-details";
import {
  type InflationIndexReadinessState,
  useInflationIndexReadiness,
} from "./use-inflation-index-readiness";

type ChartDatum = Record<string, number | string | null> & {
  readonly period: string;
  readonly periodLabel: string;
};

const formatUSDAmount = (amount: string, positiveSign = false): string =>
  `≈ ${formatDecimalAmount(amount, "USD", { positiveSign })}`;

const USDValue = ({
  amount,
  positiveSign = false,
}: {
  readonly amount: string | null;
  readonly positiveSign?: boolean;
}) =>
  amount === null ? (
    "Unavailable"
  ) : (
    <>
      {formatUSDAmount(amount, positiveSign)}{" "}
      <span className="text-muted-foreground font-normal">USD</span>
    </>
  );

export const metricLabel = (dataset: HouseholdFlowDataset): string =>
  ({
    net_income: "Net income",
    net_spend: "Net spend",
    net_flow: "Net flow",
  })[dataset.configuration.core_metric];

const ComparisonMetric = ({
  label,
  comparison,
}: {
  readonly label: string;
  readonly comparison: HouseholdFlowDataset["top_line"]["month_over_month"];
}) => (
  <div className="min-w-0 px-4 py-3">
    <dt className="font-heading text-muted-foreground text-xs font-semibold uppercase">
      {label}
    </dt>
    <dd className="mt-1 font-mono text-xl font-semibold tabular-nums">
      {comparison.change_percent === null
        ? "Unavailable"
        : `${Number(comparison.change_percent) > 0 ? "+" : ""}${formatDecimalAmount(comparison.change_percent, "USD", { positiveSign: false })}%`}
    </dd>
    <p className="text-muted-foreground mt-1 text-xs">
      {monthLabel(comparison.current_month)} vs.{" "}
      {monthLabel(comparison.baseline_month)}
    </p>
    <div className="flex flex-wrap gap-x-3">
      <UnconvertedDisclosure
        label="Current"
        count={comparison.current.unconverted_count}
      />
      <UnconvertedDisclosure
        label="Baseline"
        count={comparison.baseline.unconverted_count}
      />
    </div>
  </div>
);

export const FlowReportTopLine = ({
  dataset,
}: {
  readonly dataset: HouseholdFlowDataset;
}) => (
  <div
    className="bg-card border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
    data-testid="entity-overview-top-line"
  >
    <dl className="grid @xl:grid-cols-2 @4xl:grid-cols-4 [&>*]:border-[var(--hairline)] @4xl:[&>*]:border-t-0 [&>*:not(:first-child)]:border-t @4xl:[&>*:not(:first-child)]:border-l @xl:[&>*:nth-child(2)]:border-t-0 @xl:[&>*:nth-child(even)]:border-l">
      <div className="min-w-0 px-4 py-3">
        <dt className="font-heading text-muted-foreground text-xs font-semibold uppercase">
          This month · {metricLabel(dataset)}
        </dt>
        <dd className="mt-1 font-mono text-xl font-semibold tabular-nums">
          <USDValue
            amount={dataset.top_line.current_month_total.amount_usd}
            positiveSign={dataset.configuration.core_metric === "net_flow"}
          />
        </dd>
        <p className="text-muted-foreground mt-1 text-xs">
          Through today · {monthLabel(dataset.top_line.current_month, true)}
        </p>
        <UnconvertedDisclosure
          count={dataset.top_line.current_month_total.unconverted_count}
        />
      </div>
      <div className="min-w-0 px-4 py-3">
        <dt className="font-heading text-muted-foreground text-xs font-semibold uppercase">
          3-month average
        </dt>
        <dd className="mt-1 font-mono text-xl font-semibold tabular-nums">
          <USDValue
            amount={dataset.top_line.trailing_three_month_average.amount_usd}
            positiveSign={dataset.configuration.core_metric === "net_flow"}
          />
        </dd>
        <p className="text-muted-foreground mt-1 text-xs">
          {monthLabel(dataset.top_line.trailing_three_month_start)}–
          {monthLabel(dataset.top_line.trailing_three_month_end)}
        </p>
        <UnconvertedDisclosure
          count={
            dataset.top_line.trailing_three_month_average.unconverted_count
          }
        />
      </div>
      <ComparisonMetric
        label="Month over month"
        comparison={dataset.top_line.month_over_month}
      />
      <ComparisonMetric
        label="Year over year"
        comparison={dataset.top_line.year_over_year}
      />
    </dl>
  </div>
);

const chartKey = (seriesIndex: number, barGroup: string): string =>
  `series_${seriesIndex}_${barGroup}`;

const tooltipAmount = (value: unknown): string | null =>
  typeof value === "string" ? value : null;

const totalKey = (barGroup: string): string => `total_${barGroup}`;

const barGroupLabel = (value: string): string =>
  ({ inflow: "Inflow", net: "Net", outflow: "Outflow" })[value] ?? value;

const chartPresentation = (dataset: HouseholdFlowDataset) => {
  const seriesIndex = new Map(
    dataset.breakdown.map((series, index) => [series.series_id, index]),
  );
  const data: ChartDatum[] = dataset.periods.map((period) => {
    const row: Record<string, number | string | null> = {
      period: period.label,
      periodLabel: periodLabel(period.label, dataset.configuration.grain),
      overlay_trend:
        period.trend.amount_usd === null
          ? null
          : Number(period.trend.amount_usd),
      overlay_trend_decimal: period.trend.amount_usd,
      overlay_trend_unconverted: period.trend.unconverted_count,
    };
    for (const total of period.bar_group_totals) {
      const key = totalKey(total.bar_group);
      row[key] = total.amount_usd;
      row[`${key}_unconverted`] = total.unconverted_count;
    }
    for (const stack of period.stacks) {
      const index =
        seriesIndex.get(stack.series_id) ?? dataset.breakdown.length;
      const key = chartKey(index, stack.bar_group);
      row[key] = Number(stack.amount_usd);
      row[`${key}_decimal`] = stack.amount_usd;
      row[`${key}_unconverted`] = stack.unconverted_count;
    }
    return row as ChartDatum;
  });
  return data;
};

const formatTick = seriesFormat("usd").axis;

/** The ticks of the value axis, which hold every bar, each group of a period stacked by itself, and the line. */
const chartTicks = ({
  configuration,
  periods,
}: HouseholdFlowDataset): number[] => {
  const ends = periods.flatMap(({ stacks, trend }) => [
    Number(trend.amount_usd),
    ...configuration.bar_groups.flatMap((group) => {
      const amounts = stacks
        .filter((stack) => stack.bar_group === group)
        .map((stack) => Number(stack.amount_usd));
      return [Math.min, Math.max].map((end) =>
        amounts.reduce((total, amount) => total + end(0, amount), 0),
      );
    }),
  ]);
  return axisTicks(Math.min(...ends), Math.max(...ends), formatTick);
};

const orderedSeriesIndexes = (
  dataset: HouseholdFlowDataset,
  barGroup: HouseholdFlowDataset["configuration"]["bar_groups"][number],
): number[] => {
  const totals = new Map<string, number>();
  for (const period of dataset.periods) {
    for (const stack of period.stacks) {
      if (stack.bar_group === barGroup) {
        totals.set(
          stack.series_id,
          (totals.get(stack.series_id) ?? 0) + Number(stack.amount_usd),
        );
      }
    }
  }
  return dataset.breakdown
    .map((_, index) => index)
    .sort((leftIndex, rightIndex) => {
      const left = dataset.breakdown[leftIndex];
      const right = dataset.breakdown[rightIndex];
      if (!left || !right) return 0;
      if (left.is_other !== right.is_other) return left.is_other ? 1 : -1;
      const leftTotal = totals.get(left.series_id) ?? 0;
      const rightTotal = totals.get(right.series_id) ?? 0;
      if (leftTotal !== rightTotal) {
        return barGroup === "outflow"
          ? leftTotal - rightTotal
          : rightTotal - leftTotal;
      }
      return left.rank - right.rank;
    });
};

const deeperCategoryHref = (
  series: HouseholdFlowBreakdownSeries,
  dataset: HouseholdFlowDataset,
): string | undefined => {
  if (
    dataset.configuration.breakdown_dimension !== "categories" ||
    !series.fqn
  ) {
    return undefined;
  }
  return series.category_id
    ? `/categories/${series.category_id}`
    : `/categories/group?prefix=${encodeURIComponent(series.fqn)}`;
};

const BreakdownControl = ({
  categoriesUnavailable,
  dataset,
  disabled,
  excludedContributorIds,
  onExcludedChange,
  onSelectionChange,
  selection,
}: {
  readonly categoriesUnavailable: boolean;
  readonly dataset: HouseholdFlowDataset;
  readonly disabled: boolean;
  readonly excludedContributorIds: readonly string[];
  readonly onExcludedChange: (next: readonly string[]) => void;
  readonly onSelectionChange: (next: HouseholdFlowSelection) => void;
  readonly selection: HouseholdFlowSelection;
}) => {
  const titleId = useId();
  const updateStructure = (changes: Partial<HouseholdFlowSelection>): void =>
    onSelectionChange({
      ...selection,
      ...changes,
      excludedContributorIds: [],
    });

  return (
    <aside
      className="bg-card order-2 flex min-h-0 flex-col border-2 border-[var(--border-ink)] p-4 shadow-[var(--shadow-pixel)] @2xl:order-1"
      aria-labelledby={titleId}
      data-testid="entity-overview-breakdown"
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2
          id={titleId}
          className="font-heading text-sm font-semibold uppercase"
        >
          Contributors
        </h2>
        <div className="flex flex-wrap gap-1">
          <Button
            type="button"
            size="xs"
            variant="outline"
            disabled={disabled}
            onClick={() => onExcludedChange([])}
            data-testid="flow-contributors-all"
          >
            All
          </Button>
          <Button
            type="button"
            size="xs"
            variant="outline"
            disabled={disabled}
            onClick={() =>
              onExcludedChange(
                dataset.breakdown.map((series) => series.series_id),
              )
            }
            data-testid="flow-contributors-none"
          >
            None
          </Button>
        </div>
      </div>
      <ul className="mt-3 space-y-1">
        {dataset.breakdown.map((series, index) => {
          const checked = !excludedContributorIds.includes(series.series_id);
          const deeperHref = deeperCategoryHref(series, dataset);
          return (
            <li
              key={series.series_id}
              className="flex min-w-0 items-center gap-2 border-t border-[var(--hairline)] py-2 first:border-t-0"
            >
              <Checkbox
                aria-label={`${checked ? "Hide" : "Show"} ${series.label}`}
                checked={checked}
                disabled={disabled}
                onCheckedChange={(nextChecked) => {
                  const next = new Set(excludedContributorIds);
                  if (nextChecked === true) next.delete(series.series_id);
                  else next.add(series.series_id);
                  onExcludedChange([...next]);
                }}
              />
              <BarSwatch slot={seriesSlot(index)} />
              {deeperHref ? (
                <Tooltip asChild label={series.fqn ?? series.label}>
                  <Link
                    className="min-w-0 flex-1 truncate text-sm font-medium underline-offset-2 hover:underline"
                    to={deeperHref}
                  >
                    {series.label}
                  </Link>
                </Tooltip>
              ) : (
                <Tooltip asChild label={series.fqn ?? series.label}>
                  <span
                    className="min-w-0 flex-1 truncate text-sm font-medium"
                    tabIndex={0}
                  >
                    {series.label}
                  </span>
                </Tooltip>
              )}
              {series.unconverted_count > 0 ? (
                <span className="text-muted-foreground font-mono text-xs">
                  {series.unconverted_count} unconverted
                </span>
              ) : null}
            </li>
          );
        })}
      </ul>
      <div className="paper:hidden mt-auto flex flex-wrap items-end justify-between gap-3 border-t-2 border-[var(--border-ink)] pt-4">
        <div>
          <span className="font-heading block text-xs font-semibold uppercase">
            Named
          </span>
          <div
            className="mt-1 flex items-center gap-2"
            data-testid="flow-named-series-count"
          >
            <Button
              aria-label="Show fewer named series"
              disabled={selection.namedSeriesCount <= 5}
              onClick={() =>
                updateStructure({
                  namedSeriesCount: selection.namedSeriesCount - 1,
                })
              }
              size="icon-xs"
              type="button"
              variant="outline"
            >
              <Minus aria-hidden="true" />
            </Button>
            <span className="min-w-5 text-center font-mono text-sm font-semibold tabular-nums">
              {selection.namedSeriesCount}
            </span>
            <Button
              aria-label="Show more named series"
              onClick={() =>
                updateStructure({
                  namedSeriesCount: selection.namedSeriesCount + 1,
                })
              }
              size="icon-xs"
              type="button"
              variant="outline"
            >
              <Plus aria-hidden="true" />
            </Button>
          </div>
        </div>
        <div
          aria-label="Breakdown"
          className="flex flex-wrap gap-1"
          data-testid="flow-breakdown-select"
          role="group"
        >
          {(["accounts", "categories"] as const).map((breakdown) => (
            <Button
              key={breakdown}
              aria-pressed={selection.breakdown === breakdown}
              className="aria-pressed:bg-primary aria-pressed:text-primary-foreground"
              disabled={breakdown === "categories" && categoriesUnavailable}
              onClick={() => updateStructure({ breakdown })}
              size="xs"
              type="button"
              variant="outline"
            >
              {breakdown === "accounts" ? "Accounts" : "Categories"}
            </Button>
          ))}
        </div>
      </div>
      {categoriesUnavailable ? (
        <p className="text-muted-foreground mt-2 text-xs">
          {dataset.configuration.scope
            ? "Categories is unavailable because this report already fixes one category."
            : "Categories is unavailable because this page already fixes one category."}
        </p>
      ) : null}
    </aside>
  );
};

const realUnavailableHint = (
  readiness: InflationIndexReadinessState,
): string | undefined => {
  if (readiness.status === "failed") {
    return "Real is unavailable because the CPI index state could not be read.";
  }
  if (readiness.status !== "read") return undefined;
  if (readiness.readiness === "not_configured") {
    return "Real is unavailable because no CPI geography is chosen; choose one with the CLI or MCP.";
  }
  if (readiness.readiness === "no_data") {
    return "Real is unavailable because the CPI index is not loaded yet; run “Reload inflation index” from the command palette.";
  }
  return undefined;
};

const realUnavailableStates: readonly InflationIndexReadinessState[] = [
  { status: "failed" },
  { status: "read", readiness: "not_configured" },
  { status: "read", readiness: "no_data" },
];

const hintLineClassName =
  "col-start-1 row-start-1 flex flex-wrap items-center justify-end gap-2";

// Every Real-unavailable hint is laid out invisibly in one grid cell, so the
// row always takes the tallest hint's height at the current width and the
// chart below never moves when readiness resolves, changes, or is retried.
const RealUnavailableHintRow = ({
  hintId,
  onRetryReadiness,
  readiness,
}: {
  readonly hintId: string;
  readonly onRetryReadiness: () => void;
  readonly readiness: InflationIndexReadinessState;
}) => {
  const hint = realUnavailableHint(readiness);
  return (
    <div className="paper:hidden text-muted-foreground mt-2 grid text-xs">
      {realUnavailableStates.map((state, index) => (
        <div
          key={index}
          aria-hidden="true"
          className={`invisible ${hintLineClassName}`}
        >
          <p>{realUnavailableHint(state)}</p>
          {state.status === "failed" ? (
            <Button size="xs" tabIndex={-1} type="button" variant="outline">
              Retry index
            </Button>
          ) : null}
        </div>
      ))}
      {hint ? (
        <div className={hintLineClassName}>
          <p id={hintId}>{hint}</p>
          {readiness.status === "failed" ? (
            <Button
              onClick={onRetryReadiness}
              size="xs"
              type="button"
              variant="outline"
            >
              Retry index
            </Button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
};

const InflationAdjustmentControl = ({
  hintId,
  onSelectionChange,
  readiness,
  selection,
}: {
  readonly hintId: string;
  readonly onSelectionChange: (next: HouseholdFlowSelection) => void;
  readonly readiness: InflationIndexReadinessState;
  readonly selection: HouseholdFlowSelection;
}) => {
  const realAvailable =
    readiness.status === "read" &&
    (readiness.readiness === "ready" || readiness.readiness === "stale");
  const hint = realUnavailableHint(readiness);
  return (
    <div
      aria-label="Dollars"
      className="flex flex-wrap gap-1"
      data-testid="flow-inflation-select"
      role="group"
    >
      {(["none", "cpi"] as const).map((inflationAdjustment) => {
        const button = (
          <Button
            key={inflationAdjustment}
            aria-describedby={
              inflationAdjustment === "cpi" && hint ? hintId : undefined
            }
            aria-pressed={selection.inflationAdjustment === inflationAdjustment}
            className="aria-pressed:bg-primary aria-pressed:text-primary-foreground"
            disabled={inflationAdjustment === "cpi" && !realAvailable}
            onClick={() =>
              onSelectionChange({
                ...selection,
                excludedContributorIds: [],
                inflationAdjustment,
              })
            }
            size="xs"
            type="button"
            variant="outline"
          >
            {inflationAdjustment === "none" ? "Nominal" : "Real"}
          </Button>
        );
        // A disabled button takes no pointer events, so the theme's tooltip
        // sits on a wrapper that does; the visible hint stays the description.
        return inflationAdjustment === "cpi" && hint ? (
          <Tooltip
            key={inflationAdjustment}
            className="cursor-not-allowed"
            focusable={false}
            label={hint}
          >
            {button}
          </Tooltip>
        ) : (
          button
        );
      })}
    </div>
  );
};

const FlowChart = ({
  dataset,
  filterLabel,
  historyRange,
  onRetryReadiness,
  onSelectionChange,
  readiness,
  selection,
}: {
  readonly dataset: HouseholdFlowDataset;
  readonly filterLabel: string | undefined;
  readonly historyRange?: AccountingHistoryRange;
  readonly onRetryReadiness: () => void;
  readonly onSelectionChange: (next: HouseholdFlowSelection) => void;
  readonly readiness: InflationIndexReadinessState;
  readonly selection: HouseholdFlowSelection;
}) => {
  const inflationHintId = useId();
  const chartTitleId = useId();
  const trendId = useId();
  const data = useMemo(() => chartPresentation(dataset), [dataset]);
  const ticks = chartTicks(dataset);
  const signedValues = dataset.configuration.core_metric === "net_flow";
  const trendLabel =
    dataset.configuration.trend === "rolling_average"
      ? "Rolling 3-period average"
      : "Range-to-date rolling sum";
  const chartConfig = useMemo<ChartConfig>(() => {
    const config: ChartConfig = {
      overlay_trend: {
        color: "var(--border-ink)",
        label: trendLabel,
      },
    };
    dataset.breakdown.forEach((series, index) => {
      for (const group of dataset.configuration.bar_groups) {
        config[chartKey(index, group)] = {
          color: seriesSlot(index).ink,
          label: `${series.label} · ${barGroupLabel(group)}`,
        };
      }
    });
    return config;
  }, [dataset, trendLabel]);

  return (
    <section
      className="bg-card order-1 min-w-0 border-2 border-[var(--border-ink)] p-4 shadow-[var(--shadow-pixel)] @2xl:order-2"
      aria-labelledby={chartTitleId}
      data-testid="entity-overview-chart"
    >
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
        <div className="min-w-0 grow basis-64">
          <div className="flex min-h-6 items-center gap-1">
            <h2
              id={chartTitleId}
              className="font-heading text-sm font-semibold uppercase"
            >
              {dataset.configuration.grain === "month" ? "Monthly" : "Yearly"}{" "}
              activity
            </h2>
            <FlowReportDetails
              filterLabel={filterLabel}
              inflation={dataset.inflation}
              metric={metricLabel(dataset)}
              scope={dataset.configuration.scope}
            />
          </div>
          <p className="text-muted-foreground mt-1 text-xs">
            {dataset.configuration.period_count}-period window · bars show{" "}
            {metricLabel(dataset).toLowerCase()} · line shows{" "}
            {trendLabel.toLowerCase()}
          </p>
        </div>
        <div className="paper:hidden flex max-w-full min-w-0 flex-wrap items-center gap-2">
          <InflationAdjustmentControl
            hintId={inflationHintId}
            onSelectionChange={onSelectionChange}
            readiness={readiness}
            selection={selection}
          />
          <label className="sr-only" htmlFor={trendId}>
            Trend
          </label>
          <Select
            value={selection.trend}
            onValueChange={(trend: HouseholdFlowSelection["trend"]) =>
              onSelectionChange({ ...selection, trend })
            }
          >
            <SelectTrigger
              className="font-heading h-7 min-w-32 px-2 text-xs uppercase shadow-[var(--shadow-chip)]"
              id={trendId}
              data-testid="flow-trend-select"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="rolling_average">Rolling average</SelectItem>
              <SelectItem value="rolling_sum">Rolling sum</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
      <RealUnavailableHintRow
        hintId={inflationHintId}
        onRetryReadiness={onRetryReadiness}
        readiness={readiness}
      />
      <ChartContainer
        config={chartConfig}
        className="mt-4 aspect-auto h-[22rem] w-full"
      >
        <ComposedChart
          accessibilityLayer
          data={data}
          margin={{ left: 4, right: 12, top: 12 }}
        >
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey="periodLabel"
            tickLine={false}
            axisLine={false}
            minTickGap={18}
          />
          <YAxis
            tickLine={false}
            axisLine={false}
            domain={[ticks[0] ?? 0, ticks.at(-1) ?? 1]}
            interval={0}
            tickFormatter={formatTick}
            ticks={ticks}
            width="auto"
          />
          <ChartTooltip
            cursor={<HoverBand count={data.length} />}
            itemSorter={() => 0}
            content={
              <ChartTooltipContent
                dataTestId="flow-chart-tooltip"
                className="max-w-[min(24rem,calc(100vw-4rem))] rounded-none border-0 bg-[var(--border-ink)] font-mono text-[var(--frame-foreground)] shadow-none [&_.text-muted-foreground]:text-[var(--frame-foreground)]"
                labelFormatter={(_, payload) =>
                  payload[0]?.payload?.period
                    ? periodLabel(
                        String(payload[0].payload.period),
                        dataset.configuration.grain,
                        true,
                      )
                    : ""
                }
                formatter={(value, name, item, index) => {
                  const key = String(item.dataKey ?? name);
                  const count = Number(
                    item.payload?.[`${key}_unconverted`] ?? 0,
                  );
                  return (
                    <>
                      {index === 0 ? (
                        <div
                          className="mb-0.5 grid w-full gap-1 border-b border-[var(--frame-muted)] pb-1.5"
                          data-testid="flow-chart-summary"
                        >
                          <div
                            className="flex items-center justify-between gap-4 font-medium"
                            data-testid="flow-chart-metric"
                          >
                            <span>{trendLabel}</span>
                            <span className="shrink-0 text-right font-mono tabular-nums">
                              <USDValue
                                amount={tooltipAmount(
                                  item.payload?.overlay_trend_decimal,
                                )}
                                positiveSign={signedValues}
                              />
                              {Number(
                                item.payload?.overlay_trend_unconverted ?? 0,
                              ) > 0 ? (
                                <span className="block text-xs font-normal">
                                  {Number(
                                    item.payload?.overlay_trend_unconverted ??
                                      0,
                                  )}{" "}
                                  unconverted
                                </span>
                              ) : null}
                            </span>
                          </div>
                          <div
                            className="grid gap-1"
                            data-testid="flow-chart-totals"
                          >
                            {dataset.configuration.bar_groups.map((group) => {
                              const groupKey = totalKey(group);
                              const groupCount = Number(
                                item.payload?.[`${groupKey}_unconverted`] ?? 0,
                              );
                              return (
                                <div
                                  key={group}
                                  className="flex items-center justify-between gap-4 font-medium"
                                >
                                  <span>
                                    {dataset.configuration.bar_groups.length ===
                                    1
                                      ? "Net total"
                                      : `Total ${barGroupLabel(group).toLowerCase()}`}
                                  </span>
                                  <span className="shrink-0 text-right font-mono tabular-nums">
                                    <USDValue
                                      amount={tooltipAmount(
                                        item.payload?.[groupKey],
                                      )}
                                      positiveSign={signedValues}
                                    />
                                    {groupCount > 0 ? (
                                      <span className="block text-xs font-normal">
                                        {groupCount} unconverted
                                      </span>
                                    ) : null}
                                  </span>
                                </div>
                              );
                            })}
                          </div>
                        </div>
                      ) : null}
                      {key === "overlay_trend" ? null : (
                        <div className="flex w-full min-w-0 items-center justify-between gap-4">
                          <span className="text-muted-foreground min-w-0 [overflow-wrap:anywhere]">
                            {chartConfig[key]?.label ?? String(name)}
                          </span>
                          <span className="shrink-0 text-right font-mono tabular-nums">
                            <USDValue
                              amount={String(
                                item.payload?.[`${key}_decimal`] ?? value,
                              )}
                              positiveSign={signedValues}
                            />
                            {count > 0 ? (
                              <span className="block text-xs">
                                {count} unconverted
                              </span>
                            ) : null}
                          </span>
                        </div>
                      )}
                    </>
                  );
                }}
              />
            }
          />
          {dataset.configuration.bar_groups.flatMap((group) =>
            orderedSeriesIndexes(dataset, group).map((index) => {
              const series = dataset.breakdown[index];
              return series ? (
                <Bar
                  key={`${group}:${series.series_id}`}
                  dataKey={chartKey(index, group)}
                  fill={`var(--color-${chartKey(index, group)})`}
                  stackId={group}
                  zIndex={300}
                  isAnimationActive={false}
                />
              ) : null;
            }),
          )}
          <Line
            dataKey="overlay_trend"
            name={trendLabel}
            {...overlayLine(0)}
            // One solid line: square ends close the gaps of its dashes.
            strokeLinecap="square"
            zIndex={600}
          />
        </ComposedChart>
      </ChartContainer>
      {historyRange && (
        <FlowWindowControl
          inline
          historyRange={historyRange}
          onSelectionChange={(next) =>
            onSelectionChange({ ...selection, ...next })
          }
          selection={selection}
        />
      )}
      <div className="text-muted-foreground mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs">
        {dataset.excluded_activity.adjustment_transaction_count > 0 ? (
          <span>
            {dataset.excluded_activity.adjustment_transaction_count} adjustment
            transactions excluded
          </span>
        ) : null}
        {dataset.excluded_activity.exchange_transaction_count > 0 ? (
          <span>
            {dataset.excluded_activity.exchange_transaction_count} exchange
            transactions excluded
          </span>
        ) : null}
      </div>
    </section>
  );
};

export const FlowReportVisualization = ({
  categoriesUnavailable,
  dataset,
  displayedRequest,
  filterLabel,
  following,
  load,
  pending,
  failed,
  request,
}: {
  readonly categoriesUnavailable?: boolean;
  readonly dataset: HouseholdFlowDataset;
  readonly displayedRequest: HouseholdFlowReportQuery;
  /** The household's name for the page filter that narrows the report. */
  readonly filterLabel: string | undefined;
  readonly following: boolean;
  readonly load: (
    previous: HouseholdFlowSelection,
    next: HouseholdFlowSelection,
  ) => void;
  readonly pending: boolean;
  readonly failed: boolean;
  readonly request: HouseholdFlowReportQuery;
}) => {
  const { state: readiness, retry: onRetryReadiness } =
    useInflationIndexReadiness();
  const history = useHistoryRange(!following);
  const displayedSelection = householdFlowSelectionFromDataset(
    dataset,
    displayedRequest,
  );
  const selection: HouseholdFlowSelection =
    failed && !following
      ? displayedSelection
      : {
          breakdown: request.breakdown ?? displayedSelection.breakdown,
          grain: request.grain ?? displayedSelection.grain,
          periodCount: request.period_count ?? displayedSelection.periodCount,
          anchorDate: request.anchor_date,
          inflationAdjustment:
            request.inflation_adjustment ??
            displayedSelection.inflationAdjustment,
          namedSeriesCount:
            request.named_series_count ?? displayedSelection.namedSeriesCount,
          trend: request.trend ?? displayedSelection.trend,
          excludedContributorIds:
            request.excluded_contributor_id ??
            displayedSelection.excludedContributorIds,
        };
  const requestReport = (next: HouseholdFlowSelection) => load(selection, next);
  const historyRange = history.snapshot ?? {
    start_date: anchorDateFromPeriod(
      dataset.periods[0]?.label ?? dataset.configuration.anchor_period,
    ),
    end_date: anchorDateFromPeriod(dataset.configuration.anchor_period),
  };

  // A stored exclusion may name a series the dataset does not return.
  const includedCount = dataset.breakdown.filter(
    (series) =>
      !dataset.configuration.excluded_contributor_ids.includes(
        series.series_id,
      ),
  ).length;

  const contributorActionsDisabled =
    selection.breakdown !== displayedSelection.breakdown ||
    selection.grain !== displayedSelection.grain ||
    selection.inflationAdjustment !== displayedSelection.inflationAdjustment ||
    selection.periodCount !== displayedSelection.periodCount ||
    selection.anchorDate !== displayedSelection.anchorDate ||
    selection.namedSeriesCount !== displayedSelection.namedSeriesCount;
  return (
    <div className="space-y-3" data-testid="flow-report-visualization">
      {pending ? (
        <span className="sr-only" role="status">
          Updating report…
        </span>
      ) : null}
      <div className="grid gap-5 @2xl:grid-cols-[minmax(13rem,24%)_minmax(0,1fr)]">
        <BreakdownControl
          categoriesUnavailable={
            categoriesUnavailable ??
            dataset.configuration.scope?.categories_available === false
          }
          dataset={dataset}
          disabled={contributorActionsDisabled}
          excludedContributorIds={selection.excludedContributorIds}
          onExcludedChange={(excludedContributorIds) =>
            requestReport({ ...selection, excludedContributorIds })
          }
          onSelectionChange={requestReport}
          selection={selection}
        />
        <FlowChart
          dataset={dataset}
          filterLabel={filterLabel}
          historyRange={following ? undefined : historyRange}
          onRetryReadiness={onRetryReadiness}
          onSelectionChange={requestReport}
          readiness={readiness}
          selection={selection}
        />
      </div>
      {!following && history.errorMessage ? (
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--frame-muted)]">
          <span>{history.errorMessage}</span>
          <Button
            onClick={() => {
              void history.retry();
            }}
            size="xs"
            type="button"
            variant="outline"
          >
            Retry range
          </Button>
        </div>
      ) : null}
      <div className="flex items-center gap-2 text-xs text-[var(--frame-muted)]">
        {includedCount === dataset.breakdown.length ? (
          <Eye aria-hidden="true" />
        ) : (
          <EyeOff aria-hidden="true" />
        )}
        {includedCount} of {dataset.breakdown.length} contributors included ·
        chart totals and trend reflect these filters.
      </div>
    </div>
  );
};
