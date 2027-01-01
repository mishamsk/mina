import { Reload } from "pixelarticons/react";

import type { FlowReportWidgetConfig } from "@/api";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useFilterVariable, useVariableFailure } from "@/features/page-names";
import {
  isMissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import { cn } from "@/lib/utils";
import type {
  PageRead,
  ResolvedScope,
  WidgetProps,
} from "@/models/page-definition";

import {
  FlowReportTopLine,
  FlowReportVisualization,
  metricLabel,
} from "./flow-report";
import { useHouseholdFlowWidget } from "./use-household-flow-widget";

/** Only a report that follows no period control reserves the window control inside its chart. */
export const FlowReportSkeleton = ({
  following = false,
  selected,
}: {
  readonly following?: boolean;
  readonly selected: boolean;
}) => (
  <div
    className="@container space-y-3"
    aria-label={
      selected ? "Loading flow report" : "Loading household flow report"
    }
  >
    <div className="bg-card grid border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)] @xl:grid-cols-2 @4xl:grid-cols-4">
      {Array.from({ length: 4 }).map((_, index) => (
        <div
          key={index}
          className="min-h-23 min-w-0 border-t border-[var(--hairline)] px-4 py-3 first:border-t-0 @4xl:border-t-0 @4xl:border-l @4xl:first:border-l-0 @xl:[&:nth-child(2)]:border-t-0 @xl:[&:nth-child(even)]:border-l"
        >
          <Skeleton className="h-3 w-28" />
          <Skeleton className="mt-1 h-7 w-44 max-w-full" />
          <Skeleton className="mt-1 h-3 w-32 max-w-full" />
        </div>
      ))}
    </div>
    <div className="grid gap-5 @2xl:grid-cols-[minmax(13rem,24%)_minmax(0,1fr)]">
      <Skeleton
        className={cn(
          "order-2 @2xl:order-1 @2xl:h-auto",
          selected ? "h-40" : "h-[375px]",
        )}
      />
      <Skeleton
        className={cn(
          "order-1 @2xl:order-2",
          following
            ? "h-[620px] @sm:h-[576px] @xl:h-[568px] @2xl:h-[544px] @5xl:h-[500px]"
            : "h-[754px] @sm:h-[710px] @xl:h-[642px] @2xl:h-[618px] @5xl:h-[574px]",
        )}
      />
    </div>
    <Skeleton className="h-4 w-80 max-w-full" />
  </div>
);

/**
 * The household or selection report, or with a binding the Category or Tag it resolves to; one missing its URL input
 * shows the notice naming that input.
 */
export const FlowReportWidget = ({
  config,
  pageRead,
  scope,
  widgetId,
}: WidgetProps<FlowReportWidgetConfig>) => {
  const bound = useBoundScope(scope);
  if (isMissingScope(bound)) return <MissingScopeNotice scope={bound} />;
  if (scope && !bound) return null;
  return (
    <HouseholdFlowWidget
      config={config}
      entity={bound}
      pageRead={pageRead}
      widgetId={widgetId}
    />
  );
};

const HouseholdFlowWidget = ({
  config,
  entity,
  pageRead,
  widgetId,
}: {
  readonly config: FlowReportWidgetConfig;
  readonly entity?: ResolvedScope;
  readonly pageRead: PageRead;
  readonly widgetId: string;
}) => {
  const flow = useHouseholdFlowWidget(pageRead, widgetId, config, entity);
  const failure = useVariableFailure(pageRead, flow.errorMessage);
  const dataset = flow.displayed?.dataset;
  const scope = dataset?.configuration.scope;
  const filter = useFilterVariable(pageRead, scope?.filter);
  const selected =
    entity !== undefined ||
    Object.keys(config).some(
      (key) =>
        key === "economic_intent" ||
        key === "filter" ||
        key.startsWith("include_") ||
        key.startsWith("exclude_"),
    );
  const heading =
    dataset && (scope || entity)
      ? metricLabel(dataset)
      : selected
        ? "Flow report"
        : "Household net flow";

  return (
    <WidgetFrame
      title={heading}
      className={cn(
        "@container flex min-w-0 flex-col",
        entity ? "gap-6" : "gap-3",
      )}
      data-testid="overview-flow-report"
    >
      {flow.notFound ? (
        <p
          className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
          role="status"
        >
          {flow.errorMessage}
        </p>
      ) : flow.errorMessage ? (
        <div
          className="border-destructive bg-card flex flex-wrap items-center justify-between gap-3 border-2 p-3"
          role="alert"
        >
          <div>
            <p className="text-destructive font-semibold">
              {selected
                ? "Flow report could not be refreshed."
                : "Household flow could not be refreshed."}
            </p>
            <p className="text-muted-foreground mt-1 text-xs">
              {failure ?? flow.errorMessage}
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            {flow.canShowNominal ? (
              <Button
                type="button"
                variant="outline"
                onClick={flow.showNominal}
              >
                Show Nominal
              </Button>
            ) : null}
            <Button
              type="button"
              variant="outline"
              onClick={() => void flow.retry()}
            >
              <Reload aria-hidden="true" />
              Retry
            </Button>
          </div>
        </div>
      ) : null}
      {flow.displayed ? (
        <>
          <FlowReportTopLine dataset={flow.displayed.dataset} />
          <FlowReportVisualization
            categoriesUnavailable={
              entity &&
              entity.entity_kind === "category" &&
              entity.scope_kind === "leaf"
            }
            dataset={flow.displayed.dataset}
            following={flow.following}
            filterLabel={filter?.label}
            displayedRequest={flow.displayed.request}
            pending={flow.loading}
            failed={!!flow.errorMessage}
            request={flow.query}
            load={flow.loadSelection}
          />
        </>
      ) : flow.errorMessage ? null : (
        <FlowReportSkeleton following={flow.following} selected={selected} />
      )}
    </WidgetFrame>
  );
};
