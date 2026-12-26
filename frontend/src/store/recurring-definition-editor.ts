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

/** Opens the editor, or leaves an open one alone and focuses it. Returns whether it opened. */
const openEditor = (
  launch: Omit<RecurringDefinitionEditorLaunch, "key" | "originKey">,
): boolean => {
  if (!canLaunchEditor("definition", { relaunch: false })) return false;
  nextRecurringDefinitionEditorLaunchKey += 1;
  useRecurringDefinitionEditorStore.setState(
    {
      launch: {
        ...launch,
        key: nextRecurringDefinitionEditorLaunchKey,
        originKey: getPageInstance()?.key,
      },
    },
    false,
    "RecurringDefinitionEditorStore/openEditor",
  );
  return true;
};

export const openNewRecurringDefinitionEditor = (
  opener: HTMLElement,
  initialRecords: readonly RecurringDefinitionRecordRequest[] = [],
): boolean => openEditor({ definition: undefined, initialRecords, opener });

export const openEditRecurringDefinitionEditor = (
  definition: RecurringDefinition,
  opener: HTMLElement | undefined,
): boolean => openEditor({ definition, initialRecords: [], opener });

export const closeRecurringDefinitionEditor = (): void => {
  // The page shown next may launch an editor before this one unmounts.
  clearEditor("definition");
  useRecurringDefinitionEditorStore.setState(
    { launch: undefined },
    false,
    "RecurringDefinitionEditorStore/closeRecurringDefinitionEditor",
  );
};
