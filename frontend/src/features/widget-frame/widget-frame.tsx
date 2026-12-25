import { Plus } from "pixelarticons/react";
import {
  type ComponentProps,
  createContext,
  type Dispatch,
  type ReactNode,
  type SetStateAction,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import { TableControlsGroupContext } from "@/components/mobile-table-controls";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { WidgetIdContext } from "@/features/overlay-focus";
import { cn } from "@/lib/utils";

/** A hosted widget's heading and add button switches and its title; outside a host both show under the kind's heading. */
export const WidgetSwitchesContext = createContext<{
  readonly showAdd: boolean;
  readonly showHeader: boolean;
  readonly title?: string;
}>({ showAdd: true, showHeader: true });

/** Starts a widget's new item, as its own add button does, with the control that asked for it as the opener. */
export type CreateCommand = (opener: HTMLElement) => void;
type PageCommands = ReadonlyMap<string, CreateCommand>;

/** Where a page's widgets register the create commands its header action presses. */
export const PageCommandsContext = createContext<
  Dispatch<SetStateAction<PageCommands>> | undefined
>(undefined);

/** A page's create commands by widget id, filled by its mounted widgets through `PageCommandsContext`. */
export const usePageCommands = () => useState<PageCommands>(() => new Map());

/**
 * Where focus goes when a widget's opener is gone: its add control, its own button or the header button pressing its
 * create command, then a surviving row, its list search, or the compact Controls trigger.
 */
export const widgetFocusFallback = (widgetId: string) => {
  const id = CSS.escape(widgetId);
  const widget = `[data-widget-id="${id}"]`;
  return [
    `${widget} [data-widget-add], button[data-widget-slot-for="${id}"]`,
    `${widget} [data-focus-row]`,
    `${widget} [data-list-search-input], [data-widget-slot-for="${id}"] [data-list-search-input]`,
    "[data-mobile-table-controls-trigger]",
  ]
    .flatMap((selector) => [
      ...document.querySelectorAll<HTMLElement>(selector),
    ])
    .find((element) => element.getClientRects().length > 0);
};

const headingClassName = {
  section:
    "font-heading text-base font-bold wrap-anywhere text-[var(--frame-foreground)] uppercase",
  table:
    "font-heading text-sm font-semibold wrap-anywhere text-[var(--frame-foreground)] uppercase",
};

/**
 * Draws a widget's `h2`, the links or status beside it, and its add button, each hidden by the host's switches. The
 * heading is the widget's title, else the kind's own, and its text names the section even while hidden; without either
 * there is no heading, so no links or status beside it and no section name. A widget whose heading sits inside its
 * content, such as a label in a card, passes a function as children and places the heading it receives. The add action
 * is also the page's create command, and the widget's controls join the compact Controls sheet under its heading text.
 */
export const WidgetFrame = ({
  add,
  children,
  description,
  heading,
  title,
  trailing,
  variant = "section",
  ...section
}: Omit<ComponentProps<"section">, "children" | "title"> & {
  readonly add?: {
    readonly label: string;
    readonly onAdd: CreateCommand;
    /** A pointer-hover hint, such as the shortcut that does the same. */
    readonly hint?: string;
  };
  readonly children: ReactNode | ((heading: ReactNode) => ReactNode);
  /** A line under the heading. */
  readonly description?: ReactNode;
  /** Visible heading content when richer than the kind's heading text. */
  readonly heading?: ReactNode;
  /** The kind's own heading text, which a widget title replaces; omitted for kinds without one. */
  readonly title?: string;
  readonly trailing?: ReactNode;
  /** `table` is the compact heading above a full-width table. */
  readonly variant?: keyof typeof headingClassName;
}) => {
  const {
    showAdd,
    showHeader,
    title: configured,
  } = useContext(WidgetSwitchesContext);
  const name = configured ?? title;
  const widgetId = useContext(WidgetIdContext);
  const setCommands = useContext(PageCommandsContext);
  const headingId = useId();
  const inline = typeof children === "function";
  const onAdd = useRef(add?.onAdd);
  useLayoutEffect(() => {
    onAdd.current = add?.onAdd;
  });
  const hasAdd = add !== undefined;
  useEffect(() => {
    if (!hasAdd || !widgetId || !setCommands) return;
    const create: CreateCommand = (opener) => onAdd.current?.(opener);
    setCommands((current) => new Map(current).set(widgetId, create));
    return () => {
      setCommands((current) => {
        const next = new Map(current);
        next.delete(widgetId);
        return next;
      });
    };
  }, [hasAdd, setCommands, widgetId]);

  const headingElement =
    showHeader && name !== undefined ? (
      <h2
        id={headingId}
        className={inline ? "min-w-0 wrap-anywhere" : headingClassName[variant]}
      >
        {configured ?? heading ?? title}
      </h2>
    ) : null;
  const button = add ? (
    <Button
      type="button"
      className="ml-auto"
      data-widget-add=""
      onClick={(event) => {
        add.onAdd(event.currentTarget);
      }}
    >
      <Plus aria-hidden="true" />
      {add.label}
    </Button>
  ) : null;
  const addButton =
    add && showAdd ? (
      add.hint ? (
        <Tooltip asChild hoverOnly label={add.hint}>
          {button}
        </Tooltip>
      ) : (
        button
      )
    ) : null;
  return (
    <section
      {...section}
      aria-label={headingElement && !inline ? undefined : name}
      aria-labelledby={headingElement && !inline ? headingId : undefined}
    >
      {inline ? null : headingElement || addButton ? (
        <div
          className={cn(
            "flex flex-wrap justify-between gap-3",
            variant === "table" ? "items-end" : "items-center",
          )}
        >
          {headingElement && description ? (
            <div>
              {headingElement}
              <p className="mt-1 text-xs text-[var(--frame-muted)]">
                {description}
              </p>
            </div>
          ) : (
            headingElement
          )}
          {headingElement ? trailing : null}
          {addButton}
        </div>
      ) : null}
      <TableControlsGroupContext
        value={{ id: widgetId ?? headingId, label: name }}
      >
        {inline ? children(headingElement) : children}
      </TableControlsGroupContext>
    </section>
  );
};
