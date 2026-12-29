import { useContext, useState } from "react";

import { WidgetIdContext } from "@/features/overlay-focus";
import { canLaunchEditor } from "@/store";

/** The path a list is moving, and the control that asked for it. */
export interface RestructureTarget {
  readonly fqn: string;
  readonly opener: HTMLElement;
}

/** The guard id of a list's move dialog, apart from its edit panel's, so neither replaces the other. */
export const restructureEditorId = (widgetId: string | undefined) =>
  `restructure:${widgetId}`;

/** Holds the path a list's move dialog is open for; opening it is an editor launch, so the guard decides. */
export const useRestructureTarget = () => {
  const widgetId = useContext(WidgetIdContext);
  const [target, setTarget] = useState<RestructureTarget>();
  const [errorMessage, setErrorMessage] = useState<string>();

  return {
    target,
    errorMessage,
    setErrorMessage,
    open: (fqn: string, opener: HTMLElement) => {
      if (!canLaunchEditor(restructureEditorId(widgetId))) return;
      setErrorMessage(undefined);
      setTarget({ fqn, opener });
    },
    close: () => {
      setTarget(undefined);
      setErrorMessage(undefined);
    },
  };
};
