import type { ReactNode, Ref } from "react";

import type { PageHeader as HeaderConfig } from "@/api";
import { PageHelp } from "@/components/page-help";
import { Skeleton } from "@/components/ui/skeleton";
import type { CreateCommand } from "@/features/widget-frame";
import { cn } from "@/lib/utils";

import { PageHeaderAction } from "./page-header-action";

interface PageHeaderProps {
  /** The page definition's header button, pressing widget targets through `commands`. */
  readonly action?: HeaderConfig["action"];
  readonly actions?: ReactNode;
  readonly commands?: ReadonlyMap<string, CreateCommand>;
  readonly eyebrow?: string;
  readonly help?: ReactNode;
  /** Reserves the eyebrow line while a built-in page's definition loads. */
  readonly reserveEyebrow?: boolean;
  /** The page scope entity's ID, which a link action's `{id}` stands for. */
  readonly scopeId?: number;
  /** The primary widget's id, carried by the offered toolbar slot. */
  readonly slotsFor?: string;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId?: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
  readonly titleTabIndex?: number;
  readonly toolbar?: ReactNode;
  readonly toolbarLoading?: boolean;
  /** A toolbar element a page shell offers its primary widget, drawing no row while empty. */
  readonly toolbarSlot?: Ref<HTMLDivElement>;
}

const eyebrowClassName =
  "font-heading text-sm font-semibold text-[var(--frame-muted)] uppercase";
const toolbarRowClassName =
  "roomy-shell:border-t-2 roomy-shell:border-[var(--border-ink)] roomy-shell:pt-4";

/** A page definition's header as `PageHeader` props: its eyebrow, its help behind a button named after the page, and its action. */
export const pageHeaderProps = (
  header: HeaderConfig | undefined,
  name: string | undefined,
) => ({
  action: header?.action,
  eyebrow: header?.eyebrow,
  help: header?.help ? (
    <PageHelp label={`${name ?? "Page"} help`}>{header.help}</PageHelp>
  ) : undefined,
});

export const PageHeader = ({
  action,
  actions,
  commands,
  eyebrow,
  help,
  reserveEyebrow = false,
  scopeId,
  slotsFor,
  title,
  titleClassName,
  titleId,
  titleRef,
  titleTabIndex = -1,
  toolbar,
  toolbarLoading,
  toolbarSlot,
}: PageHeaderProps) => (
  <header className="flex flex-col gap-4 border-b-2 border-[var(--border-ink)] pb-5 text-[var(--frame-foreground)]">
    <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div className="min-w-0">
        {eyebrow ? (
          <p className={eyebrowClassName}>{eyebrow}</p>
        ) : reserveEyebrow ? (
          <p aria-hidden="true" className={cn(eyebrowClassName, "invisible")}>
            &nbsp;
          </p>
        ) : null}
        <div className="relative mt-1 flex items-center gap-2">
          <h1
            id={titleId}
            ref={titleRef}
            tabIndex={titleTabIndex}
            className={cn("text-pixel min-w-0 text-2xl", titleClassName)}
          >
            {title}
          </h1>
          {help}
        </div>
      </div>
      {action || actions ? (
        <div className="flex flex-wrap items-center gap-3">
          {action ? (
            <PageHeaderAction
              action={action}
              commands={commands}
              scopeId={scopeId}
            />
          ) : null}
          {actions}
        </div>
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
