import { useEffect, useLayoutEffect, useRef } from "react";
import { useShallow } from "zustand/react/shallow";

import { apiErrorDetails, fetchAllTransactionTemplates } from "@/api";
import {
  getTransactionTemplatesSnapshot,
  isCurrentTransactionTemplatesLoad,
  refreshManagementLists,
  setTransactionTemplates,
  setTransactionTemplatesError,
  startTransactionTemplatesLoad,
  useListResource,
  useTransactionTemplatesStore,
  useTransactionTemplatesView,
} from "@/store";

const loadTransactionTemplates = async (
  generation: number,
): Promise<boolean> => {
  const result = await fetchAllTransactionTemplates();
  if (!isCurrentTransactionTemplatesLoad(generation)) {
    return true;
  }
  if (!result.data) {
    setTransactionTemplatesError(
      apiErrorDetails(
        result.error,
        "Transaction templates could not be loaded.",
      ),
    );
    return false;
  }
  setTransactionTemplates(result.data.transaction_templates);
  return true;
};

const refreshTransactionTemplates = async (): Promise<boolean> =>
  loadTransactionTemplates(startTransactionTemplatesLoad());

export const useTransactionTemplatesResource = (enabled = true) => {
  const resource = useTransactionTemplatesView();
  const attemptedInvalidationVersionRef = useRef<number | undefined>(undefined);

  useEffect(() => {
    if (!enabled) {
      attemptedInvalidationVersionRef.current = undefined;
      return;
    }
    const snapshot = getTransactionTemplatesSnapshot();
    if (snapshot.loading) {
      return;
    }
    if (
      (snapshot.snapshot && !snapshot.errorMessage) ||
      attemptedInvalidationVersionRef.current === resource.invalidationVersion
    ) {
      return;
    }
    attemptedInvalidationVersionRef.current = resource.invalidationVersion;
    const generation = startTransactionTemplatesLoad();
    void loadTransactionTemplates(generation);
  }, [
    enabled,
    resource.errorMessage,
    resource.invalidationVersion,
    resource.loading,
    resource.snapshot,
  ]);

  return resource;
};

export const refreshAfterTemplateMutation = async () => {
  const [choices] = await Promise.all([
    refreshTransactionTemplates(),
    refreshManagementLists(),
  ]);
  return choices;
};

export const useTemplateList = (search: string) => {
  const q = search.trim();
  const lookup = useTransactionTemplatesStore(
    useShallow((state) => (q ? undefined : state)),
  );
  const version = useTransactionTemplatesStore(
    (state) => state.mutationVersion,
  );
  const filtered = useListResource(
    "templates",
    JSON.stringify(q),
    async () => {
      const mutationVersion = getTransactionTemplatesSnapshot().mutationVersion;
      const result = await fetchAllTransactionTemplates(q);
      if (!result.data)
        throw new Error(
          apiErrorDetails(result.error, "Templates could not be searched."),
        );
      return { templates: result.data.transaction_templates, mutationVersion };
    },
    (snapshot) => snapshot.templates.length > 0,
    Boolean(q),
  );
  useLayoutEffect(() => {
    if (!q && !getTransactionTemplatesSnapshot().loading)
      void refreshTransactionTemplates();
  }, [q, lookup?.invalidationVersion]);
  if (!lookup)
    return {
      ...filtered,
      actionable: filtered.snapshot?.mutationVersion === version,
    };
  return {
    ...lookup,
    snapshot:
      lookup.loading && !lookup.snapshot?.templates.length
        ? undefined
        : lookup.snapshot,
    actionable: true,
    whenSettled: filtered.whenSettled,
    retry: () => {
      void refreshTransactionTemplates();
    },
  };
};
