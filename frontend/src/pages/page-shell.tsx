import { type ReactNode, type Ref, useContext, useMemo, useState } from "react";
import { useSearchParams } from "react-router";

import type { PageHeader as HeaderConfig, PageScope } from "@/api";
import {
  PageHeader,
  pageHeaderProps,
  PageHeaderSlotsContext,
} from "@/features/app-shell";
import { ScopeTitle } from "@/features/ledger";
import type { PageResource } from "@/features/page-definitions";
import {
  boundScope,
  isMissingScope,
  UrlInputsContext,
} from "@/features/page-scope";
import { PageCommandsContext, usePageCommands } from "@/features/widget-frame";
import { fillsScreen } from "@/features/widget-host";
import { cn } from "@/lib/utils";
import type { ResolvedScope } from "@/models/page-definition";

import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

interface PageFrameProps {
  readonly children: ReactNode;
  readonly header?: HeaderConfig;
  /** The page's plain-text name for its help button. */
  readonly name?: string;
  readonly reserveEyebrow?: boolean;
  readonly scopeId?: number;
  readonly title: ReactNode;
  readonly titleClassName?: string;
  readonly titleId: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
}

/**
 * The header with its configured eyebrow, help and action and a toolbar slot for the primary, above the page's content.
 * A page with a `fill` widget takes the roomy screen-height frame; any other scrolls as a document.
 */
const PageFrame = ({
  children,
  fills = false,
  header,
  name,
  primary,
  toolbarLoading,
  ...frame
}: PageFrameProps & {
  readonly fills?: boolean;
  readonly primary: string | undefined;
  readonly toolbarLoading?: boolean;
}) => {
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const [commands, setCommands] = usePageCommands();
  const headerSlots = useMemo(() => ({ toolbar: toolbarSlot }), [toolbarSlot]);
  return (
    <section
      className={fills ? screenPageClassName : "flex flex-col gap-6"}
      aria-labelledby={frame.titleId}
    >
      <PageHeader
        {...frame}
        {...pageHeaderProps(header, name)}
        commands={commands}
        slotsFor={primary}
        toolbarSlot={primary === undefined ? undefined : setToolbarSlot}
        toolbarLoading={toolbarLoading}
      />
      <PageCommandsContext value={setCommands}>
        <PageHeaderSlotsContext
          value={primary === undefined ? undefined : headerSlots}
        >
          {children}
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
 * deleted page, or the widgets with their notices. The header shows the definition's eyebrow, help and action, and its
 * title, verbatim when stored, or the page scope entity's name when the definition asks for it; the route's fallback
 * title shows before that. Only the definition's primary is offered the toolbar slot.
 */
export const StoredPage = ({
  entity,
  fallbackTitle,
  missingTitle = fallbackTitle,
  reserveEyebrow = false,
  reserveToolbar = false,
  resource,
  skeleton,
  titleClassName,
  ...frame
}: Pick<PageFrameProps, "titleClassName" | "titleId" | "titleRef"> & {
  /** A detail route's entity, which every widget bound to the shell resolves. */
  readonly entity?: ResolvedScope;
  readonly fallbackTitle: string;
  readonly missingTitle?: string;
  /** Reserves the eyebrow line while the definition loads, for a built-in page. */
  readonly reserveEyebrow?: boolean;
  /** Reserves the roomy toolbar row while the definition loads, for a page whose default primary has a toolbar. */
  readonly reserveToolbar?: boolean;
  readonly resource: PageResource;
  readonly skeleton?: ReactNode;
}) => {
  const definition =
    resource.status === "ready" ? resource.definition : undefined;
  const shellScope = useMemo<PageScope | undefined>(
    () => (entity ? { ...entity, source: "fixed" } : undefined),
    [entity],
  );
  const urlInputs = useContext(UrlInputsContext);
  const [params] = useSearchParams();
  const bound =
    definition &&
    boundScope(
      { source: "shell" },
      shellScope ?? definition.scope,
      urlInputs ? params : undefined,
    );
  const scope = isMissingScope(bound) ? undefined : bound;
  const title = definition
    ? definition.title
    : resource.status === "missing"
      ? missingTitle
      : fallbackTitle;
  const entityTitle = definition?.header?.entity_title === true;
  return (
    <PageFrame
      {...frame}
      header={definition?.header}
      fills={definition ? fillsScreen(definition) : false}
      name={title}
      primary={definition?.primary_widget}
      reserveEyebrow={reserveEyebrow && resource.status === "loading"}
      scopeId={scope?.scope_kind === "leaf" ? scope.id : undefined}
      title={
        entityTitle ? <ScopeTitle fallback={title} scope={scope} /> : title
      }
      titleClassName={cn(
        titleClassName ??
          (resource.status === "ready" && resource.source !== "default"
            ? verbatimTitleClassName
            : undefined),
        entityTitle && "normal-case!",
      )}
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
