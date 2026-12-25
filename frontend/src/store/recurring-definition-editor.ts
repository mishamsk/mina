import { create } from "zustand";
import { devtools } from "zustand/middleware";

import type {
  RecurringDefinition,
  RecurringDefinitionRecordRequest,
} from "@/api";

import { canLaunchEditor, clearEditor } from "./editor-guard";
import { getPageInstance } from "./page-instance";

export interface RecurringDefinitionEditorLaunch {
  readonly definition: RecurringDefinition | undefined;
  readonly initialRecords: readonly RecurringDefinitionRecordRequest[];
  readonly key: number;
  readonly opener: HTMLElement | undefined;
  /** The page instance it was opened on; leaving that instance closes it. */
  readonly originKey: string | undefined;
}

interface RecurringDefinitionEditorState {
  readonly launch: RecurringDefinitionEditorLaunch | undefined;
}

export const useRecurringDefinitionEditorStore =
  create<RecurringDefinitionEditorState>()(
    devtools(
      () => ({
        launch: undefined,
      }),
      { name: "RecurringDefinitionEditorStore" },
    ),
  );

let nextRecurringDefinitionEditorLaunchKey = 0;
export const useRecurringDefinitionEditorLaunch = () =>
  useRecurringDefinitionEditorStore((state) => state.launch);

export const openNewRecurringDefinitionEditor = (
  opener?: HTMLElement,
  initialRecords: readonly RecurringDefinitionRecordRequest[] = [],
): void => {
  if (!canLaunchEditor("definition")) return;
  if (useRecurringDefinitionEditorStore.getState().launch !== undefined) {
    return;
  }
  nextRecurringDefinitionEditorLaunchKey += 1;
  useRecurringDefinitionEditorStore.setState(
    {
      launch: {
        definition: undefined,
        initialRecords,
        key: nextRecurringDefinitionEditorLaunchKey,
        opener,
        originKey: getPageInstance()?.key,
      },
    },
    false,
    "RecurringDefinitionEditorStore/openNewRecurringDefinitionEditor",
  );
};

export const openEditRecurringDefinitionEditor = (
  definition: RecurringDefinition,
  opener: HTMLElement | undefined,
): void => {
  if (useRecurringDefinitionEditorStore.getState().launch !== undefined) {
    return;
  }
  nextRecurringDefinitionEditorLaunchKey += 1;
  useRecurringDefinitionEditorStore.setState(
    {
      launch: {
        definition,
        initialRecords: [],
        key: nextRecurringDefinitionEditorLaunchKey,
        opener,
        originKey: getPageInstance()?.key,
      },
    },
    false,
    "RecurringDefinitionEditorStore/openEditRecurringDefinitionEditor",
  );
};

export const closeRecurringDefinitionEditor = (): void => {
  // The page shown next may launch an editor before this one unmounts.
  clearEditor("definition");
  useRecurringDefinitionEditorStore.setState(
    { launch: undefined },
    false,
    "RecurringDefinitionEditorStore/closeRecurringDefinitionEditor",
  );
};
