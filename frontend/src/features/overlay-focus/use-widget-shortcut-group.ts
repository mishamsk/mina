import { createContext, useContext, useMemo } from "react";

import { useShortcutGroup } from "@/hooks/use-shortcut-group";
import {
  registerShortcutGroup,
  type ShortcutGroup,
  unregisterShortcutGroup,
} from "@/store";

export const WidgetIdContext = createContext<string | undefined>(undefined);

/** Registers help for the surrounding widget, including controls portaled into the page header. */
export const useWidgetShortcutGroup = (
  group: ShortcutGroup,
  enabled = true,
): void => {
  const widgetId = useContext(WidgetIdContext);
  const owned = useMemo(
    () => (widgetId ? { ...group, owner: { widgetId } } : group),
    [group, widgetId],
  );
  useShortcutGroup(
    owned,
    registerShortcutGroup,
    unregisterShortcutGroup,
    enabled,
  );
};
