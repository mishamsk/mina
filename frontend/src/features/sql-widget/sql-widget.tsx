import { useEffect, useRef } from "react";

import type { SqlWidgetConfig } from "@/api";
import { ErrorState } from "@/components/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";
import {
  usePageRecordView,
  useWidgetResourceView,
  widgetStateKey,
} from "@/store";

import { Bars } from "./bars";
import { loadReport, mountReport, watchReportDate } from "./reports";
import { ReportTable } from "./table";
import { Trend } from "./trend";

type Props = WidgetProps<SqlWidgetConfig>;
export const SqlWidget = ({ pageRead, widgetId, config }: Props) => {
  const focusTarget = useRef<HTMLElement>(null);
  const key = widgetStateKey(pageRead, widgetId);
  const {
    snapshot: result,
    errorMessage: error,
    loading,
  } = useWidgetResourceView("sql", key);
  const variables = JSON.stringify(
    usePageRecordView(pageRead).record?.definition.variables,
  );
  const drawing = JSON.stringify([config.formats, config.chart]);
  useEffect(() => mountReport(key), [key]);
  useEffect(() => {
    void loadReport(key);
  }, [key, config.query, config.display, drawing, variables]);
  useEffect(
    () => (result ? watchReportDate(key, result.today_ends_at) : undefined),
    [key, result],
  );
  return (
    <WidgetFrame
      ref={focusTarget}
      tabIndex={-1}
      aria-busy={loading}
      className="@container flex min-w-0 flex-col gap-3"
      trailing={
        <span
          role="status"
          // It takes only the room the title leaves, so it never wraps under it.
          className={cn(
            "min-w-0 flex-1 basis-0 truncate text-right text-xs text-[var(--frame-foreground)]",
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
            result
              ? "Couldn’t refresh this report. Showing the last result."
              : "Couldn’t load this report. Check the saved query and try again."
          }
          details={error}
          onRetry={() => {
            focusTarget.current?.focus();
            void loadReport(key);
          }}
        />
      )}
      {(result || !error) && (
        <div className="bg-card min-w-0 border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]">
          {result ? (
            <>
              {result.display === "table" ? (
                <ReportTable result={result} formats={config.formats} />
              ) : result.rows.length === 0 ? (
                <p className="p-4">No rows returned.</p>
              ) : result.display === "trend" ? (
                <Trend result={result} formats={config.formats} />
              ) : (
                <Bars result={result} config={config} />
              )}
            </>
          ) : result === null && !loading ? (
            <p className="p-4">This widget is no longer on the page.</p>
          ) : (
            <div role="status" className="space-y-4 p-4">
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
        </div>
      )}
    </WidgetFrame>
  );
};
