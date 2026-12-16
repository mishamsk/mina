import { createContext, useCallback, useEffect, useRef, useState } from "react";

import type {
  EntityOverviewRequest,
  HouseholdFlowDataset,
  HouseholdFlowEntityResponse,
  HouseholdFlowReportQuery,
  HouseholdFlowSelection,
} from "@/api";
import {
  apiErrorMessage,
  fetchEntityOverview,
  householdFlowSelectionFromDataset,
  householdFlowSelectionQuery,
} from "@/api";
import { transactionEntrySavedEvent } from "@/features/ledger";

import { fetchFlowReportForDisplayed } from "./flow-report-refetch";
import { householdFlowWidgetQuery } from "./use-household-flow-widget";
import { inflationIndexLoadedEvent } from "./use-inflation-index-readiness";

export const EntityFlowContext = createContext<
  | {
      readonly request: EntityOverviewRequest;
      readonly report: HouseholdFlowEntityResponse;
      /** The report query that produced the displayed dataset, so controls keep its anchor. */
      readonly query: HouseholdFlowReportQuery;
      readonly setFlowReportDataset: (
        dataset: HouseholdFlowDataset,
        query: HouseholdFlowReportQuery,
      ) => void;
    }
  | undefined
>(undefined);

/** The overview query for a configuration overlaid by chart selections. */
export const entityReportQuery = (
  config: HouseholdFlowReportQuery,
  selection?: HouseholdFlowSelection,
): HouseholdFlowReportQuery =>
  householdFlowWidgetQuery(
    config,
    selection && householdFlowSelectionQuery(selection),
  );

const defaultConfig: HouseholdFlowReportQuery = {};

interface EntityOverviewState {
  readonly errorMessage?: string;
  readonly notFound?: boolean;
  readonly query?: HouseholdFlowReportQuery;
  readonly report?: HouseholdFlowEntityResponse;
  readonly requestKey: string;
}

export const useEntityOverview = (
  request: EntityOverviewRequest | undefined,
  config: HouseholdFlowReportQuery = defaultConfig,
) => {
  const [reload, setReload] = useState<{ readonly nominalFor?: string }>({});
  const [state, setState] = useState<EntityOverviewState>({ requestKey: "" });
  const reportRef = useRef<
    | {
        readonly query: HouseholdFlowReportQuery;
        readonly report: HouseholdFlowEntityResponse;
        readonly requestKey: string;
      }
    | undefined
  >(undefined);
  const requestKey = JSON.stringify([request, config]);
  if (reload.nominalFor && reload.nominalFor !== requestKey) {
    setReload({});
  }
  const entityKind = request?.entityKind;
  const scopeKind = request?.scopeKind;
  const entityId =
    request && "entityId" in request ? request.entityId : undefined;
  const fqn = request && "fqn" in request ? request.fqn : undefined;
  const refresh = useCallback(() => {
    setState((current) =>
      current.requestKey === requestKey && current.report
        ? { ...current, errorMessage: undefined }
        : current,
    );
    setReload((current) => ({ ...current }));
  }, [requestKey]);

  useEffect(() => {
    let currentRequest: EntityOverviewRequest | undefined;
    if (entityKind === "category" && scopeKind === "leaf" && entityId) {
      currentRequest = { entityId, entityKind, scopeKind };
    } else if (entityKind === "tag" && scopeKind === "leaf" && entityId) {
      currentRequest = { entityId, entityKind, scopeKind };
    } else if (entityKind === "category" && scopeKind === "group" && fqn) {
      currentRequest = { entityKind, fqn, scopeKind };
    } else if (entityKind === "tag" && scopeKind === "group" && fqn) {
      currentRequest = { entityKind, fqn, scopeKind };
    }
    if (!currentRequest) {
      return;
    }

    let active = true;
    const previous =
      reportRef.current?.requestKey === requestKey
        ? reportRef.current
        : undefined;
    const entityRequest = currentRequest;
    const initial =
      !previous && reload.nominalFor === requestKey
        ? householdFlowWidgetQuery(config, {
            inflation_adjustment: "none",
            excluded_contributor_id: [],
          })
        : config;
    let query = initial;
    void fetchFlowReportForDisplayed(
      previous?.report.dataset,
      previous
        ? householdFlowSelectionFromDataset(
            previous.report.dataset,
            previous.query,
          )
        : undefined,
      (selection) => {
        query = entityReportQuery(initial, selection);
        return fetchEntityOverview(entityRequest, query);
      },
      (report) => report.dataset,
    ).then((result) => {
      if (!active) {
        return;
      }
      if (result.data) {
        reportRef.current = { query, report: result.data, requestKey };
        setState({ query, report: result.data, requestKey });
      } else if (result.response?.status === 404) {
        setState({ notFound: true, requestKey });
      } else {
        setState((current) =>
          current.requestKey === requestKey && current.report
            ? {
                ...current,
                errorMessage: apiErrorMessage(result.error),
                notFound: false,
              }
            : {
                errorMessage: apiErrorMessage(result.error),
                query,
                requestKey,
              },
        );
      }
    });

    return () => {
      active = false;
    };
  }, [config, entityId, entityKind, fqn, requestKey, reload, scopeKind]);

  useEffect(() => {
    window.addEventListener(transactionEntrySavedEvent, refresh);
    window.addEventListener(inflationIndexLoadedEvent, refresh);
    return () => {
      window.removeEventListener(transactionEntrySavedEvent, refresh);
      window.removeEventListener(inflationIndexLoadedEvent, refresh);
    };
  }, [refresh]);

  // A chart-control response changes only the dataset; the page refresh owns
  // the rest of the report and its alert. After a failed page refresh the
  // preview is stale, so a chart success reruns the page refresh for the new
  // selection, and only that refresh's success clears the alert.
  const pageRefreshFailed =
    state.requestKey === requestKey &&
    Boolean(state.report) &&
    Boolean(state.errorMessage);
  const setFlowReportDataset = useCallback(
    (dataset: HouseholdFlowDataset, query: HouseholdFlowReportQuery): void => {
      setState((currentState) => {
        if (currentState.requestKey !== requestKey || !currentState.report) {
          return currentState;
        }
        const report = { ...currentState.report, dataset };
        reportRef.current = { query, report, requestKey };
        return { ...currentState, query, report };
      });
      if (pageRefreshFailed) {
        setReload((current) => ({ ...current }));
      }
    },
    [pageRefreshFailed, requestKey],
  );

  const current = state.requestKey === requestKey ? state : undefined;
  return {
    errorMessage: current?.errorMessage,
    loading: Boolean(request && !current),
    notFound: current?.notFound ?? false,
    query: current?.query,
    report: current?.report,
    retry: refresh,
    showNominal:
      !current?.report && current?.query?.inflation_adjustment === "cpi"
        ? () => setReload({ nominalFor: requestKey })
        : undefined,
    setFlowReportDataset,
  };
};
