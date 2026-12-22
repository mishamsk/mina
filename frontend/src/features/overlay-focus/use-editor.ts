import { type RefObject, useLayoutEffect, useState } from "react";

import { clearEditor, setEditor } from "@/store";

/** Local panels remount per draft and take their identity from their widget. */
export const useEditor = (
  name: string,
  panel: RefObject<HTMLElement | null>,
  open: boolean,
  draft?: object,
) => {
  const local = draft !== undefined;
  const signature = JSON.stringify(draft);
  const [baseline] = useState(signature);
  const dirty = signature !== baseline;

  useLayoutEffect(() => {
    if (!open) return;
    const id = !local
      ? name
      : `widget:${panel.current?.closest<HTMLElement>("[data-widget-id]")?.dataset.widgetId}`;
    setEditor({
      id,
      dirtyPanel: dirty ? name : undefined,
      focus: () => {
        const root = panel.current;
        (
          root?.querySelector<HTMLElement>(
            "input:not([disabled], [readonly], [type=hidden])",
          ) ?? root
        )?.focus();
      },
    });
    return () => clearEditor(id);
  }, [dirty, name, open, panel, local]);
};
