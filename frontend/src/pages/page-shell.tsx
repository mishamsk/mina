import { type ComponentProps, type ReactNode, type Ref, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { PageScope } from "@/api";
import { PageHeader, pageHeaderProps } from "@/features/app-shell";
import { ScopeTitle } from "@/features/ledger";
import type { PageResource } from "@/features/page-definitions";
import { boundScope, isMissingScope, scopeUrlKey } from "@/features/page-scope";
import {
  ControlsTargetsContext,
  PageCommandsContext,
  useControlsTargets,
  usePageCommands,
} from "@/features/widget-frame";
import { fillsScreen, hasHeaderArea, WidgetHost } from "@/features/widget-host";
import { cn } from "@/lib/utils";
import type { PageRead, ResolvedScope } from "@/models/page-definition";

import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";
import { usePageInstance } from "./use-page-instance";

type PageFrameProps = ComponentProps<typeof PageHeader> & {
  readonly children: ReactNode;
  readonly titleId: string;
};

interface PageAddressProps {
  /** The query input a route reads its entity from, if any; an entity in the address path has none. */
  readonly entityParam?: string;
  readonly pageId: string;
  readonly view?: PageRead["view"];
}

/**
 * The header above the page's content, both sharing the page's create commands and controls widgets. A page with a
 * `fill` widget takes the roomy screen-height frame; any other scrolls as a document.
 */
const PageFrame = ({
  children,
  fills = false,
  ...header
}: PageFrameProps & { readonly fills?: boolean }) => {
  const [commands, setCommands] = usePageCommands();
  const controls = useControlsTargets();
  return (
    <section
      className={fills ? screenPageClassName : "flex flex-col gap-6"}
      aria-labelledby={header.titleId}
    >
      <ControlsTargetsContext value={controls}>
        <PageHeader {...header} commands={commands} />
        <PageCommandsContext value={setCommands}>
          {children}
        </PageCommandsContext>
      </ControlsTargetsContext>
    </section>
  );
};

/** The shared frame for a route's content without a definition, such as an invalid-address message. */
export const PageShell = ({
  entityParam,
  pageId,
  view,
  ...frame
}: PageFrameProps & PageAddressProps) => {
  usePageInstance(pageId, { entityParam, view });
  return <PageFrame {...frame} />;
};

const verbatimTitleClassName = "wrap-anywhere normal-case!";

/**
 * A page rendered from its definition read: the shell shows the loading skeleton, the failed read with Retry, the
 * deleted page, or the widgets with their notices. The header shows the definition's eyebrow, help and action, its
 * header-area widgets in the toolbar row, and its title, verbatim when stored, or the page scope entity's name when the
 * definition asks for it; the route's fallback title shows before that. The declared scope decides the effective shell
 * scope for the title, `{id}` links and both hosts; a detail route's entity only supplies the value of a URL scope of
 * its entity kind and leaf or group. The page instance keys the whole frame, so another entity starts the page afresh.
 */
export const StoredPage = ({
  entity,
  entityParam,
  fallbackTitle,
  missingTitle = fallbackTitle,
  pageId,
  view,
  reserveEyebrow = false,
  reserveToolbar = false,
  resource,
  skeleton,
  titleClassName,
  titleId,
  titleRef,
}: PageAddressProps & {
  /** A detail route's entity, the value of a URL page scope of its entity kind and leaf or group. */
  readonly entity?: ResolvedScope;
  readonly fallbackTitle: string;
  readonly missingTitle?: string;
  /** Reserves the eyebrow line while the definition loads, for a built-in page. */
  readonly reserveEyebrow?: boolean;
  /** Reserves the roomy toolbar row while the definition loads, for a page whose default has header-area widgets. */
  readonly reserveToolbar?: boolean;
  readonly resource: PageResource;
  readonly skeleton?: ReactNode;
  readonly titleClassName?: string;
  readonly titleId: string;
  readonly titleRef?: Ref<HTMLHeadingElement>;
}) => {
  const pageRead = useMemo(() => ({ page_id: pageId, view }), [pageId, view]);
  const ready = resource.status === "ready" ? resource : undefined;
  const definition = ready?.definition;
  const declared = definition?.scope;
  const shellScope = useMemo<PageScope | undefined>(
    () =>
      entity &&
      declared?.source === "url" &&
      declared.entity_kind === entity.entity_kind &&
      declared.scope_kind === entity.scope_kind
        ? { ...entity, source: "fixed" }
        : declared,
    [declared, entity],
  );
  const [params] = useSearchParams();
  const bound = boundScope({ source: "shell" }, shellScope, params);
  const scope = isMissingScope(bound) ? undefined : bound;
  const instanceKey = usePageInstance(
    pageId,
    !entity && declared?.source === "url"
      ? { view, entity: scope, entityParam: scopeUrlKey(declared) }
      : { view, entity, entityParam },
  );
  const title = definition
    ? definition.title
    : resource.status === "missing"
      ? missingTitle
      : fallbackTitle;
  const entityTitle = definition?.header?.entity_title === true;
  return (
    <PageFrame
      key={instanceKey}
      {...pageHeaderProps(resource)}
      fills={definition ? fillsScreen(definition) : false}
      reserveEyebrow={reserveEyebrow && resource.status === "loading"}
      scopeId={scope?.scope_kind === "leaf" ? scope.id : undefined}
      title={
        entityTitle ? <ScopeTitle fallback={title} scope={scope} /> : title
      }
      titleClassName={cn(
        titleClassName ??
          (ready && ready.source !== "default"
            ? verbatimTitleClassName
            : undefined),
        entityTitle && "normal-case!",
      )}
      titleId={titleId}
      titleRef={titleRef}
      toolbar={
        ready && hasHeaderArea(ready.definition) ? (
          <WidgetHost
            pageRead={pageRead}
            area="header"
            definition={ready.definition}
            notices={ready.notices}
            shellScope={shellScope}
          />
        ) : undefined
      }
      toolbarLoading={reserveToolbar && resource.status === "loading"}
    >
      <StoredPageWidgets
        pageRead={pageRead}
        resource={resource}
        shellScope={shellScope}
        skeleton={skeleton}
      />
    </PageFrame>
  );
};
