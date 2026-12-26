import {
  createContext,
  type Dispatch,
  type SetStateAction,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react";

import type { EmptyWidgetConfig } from "@/api";
import type { WidgetProps } from "@/models/page-definition";

import { WidgetFrame } from "./widget-frame";

type ControlsTargets = ReadonlyMap<string, HTMLElement>;

/** A page's controls widget elements by widget id, shared by every host on the page, the header band's included. */
export const ControlsTargetsContext = createContext<
  | {
      readonly targets: ControlsTargets;
      readonly setTargets: Dispatch<SetStateAction<ControlsTargets>>;
    }
  | undefined
>(undefined);

export const useControlsTargets = () => {
  const [targets, setTargets] = useState<ControlsTargets>(() => new Map());
  return useMemo(() => ({ setTargets, targets }), [targets]);
};

/** The element of the controls widget a hosted table names, once it mounts; undefined until then or when it names none. */
export const ControlsTargetContext = createContext<HTMLElement | undefined>(
  undefined,
);

/** Whether a hosted table's definition names a controls widget, true before that widget mounts its element. */
export const NamesControlsContext = createContext(false);

/** The `controls` kind: an empty place where the one table that names it draws its search and filter row. */
export const ControlsWidget = ({
  widgetId,
}: WidgetProps<EmptyWidgetConfig>) => {
  const setTargets = useContext(ControlsTargetsContext)?.setTargets;
  const register = useCallback(
    (element: HTMLDivElement | null) => {
      if (!element || !setTargets) return;
      setTargets((current) => new Map(current).set(widgetId, element));
      return () => {
        setTargets((current) => {
          const next = new Map(current);
          next.delete(widgetId);
          return next;
        });
      };
    },
    [setTargets, widgetId],
  );
  return (
    <WidgetFrame className="flex min-w-0 flex-col gap-3">
      <div ref={register} />
    </WidgetFrame>
  );
};
