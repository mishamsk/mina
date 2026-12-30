import { useEffect, useRef } from "react";

import type { SqlWidgetConfig } from "@/api";
import { ErrorState } from "@/components/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetFrame } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";
import {
  usePageRecordView,
  useWidgetResourceView,
  widgetStateKey,
} from "@/store";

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
  const formats = JSON.stringify(config.formats);
  useEffect(() => mountReport(key), [key]);
  useEffect(() => {
    void loadReport(key);
  }, [key, config.query, config.display, formats, variables]);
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
          className={
            loading && result
              ? "shrink-0 text-xs text-[var(--frame-foreground)]"
              : "invisible shrink-0 text-xs"
          }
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
              {result.display === "trend" && result.rows.length === 0 ? (
                <p className="p-4">No rows returned.</p>
              ) : result.display === "trend" ? (
                <Trend result={result} formats={config.formats} />
              ) : (
                <ReportTable result={result} formats={config.formats} />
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
    </WidgetFrame>
  );
};
