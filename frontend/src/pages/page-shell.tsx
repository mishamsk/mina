import { type ReactNode, type Ref, useMemo, useState } from "react";

import type { PageHeaderAction as Action, PageScope } from "@/api";
import {
  PageHeader,
  PageHeaderSlotsContext,
  PageTitleSlotContext,
} from "@/features/app-shell";
import type { PageResource } from "@/features/page-definitions";
import { PageCommandsContext, usePageCommands } from "@/features/widget-frame";
import { fillsScreen } from "@/features/widget-host";
import type { ResolvedScope } from "@/models/page-definition";

import { PageHeaderAction } from "./page-header-action";
import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

interface PageFrameProps {
  readonly children: ReactNode;
  readonly eyebrow?: string;
  readonly help?: ReactNode;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
}

/**
 * The header with its configured action, a toolbar slot for the primary and a title slot when asked, above the page's
 * content. A page with a `fill` widget takes the roomy screen-height frame; any other scrolls as a document.
 */
const PageFrame = ({
  action,
  children,
  entityTitle = false,
  eyebrow,
  fills = false,
  help,
  primary,
  title,
  titleClassName,
  titleId,
  titleRef,
  toolbarLoading,
}: PageFrameProps & {
  readonly action?: Action;
  readonly entityTitle?: boolean;
  readonly fills?: boolean;
  readonly primary: string | undefined;
  readonly toolbarLoading?: boolean;
}) => {
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const [titleSlot, setTitleSlot] = useState<HTMLSpanElement | null>(null);
  const { commands, registry } = usePageCommands();
  const headerSlots = useMemo(
    () => ({ actions: null, toolbar: toolbarSlot }),
    [toolbarSlot],
  );
  return (
    <section
      className={fills ? screenPageClassName : "flex flex-col gap-6"}
      aria-labelledby={titleId}
    >
      <PageHeader
        actions={
          action ? (
            <PageHeaderAction action={action} commands={commands} />
          ) : undefined
        }
        title={title}
        titleClassName={titleClassName}
        titleId={titleId}
        titleRef={titleRef}
        titleSlot={entityTitle ? setTitleSlot : undefined}
        eyebrow={eyebrow}
        help={help}
        slotsFor={primary}
        toolbarSlot={primary === undefined ? undefined : setToolbarSlot}
        toolbarLoading={toolbarLoading}
      />
      <PageCommandsContext value={registry}>
        <PageHeaderSlotsContext
          value={primary === undefined ? undefined : headerSlots}
        >
          <PageTitleSlotContext value={entityTitle ? titleSlot : undefined}>
            {children}
          </PageTitleSlotContext>
        </PageHeaderSlotsContext>
      </PageCommandsContext>
    </section>
  );
};

/** The shared frame for a route's content without a definition, such as an invalid-address message. */
export const PageShell = ({ children, ...frame }: PageFrameProps) => (
  <PageFrame {...frame} primary={undefined}>
    {children}
  </PageFrame>
);

const verbatimTitleClassName = "wrap-anywhere normal-case!";

/**
 * A page rendered from its definition read: the shell shows the loading skeleton, the failed read with Retry, the
 * deleted page, or the widgets with their notices. The title is the definition's once loaded and the route's fallback
 * before that; a stored title renders verbatim. The header shows the definition's action, and only its primary is
 * offered the toolbar slot.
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
  readonly entity?: ResolvedScope;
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
      action={ready?.definition.header?.action}
      entityTitle={entityTitle}
      fills={ready ? fillsScreen(ready.definition) : false}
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
