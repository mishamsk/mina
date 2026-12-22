import { type ReactNode, type Ref, useMemo, useState } from "react";

import type { PageFixedGroupScope, PageFixedLeafScope, PageScope } from "@/api";
import {
  PageHeader,
  PageHeaderSlotsContext,
  PageTitleSlotContext,
} from "@/features/app-shell";
import type { PageResource } from "@/features/page-definitions";

import { browserPageClassName, StoredPageWidgets } from "./stored-page-widgets";

/**
 * `document` grows with its content and scrolls the page. `fixed` bounds roomy shells to the canvas so the primary fills
 * the rest and scrolls inside itself, and scrolls the page only when too little room is left. Compact shells always use
 * document flow.
 */
export type PageLayout = "document" | "fixed";

/** The entity a detail route validated from its address. */
export type RouteEntity =
  Omit<PageFixedGroupScope, "source"> | Omit<PageFixedLeafScope, "source">;

const layoutClassName: Record<PageLayout, string> = {
  document: "flex flex-col gap-6",
  fixed: browserPageClassName,
};

interface PageFrameProps {
  readonly children: ReactNode;
  readonly eyebrow?: string;
  readonly help?: ReactNode;
  readonly layout: PageLayout;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
}

/** The header, with slots for the primary and a title slot when asked, above the page's content. */
const PageFrame = ({
  children,
  entityTitle = false,
  eyebrow,
  help,
  layout,
  primary,
  title,
  titleClassName,
  titleId,
  titleRef,
  toolbarLoading,
}: PageFrameProps & {
  readonly entityTitle?: boolean;
  readonly primary: string | undefined;
  readonly toolbarLoading?: boolean;
}) => {
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const [titleSlot, setTitleSlot] = useState<HTMLSpanElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );
  return (
    <section className={layoutClassName[layout]} aria-labelledby={titleId}>
      <PageHeader
        title={title}
        titleClassName={titleClassName}
        titleId={titleId}
        titleRef={titleRef}
        titleSlot={entityTitle ? setTitleSlot : undefined}
        eyebrow={eyebrow}
        help={help}
        actionsSlot={primary === undefined ? undefined : setActionsSlot}
        slotsFor={primary}
        toolbarSlot={primary === undefined ? undefined : setToolbarSlot}
        toolbarLoading={toolbarLoading}
      />
      <PageHeaderSlotsContext
        value={primary === undefined ? undefined : headerSlots}
      >
        <PageTitleSlotContext value={entityTitle ? titleSlot : undefined}>
          {children}
        </PageTitleSlotContext>
      </PageHeaderSlotsContext>
    </section>
  );
};

/**
 * The shared frame for a page without a definition, such as Status, Settings or an invalid address. A static `primary`
 * id makes the children that page's primary: they get the header slots and live compact Controls.
 */
export const PageShell = ({
  children,
  primary,
  ...frame
}: PageFrameProps & { readonly primary?: string }) => (
  <PageFrame {...frame} primary={primary}>
    {primary === undefined ? (
      children
    ) : (
      <div className="contents" data-widget-id={primary} data-widget-primary="">
        {children}
      </div>
    )}
  </PageFrame>
);

const verbatimTitleClassName = "wrap-anywhere normal-case!";

/**
 * A page rendered from its definition read: the shell shows the loading skeleton, the failed read with Retry, the
 * deleted page, or the widgets with their notices. The title is the definition's once loaded and the route's fallback
 * before that; a stored title renders verbatim. Only the definition's primary is offered the header slots.
 */
export const StoredPage = ({
  entity,
  entityTitle = false,
  fallbackTitle,
  missingTitle = fallbackTitle,
  reserveToolbar = false,
  resource,
  skeleton,
  titleClassName,
  ...frame
}: Omit<PageFrameProps, "children" | "title"> & {
  /** A detail route's entity, which every widget bound to the shell resolves. */
  readonly entity?: RouteEntity;
  /** Lets a header widget bound to the shell title the page with its entity's identity. */
  readonly entityTitle?: boolean;
  readonly fallbackTitle: string;
  readonly missingTitle?: string;
  /** Reserves the roomy toolbar row while the definition loads, for a page whose default primary has a toolbar. */
  readonly reserveToolbar?: boolean;
  readonly resource: PageResource;
  readonly skeleton?: ReactNode;
}) => {
  const ready = resource.status === "ready" ? resource : undefined;
  const shellScope = useMemo<PageScope | undefined>(
    () => (entity ? { ...entity, source: "fixed" } : undefined),
    [entity],
  );
  return (
    <PageFrame
      {...frame}
      entityTitle={entityTitle}
      primary={ready?.definition.primary_widget}
      title={
        ready
          ? ready.definition.title
          : resource.status === "missing"
            ? missingTitle
            : fallbackTitle
      }
      titleClassName={
        titleClassName ??
        (ready && ready.source !== "default"
          ? verbatimTitleClassName
          : undefined)
      }
      toolbarLoading={reserveToolbar && resource.status === "loading"}
    >
      <StoredPageWidgets
        resource={resource}
        shellScope={shellScope}
        skeleton={skeleton}
      />
    </PageFrame>
  );
};
