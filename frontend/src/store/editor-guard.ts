import { create } from "zustand";
import { devtools } from "zustand/middleware";

interface Editor {
  readonly id: string;
  readonly focus: () => void;
  readonly dirtyPanel?: string;
}

export const useEditorGuardStore = create<{ editor?: Editor }>()(
  devtools(() => ({}), { name: "EditorGuardStore" }),
);

export const useDirtyPanel = () =>
  useEditorGuardStore((state) => state.editor?.dirtyPanel);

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

/** Every launch, from a control or the address, asks first; a refusal focuses the open editor, and relaunching it follows its own draft rules. */
export const canLaunchEditor = (id: string): boolean => {
  const { editor } = getEditorGuardSnapshot();
  if (!editor || editor.id === id) return true;
  // Let a closing palette or row menu finish restoring focus first.
  window.requestAnimationFrame(editor.focus);
  return false;
};
