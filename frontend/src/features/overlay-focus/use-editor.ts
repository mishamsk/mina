import { type RefObject, useContext, useLayoutEffect, useState } from "react";

import { focusWithoutTooltip } from "@/components/tooltip";
import { clearEditor, setEditor } from "@/store";

import { WidgetIdContext } from "./use-widget-shortcut-group";

interface EditorRegistration {
  /** The guard id; a widget-local panel omits it and takes its widget's. */
  readonly id?: string;
  /** Names the editor in the discard prompt. */
  readonly label: string;
  readonly panel: RefObject<HTMLElement | null>;
  readonly open: boolean;
  /** Unsaved changes in it make leaving the page ask first. */
  readonly draft?: object;
  /** What the draft is compared with: the opening draft unless the caller moves it on save. */
  readonly baseline?: object;
  /** Holds leaving the page without asking. */
  readonly saving?: boolean;
}

/** Registers the open editor with the guard; local panels remount per draft. */
export const useEditor = ({
  id,
  label,
  panel,
  open,
  draft,
  baseline,
  saving = false,
}: EditorRegistration) => {
  const widgetId = useContext(WidgetIdContext);
  const editorId = id ?? `widget:${widgetId}`;
  const signature = JSON.stringify(draft);
  const [opening] = useState(signature);
  const dirty =
    signature !== (baseline === undefined ? opening : JSON.stringify(baseline));

  useLayoutEffect(() => {
    if (!open) return;
    setEditor({
      id: editorId,
      label,
      dirty,
      saving,
      root: panel,
      focus: (control) => {
        const root = panel.current;
        if (
          control instanceof HTMLElement &&
          control.isConnected &&
          root?.contains(control)
        ) {
          focusWithoutTooltip(control, { preventScroll: true });
          return;
        }
        (
          root?.querySelector<HTMLElement>(
            "input:not([disabled], [readonly], [type=hidden])",
          ) ?? root
        )?.focus();
      },
    });
    return () => clearEditor(editorId);
  }, [dirty, editorId, label, open, panel, saving]);
};
