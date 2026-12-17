import { useCallback, useEffect, useRef } from "react";
import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import { type SqlWidgetConfig, type SqlWidgetResult } from "@/api";
import { ErrorState } from "@/components/error-state";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
} from "@/components/ui/chart";
import { Skeleton } from "@/components/ui/skeleton";
import { useRovingRows } from "@/hooks/use-roving-rows";
import type { WidgetProps } from "@/models/page-definition";
import { useWidgetResourceView, widgetStateKey } from "@/store";

import { loadReport } from "./reports";

type Props = WidgetProps<SqlWidgetConfig>;
export const SqlWidget = ({ pageId, widgetId, config }: Props) => {
  const heading = useRef<HTMLHeadingElement>(null);
  const key = widgetStateKey(pageId, widgetId);
  const {
    snapshot: result,
    errorMessage: error,
    loading,
  } = useWidgetResourceView("sql", key);
  useEffect(() => {
    void loadReport(key);
  }, [key, config.query, config.display]);
  const title =
    widgetId.charAt(0).toUpperCase() + widgetId.slice(1).replaceAll("_", " ");
  return (
    <section
      aria-label={title}
      aria-busy={loading}
      className="@container flex min-w-0 flex-col gap-3"
    >
      <div className="flex items-center justify-between gap-2 text-[var(--frame-foreground)]">
        <h2
          ref={heading}
          tabIndex={-1}
          className="font-heading text-base font-bold wrap-anywhere uppercase"
        >
          {title}
        </h2>
        <span
          role="status"
          className={
            loading && result
              ? "shrink-0 text-xs"
              : "invisible shrink-0 text-xs"
          }
        >
          Refreshing report…
        </span>
      </div>
      {error && (
        <ErrorState
          message={
            result
              ? "Couldn’t refresh this report. Showing the last result."
              : "Couldn’t load this report. Check the saved query and try again."
          }
          details={error}
          onRetry={() => {
            heading.current?.focus();
            void loadReport(key);
          }}
        />
      )}
      {(result || !error) && (
        <div className="bg-card min-w-0 border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]">
          {result ? (
            <>
              {result.display === "trend" && result.rows.length === 0 ? (
                <p className="p-4">No rows returned.</p>
              ) : result.display === "trend" ? (
                <Trend {...result} title={title} />
              ) : (
                <Table {...result} title={title} />
              )}
            </>
          ) : result === null && !loading ? (
            <p className="p-4">This widget is no longer on the page.</p>
          ) : (
            <div role="status" className="space-y-4 p-4">
              <span className="sr-only">Loading report</span>
              {config.display === "trend" ? (
                <>
                  <Skeleton className="h-4 w-1/2" />
                  <Skeleton className="h-64" />
                </>
              ) : (
                <>
                  <Skeleton className="h-5" />
                  <Skeleton className="h-4" />
                  <Skeleton className="h-4" />
                </>
              )}
            </div>
          )}
        </div>
      )}
    </section>
  );
};

const numbers = new Intl.NumberFormat(undefined, { maximumFractionDigits: 8 });
// Intl accepts decimal strings directly, preserving all digits before grouping.
const numberText = (value: string | null | undefined) =>
  value == null ? "—" : numbers.format(value as `${number}`);

// Keep the date's calendar fields fixed, even on days skipped by the local zone.
const dateOptions = {
  timeZone: "UTC",
  day: "numeric",
  month: "short",
} as const;
const monthDay = new Intl.DateTimeFormat(undefined, dateOptions);
const fullDate = new Intl.DateTimeFormat(undefined, {
  ...dateOptions,
  year: "numeric",
});
const reportDate = (value: string) => {
  const year = Number(value.slice(0, 4));
  // Intl would render year zero as year 1 without an era.
  if (year === 0) return value;
  const formatter = year === new Date().getFullYear() ? monthDay : fullDate;
  return formatter.format(new Date(value));
};

const instantWithEra = new Intl.DateTimeFormat(undefined, {
  era: "short",
  year: "numeric",
  month: "numeric",
  day: "numeric",
  hour: "numeric",
  minute: "numeric",
  second: "numeric",
});
const reportInstant = (value: string) => {
  const date = new Date(value);
  return date.getFullYear() <= 0
    ? instantWithEra.format(date)
    : date.toLocaleString();
};

