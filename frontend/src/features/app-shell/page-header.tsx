import type { ReactNode, Ref } from "react";

import { MobileTableControls } from "@/components/mobile-table-controls";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

interface PageHeaderProps {
  readonly actions?: ReactNode;
  readonly eyebrow?: string;
  readonly help?: ReactNode;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId?: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
  readonly titleTabIndex?: number;
  readonly toolbar?: ReactNode;
  readonly toolbarLoading?: boolean;
}

export const PageHeader = ({
  actions,
  eyebrow,
  help,
  title,
  titleClassName,
  titleId,
  titleRef,
  titleTabIndex = -1,
  toolbar,
  toolbarLoading,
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
            {title}
          </h1>
          {help}
        </div>
      </div>
      {actions ? (
        <div className="flex flex-wrap items-center gap-3">{actions}</div>
      ) : null}
    </div>
    <div
      className={cn(
        "min-h-0",
        (toolbar || toolbarLoading) &&
          "roomy-shell:border-t-2 roomy-shell:border-[var(--border-ink)] roomy-shell:pt-4",
      )}
    >
      {toolbar ? <MobileTableControls>{toolbar}</MobileTableControls> : null}
      {toolbarLoading ? (
        <Skeleton
          aria-hidden="true"
          className="roomy-shell:block hidden h-10 max-w-xl"
        />
      ) : null}
    </div>
  </header>
);
