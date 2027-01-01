import { type ReactNode, useContext } from "react";

import type { StatWidgetConfig } from "@/api";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetSwitchesContext } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type { WidgetProps } from "@/models/page-definition";

import { FigureMarker } from "./figure-marker";
import { FiguresFrame } from "./figures-frame";
import { FiguresContext, LiveText, useFiguresPending } from "./live-text";
import { measureHasValue, measureLines, MeasureValue } from "./measure-figure";

const Value = ({
  children,
  grouped,
  pending,
}: {
  readonly children: ReactNode;
  readonly grouped: boolean;
  readonly pending: boolean;
}) =>
  pending ? (
    <Skeleton className="h-10 w-[7.4rem] max-w-full" />
  ) : (
    <p
      className={cn(
        "font-mono text-4xl/[1.1] font-bold tracking-[-0.01em] wrap-break-word tabular-nums @max-[15rem]:text-[28px]/[1.1]",
        "[&_.live-figure]:[font-weight:inherit]",
        grouped ? "paper:text-[26px]/[1.1]" : "paper:text-[30px]/[1.1]",
      )}
    >
      {children}
    </p>
  );

const TextValue = ({
  grouped,
  text,
}: {
  readonly grouped: boolean;
  readonly text: string;
}) => (
  <Value grouped={grouped} pending={useFiguresPending(text)}>
    <LiveText large text={text} />
  </Value>
);

const LineSkeleton = () => <Skeleton className="h-[18px] w-52 max-w-full" />;

const Caption = ({ text }: { readonly text: string }) => (
  <p className="text-muted-foreground [&_.live-figure]:text-foreground text-xs/normal wrap-anywhere">
    <LiveText text={text} />
  </p>
);

/** The value and its details, which with room sit beside it behind a rule unless they are centered. */
const Body = ({
  centered,
  lines,
  value,
}: {
  readonly centered: boolean;
  readonly lines: readonly ReactNode[];
  readonly value: ReactNode;
}) => (
  <div
    className={cn(
      "paper:gap-y-[3px] flex max-w-full min-w-0 flex-col gap-1.5",
      centered
        ? "items-center"
        : "paper:@md:gap-x-5 @md:flex-row @md:items-center @md:gap-7",
    )}
  >
    {/* Beside details a text may take two thirds of the row, and an unbroken figure the width it needs. */}
    <div
      className={cn(
        "max-w-full",
        !centered && lines.length && "@md:max-w-2/3 @md:min-w-min @md:shrink-0",
      )}
    >
      {value}
    </div>
    {lines.length ? (
      <div
        className={cn(
          "flex min-w-0 flex-col gap-0.5",
          centered
            ? "items-center"
            : "@md:border-l @md:border-[var(--hairline)] @md:pl-5",
        )}
      >
        {lines}
      </div>
    ) : null}
  </div>
);

interface BodyProps {
  readonly captions: readonly ReactNode[];
  readonly centered: boolean;
  readonly grouped: boolean;
}

/** A value the server works out over a filter, with what it says about it above the page's own lines. */
const MeasureBody = ({
  captions,
  centered,
  comparing,
  grouped,
}: BodyProps & { readonly comparing: boolean }) => {
  const { loading, measure } = useContext(FiguresContext);
  const pending = loading && !measure;
  const lines = measure
    ? measureLines(measure)
    : pending && comparing
      ? [<LineSkeleton key="change" />]
      : [];
  return (
    <Body
      centered={centered}
      lines={[...lines, ...captions]}
      value={
        <Value grouped={grouped} pending={pending}>
          {measure && measureHasValue(measure) ? (
            <MeasureValue measure={measure} />
          ) : (
            <FigureMarker
              large
              state={
                measure && measure.state !== "failed" ? "missing" : "failed"
              }
            />
          )}
        </Value>
      }
    />
  );
};

/** One value under its label, from a text or a measure. In a group's card it is a flat tile as tall as its row. */
export const StatWidget = (widget: WidgetProps<StatWidgetConfig>) => {
  const { grouped = false } = useContext(WidgetSwitchesContext);
  const {
    align,
    captions = [],
    compare,
    label,
    measure,
    value = "",
  } = widget.config;
  const centered = align === "center";
  const body = {
    captions: captions.map((caption, index) => (
      <Caption key={index} text={caption} />
    )),
    centered,
    grouped,
  };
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
      {measure ? (
        <MeasureBody {...body} comparing={compare !== undefined} />
      ) : (
        <Body
          centered={centered}
          lines={body.captions}
          value={<TextValue grouped={grouped} text={value} />}
        />
      )}
    </FiguresFrame>
  );
};
