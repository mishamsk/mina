import { Slider } from "radix-ui";
import { useCallback, useEffect, useRef, useState } from "react";

import type {
  AccountingHistoryRange,
  HouseholdFlowDataset,
  HouseholdFlowSelection,
} from "@/api";
import { apiErrorMessage, fetchAccountingHistoryRange } from "@/api";
import { Button } from "@/components/ui/button";
import { transactionEntrySavedEvent } from "@/features/ledger";
import { localYearMonth } from "@/utils/date";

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

const anchorDateFromPeriod = (value: string): string =>
  value.length === 4 ? `${value}-01-01` : `${value}-01`;

export const FlowWindowControl = ({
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

export const useHistoryRange = (dataset: HouseholdFlowDataset) => {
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

  return {
    historyRange,
    historyRangeErrorMessage,
    requestHistoryRange,
    setHistoryRangeErrorMessage,
  };
};
