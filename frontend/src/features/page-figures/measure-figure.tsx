import { ArrowDown, ArrowUp } from "pixelarticons/react";
import type { ReactNode } from "react";

import type { WidgetMeasure, WidgetMeasureBaseline } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { UnconvertedDisclosure } from "@/components/unconverted-disclosure";
import { formatDecimalAmount } from "@/features/ledger";
import { cn } from "@/lib/utils";
import { formatCivilDateRange } from "@/utils/date";

import { formatFigure, numberText } from "./format";

/** A window of dates with the exact figure in it, `Jan 1 – Oct 31, 2026 · ≈ 18,420.55 USD`. */
const windowText = (
  { counts, measure }: WidgetMeasure,
  { from, matched, to, value }: Partial<WidgetMeasureBaseline>,
): string => {
  const figure =
    measure === "count"
      ? `${numberText(String(matched))} ${matched === 1 ? counts.slice(0, -1) : counts}`
      : value
        ? `≈ ${formatDecimalAmount(value, "USD", { positiveSign: false })} USD`
        : "no USD amount";
  return `${formatCivilDateRange(from ?? "", to ?? "")} · ${figure}`;
};

/** Text whose tooltip says more. The accessible name says it too, after `name` when the tooltip leaves something out. */
const Explained = ({
  children,
  name,
  text,
}: {
  readonly children: ReactNode;
  readonly name?: string;
  readonly text: string;
}) => (
  <Tooltip
    className="flex-wrap items-center gap-x-1.5 gap-y-1"
    label={text}
    triggerLabel={name ? `${name} · ${text}` : text}
  >
    {children}
  </Tooltip>
);

/** The value of a measure that has one: a compact amount or a whole number. */
export const MeasureValue = ({
  measure,
}: {
  readonly measure: WidgetMeasure;
}) => (
  <Explained text={windowText(measure, measure)}>
    <span
      className={cn(
        "whitespace-nowrap",
        !measure.matched && "text-muted-foreground",
      )}
    >
      {measure.measure === "count"
        ? numberText(String(measure.matched))
        : formatFigure(measure.value ?? "", "decimal", "usd_compact")}
    </span>
  </Explained>
);

/** Whether a measure ends in a figure at all, and not in a marker. */
export const measureHasValue = (measure: WidgetMeasure): boolean =>
  measure.state === "value" &&
  (measure.measure === "count" || measure.value !== null);

/** Says of its children how many records had no USD amount, and what they are left out of. */
const LeftOut = ({
  children,
  count,
  from,
  of = "",
}: {
  readonly children: ReactNode;
  readonly count: number;
  readonly from: string;
  readonly of?: string;
}) => {
  const [records, have, are] =
    count === 1 ? ["record", "has", "is"] : ["records", "have", "are"];
  return (
    <Explained
      text={`${numberText(String(count))} ${records}${of} ${have} no USD amount and ${are} left out of ${from}.`}
    >
      {children}
    </Explained>
  );
};

const changeClass =
  "paper:text-xs font-mono text-[13px]/[1.4] tabular-nums [&>span]:max-w-full";

const Change = ({
  baseline,
  measure,
}: {
  readonly baseline: WidgetMeasureBaseline;
  readonly measure: WidgetMeasure;
}) => {
  const leftOut = baseline.unconverted ? (
    <>
      {" "}
      <LeftOut
        count={baseline.unconverted}
        from="the comparison"
        of=" of a year earlier"
      >
        <span className="text-muted-foreground">
          ({baseline.unconverted} unconverted)
        </span>
      </LeftOut>
    </>
  ) : null;
  if (measure.change_percent === null) {
    const unavailable = "Unavailable vs a year earlier";
    const counting = measure.measure === "count";
    const zero =
      counting || (baseline.value !== null && measure.value !== null);
    return (
      <p className={`text-muted-foreground ${changeClass}`}>
        <Explained
          name={unavailable}
          text={
            zero
              ? `Nothing to compare with: the same window a year earlier ${counting ? "counts zero" : "sums to zero or almost zero"}.`
              : "Nothing to compare with: one of the two sums has no USD amount."
          }
        >
          {unavailable}
        </Explained>
        {leftOut}
      </p>
    );
  }
  const change = Number(measure.change_percent);
  const Arrow = change > 0 ? ArrowUp : ArrowDown;
  const percent = formatFigure(measure.change_percent, "decimal", "pct_signed");
  return (
    <p className={changeClass}>
      <Explained
        name={`${percent} vs a year earlier`}
        text={windowText(measure, baseline)}
      >
        {change === 0 ? null : (
          <Arrow className="size-4 shrink-0" aria-hidden="true" />
        )}
        <span className="font-semibold">{percent}</span>
        <span className="text-muted-foreground">vs a year earlier</span>
      </Explained>
      {leftOut}
    </p>
  );
};

/** The lines a measure adds under its value: the change, that nothing matched, and the records it left out. */
export const measureLines = (measure: WidgetMeasure): ReactNode[] => {
  const { baseline, matched, state, unconverted = 0 } = measure;
  if (state !== "value") return [];
  return [
    baseline ? (
      <Change key="change" baseline={baseline} measure={measure} />
    ) : null,
    matched ? null : (
      <p key="nothing" className="text-muted-foreground text-xs/normal">
        Nothing matched
      </p>
    ),
    unconverted ? (
      <p key="unconverted" className="flex text-xs/normal">
        <LeftOut count={unconverted} from="this sum">
          <UnconvertedDisclosure count={unconverted} />
        </LeftOut>
      </p>
    ) : null,
  ].filter((line) => line !== null);
};
