import { Reload, WarningDiamond } from "pixelarticons/react";
import { type ReactNode, useMemo, useRef } from "react";

import type { WidgetFailure } from "@/api";
import { ErrorDetails, ErrorState } from "@/components/error-state";
import { Button } from "@/components/ui/button";
import { usePageBlock } from "@/features/page-reads";
import { WidgetCard, WidgetFrame } from "@/features/widget-frame";
import type { WidgetProps } from "@/models/page-definition";

import { FiguresContext } from "./live-text";

/** Names the variable a figure, a chart or a list lacks, by the household's name for it. */
export const failureText = (label: string): string =>
  `“${label}” could not be worked out.`;

const FailureLine = ({
  failure,
  onRetry,
}: {
  readonly failure: WidgetFailure;
  readonly onRetry: () => void;
}) => (
  <div className="paper:hidden mt-3 flex flex-wrap items-center gap-x-3 gap-y-2 self-stretch border-t border-[var(--hairline)] pt-2.5 text-left text-xs/[1.45]">
    <WarningDiamond
      className="size-4 shrink-0 text-[var(--chart-5)]"
      aria-hidden="true"
    />
    <span className="min-w-0 flex-[1_1_12rem]">
      {failureText(failure.label)}
    </span>
    <ErrorDetails
      className="text-xs [&>summary]:underline"
      details={failure.message}
    />
    <Button type="button" variant="outline" size="xs" onClick={onRetry}>
      <Reload aria-hidden="true" />
      Retry
    </Button>
  </div>
);

/**
 * The card of a widget whose text quotes page figures. It reads them for the live text inside it and adds one line for
 * each variable that could not be worked out. The text itself never waits for the read.
 */
export const FiguresFrame = ({
  children,
  className,
  config,
  padding,
  pageRead,
  widgetId,
}: Omit<WidgetProps<unknown>, "scope"> & {
  readonly children: ReactNode;
  readonly className?: string;
  readonly padding: string;
}) => {
  const focusTarget = useRef<HTMLElement>(null);
  const { errorMessage, loading, reload, snapshot } = usePageBlock(
    "figures",
    pageRead,
    widgetId,
    config,
  );
  const figures = useMemo(
    () => new Map(snapshot?.figures.map((figure) => [figure.text, figure])),
    [snapshot],
  );
  const retry = () => {
    focusTarget.current?.focus();
    reload();
  };
  const read = useMemo(
    () => ({
      figures,
      loading: loading || snapshot === undefined,
      measure: snapshot?.measure,
    }),
    [figures, loading, snapshot],
  );
  return (
    <WidgetFrame
      ref={focusTarget}
      tabIndex={-1}
      aria-busy={loading}
      className="flex min-w-0 flex-col gap-3"
    >
      {errorMessage && (
        <ErrorState
          message={
            snapshot
              ? "Couldn’t refresh these figures. Showing the last ones."
              : "Couldn’t load these figures."
          }
          details={errorMessage}
          onRetry={retry}
        />
      )}
      <WidgetCard className={className} padding={padding}>
        {snapshot === null && !loading ? (
          <p>This widget is no longer on the page.</p>
        ) : (
          <>
            <FiguresContext value={read}>{children}</FiguresContext>
            {snapshot?.failures.map((failure) => (
              <FailureLine
                key={failure.variable}
                failure={failure}
                onRetry={retry}
              />
            ))}
          </>
        )}
      </WidgetCard>
    </WidgetFrame>
  );
};
