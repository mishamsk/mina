/* eslint-disable @typescript-eslint/no-unsafe-member-access */
import { Eye, EyeOff, Minus, Plus, Reload } from "pixelarticons/react";
import { Slider } from "radix-ui";
import {
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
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
  HouseholdFlowInflationDisclosure,
  HouseholdFlowMetricValue,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorMessage,
  fetchAccountingHistoryRange,
  householdFlowSelectionFromDataset,
} from "@/api";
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
import {
  formatDecimalAmount,
  transactionEntrySavedEvent,
} from "@/features/ledger";
import { baseCurrency } from "@/store/household";
import { localYearMonth } from "@/utils/date";

import { fetchFlowReportForDisplayed } from "./flow-report-refetch";
import {
  type InflationIndexReadinessState,
  useInflationIndexReadiness,
} from "./use-inflation-index-readiness";

type ChartDatum = Record<string, number | string | null> & {
  readonly period: string;
  readonly periodLabel: string;
};

const seriesPalette = [
  "var(--chart-1)",
  "var(--chart-2)",
  "var(--chart-3)",
  "var(--chart-4)",
  "var(--chart-5)",
  "var(--muted-foreground)",
] as const;

const seriesColor = (index: number): string =>
  seriesPalette[index % seriesPalette.length] ?? "var(--muted-foreground)";

const formatBaseAmount = (amount: string, positiveSign = false): string =>
  `≈ ${formatDecimalAmount(amount, baseCurrency(), { positiveSign })}`;

const formatBaseAxisTick = (amount: string, positiveSign = false): string =>
  `${formatBaseAmount(amount, positiveSign)} ${baseCurrency()}`;

