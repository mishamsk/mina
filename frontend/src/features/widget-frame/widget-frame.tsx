import { Plus } from "pixelarticons/react";
import {
  type ComponentProps,
  createContext,
  type ReactNode,
  type Ref,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
} from "react";

import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { WidgetIdContext } from "@/features/overlay-focus";
import { cn } from "@/lib/utils";

import { PageCommandsContext } from "./page-commands";

/** A hosted widget's own heading and add button switches; outside a host both show. */
export interface WidgetSwitches {
  readonly showAdd: boolean;
  readonly showHeader: boolean;
}

export const WidgetSwitchesContext = createContext<WidgetSwitches>({
  showAdd: true,
  showHeader: true,
});

/** A widget's add action: its own button and the create command the page header may press. */
export interface WidgetAdd {
  readonly label: string;
  readonly onAdd: (opener: HTMLElement) => void;
  /** A pointer-hover hint, such as the shortcut that does the same. */
  readonly hint?: string;
}

const headingClassName = {
  section:
    "font-heading text-base font-bold wrap-anywhere text-[var(--frame-foreground)] uppercase",
  table:
    "font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase",
};

/**
 * Draws a widget's own `h2` with its trailing links or status, and its add button, each hidden by the host's switches;
 * a hidden heading still names the section. A widget whose heading sits inside its content, such as a label in a card,
 * passes a function as children and places the labelling element it receives. `heading={null}` means the form has no
 * visible heading.
 */
export const WidgetFrame = ({
  add,
  children,
  className,
  description,
  heading,
  headingRef,
  title,
  trailing,
  variant = "section",
  ...section
}: Omit<ComponentProps<"section">, "children" | "title"> & {
  readonly add?: WidgetAdd;
  readonly children: ReactNode | ((heading: ReactNode) => ReactNode);
  /** A line under the heading. */
  readonly description?: ReactNode;
  /** Visible heading content when richer than the title. */
  readonly heading?: ReactNode;
  readonly headingRef?: Ref<HTMLHeadingElement>;
  /** The widget's name: its heading text and its accessible name while the heading is hidden. */
  readonly title: string;
  /** Links or status drawn beside the heading. */
  readonly trailing?: ReactNode;
  /** `table` is the compact heading above a full-width table. */
  readonly variant?: keyof typeof headingClassName;
}) => {
  const { showAdd, showHeader } = useContext(WidgetSwitchesContext);
  const widgetId = useContext(WidgetIdContext);
  const commands = useContext(PageCommandsContext);
  const headingId = useId();
  const inline = typeof children === "function";

  const onAdd = useRef(add?.onAdd);
  useLayoutEffect(() => {
    onAdd.current = add?.onAdd;
  });
  const hasAdd = add !== undefined;
  useEffect(() => {
    if (!hasAdd || !widgetId || !commands) return;
    return commands.register(widgetId, (opener) => onAdd.current?.(opener));
  }, [commands, hasAdd, widgetId]);

  const shown = showHeader && heading !== null;
  // A heading inside the content names its section without a second heading beside the page title.
  const headingElement = !shown ? null : inline ? (
    <span id={headingId} className="min-w-0">
      {heading ?? title}
    </span>
  ) : (
    <h2
      id={headingId}
      ref={headingRef}
      tabIndex={headingRef ? -1 : undefined}
      className={headingClassName[variant]}
    >
      {heading ?? title}
    </h2>
  );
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
      aria-label={shown ? undefined : title}
      aria-labelledby={shown ? headingId : undefined}
      className={className}
    >
      {!inline && (headingElement || addButton) ? (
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
      {inline ? children(headingElement) : children}
    </section>
  );
};
