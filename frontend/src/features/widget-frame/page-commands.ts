import { createContext, useMemo, useState } from "react";

/** Starts a widget's new item, as its own add button does, with the control that asked for it as the opener. */
export type CreateCommand = (opener: HTMLElement) => void;

/** Where a page's widgets register the create command its header action may press. */
export interface PageCommandRegistry {
  /** Registers `create` for `widgetId` and returns its removal. */
  readonly register: (widgetId: string, create: CreateCommand) => () => void;
}

/** Undefined outside a page that offers its header to widget commands. */
export const PageCommandsContext = createContext<
  PageCommandRegistry | undefined
>(undefined);

/** A page's create commands by widget id, and the registry its widgets fill once they mount. */
export const usePageCommands = () => {
  const [commands, setCommands] = useState<ReadonlyMap<string, CreateCommand>>(
    () => new Map(),
  );
  const registry = useMemo<PageCommandRegistry>(
    () => ({
      register: (widgetId, create) => {
        setCommands((current) => new Map(current).set(widgetId, create));
        return () => {
          setCommands((current) => {
            if (current.get(widgetId) !== create) return current;
            const next = new Map(current);
            next.delete(widgetId);
            return next;
          });
        };
      },
    }),
    [],
  );
  return { commands, registry };
};

/** Marks the page header button that presses a widget's create command. */
export const createCommandMarker = "data-widget-create-for";

/**
 * A widget's add control for focus fallbacks: its own add button, or the page header button pressing its create
 * command while that is hidden.
 */
export const findWidgetAddControl = (widgetId: string): HTMLElement | null => {
  const id = CSS.escape(widgetId);
  return document.querySelector<HTMLElement>(
    `[data-widget-id="${id}"] [data-widget-add], [${createCommandMarker}="${id}"]`,
  );
};
