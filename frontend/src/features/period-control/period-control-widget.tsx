import { useContext } from "react";

import type { PeriodControlWidgetConfig } from "@/api";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetFrame, WidgetSwitchesContext } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";

import { useHistoryRange, usePeriodInput } from "./use-period-window";
import { FlowWindowControl } from "./window-control";

export const PeriodControlWidget = ({
  config,
  pageRead,
}: WidgetProps<PeriodControlWidgetConfig>) => {
  const { title } = useContext(WidgetSwitchesContext);
  const history = useHistoryRange();
  const period = usePeriodInput(pageRead, config.variable);
  if (!period) return null;
  return (
    <WidgetFrame
      className="@container flex min-w-0 flex-col gap-3"
      data-period={config.variable}
    >
      <div
        role="group"
        aria-label={title ?? period.label}
        className="bg-card text-foreground border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)]"
      >
        {history.snapshot ? (
          <FlowWindowControl
            historyRange={history.snapshot}
            selection={period.selection}
            onSelectionChange={period.set}
          />
        ) : history.errorMessage ? null : (
          <Skeleton
            aria-label="Loading period"
            className="h-[108px] @xl:h-12"
          />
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