const BaseValue = ({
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
      {formatBaseAmount(amount, positiveSign)}{" "}
      <span className="text-muted-foreground font-normal">
        {baseCurrency()}
      </span>
    </>
  );

const monthLabel = (value: string, long = false): string => {
  const [year = "0", month = "1"] = value.split("-");
  return new Intl.DateTimeFormat(undefined, {
    month: long ? "long" : "short",
    year: long ? "numeric" : "2-digit",
  }).format(new Date(Number(year), Number(month) - 1, 1));
};

const periodLabel = (
  value: string,
  grain: HouseholdFlowDataset["configuration"]["grain"],
  long = false,
): string => (grain === "year" ? value : monthLabel(value, long));

const periodOrdinal = (
  value: string,
  grain: HouseholdFlowDataset["configuration"]["grain"],
): number => {
  const [year = 0, month = 1] = value.split("-").map(Number);
  return grain === "year" ? year : year * 12 + month - 1;
};

const ordinalPeriod = (
  value: number,
  grain: HouseholdFlowDataset["configuration"]["grain"],
): string => {
  if (grain === "year") return String(value);
  const year = Math.floor(value / 12);
  const month = (value % 12) + 1;
  return `${year}-${String(month).padStart(2, "0")}`;
};

const anchorDateFromPeriod = (value: string): string =>
  value.length === 4 ? `${value}-01-01` : `${value}-01`;

const metricLabel = (dataset: HouseholdFlowDataset): string =>
  ({
    net_income: "Net income",
    net_spend: "Net spend",
    net_flow: "Net flow",
  })[dataset.configuration.core_metric];

const inflationSourceLabels: Record<
  NonNullable<HouseholdFlowInflationDisclosure["source"]>,
  string
> = { "bls-cpi-u": "CPI-U" };

const inflationCaption = ({
  source,
  area_label,
  base_period,
  first,
  last,
}: HouseholdFlowInflationDisclosure): string => {
  if (source === null || area_label === null) {
    return `Real ${baseCurrency()} · no CPI geography chosen`;
  }
  const index = `${inflationSourceLabels[source]} ${area_label}`;
  if (first === null || last === null) {
    return `Real ${baseCurrency()} · ${index} · CPI index not loaded`;
  }
  return `${base_period} ${baseCurrency()} · ${index} · CPI ${first} through ${last}`;
};

const UnconvertedDisclosure = ({
  label,
  value,
}: {
  readonly label?: string;
  readonly value: HouseholdFlowMetricValue;
}) =>
  value.unconverted_count > 0 ? (
    <span className="text-muted-foreground text-xs">
      {label ? `${label}: ` : ""}
      {value.unconverted_count} unconverted
    </span>
  ) : null;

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
        : `${Number(comparison.change_percent) > 0 ? "+" : ""}${formatDecimalAmount(comparison.change_percent, baseCurrency(), { positiveSign: false })}%`}
    </dd>
    <p className="text-muted-foreground mt-1 text-xs">
      {monthLabel(comparison.current_month)} vs.{" "}
      {monthLabel(comparison.baseline_month)}
    </p>
    <div className="flex flex-wrap gap-x-3">
      <UnconvertedDisclosure label="Current" value={comparison.current} />
      <UnconvertedDisclosure label="Baseline" value={comparison.baseline} />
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
    {dataset.inflation ? (
      <p
        className="text-muted-foreground border-b border-[var(--hairline)] px-4 py-2 font-mono text-xs"
        data-testid="flow-top-line-inflation"
      >
        {inflationCaption(dataset.inflation)}
      </p>
    ) : null}
    <dl className="grid @xl:grid-cols-2 @4xl:grid-cols-4 [&>*]:border-[var(--hairline)] @4xl:[&>*]:border-t-0 [&>*:not(:first-child)]:border-t @4xl:[&>*:not(:first-child)]:border-l @xl:[&>*:nth-child(2)]:border-t-0 @xl:[&>*:nth-child(even)]:border-l">
      <div className="min-w-0 px-4 py-3">
        <dt className="font-heading text-muted-foreground text-xs font-semibold uppercase">
          This month · {metricLabel(dataset)}
        </dt>
        <dd className="mt-1 font-mono text-xl font-semibold tabular-nums">
          <BaseValue
            amount={dataset.top_line.current_month_total.amount_base}
            positiveSign={dataset.configuration.core_metric === "net_flow"}
          />
        </dd>
        <p className="text-muted-foreground mt-1 text-xs">
          Through today · {monthLabel(dataset.top_line.current_month, true)}
        </p>
        <UnconvertedDisclosure value={dataset.top_line.current_month_total} />
      </div>
      <div className="min-w-0 px-4 py-3">
        <dt className="font-heading text-muted-foreground text-xs font-semibold uppercase">
          3-month average
        </dt>
        <dd className="mt-1 font-mono text-xl font-semibold tabular-nums">
          <BaseValue
            amount={dataset.top_line.trailing_three_month_average.amount_base}
            positiveSign={dataset.configuration.core_metric === "net_flow"}
          />
        </dd>
        <p className="text-muted-foreground mt-1 text-xs">
          {monthLabel(dataset.top_line.trailing_three_month_start)}–
          {monthLabel(dataset.top_line.trailing_three_month_end)}
        </p>
        <UnconvertedDisclosure
          value={dataset.top_line.trailing_three_month_average}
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
        period.trend.amount_base === null
          ? null
          : Number(period.trend.amount_base),
      overlay_trend_decimal: period.trend.amount_base,
      overlay_trend_unconverted: period.trend.unconverted_count,
    };
    for (const total of period.bar_group_totals) {
      const key = totalKey(total.bar_group);
      row[key] = total.amount_base;
      row[`${key}_unconverted`] = total.unconverted_count;
    }
    for (const stack of period.stacks) {
      const index =
        seriesIndex.get(stack.series_id) ?? dataset.breakdown.length;
      const key = chartKey(index, stack.bar_group);
      row[key] = Number(stack.amount_base);
      row[`${key}_decimal`] = stack.amount_base;
      row[`${key}_unconverted`] = stack.unconverted_count;
    }
    return row as ChartDatum;
  });
  return data;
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
          (totals.get(stack.series_id) ?? 0) + Number(stack.amount_base),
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
              <span
                className="size-3 shrink-0 border border-[var(--border-ink)]"
                style={{ backgroundColor: seriesColor(index) }}
                aria-hidden="true"
              />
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
      <div className="mt-auto flex flex-wrap items-end justify-between gap-3 border-t-2 border-[var(--border-ink)] pt-4">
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
          Categories is unavailable because this page already fixes one
          category.
        </p>
      ) : null}
    </aside>
  );
};

