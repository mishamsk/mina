import type { RefObject } from "react";
import { create } from "zustand";
import { devtools } from "zustand/middleware";
import { useShallow } from "zustand/react/shallow";

interface Editor {
  readonly id: string;
  /** Names the editor in the discard prompt. */
  readonly label: string;
  readonly dirty: boolean;
  readonly saving: boolean;
  /** The editor's own element, which help and launches of another editor do not count as a blocking overlay. */
  readonly root: RefObject<HTMLElement | null>;
  /** Focuses `control` while it is still inside the editor, else the editor's focus target. */
  readonly focus: (control?: Element | null) => void;
}

export const useEditorGuardStore = create<{ editor?: Editor }>()(
  devtools(() => ({}), { name: "EditorGuardStore" }),
);

/** The open editor's label while it has unsaved changes, and whether it is saving. */
export const useEditorNavigation = () =>
  useEditorGuardStore(
    useShallow((state) => ({
      dirtyLabel: state.editor?.dirty ? state.editor.label : undefined,
      saving: state.editor?.saving ?? false,
    })),
  );

export const getEditorGuardSnapshot = () => useEditorGuardStore.getState();

export const setEditor = (editor: Editor) =>
  useEditorGuardStore.setState({ editor }, false, "EditorGuardStore/setEditor");

export const clearEditor = (id: string) => {
  if (getEditorGuardSnapshot().editor?.id === id)
    useEditorGuardStore.setState(
      { editor: undefined },
      false,
      "EditorGuardStore/clearEditor",
    );
};

/** Every launch, from a control or the address, asks first; a refusal focuses the open editor. Relaunching the open editor follows its own draft rules unless `relaunch` is false. */
export const canLaunchEditor = (
  id: string,
  { relaunch = true }: { readonly relaunch?: boolean } = {},
): boolean => {
  const { editor } = getEditorGuardSnapshot();
  if (!editor || (relaunch && editor.id === id)) return true;
  // Let a closing palette or row menu finish restoring focus first.
  window.requestAnimationFrame(() => editor.focus());
  return false;
};
