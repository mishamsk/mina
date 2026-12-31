import { useContext } from "react";

import type { StatWidgetConfig } from "@/api";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetSwitchesContext } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";

import { FiguresFrame } from "./figures-frame";
import { LiveText, useFiguresPending } from "./live-text";

const Value = ({
  grouped,
  text,
}: {
  readonly grouped: boolean;
  readonly text: string;
}) =>
  useFiguresPending(text) ? (
    <Skeleton className="h-10 w-[7.4rem] max-w-full" />
  ) : (
    <p
      className={cn(
        "font-mono text-4xl/[1.1] font-bold tracking-[-0.01em] whitespace-nowrap tabular-nums @max-[15rem]:text-[28px]/[1.1]",
        "[&_.live-figure]:[font-size:inherit] [&_.live-figure]:[font-weight:inherit]",
        grouped ? "paper:text-[26px]/[1.1]" : "paper:text-[30px]/[1.1]",
      )}
    >
      <LiveText largeMarker text={text} />
    </p>
  );

const Caption = ({ text }: { readonly text: string }) =>
  useFiguresPending(text) ? (
    <Skeleton className="h-[18px] w-52 max-w-full" />
  ) : (
    <p className="text-muted-foreground [&_.live-figure]:text-foreground text-xs/normal wrap-anywhere">
      <LiveText text={text} />
    </p>
  );

/**
 * One value under its label. With room its captions sit beside the value behind a rule, unless it is centered. In a
 * group's card it is a flat tile as tall as its row.
 */
export const StatWidget = (widget: WidgetProps<StatWidgetConfig>) => {
  const { grouped = false } = useContext(WidgetSwitchesContext);
  const { align = "left", captions, label, value } = widget.config;
  const centered = align === "center";
  return (
    <FiguresFrame
      {...widget}
      className={cn(
        "paper:gap-0.5 @container flex flex-col gap-1",
        grouped && "paper:px-3 paper:py-1.5 bg-[var(--band)] px-4 py-3",
        centered && "items-center justify-center text-center",
      )}
      padding="p-4 paper:px-3.5 paper:py-2"
    >
      <p className="text-muted-foreground font-mono text-xs/[1.4] font-semibold wrap-anywhere [&_.live-figure]:[font-size:inherit] [&_.live-figure]:[font-weight:inherit]">
        <LiveText text={label} />
      </p>
      <div
        className={cn(
          "paper:gap-y-[3px] flex max-w-full min-w-0 flex-col gap-1.5",
          centered
            ? "items-center"
            : "paper:@md:gap-x-5 @md:flex-row @md:items-center @md:gap-7",
        )}
      >
        <Value grouped={grouped} text={value} />
        {captions ? (
          <div
            className={cn(
              "flex min-w-0 flex-col gap-0.5",
              centered
                ? "items-center"
                : "@md:border-l @md:border-[var(--hairline)] @md:pl-5",
            )}
          >
            {captions.map((caption, index) => (
              <Caption key={index} text={caption} />
            ))}
          </div>
        ) : null}
      </div>
    </FiguresFrame>
  );
};
