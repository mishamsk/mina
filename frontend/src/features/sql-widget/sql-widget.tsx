import { useEffect, useState } from "react";
import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import {
  apiErrorMessage,
  apiMutationCompletedEvent,
  getSqlWidgetData,
  type SqlWidgetConfig,
  type SqlWidgetResult,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
} from "@/components/ui/chart";
import { Skeleton } from "@/components/ui/skeleton";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import type { WidgetProps } from "@/models/page-definition";
import {
  setWidgetResource,
  setWidgetResourceError,
  setWidgetResourceLoading,
  useWidgetResourceView,
  widgetStateKey,
} from "@/store";

type Props = WidgetProps<SqlWidgetConfig>;
export const SqlWidget = ({ pageId, widgetId, config }: Props) => {
  const key = widgetStateKey(pageId, widgetId);
  const {
    snapshot: result,
    errorMessage: error,
    loading,
  } = useWidgetResourceView("sql", key);
  const [attempt, retry] = useState(0);
  useEffect(() => {
    let active: AbortController | undefined;
    const load = () => {
      active?.abort();
      const generation = setWidgetResourceLoading("sql", key);
      active = new AbortController();
      const { signal } = active;
      void getSqlWidgetData({
        path: { page_id: pageId, widget_id: widgetId },
        signal,
      }).then((response) => {
        if (signal.aborted) return;
        if (response.data) {
          setWidgetResource("sql", key, response.data, generation);
        } else if (response.response?.status === 404) {
          setWidgetResource("sql", key, null, generation);
        } else
          setWidgetResourceError(
            "sql",
            key,
            apiErrorMessage(response.error),
            generation,
          );
      });
    };
    load();
    window.addEventListener(apiMutationCompletedEvent, load);
    window.addEventListener(inflationIndexLoadedEvent, load);
    return () => {
      active?.abort();
      window.removeEventListener(apiMutationCompletedEvent, load);
      window.removeEventListener(inflationIndexLoadedEvent, load);
    };
  }, [key, pageId, widgetId, attempt]);
  const title =
    widgetId.charAt(0).toUpperCase() + widgetId.slice(1).replaceAll("_", " ");
  return (
    <section
      aria-label={title}
      aria-busy={loading}
      className="@container flex min-w-0 flex-col gap-3"
    >
      <h2 className="font-heading text-base font-bold wrap-anywhere text-[var(--frame-foreground)] uppercase">
        {title}
      </h2>
      {error && (
        <ErrorState
          message={
            result
              ? "Couldn’t refresh this report. Showing the last result."
              : "Couldn’t load this report. Check the saved query and try again."
          }
          details={error}
          onRetry={() => retry((n) => n + 1)}
        />
      )}
      {(result || !error) && (
        <div className="bg-card min-w-0 border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]">
          {result ? (
            <>
              {loading && (
                <p role="status" className="px-4 py-2 text-sm">
                  Refreshing report…
                </p>
              )}
              {result.rows.length === 0 ? (
                <p className="p-4">No rows returned.</p>
              ) : result.display === "trend" ? (
                <Trend {...result} />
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

const alignment = (type: string) =>
  type === "integer" || type === "decimal" ? "text-right" : "text-left";
const Table = ({
  title,
  columns,
  rows,
}: SqlWidgetResult & { title: string }) => (
  <div className="overflow-x-auto">
    <table aria-label={title} className="w-full font-mono text-sm">
      <thead className="bg-[var(--table-header)] text-xs uppercase @max-md:sr-only">
        <tr>
          {columns.map(({ name, type }, i) => (
            <th scope="col" key={i} className={alignment(type) + " px-3 py-2"}>
              {name}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row, i) => (
          <tr
            key={i}
            className="even:bg-[var(--band)] @max-md:block @max-md:py-2"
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
                    className="hidden text-left font-bold @max-md:inline"
                  >
                    {name}
                  </span>
                  <span>
                    {cell == null
                      ? "—"
                      : type === "instant"
                        ? new Date(cell).toLocaleString()
                        : type === "integer" || type === "decimal"
                          ? numberText(cell)
                          : cell}
                  </span>
                </td>
              );
            })}
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);

const Trend = ({ columns, rows }: SqlWidgetResult) => {
  const config: ChartConfig = {};
  const series = columns.slice(1).map(({ name }, i) => {
    const key = "s" + String(i);
    const color = "var(--chart-" + String((i % 5) + 1) + ")";
    config[key] = { label: name, color };
    return { name, key, color, dash: i % 2 ? "6 3" : undefined };
  });
  const points = rows.map((row, index) => ({
    index,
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
      <ChartContainer config={config} className="aspect-auto h-64 w-full">
        <LineChart
          data={points}
          accessibilityLayer
          margin={{ right: 16, top: 8 }}
        >
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey="index"
            tickFormatter={(i) => rows[Number(i)]?.[0] ?? ""}
            minTickGap={12}
          />
          <YAxis width="auto" />
          <ChartTooltip
            filterNull={false}
            content={({ active, label }) => {
              const row = rows[Number(label)];
              if (!active || !row) return null;
              return (
                <div
                  role="status"
                  className="bg-[var(--border-ink)] p-2 font-mono text-xs text-[var(--frame-foreground)]"
                >
                  {row[0]}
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
