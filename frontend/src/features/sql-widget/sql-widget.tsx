import { useRef } from "react";

import type { SqlWidgetConfig, SqlWidgetResult } from "@/api";
import { ErrorState } from "@/components/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { fittingFormats } from "@/features/page-figures";
import { usePageBlock } from "@/features/page-reads";
import { WidgetCard, WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";

import { Bars } from "./bars";
import { Donut } from "./donut";
import { Scatter } from "./scatter";
import { ReportTable } from "./table";
import { Trend } from "./trend";

/** Whether some row gives a chart a mark: in a scatter one with both places, in any other one with a value or a share. */
const drawsMarks = (
  { chart: settings }: SqlWidgetConfig,
  { chart, columns, display, rows }: SqlWidgetResult,
): boolean => {
  const places = [settings?.x, settings?.y].map((name) =>
    columns.findIndex((column) => column.name === name),
  );
  return rows.some((row, index) =>
    display === "scatter"
      ? places.every((place) => row[place] != null)
      : (chart?.shares?.[index] ?? row.slice(1)).some((cell) => cell !== null),
  );
};

/** Says how many amounts a chart of shares leaves out. */
const NotDrawn = ({ count }: { readonly count: number }) => (
  <p className="text-muted-foreground mt-2 text-xs/normal">
    {count} negative {count === 1 ? "amount" : "amounts"} not drawn
  </p>
);

type Props = WidgetProps<SqlWidgetConfig>;
export const SqlWidget = ({ pageRead, widgetId, config }: Props) => {
  const focusTarget = useRef<HTMLElement>(null);
  const {
    errorMessage: error,
    failure,
    loading,
    reload,
    snapshot: result,
  } = usePageBlock("sql", pageRead, widgetId);
  const shown = {
    ...config,
    formats: fittingFormats(config.formats, result?.columns ?? []),
  };
  return (
    <WidgetFrame
      ref={focusTarget}
      tabIndex={-1}
      aria-busy={loading}
      className="@container flex min-w-0 flex-col gap-3"
      trailing={
        <span
          role="status"
          className={cn(
            "min-w-0 flex-1 basis-0 truncate text-right text-xs",
            !(loading && result) && "invisible",
          )}
        >
          Refreshing report…
        </span>
      }
    >
      {error && (
        <ErrorState
          message={
            failure ??
            (result
              ? "Couldn’t refresh this report. Showing the last result."
              : "Couldn’t load this report. Check the saved query and try again.")
          }
          details={error}
          onRetry={() => {
            focusTarget.current?.focus();
            reload();
          }}
        />
      )}
      {(result || !error) && (
        <WidgetCard padding={result?.display === "table" ? "" : undefined}>
          {result ? (
            <>
              {result.display === "table" ? (
                <ReportTable result={result} formats={shown.formats} />
              ) : result.rows.length === 0 ? (
                <p>No rows returned.</p>
              ) : !drawsMarks(config, result) ? (
                <p>No values to draw.</p>
              ) : result.display === "trend" ? (
                <Trend result={result} formats={shown.formats} />
              ) : result.display === "scatter" ? (
                <Scatter config={shown} result={result} />
              ) : result.display === "donut" ? (
                <Donut config={shown} result={result} />
              ) : (
                <Bars result={result} config={shown} />
              )}
              {result.chart?.not_drawn && (
                <NotDrawn count={result.chart.not_drawn} />
              )}
            </>
          ) : result === null && !loading ? (
            <p>This widget is no longer on the page.</p>
          ) : (
            <div role="status" className="space-y-4">
              <span className="sr-only">Loading report</span>
              {config.display === "table" ? (
                <>
                  <Skeleton className="h-5" />
                  <Skeleton className="h-4" />
                  <Skeleton className="h-4" />
                </>
              ) : (
                <>
                  <Skeleton className="h-4 w-1/2" />
                  <div className="flex h-64 items-end gap-3">
                    {["h-1/2", "h-3/4", "h-2/5", "h-full", "h-3/5"].map(
                      (height) => (
                        <Skeleton key={height} className={height + " grow"} />
                      ),
                    )}
                  </div>
                </>
              )}
            </div>
          )}
        </WidgetCard>
      )}
    </WidgetFrame>
  );
};