const FlowWindowControl = ({
  acceptedAnchor,
  dataset,
  historyRange,
  onSelectionChange,
  selection,
}: {
  readonly acceptedAnchor?: string;
  readonly dataset: HouseholdFlowDataset;
  readonly historyRange: AccountingHistoryRange;
  readonly onSelectionChange: (next: HouseholdFlowSelection) => void;
  readonly selection: HouseholdFlowSelection;
}) => {
  const grain = dataset.configuration.grain;
  const minimumSteps = grain === "month" ? 5 : 2;
  const rangeStart = periodOrdinal(
    grain === "month"
      ? historyRange.start_date.slice(0, 7)
      : historyRange.start_date.slice(0, 4),
    grain,
  );
  const domainEnd = periodOrdinal(
    grain === "month"
      ? historyRange.end_date.slice(0, 7)
      : historyRange.end_date.slice(0, 4),
    grain,
  );
  const selectedStart = periodOrdinal(
    dataset.periods[0]?.label ?? dataset.configuration.anchor_period,
    grain,
  );
  const selectedEnd = periodOrdinal(dataset.configuration.anchor_period, grain);
  const domainStart = Math.min(
    rangeStart,
    selectedStart,
    domainEnd - minimumSteps,
  );
  // During a drag only the thumbs have a draft. It is cleared in the bubbling
  // pointer-up handler that runs just before Radix commits, so the commit still
  // sees the dragged values. Released drags and keyboard commits then follow the
  // outstanding selection until the server accepts or rejects it. The draft holds
  // period ordinals, so history bounds arriving mid-drag keep its calendar dates.
  const [drag, setDrag] = useState<[number, number]>();
  const endPeriod =
    selection.grain === grain && selection.anchorDate
      ? periodOrdinal(selection.anchorDate, grain)
      : selectedEnd;
  const startPeriod =
    selection.grain === grain
      ? endPeriod - selection.periodCount + 1
      : selectedStart;
  const selectedWindow: [number, number] = [
    startPeriod - domainStart,
    endPeriod - domainStart,
  ];
  const windowValue: [number, number] = drag
    ? [drag[0] - domainStart, drag[1] - domainStart]
    : selectedWindow;
  const draftPeriods = ([start, end]: [number, number]): [number, number] => [
    domainStart + start,
    domainStart + end,
  ];
  const maximumSteps = grain === "month" ? 23 : undefined;
  const domainMaximum = Math.max(domainEnd, selectedEnd) - domainStart;

  const updateStructure = (changes: Partial<HouseholdFlowSelection>): void =>
    onSelectionChange({
      ...selection,
      ...changes,
      excludedContributorIds: [],
    });

  const boundedWindow = (nextValue: number[]): [number, number] => {
    const [rawStart = 0, rawEnd = minimumSteps] = nextValue;
    let start = rawStart;
    let end = rawEnd;
    if (maximumSteps !== undefined && end - start > maximumSteps) {
      if (start !== windowValue[0]) start = end - maximumSteps;
      else end = start + maximumSteps;
    }
    return [start, end];
  };

  return (
    <div className="mt-3 grid items-end gap-4 border-t-2 border-[var(--border-ink)] pt-3 @xl:grid-cols-[auto_minmax(0,1fr)]">
      <div>
        <span className="font-heading block text-xs font-semibold uppercase">
          Grain
        </span>
        <div
          aria-label="Grain"
          className="mt-1 flex gap-1"
          data-testid="flow-grain-select"
          role="group"
        >
          {(["month", "year"] as const).map((nextGrain) => (
            <Button
              key={nextGrain}
              aria-pressed={selection.grain === nextGrain}
              className="aria-pressed:bg-primary aria-pressed:text-primary-foreground"
              onClick={() =>
                updateStructure({
                  grain: nextGrain,
                  periodCount: nextGrain === "month" ? 12 : 6,
                  trend:
                    nextGrain === "month" ? "rolling_average" : "rolling_sum",
                })
              }
              size="xs"
              type="button"
              variant="outline"
            >
              {nextGrain === "month" ? "Month" : "Year"}
            </Button>
          ))}
        </div>
      </div>
      <div className="min-w-0">
        <div className="mb-1 flex items-center justify-between gap-3 text-xs">
          <span className="font-heading font-semibold uppercase">Window</span>
          <span className="text-muted-foreground font-mono tabular-nums">
            {periodLabel(
              ordinalPeriod(domainStart + windowValue[0], grain),
              grain,
            )}
            {" – "}
            {periodLabel(
              ordinalPeriod(domainStart + windowValue[1], grain),
              grain,
            )}
            {" · "}
            {windowValue[1] - windowValue[0] + 1}{" "}
            {grain === "month" ? "mo" : "yr"}
          </span>
        </div>
        <Slider.Root
          aria-label="Visible report window"
          className="relative flex h-7 w-full touch-none items-center select-none"
          data-testid="flow-range-slider"
          max={domainMaximum}
          min={0}
          minStepsBetweenThumbs={minimumSteps}
          onPointerDownCapture={() => setDrag(draftPeriods(windowValue))}
          onPointerUp={() => setDrag(undefined)}
          onPointerCancel={() => setDrag(undefined)}
          onValueChange={(values) =>
            setDrag((current) => current && draftPeriods(boundedWindow(values)))
          }
          onValueCommit={(values) => {
            const [start, end] = boundedWindow(values);
            // A step past the window limit clamps back to the current dates.
            if (start === selectedWindow[0] && end === selectedWindow[1]) {
              return;
            }
            updateStructure({
              anchorDate:
                domainStart + end === selectedEnd
                  ? acceptedAnchor
                  : anchorDateFromPeriod(
                      ordinalPeriod(domainStart + end, grain),
                    ),
              periodCount: end - start + 1,
            });
          }}
          step={1}
          value={windowValue}
        >
          <Slider.Track className="bg-muted relative h-2 grow border-2 border-[var(--border-ink)]">
            <Slider.Range className="bg-primary absolute h-full" />
          </Slider.Track>
          <Slider.Thumb
            aria-label="First visible period"
            className="bg-card block size-5 border-2 border-[var(--border-ink)] shadow-[var(--shadow-chip)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--ring)]"
          />
          <Slider.Thumb
            aria-label="Final visible period"
            className="bg-card block size-5 border-2 border-[var(--border-ink)] shadow-[var(--shadow-chip)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--ring)]"
          />
        </Slider.Root>
      </div>
    </div>
  );
};

