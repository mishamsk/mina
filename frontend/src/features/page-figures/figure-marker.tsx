import { WarningDiamond } from "pixelarticons/react";

import { cn } from "@/lib/utils";

/**
 * Stands in for a page figure that has no value or could not be worked out, so neither ever reads as zero. `large` takes
 * the place of a big number's value.
 */
export const FigureMarker = ({
  large = false,
  state,
}: {
  readonly large?: boolean;
  readonly state: "failed" | "missing";
}) => (
  <span
    className={cn(
      "inline-flex items-center gap-[3px] border font-mono tracking-normal whitespace-nowrap",
      large
        ? "my-1 border-2 px-2.5 py-1 text-base/normal font-semibold"
        : "px-[5px] text-xs/[1.35] font-medium",
      state === "failed"
        ? "text-foreground border-[var(--border-ink)] bg-[var(--chart-5-bright)]"
        : "border-muted-foreground text-muted-foreground bg-[var(--band)]",
    )}
  >
    {state === "failed" && large ? (
      <WarningDiamond className="size-4" aria-hidden="true" />
    ) : null}
    {state === "failed" ? "unavailable" : "no value"}
  </span>
);
