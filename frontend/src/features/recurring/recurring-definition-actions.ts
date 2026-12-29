import { useEffect, useSyncExternalStore } from "react";

import {
  confirmNextRecurringDefinition,
  deferRecurringDefinition,
  deleteRecurringDefinition,
  pauseRecurringDefinition,
  type RecurringDefinitionDeferRequest,
  resumeRecurringDefinition,
  type Transaction,
} from "@/api";
import {
  sendDefinitionWrite,
  useRecurringDefinitionEditorLaunch,
  useRecurringDefinitionEditorStore,
} from "@/store";

export type DefinitionActionResult<T = unknown> = Promise<{
  readonly data?: T;
  readonly error?: unknown;
}>;

/** Every change to a definition from outside its editor; checked at dispatch, so a dialog opened earlier is refused too. */
const unlessOpenInEditor = <T>(
  definitionId: number,
  run: (path: { recurring_definition_id: number }) => DefinitionActionResult<T>,
): DefinitionActionResult<T> =>
  useRecurringDefinitionEditorStore.getState().launch?.definition
    ?.recurring_definition_id === definitionId
    ? Promise.resolve({
        error: {
          error: {
            code: "definition_open",
            message:
              "This definition is open in its editor. Save or close the editor first.",
          },
        },
      })
    : sendDefinitionWrite(() => run({ recurring_definition_id: definitionId }));

/** Clears a shown action failure as the definition editor closes, since a refusal asks for exactly that. */
export const useClearOnDefinitionEditorClose = (
  clear: (value: undefined) => void,
) => {
  const launch = useRecurringDefinitionEditorLaunch();
  useEffect(() => {
    if (!launch) return;
    return () => clear(undefined);
  }, [clear, launch]);
};

export const setDefinitionPaused = (definitionId: number, paused: boolean) =>
  unlessOpenInEditor(definitionId, (path) =>
    paused
      ? pauseRecurringDefinition({ path })
      : resumeRecurringDefinition({ path }),
  );

export const deferDefinition = (
  definitionId: number,
  body: RecurringDefinitionDeferRequest,
) =>
  unlessOpenInEditor(definitionId, (path) =>
    deferRecurringDefinition({ body, path }),
  );

export const cancelDefinition = (definitionId: number) =>
  unlessOpenInEditor<unknown>(definitionId, (path) =>
    deleteRecurringDefinition({ path }),
  );

const confirming = new Set<number>();
const confirmingListeners = new Set<() => void>();
let confirmingIds: ReadonlySet<number> = new Set();

const publishConfirming = () => {
  confirmingIds = new Set(confirming);
  for (const listener of confirmingListeners) listener();
};

const subscribeConfirming = (listener: () => void) => {
  confirmingListeners.add(listener);
  return () => {
    confirmingListeners.delete(listener);
  };
};

const getConfirmingIds = () => confirmingIds;

/** Definitions whose next occurrence is being confirmed anywhere, until the request is answered. */
export const useConfirmingDefinitionIds = () =>
  useSyncExternalStore(subscribeConfirming, getConfirmingIds, getConfirmingIds);

export const confirmNextDefinition = async (
  definitionId: number,
): DefinitionActionResult<Transaction> => {
  confirming.add(definitionId);
  publishConfirming();
  try {
    return await unlessOpenInEditor(definitionId, (path) =>
      confirmNextRecurringDefinition({ body: { status: "posted" }, path }),
    );
  } finally {
    confirming.delete(definitionId);
    publishConfirming();
  }
};
