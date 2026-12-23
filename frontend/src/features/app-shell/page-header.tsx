import type { ReactNode, Ref } from "react";

import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

interface PageHeaderProps {
  readonly actions?: ReactNode;
  /** An actions element a page shell offers its primary widget, drawing nothing while empty. */
  readonly actionsSlot?: Ref<HTMLDivElement>;
  readonly eyebrow?: string;
  readonly help?: ReactNode;
  /** The primary widget's id, carried by the offered slots. */
  readonly slotsFor?: string;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId?: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
  /** An element a header widget may fill with its entity's identity; the title shows whenever it is empty. */
  readonly titleSlot?: Ref<HTMLSpanElement>;
  readonly titleTabIndex?: number;
  readonly toolbar?: ReactNode;
  readonly toolbarLoading?: boolean;
  /** A toolbar element a page shell offers its primary widget, drawing no row while empty. */
  readonly toolbarSlot?: Ref<HTMLDivElement>;
}

const actionsClassName = "flex flex-wrap items-center gap-3";
const toolbarRowClassName =
  "roomy-shell:border-t-2 roomy-shell:border-[var(--border-ink)] roomy-shell:pt-4";

export const PageHeader = ({
  actions,
  actionsSlot,
  eyebrow,
  help,
  slotsFor,
  title,
  titleClassName,
  titleId,
  titleRef,
  titleSlot,
  titleTabIndex = -1,
  toolbar,
  toolbarLoading,
  toolbarSlot,
}: PageHeaderProps) => (
  <header className="flex flex-col gap-4 border-b-2 border-[var(--border-ink)] pb-5 text-[var(--frame-foreground)]">
    <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div className="min-w-0">
        {eyebrow ? (
          <p className="font-heading text-sm font-semibold text-[var(--frame-muted)] uppercase">
            {eyebrow}
          </p>
        ) : null}
        <div className="relative mt-1 flex items-center gap-2">
          <h1
            id={titleId}
            ref={titleRef}
            tabIndex={titleTabIndex}
            className={cn("text-pixel min-w-0 text-2xl", titleClassName)}
          >
            {titleSlot ? (
              <>
                <span ref={titleSlot} className="peer empty:hidden" />
                <span className="peer-[:not(:empty)]:hidden">{title}</span>
              </>
            ) : (
              title
            )}
          </h1>
          {help}
        </div>
      </div>
      {actionsSlot ? (
        <div
          ref={actionsSlot}
          className={cn(actionsClassName, "empty:hidden")}
          data-widget-slot-for={slotsFor}
        />
      ) : actions ? (
        <div className={actionsClassName}>{actions}</div>
      ) : null}
    </div>
    <div
      className={cn(
        "min-h-0",
        (toolbar || toolbarLoading) && toolbarRowClassName,
      )}
    >
      {toolbarSlot ? (
        <div
          ref={toolbarSlot}
          className={cn(toolbarRowClassName, "empty:hidden")}
          data-widget-slot-for={slotsFor}
        />
      ) : (
        toolbar
      )}
      {toolbarLoading ? (
        <Skeleton
          aria-hidden="true"
          className="roomy-shell:block hidden h-14 max-w-xl"
        />
      ) : null}
    </div>
  </header>
);
