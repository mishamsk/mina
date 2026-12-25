import {
  confirmNextRecurringDefinition,
  deferRecurringDefinition,
  deleteRecurringDefinition,
  pauseRecurringDefinition,
  type RecurringDefinitionDeferRequest,
  resumeRecurringDefinition,
  type Transaction,
} from "@/api";
import { useRecurringDefinitionEditorStore } from "@/store";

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
    : run({ recurring_definition_id: definitionId });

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

type PostedRecurringDefinitionConfirmationRequest =
  DefinitionActionResult<Transaction>;

interface PendingPostedRecurringDefinitionConfirmation {
  consumers: number;
  readonly request: PostedRecurringDefinitionConfirmationRequest;
}

export interface PostedRecurringDefinitionConfirmation {
  readonly release: () => void;
  readonly result: PostedRecurringDefinitionConfirmationRequest;
}

const pendingPostedConfirmations = new Map<
  number,
  PendingPostedRecurringDefinitionConfirmation
>();
const pendingPostedConfirmationListeners = new Set<() => void>();
let pendingPostedConfirmationIds: ReadonlySet<number> = new Set();

const publishPendingPostedConfirmations = () => {
  pendingPostedConfirmationIds = new Set(pendingPostedConfirmations.keys());
  for (const listener of pendingPostedConfirmationListeners) {
    listener();
  }
};

export const getPendingPostedRecurringDefinitionConfirmationIds = () =>
  pendingPostedConfirmationIds;

export const subscribePendingPostedRecurringDefinitionConfirmations = (
  listener: () => void,
) => {
  pendingPostedConfirmationListeners.add(listener);
  return () => {
    pendingPostedConfirmationListeners.delete(listener);
  };
};

export const confirmNextRecurringDefinitionPosted = (
  recurringDefinitionId: number,
): PostedRecurringDefinitionConfirmation => {
  let pending = pendingPostedConfirmations.get(recurringDefinitionId);
  if (!pending) {
    pending = {
      consumers: 0,
      request: unlessOpenInEditor(recurringDefinitionId, (path) =>
        confirmNextRecurringDefinition({ body: { status: "posted" }, path }),
      ),
    };
    pendingPostedConfirmations.set(recurringDefinitionId, pending);
    publishPendingPostedConfirmations();
  }
  pending.consumers += 1;
  let released = false;
  return {
    release: () => {
      if (released) {
        return;
      }
      released = true;
      const current = pendingPostedConfirmations.get(recurringDefinitionId);
      if (!current) {
        return;
      }
      current.consumers -= 1;
      if (current.consumers > 0) {
        return;
      }
      pendingPostedConfirmations.delete(recurringDefinitionId);
      publishPendingPostedConfirmations();
    },
    result: pending.request,
  };
};