const realUnavailableHint = (
  readiness: InflationIndexReadinessState,
): string | undefined => {
  if (readiness.status === "failed") {
    return "Real is unavailable because the CPI index state could not be read.";
  }
  if (readiness.status !== "read") return undefined;
  if (readiness.readiness === "unmatched")
    return "Real is unavailable because no price index matches the household currency and country.";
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
  { status: "read", readiness: "unmatched" },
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
    <div className="text-muted-foreground mt-2 grid text-xs">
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
      aria-label="Inflation adjustment"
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
  acceptedAnchor,
  dataset,
  historyRange,
  onRetryReadiness,
  onSelectionChange,
  readiness,
  selection,
}: {
  readonly acceptedAnchor?: string;
  readonly dataset: HouseholdFlowDataset;
  readonly historyRange: AccountingHistoryRange;
  readonly onRetryReadiness: () => void;
  readonly onSelectionChange: (next: HouseholdFlowSelection) => void;
  readonly readiness: InflationIndexReadinessState;
  readonly selection: HouseholdFlowSelection;
}) => {
  const inflationHintId = useId();
  const chartTitleId = useId();
  const trendId = useId();
  const data = useMemo(() => chartPresentation(dataset), [dataset]);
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
          color: seriesColor(index),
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
          <h2
            id={chartTitleId}
            className="font-heading text-sm font-semibold uppercase"
          >
            {dataset.configuration.grain === "month" ? "Monthly" : "Yearly"}{" "}
            activity
          </h2>
          <p className="text-muted-foreground mt-1 text-xs">
            {dataset.configuration.period_count}-period window · bars show{" "}
            {metricLabel(dataset).toLowerCase()} · line shows{" "}
            {trendLabel.toLowerCase()}
          </p>
          {dataset.inflation ? (
            <p
              className="mt-1 font-mono text-xs font-semibold"
              data-testid="flow-chart-inflation"
            >
              {inflationCaption(dataset.inflation)}
            </p>
          ) : null}
        </div>
        <div className="flex max-w-full min-w-0 flex-wrap items-center gap-2">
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
        initialDimension={{ width: 720, height: 352 }}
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
            tickFormatter={(value) =>
              formatBaseAxisTick(String(value), signedValues)
            }
            width="auto"
          />
          <ChartTooltip
            cursor={{ fill: "var(--band)" }}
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
                              <BaseValue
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
                                    <BaseValue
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
                            <BaseValue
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
            stroke="var(--color-overlay_trend)"
            strokeWidth={4}
            strokeDasharray="8 4"
            strokeLinecap="square"
            dot={{
              fill: "var(--color-class-adjustment-bright)",
              r: 4,
              stroke: "var(--border-ink)",
              strokeWidth: 2,
            }}
            activeDot={{
              fill: "var(--color-class-adjustment-bright)",
              r: 6,
              stroke: "var(--border-ink)",
              strokeWidth: 2,
            }}
            zIndex={600}
            isAnimationActive={false}
            type="linear"
          />
        </ComposedChart>
      </ChartContainer>
      {/* A change of displayed grain remounts the window control, discarding a drag draft counted in the other grain. */}
      <FlowWindowControl
        key={dataset.configuration.grain}
        acceptedAnchor={acceptedAnchor}
        dataset={dataset}
        historyRange={historyRange}
        onSelectionChange={onSelectionChange}
        selection={selection}
      />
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

interface FlowReportLoadResult {
  readonly data?: HouseholdFlowDataset;
  readonly commit: (dataset: HouseholdFlowDataset) => void;
  readonly error?: unknown;
}

type FlowReportLoader = (
  selection: HouseholdFlowSelection,
) => Promise<FlowReportLoadResult>;

/**
 * Latest control request per report key. A response still commits after the
 * report unmounts, so a selection survives navigation, unless a newer request
 * for the same report superseded it.
 */
const reportRequestGenerations = new Map<string, number>();

const FlowReportController = ({
  categoriesUnavailable,
  dataset,
  load,
  onRetryReadiness,
  readiness,
  reportKey,
  request,
  staleExclusionReset,
}: {
  readonly categoriesUnavailable: boolean;
  readonly dataset: HouseholdFlowDataset;
  readonly load: FlowReportLoader;
  readonly request?: HouseholdFlowReportQuery;
  readonly onRetryReadiness: () => void;
  readonly readiness: InflationIndexReadinessState;
  readonly reportKey: string;
  readonly staleExclusionReset?: HouseholdFlowSelection;
}) => {
  const displayedSelection = householdFlowSelectionFromDataset(
    dataset,
    request,
  );
  const [pending, setPending] = useState<HouseholdFlowSelection>();
  const selection = pending ?? displayedSelection;
  const [errorMessage, setErrorMessage] = useState<string>();
  const [historyRange, setHistoryRange] = useState<AccountingHistoryRange>(
    () => ({
      start_date: anchorDateFromPeriod(
        dataset.periods[0]?.label ?? dataset.configuration.anchor_period,
      ),
      end_date: anchorDateFromPeriod(dataset.configuration.anchor_period),
    }),
  );
  const [historyRangeErrorMessage, setHistoryRangeErrorMessage] =
    useState<string>();
  const historyRangeGeneration = useRef(0);
  const failedSelection = useRef<
    | { selection: HouseholdFlowSelection; basis: HouseholdFlowDataset }
    | undefined
  >(undefined);

  const requestHistoryRange = useCallback(async (): Promise<void> => {
    const generation = ++historyRangeGeneration.current;
    const result = await fetchAccountingHistoryRange();
    if (generation !== historyRangeGeneration.current) return;
    if (result.data) {
      setHistoryRangeErrorMessage(undefined);
      setHistoryRange(result.data);
      return;
    }
    setHistoryRangeErrorMessage(
      apiErrorMessage(
        result.error,
        "The full accounting history range could not be loaded.",
      ),
    );
  }, []);

  // History grows with the calendar, so a new local month rereads the bounds.
  const month = localYearMonth();
  useEffect(() => {
    const refresh = () => void requestHistoryRange();
    refresh();
    window.addEventListener(transactionEntrySavedEvent, refresh);
    return () => {
      window.removeEventListener(transactionEntrySavedEvent, refresh);
      historyRangeGeneration.current += 1;
    };
  }, [requestHistoryRange, month]);

  const requestReport = useCallback(
    async (next: HouseholdFlowSelection, basis = dataset): Promise<void> => {
      const generation = (reportRequestGenerations.get(reportKey) ?? 0) + 1;
      reportRequestGenerations.set(reportKey, generation);
      setPending(next);
      setErrorMessage(undefined);
      failedSelection.current = undefined;
      const result = await fetchFlowReportForDisplayed(
        basis,
        next,
        load,
        (data) => data,
      );
      if (reportRequestGenerations.get(reportKey) !== generation) return;
      setPending(undefined);
      if (!result.data) {
        failedSelection.current = { selection: next, basis };
        setErrorMessage(
          apiErrorMessage(
            result.error,
            "The flow report could not be refreshed.",
          ),
        );
        return;
      }
      result.commit(result.data);
    },
    [dataset, load, reportKey],
  );

  // Exclusions outlived their ranked window: clear them like any control change, so a newer selection wins and a
  // failure shows its error and Retry.
  useEffect(() => {
    // Only this reset's own failure waits for Retry; an unrelated failed control does not block it.
    if (
      !staleExclusionReset ||
      pending ||
      (errorMessage &&
        failedSelection.current?.selection === staleExclusionReset)
    ) {
      return;
    }
    let active = true;
    queueMicrotask(() => {
      if (active) void requestReport(staleExclusionReset);
    });
    return () => {
      active = false;
    };
  }, [errorMessage, pending, requestReport, staleExclusionReset]);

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
      {errorMessage ? (
        <div
          className="border-destructive bg-card flex flex-wrap items-center justify-between gap-3 border-2 p-3"
          data-testid="flow-report-error"
          role="alert"
        >
          <div>
            <p className="text-destructive font-semibold">
              Flow report could not be refreshed.
            </p>
            <p className="text-muted-foreground mt-1 text-xs">{errorMessage}</p>
          </div>
          <Button
            type="button"
            variant="outline"
            onClick={() =>
              void requestReport(
                failedSelection.current?.selection ?? selection,
                failedSelection.current?.basis,
              )
            }
          >
            <Reload aria-hidden="true" />
            Retry
          </Button>
        </div>
      ) : null}
      {pending ? (
        <span className="sr-only" role="status">
          Updating report…
        </span>
      ) : null}
      <div className="grid gap-5 @2xl:grid-cols-[minmax(13rem,24%)_minmax(0,1fr)]">
        <BreakdownControl
          categoriesUnavailable={categoriesUnavailable}
          dataset={dataset}
          disabled={contributorActionsDisabled}
          excludedContributorIds={selection.excludedContributorIds}
          onExcludedChange={(excludedContributorIds) =>
            void requestReport({ ...selection, excludedContributorIds })
          }
          onSelectionChange={(next) => void requestReport(next)}
          selection={selection}
        />
        <FlowChart
          acceptedAnchor={displayedSelection.anchorDate}
          dataset={dataset}
          historyRange={historyRange}
          onRetryReadiness={onRetryReadiness}
          onSelectionChange={(next) => void requestReport(next)}
          readiness={readiness}
          selection={selection}
        />
      </div>
      {historyRangeErrorMessage ? (
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--frame-muted)]">
          <span>{historyRangeErrorMessage}</span>
          <Button
            onClick={() => {
              setHistoryRangeErrorMessage(undefined);
              void requestHistoryRange();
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

interface FlowReportVisualizationProps {
  readonly categoriesUnavailable?: boolean;
  readonly dataset: HouseholdFlowDataset;
  readonly load: FlowReportLoader;
  readonly request?: HouseholdFlowReportQuery;
  readonly reportKey: string;
  readonly staleExclusionReset?: HouseholdFlowSelection;
}

export const FlowReportVisualization = ({
  categoriesUnavailable = false,
  dataset,
  load,
  reportKey,
  request,
  staleExclusionReset,
}: FlowReportVisualizationProps) => {
  const readiness = useInflationIndexReadiness();
  return (
    <FlowReportController
      key={reportKey}
      request={request}
      categoriesUnavailable={categoriesUnavailable}
      dataset={dataset}
      load={load}
      onRetryReadiness={readiness.retry}
      readiness={readiness.state}
      reportKey={reportKey}
      staleExclusionReset={staleExclusionReset}
    />
  );
};
