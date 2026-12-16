import { useEffect, useState } from "react";
import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import {
  apiErrorMessage,
  apiMutationCompletedEvent,
  getSqlWidgetData,
  type SqlWidgetConfig,
  type SqlWidgetResult,
} from "@/api";
import { Button } from "@/components/ui/button";
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
} from "@/components/ui/chart";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import type { WidgetProps } from "@/models/page-definition";

type Props = WidgetProps<SqlWidgetConfig>;
export const SqlWidget = (props: Props) => (
  <Report key={props.pageId + "/" + props.widgetId} {...props} />
);

const Report = ({ pageId, widgetId }: Props) => {
  const [result, setResult] = useState<SqlWidgetResult>();
  const [error, setError] = useState<string>();
  const [attempt, retry] = useState(0);
  useEffect(() => {
    let active: AbortController | undefined;
    const load = () => {
      active?.abort();
      active = new AbortController();
      const { signal } = active;
      void getSqlWidgetData({
        path: { page_id: pageId, widget_id: widgetId },
        signal,
      }).then((response) => {
        if (signal.aborted) return;
        if (response.data) {
          setResult(response.data);
          setError(undefined);
        } else setError(apiErrorMessage(response.error));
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
  }, [pageId, widgetId, attempt]);
  const title =
    widgetId.charAt(0).toUpperCase() + widgetId.slice(1).replaceAll("_", " ");
  return (
    <section
      aria-label={title}
      className="bg-card @container min-w-0 border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
    >
      <h2 className="border-b-2 border-[var(--border-ink)] px-4 py-3 font-mono font-bold wrap-anywhere uppercase">
        {title}
      </h2>
      {error && (
        <div role="alert" className="space-y-3 p-4 text-sm">
          <p>
            Couldn’t load this report. {result && "Showing the last result. "}
            Check the saved query and try again.
          </p>
          <details>
            <summary className="cursor-pointer font-mono font-bold">
              Query error
            </summary>
            <p className="mt-2 font-mono wrap-anywhere">{error}</p>
          </details>
          <Button variant="outline" onClick={() => retry((n) => n + 1)}>
            Retry
          </Button>
        </div>
      )}
      {result ? (
        result.rows.length === 0 ? (
          <p className="p-4">No rows returned.</p>
        ) : result.display === "trend" ? (
          <Trend {...result} />
        ) : (
          <Table {...result} title={title} />
        )
      ) : (
        !error && (
          <div role="status" className="bg-muted m-4 h-20 animate-pulse">
            <span className="sr-only">Loading report</span>
          </div>
        )
      )}
    </section>
  );
};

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
            className="hover:bg-accent even:bg-[var(--band)] @max-md:block @max-md:py-2"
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
    return { name, key, color };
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
        {series.map(({ name, key, color }) => (
          <li key={key} className="flex items-center gap-2 wrap-anywhere">
            <span
              className="size-3 shrink-0 border border-[var(--border-ink)]"
              style={{ backgroundColor: color }}
            />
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
                      {name} · {row[i + 1] ?? "—"}
                    </div>
                  ))}
                </div>
              );
            }}
          />
          {series.map(({ key, name }, i) => (
            <Line
              key={key}
              name={name}
              dataKey={key}
              stroke={"var(--color-" + key + ")"}
              strokeWidth={2}
              strokeDasharray={i % 2 ? "6 3" : undefined}
              isAnimationActive={false}
              connectNulls={false}
            />
          ))}
        </LineChart>
      </ChartContainer>
    </div>
  );
};
