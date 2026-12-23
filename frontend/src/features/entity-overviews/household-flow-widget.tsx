import { Reload } from "pixelarticons/react";
import { useContext } from "react";

import { fetchEntityOverview, type HouseholdFlowDataset } from "@/api";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { WidgetFrame } from "@/features/widget-frame";
import type {
  FlowReportWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import { widgetStateKey } from "@/store";

import {
  FlowReportTopLine,
  FlowReportVisualization,
  metricLabel,
} from "./flow-report";
import { EntityFlowContext, entityReportQuery } from "./use-entity-overview";
import { useHouseholdFlowWidget } from "./use-household-flow-widget";

const FlowReportSkeleton = ({ selected }: { readonly selected: boolean }) => (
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
          className="min-h-28 min-w-0 border-t border-[var(--hairline)] px-4 py-3 first:border-t-0 @4xl:border-t-0 @4xl:border-l @4xl:first:border-l-0 @xl:[&:nth-child(2)]:border-t-0 @xl:[&:nth-child(even)]:border-l"
        >
          <Skeleton className="h-3 w-28" />
          <Skeleton className="mt-1 h-7 w-44 max-w-full" />
          <Skeleton className="mt-1 h-3 w-32 max-w-full" />
        </div>
      ))}
    </div>
    <div className="grid gap-5 @2xl:grid-cols-[minmax(13rem,24%)_minmax(0,1fr)]">
      <Skeleton className="order-2 h-40 @2xl:order-1 @2xl:h-auto" />
      <Skeleton className="order-1 h-[754px] @sm:h-[710px] @xl:h-[642px] @2xl:order-2 @2xl:h-[618px] @5xl:h-[574px]" />
    </div>
    <Skeleton className="h-4 w-80 max-w-full" />
  </div>
);

export const FlowReportWidget = (
  props: WidgetProps<FlowReportWidgetConfig>,
) => {
  const entity = useContext(EntityFlowContext);
  if (props.scope?.source !== "shell")
    return <HouseholdFlowWidget {...props} />;
  // An inherited report without its route scope renders nothing rather than the household.
  if (!entity) return null;
  const { query, request, report, setFlowReportDataset } = entity;
  // The page title already names the entity, so this form draws no heading.
  return (
    <WidgetFrame
      title="Flow report"
      heading={null}
      className="@container min-w-0 space-y-6"
    >
      <FlowReportTopLine dataset={report.dataset} />
      <FlowReportVisualization
        categoriesUnavailable={
          request.entityKind === "category" && request.scopeKind === "leaf"
        }
        dataset={report.dataset}
        load={async (selection) => {
          const selectionQuery = entityReportQuery(props.config, selection);
          const result = await fetchEntityOverview(request, selectionQuery);
          return {
            data: result.data?.dataset,
            error: result.error,
            commit: (dataset: HouseholdFlowDataset) => {
              setFlowReportDataset(dataset, selectionQuery);
            },
          };
        }}
        request={query}
        reportKey={JSON.stringify([
          props.pageId,
          props.widgetId,
          report.scope.fqn,
        ])}
      />
    </WidgetFrame>
  );
};

type FlowScope = NonNullable<HouseholdFlowDataset["configuration"]["scope"]>;

const SelectionLists = ({ scope }: { readonly scope: FlowScope }) => {
  const lists = [
    ["Included Categories", scope.include_categories],
    ["Excluded Categories", scope.exclude_categories],
    ["Included Tags", scope.include_tags],
    ["Excluded Tags", scope.exclude_tags],
  ] as const;
  return (
    <div className="flex flex-wrap gap-x-8 gap-y-2 font-mono text-sm text-[var(--frame-foreground)]">
      {lists.map(([label, terms]) =>
        terms.length ? (
          <div key={label} className="min-w-0">
            <h3 className="text-xs font-bold text-[var(--frame-muted)] uppercase">
              {label}
            </h3>
            <ul aria-label={label}>
              {terms.map(({ id, fqn }) => (
                <li
                  key={id === undefined ? `path:${fqn}` : `id:${id}`}
                  className="wrap-anywhere"
                >
                  <span className="font-semibold">
                    {id === undefined ? "Path" : `ID ${id}`}
                  </span>{" "}
                  {fqn}
                </li>
              ))}
            </ul>
          </div>
        ) : null,
      )}
    </div>
  );
};

const HouseholdFlowWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<FlowReportWidgetConfig>) => {
  const flow = useHouseholdFlowWidget(widgetStateKey(pageId, widgetId), config);
  const dataset = flow.snapshot?.dataset;
  const scope = dataset?.configuration.scope;
  const selected = Object.keys(config).some(
    (key) =>
      key === "economic_intent" ||
      key.startsWith("include_") ||
      key.startsWith("exclude_"),
  );
  const intent = scope?.economic_intent;
  const heading =
    dataset && scope
      ? metricLabel(dataset) +
        (intent ? (intent === "expense" ? " · Expenses" : " · Income") : "")
      : selected
        ? "Flow report"
        : "Household net flow";

  return (
    <WidgetFrame
      title={heading}
      className="@container flex flex-col gap-3"
      data-testid="overview-flow-report"
    >
      {scope && <SelectionLists scope={scope} />}
      {flow.errorMessage ? (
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
              {flow.errorMessage}
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            {!dataset && flow.query.inflation_adjustment === "cpi" ? (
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
      {dataset ? (
        <>
          <FlowReportTopLine dataset={dataset} />
          <FlowReportVisualization
            dataset={dataset}
            reportKey={flow.reportKey}
            request={flow.query}
            load={flow.loadSelection}
            staleExclusionReset={flow.staleExclusionReset}
          />
        </>
      ) : flow.errorMessage ? null : (
        <FlowReportSkeleton selected={selected} />
      )}
    </WidgetFrame>
  );
};