const numeric = (type: string) => type === "integer" || type === "decimal";
const alignment = (type: string) =>
  numeric(type) ? "text-right" : "text-left";
const Table = ({
  title,
  columns,
  rows,
}: SqlWidgetResult & { title: string }) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const rowProps = useRovingRows({
    containerRef,
    rowSelector: rows.length ? "tbody tr" : "thead tr",
    onKeyDown: (_, _row, event) => {
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
      event.preventDefault();
      containerRef.current?.scrollBy({
        left: event.key === "ArrowLeft" ? -100 : 100,
      });
    },
  });
  return (
    <div ref={containerRef} className="overflow-x-auto">
      <table aria-label={title} className="w-full font-mono text-sm">
        <thead
          className={
            "bg-[var(--table-header)] text-xs" +
            (rows.length ? " @max-md:sr-only" : "")
          }
        >
          <tr
            {...(!rows.length && rowProps(0))}
            className="compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] focus-visible:outline-ring focus-visible:outline-2 focus-visible:-outline-offset-2"
          >
            {columns.map(({ name, type }, i) => (
              <th
                scope="col"
                key={i}
                className={alignment(type) + " px-3 py-2"}
              >
                {name}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr
              key={i}
              {...rowProps(i)}
              className="compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] focus-visible:outline-ring even:bg-[var(--band)] focus-visible:outline-2 focus-visible:-outline-offset-2 @max-md:block @max-md:py-2"
            >
              {columns.map(({ name, type }, j) => {
                const cell = row[j];
                return (
                  <td
                    key={j}
                    className={
                      alignment(type) +
                      " px-3 py-2 wrap-anywhere whitespace-pre-wrap @max-md:flex @max-md:justify-between @max-md:gap-3 @max-md:py-1"
                    }
                  >
                    <span
                      aria-hidden
                      className="hidden max-w-1/2 shrink-0 text-left font-bold @max-md:inline"
                    >
                      {name}
                    </span>
                    <span
                      className={
                        numeric(type) ? "whitespace-nowrap" : undefined
                      }
                    >
                      {cell == null
                        ? "—"
                        : numeric(type)
                          ? numberText(cell)
                          : type === "instant"
                            ? reportInstant(cell)
                            : type === "date"
                              ? reportDate(cell)
                              : cell}
                    </span>
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
      {!rows.length && <p className="p-4">No rows returned.</p>}
    </div>
  );
};

const strokes = [undefined, "6 3", "2 3"];
const Trend = ({
  title,
  columns,
  rows,
}: SqlWidgetResult & { title: string }) => {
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
    const color = "var(--chart-" + String((i % 5) + 1) + ")";
    config[key] = { label: name, color };
    return { name, key, color, dash: strokes[i % strokes.length] };
  });
  const points = rows.map((row, index) => ({
    index,
    period: row[0] ? reportDate(row[0]) : "",
    ...Object.fromEntries(
      series.map(({ key }, i) => [
        key,
        row[i + 1] == null ? null : Number(row[i + 1]),
      ]),
    ),
  }));
  return (
    <div className="p-4">
      <ul className="mb-4 flex flex-wrap gap-4 font-mono text-xs">
        {series.map(({ name, key, color, dash }) => (
          <li key={key} className="flex items-center gap-2 wrap-anywhere">
            <svg aria-hidden="true" width="24" height="12" className="shrink-0">
              <line
                y1="6"
                x2="24"
                y2="6"
                stroke={color}
                strokeWidth={2}
                strokeDasharray={dash}
              />
            </svg>
            {name}
          </li>
        ))}
      </ul>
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
          aria-label={title}
          data={points}
          accessibilityLayer
          margin={{ right: 16, top: 8 }}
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
            tickFormatter={(value: number) => numbers.format(value)}
          />
          <ChartTooltip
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
                  {series.map(({ name, key }, i) => (
                    <div key={key}>
                      {name} · {numberText(row[i + 1])}
                    </div>
                  ))}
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
