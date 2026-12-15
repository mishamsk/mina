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
      readonly setFlowReportDataset: (dataset: HouseholdFlowDataset) => void;
    }
  | undefined
>(undefined);

export const loadEntityReport = (
  request: EntityOverviewRequest,
  config: HouseholdFlowReportQuery,
  selection?: HouseholdFlowSelection,
) =>
  fetchEntityOverview(
    request,
    householdFlowWidgetQuery(
      config,
      selection && householdFlowSelectionQuery(selection),
    ),
  );

const defaultConfig: HouseholdFlowReportQuery = {};

interface EntityOverviewState {
  readonly errorMessage?: string;
  readonly notFound?: boolean;
  readonly report?: HouseholdFlowEntityResponse;
  readonly requestKey: string;
}

export const useEntityOverview = (
  request: EntityOverviewRequest | undefined,
  config: HouseholdFlowReportQuery = defaultConfig,
) => {
  const [retryToken, setRetryToken] = useState(0);
  const [state, setState] = useState<EntityOverviewState>({ requestKey: "" });
  const reportRef = useRef<
    | {
        readonly report: HouseholdFlowEntityResponse;
        readonly requestKey: string;
      }
    | undefined
  >(undefined);
  const requestKey = request
    ? `${request.entityKind}:${request.scopeKind}:${"entityId" in request ? request.entityId : request.fqn}`
    : "invalid";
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
    setRetryToken((current) => current + 1);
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
    const previousReport =
      reportRef.current?.requestKey === requestKey
        ? reportRef.current.report
        : undefined;
    const entityRequest = currentRequest;
    void fetchFlowReportForDisplayed(
      previousReport?.dataset,
      previousReport
        ? householdFlowSelectionFromDataset(previousReport.dataset)
        : undefined,
      (selection) => loadEntityReport(entityRequest, config, selection),
      (report) => report.dataset,
    ).then((result) => {
      if (!active) {
        return;
      }
      if (result.data) {
        reportRef.current = { report: result.data, requestKey };
        setState({ report: result.data, requestKey });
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
                requestKey,
              },
        );
      }
    });

    return () => {
      active = false;
    };
  }, [config, entityId, entityKind, fqn, requestKey, retryToken, scopeKind]);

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
    (dataset: HouseholdFlowDataset): void => {
      setState((currentState) => {
        if (currentState.requestKey !== requestKey || !currentState.report) {
          return currentState;
        }
        const report = { ...currentState.report, dataset };
        reportRef.current = { report, requestKey };
        return { ...currentState, report };
      });
      if (pageRefreshFailed) {
        setRetryToken((current) => current + 1);
      }
    },
    [pageRefreshFailed, requestKey],
  );

  const current = state.requestKey === requestKey ? state : undefined;
  return {
    errorMessage: current?.errorMessage,
    loading: Boolean(request && !current),
    notFound: current?.notFound ?? false,
    report: current?.report,
    retry: refresh,
    setFlowReportDataset,
  };
};
