import { Plus } from "pixelarticons/react";
import {
  type ComponentProps,
  createContext,
  type ReactNode,
  useContext,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import { TableControlsGroupContext } from "@/components/mobile-table-controls";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { WidgetIdContext } from "@/features/overlay-focus";
import { cn } from "@/lib/utils";

/**
 * A hosted widget's heading and add button switches and its title, `verbatimTitle` when the household wrote it; outside a
 * host both show under the kind's heading. A `grouped` widget draws flat inside its group's card.
 */
export const WidgetSwitchesContext = createContext<{
  readonly grouped?: boolean;
  readonly showAdd: boolean;
  readonly showHeader: boolean;
  readonly title?: string;
  readonly verbatimTitle?: boolean;
}>({ showAdd: true, showHeader: true });

/** Starts a widget's new item, as its own add button does, with the control that asked for it as the opener. */
type CreateCommand = (opener: HTMLElement) => void;
type PageCommands = ReadonlyMap<
  string,
  { readonly name?: string; readonly create?: CreateCommand }
>;

/** Mounted widgets register their heading and optional create command by widget ID. */
export const usePageCommands = () => {
  const [commands, setCommands] = useState<PageCommands>(() => new Map());
  return useMemo(() => ({ commands, setCommands }), [commands]);
};

export const PageCommandsContext = createContext<
  ReturnType<typeof usePageCommands> | undefined
>(undefined);

const headingClassName = {
  section: "font-heading text-base font-bold wrap-anywhere paper:text-[13px]",
  table: "font-heading text-sm font-semibold wrap-anywhere paper:text-[13px]",
};
const groupedHeadingClassName =
  "font-mono text-sm font-semibold wrap-anywhere paper:text-[13px]";

/**
 * The card that holds a widget's result, as tall as its row. Inside a group the group draws the one card and this one is
 * flat, without its `padding`.
 */
export const WidgetCard = ({
  className,
  padding = "p-4 paper:px-3.5 paper:py-2.5",
  ...card
}: ComponentProps<"div"> & { readonly padding?: string }) => {
  const { grouped } = useContext(WidgetSwitchesContext);
  return (
    <div
      className={cn(
        "min-w-0 grow",
        !grouped &&
          "bg-card text-card-foreground border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]",
        !grouped && padding,
        className,
      )}
      {...card}
    />
  );
};

/**
 * Draws a widget's `h2`, or `h3` inside a group, the links or status beside it, and its add button, each hidden by the
 * host's switches. The heading is the widget's title, else the kind's own, and its text names the section even while
 * hidden; without either there is no heading, so no links or status beside it and no section name. A widget whose
 * heading sits inside its content, such as a label in a card, passes a function as children and places the heading it
 * receives. A title the household wrote and a `heading` built from an entity keep their case; text Mina supplies is
 * uppercase. The add action is also the page's create command, and the widget's controls join the compact Controls
 * sheet under its heading text.
 */
export const WidgetFrame = ({
  add,
  children,
  className,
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
  /** The entity's own name as the visible heading, when richer than the kind's heading text. */
  readonly heading?: ReactNode;
  /** The kind's own heading text, which a widget title replaces; omitted for kinds without one. */
  readonly title?: string;
  readonly trailing?: ReactNode;
  /** `table` is the compact heading above a full-width table. */
  readonly variant?: keyof typeof headingClassName;
}) => {
  const {
    grouped = false,
    showAdd,
    showHeader,
    title: configured,
    verbatimTitle = false,
  } = useContext(WidgetSwitchesContext);
  const name = configured ?? title;
  const ownCase = configured === undefined ? Boolean(heading) : verbatimTitle;
  const widgetId = useContext(WidgetIdContext);
  const setCommands = useContext(PageCommandsContext)?.setCommands;
  const headingId = useId();
  const inline = typeof children === "function";
  const onAdd = useRef(add?.onAdd);
  useLayoutEffect(() => {
    onAdd.current = add?.onAdd;
  });
  const hasAdd = add !== undefined;
  useLayoutEffect(() => {
    if ((!name && !hasAdd) || !widgetId || !setCommands) return;
    const create: CreateCommand | undefined = hasAdd
      ? (opener) => onAdd.current?.(opener)
      : undefined;
    setCommands((current) => new Map(current).set(widgetId, { name, create }));
    return () => {
      setCommands((current) => {
        const next = new Map(current);
        next.delete(widgetId);
        return next;
      });
    };
  }, [hasAdd, name, setCommands, widgetId]);

  const Heading = grouped ? "h3" : "h2";
  const headingElement =
    showHeader && name !== undefined ? (
      <Heading
        id={headingId}
        className={
          inline
            ? "min-w-0 wrap-anywhere"
            : cn(
                grouped ? groupedHeadingClassName : headingClassName[variant],
                !ownCase && "uppercase",
              )
        }
      >
        {configured ?? heading ?? title}
      </Heading>
    ) : null;
  const button = add ? (
    <Button
      type="button"
      className="ml-auto"
      data-widget-slot-for={widgetId}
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
      className={cn(
        className,
        "paper:gap-1.5 grow",
        grouped && "paper:gap-1 gap-2",
      )}
      aria-label={headingElement && !inline ? undefined : name}
      aria-labelledby={headingElement && !inline ? headingId : undefined}
    >
      {inline ? null : headingElement || addButton ? (
        <div
          className={cn(
            // A status beside the title takes only the room the title leaves, so it never wraps under it.
            "paper:*:not-first:hidden flex flex-wrap justify-between gap-3 has-[>[role=status]]:flex-nowrap",
            variant === "table" ? "items-end" : "items-center",
            !grouped && "text-[var(--frame-foreground)]",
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
        value={{ id: widgetId ?? headingId, label: name, ownCase }}
      >
        {inline ? children(headingElement) : children}
      </TableControlsGroupContext>
    </section>
  );
};
