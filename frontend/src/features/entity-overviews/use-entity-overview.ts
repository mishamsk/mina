import { useCallback, useEffect, useRef, useState } from "react";

import type { EntityOverviewRequest, HouseholdFlowEntityResponse } from "@/api";
import {
  apiErrorMessage,
  fetchEntityOverview,
  householdFlowSelectionFromDataset,
} from "@/api";
import { transactionEntrySavedEvent } from "@/features/ledger";

import {
  fetchFlowReportForDisplayed,
  type FlowReportLoader,
} from "./flow-report-refetch";
import { inflationIndexLoadedEvent } from "./use-inflation-index-readiness";

interface EntityOverviewState {
  readonly errorMessage?: string;
  readonly notFound?: boolean;
  readonly report?: HouseholdFlowEntityResponse;
  readonly requestKey: string;
}

export const useEntityOverview = (
  request: EntityOverviewRequest | undefined,
) => {
  const [retryToken, setRetryToken] = useState(0);
  const [state, setState] = useState<EntityOverviewState>({ requestKey: "" });
  // One generation orders page refreshes and chart loads: only the newest
  // request may replace the displayed report.
  const reportGeneration = useRef(0);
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
    const generation = ++reportGeneration.current;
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
      (selection) => fetchEntityOverview(entityRequest, selection),
      (report) => report.dataset,
    ).then((result) => {
      if (!active || generation !== reportGeneration.current) {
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
  }, [entityId, entityKind, fqn, requestKey, retryToken, scopeKind]);

  useEffect(() => {
    window.addEventListener(transactionEntrySavedEvent, refresh);
    window.addEventListener(inflationIndexLoadedEvent, refresh);
    return () => {
      window.removeEventListener(transactionEntrySavedEvent, refresh);
      window.removeEventListener(inflationIndexLoadedEvent, refresh);
    };
  }, [refresh]);

  const loadFlowReport = useCallback<FlowReportLoader>(
    async (selection, displayed) => {
      if (!request) {
        return { error: new Error("The entity scope is unavailable.") };
      }
      const generation = ++reportGeneration.current;
      const result = await fetchFlowReportForDisplayed(
        displayed,
        selection,
        (next) => fetchEntityOverview(request, next ?? selection),
        (report) => report.dataset,
      );
      if (generation !== reportGeneration.current) {
        return { superseded: true };
      }
      if (result.data) {
        reportRef.current = { report: result.data, requestKey };
        setState({ report: result.data, requestKey });
      }
      return { data: result.data?.dataset, error: result.error };
    },
    [request, requestKey],
  );

  const current = state.requestKey === requestKey ? state : undefined;
  return {
    errorMessage: current?.errorMessage,
    loading: Boolean(request && !current),
    notFound: current?.notFound ?? false,
    loadFlowReport,
    report: current?.report,
    retry: refresh,
  };
};
