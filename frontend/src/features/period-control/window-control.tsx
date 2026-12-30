import { Slider } from "radix-ui";
import { useState } from "react";

import type {
  AccountingHistoryRange,
  HouseholdFlowDataset,
  HouseholdFlowSelection,
} from "@/api";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export const monthLabel = (value: string, long = false): string => {
  const [year = "0", month = "1"] = value.split("-");
  return new Intl.DateTimeFormat(undefined, {
    month: long ? "long" : "short",
    year: long ? "numeric" : "2-digit",
  }).format(new Date(Number(year), Number(month) - 1, 1));
};

export const periodLabel = (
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

export const anchorDateFromPeriod = (value: string): string =>
  value.length === 4 ? `${value}-01-01` : `${value}-01`;

export type PeriodWindow = Pick<
  HouseholdFlowSelection,
  "grain" | "periodCount" | "anchorDate"
>;

export const defaultCount = (grain: PeriodWindow["grain"]) =>
  grain === "month" ? 12 : 6;

interface WindowProps {
  readonly historyRange: AccountingHistoryRange;
  readonly onSelectionChange: (next: PeriodWindow) => void;
  readonly selection: PeriodWindow;
}

export const FlowWindowControl = ({
  inline,
  historyRange,
  onSelectionChange,
  selection,
}: WindowProps & { readonly inline?: boolean }) => {
  const { grain, periodCount, anchorDate } = selection;
  return (
    <div
      className={cn(
        "grid items-end gap-4 @xl:grid-cols-[auto_minmax(0,1fr)]",
        inline &&
          "paper:hidden mt-3 border-t-2 border-[var(--border-ink)] pt-3",
      )}
    >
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
              onClick={() => {
                const count = defaultCount(nextGrain);
                if (grain !== nextGrain || count !== periodCount)
                  onSelectionChange({
                    grain: nextGrain,
                    periodCount: count,
                    anchorDate,
                  });
              }}
              size="xs"
              type="button"
              variant="outline"
            >
              {nextGrain === "month" ? "Month" : "Year"}
            </Button>
          ))}
        </div>
      </div>
      <WindowSlider
        key={grain}
        historyRange={historyRange}
        onSelectionChange={onSelectionChange}
        selection={selection}
      />
    </div>
  );
};

const WindowSlider = ({
  historyRange,
  onSelectionChange,
  selection,
}: WindowProps) => {
  const { grain, periodCount, anchorDate } = selection;
  const minimumSteps = grain === "month" ? 1 : 2;
  const rangeStart = periodOrdinal(historyRange.start_date, grain);
  const domainEnd = periodOrdinal(historyRange.end_date, grain);
  const selectedEnd = anchorDate ? periodOrdinal(anchorDate, grain) : domainEnd;
  const selectedStart = selectedEnd - periodCount + 1;
  const domainStart = Math.min(
    rangeStart,
    selectedStart,
    domainEnd - minimumSteps,
  );
  // A draft holds calendar periods so a change in history bounds preserves its dates until Radix commits.
  const [drag, setDrag] = useState<[number, number]>();
  const selectedWindow: [number, number] = [
    selectedStart - domainStart,
    selectedEnd - domainStart,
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
          onSelectionChange({
            grain,
            anchorDate:
              domainStart + end === selectedEnd
                ? anchorDate
                : anchorDateFromPeriod(ordinalPeriod(domainStart + end, grain)),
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
  );
};
