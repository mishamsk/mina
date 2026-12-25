import { useContext } from "react";

import type { PeriodControlWidgetConfig } from "@/api";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetFrame, WidgetSwitchesContext } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";
import { setPeriodWindow, useWidgetsStore, widgetStateKey } from "@/store";

import { useHistoryRange } from "./use-period-window";
import { defaultCount, FlowWindowControl } from "./window-control";

export const PeriodControlWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<PeriodControlWidgetConfig>) => {
  const { title } = useContext(WidgetSwitchesContext);
  const history = useHistoryRange();
  const key = widgetStateKey(pageId, widgetId);
  const window = useWidgetsStore((state) => state.periods[key]) ?? config;
  const grain = window.grain ?? "month";
  return (
    <WidgetFrame className="@container flex min-w-0 flex-col gap-3">
      <div
        role="group"
        aria-label={title ?? "Period"}
        className="bg-card text-foreground border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)]"
      >
        {history.snapshot ? (
          <FlowWindowControl
            key={grain}
            historyRange={history.snapshot}
            endDate={history.snapshot.end_date}
            selection={{
              grain,
              periodCount: window.period_count ?? defaultCount(grain),
              anchorDate: window.anchor_date,
            }}
            onSelectionChange={(next) =>
              setPeriodWindow(pageId, widgetId, {
                grain: next.grain,
                period_count: next.periodCount,
                anchor_date: next.anchorDate,
              })
            }
          />
        ) : history.errorMessage ? null : (
          <Skeleton aria-label="Loading period" className="h-12" />
        )}
        {history.errorMessage ? (
          <div
            role="alert"
            className="flex items-center justify-between gap-2 text-sm"
          >
            {history.errorMessage}
            <Button
              size="xs"
              variant="outline"
              onClick={() => void history.retry()}
            >
              Retry
            </Button>
          </div>
        ) : null}
      </div>
    </WidgetFrame>
  );
};
