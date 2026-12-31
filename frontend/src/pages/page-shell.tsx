import {
  type ComponentProps,
  type ReactNode,
  type Ref,
  useLayoutEffect,
  useMemo,
  useState,
} from "react";
import { useSearchParams } from "react-router";

import type { PageScope } from "@/api";
import { Toast } from "@/components/toast";
import { PageHeader, pageHeaderProps } from "@/features/app-shell";
import { ScopeTitle } from "@/features/ledger";
import type { PageResource } from "@/features/page-definitions";
import { boundScope, isMissingScope } from "@/features/page-scope";
import {
  ControlsTargetsContext,
  PageCommandsContext,
  useControlsTargets,
  usePageCommands,
} from "@/features/widget-frame";
import { fillsScreen, hasHeaderArea, WidgetHost } from "@/features/widget-host";
import { usePaper } from "@/hooks/use-paper";
import type { PageRead, ResolvedScope } from "@/models/page-definition";

import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

type PageFrameProps = Omit<ComponentProps<typeof PageHeader>, "titleId"> & {
  readonly children: ReactNode;
};

const titleId = "page-title";

/** The page title in the foot of every printed sheet, a rule of its own because a margin box cannot read the document. */
const PaperFoot = () => {
  const title =
    usePaper() && document.getElementById(titleId)?.textContent.trim();
  return title ? (
    <style>{`@page { @bottom-left { content: "${CSS.escape(title)}" } }`}</style>
  ) : null;
};

/**
 * The header above the page's content, both sharing the page's create commands and controls widgets. A page with a
 * `fill` widget takes the roomy screen-height frame; any other scrolls as a document.
 */
export const PageFrame = ({
  children,
  fills = false,
  ...header
}: PageFrameProps & { readonly fills?: boolean }) => {
  const commands = usePageCommands();
  const controls = useControlsTargets();
  return (
    <section
      className={
        fills ? screenPageClassName : "paper:block flex flex-col gap-6"
      }
      aria-labelledby={titleId}
    >
      <ControlsTargetsContext value={controls}>
        <PageCommandsContext value={commands}>
          <PageHeader {...header} titleId={titleId} />
          <PaperFoot />
          {children}
        </PageCommandsContext>
      </ControlsTargetsContext>
    </section>
  );
};

/** The heading is where focus rests while no control holds it, unless an entry is about to open. */
export const focusHeading = (heading: HTMLElement | null) => {
  if (
    document.activeElement === document.body &&
    !new URLSearchParams(window.location.search).get("entry")
  )
    heading?.focus({ preventScroll: true });
};

/** Says that the stored page changed while it was open. Focus whose control the change took away rests on the title. */
const UpdateNotice = ({ updates }: { readonly updates: number }) => {
  const [told, setTold] = useState(updates);
  const updated = updates !== told;
  useLayoutEffect(() => {
    if (updated) focusHeading(document.getElementById(titleId));
  }, [updated, updates]);
  return (
    <Toast
      key={updates}
      message={updated ? "This page was updated." : undefined}
      onDismiss={() => setTold(updates)}
    />
  );
};

const verbatimTitleClassName = "wrap-anywhere normal-case!";

/**
 * A page rendered from its definition read: the shell shows the loading skeleton, the failed read with Retry, the
 * deleted page, or the widgets with their notices. The header shows the definition's eyebrow, help and action, its
 * header-area widgets in the toolbar row, and its title, verbatim when stored, or the page scope entity's name when the
 * definition asks for it; the route's fallback title shows before that. The declared scope decides the effective shell
 * scope for the title, `{id}` links and both hosts. A detail route or an exact page's query supplies the entity
 * for a matching URL scope. The page instance keys the whole frame, so another entity starts the page afresh.
 */
export const StoredPage = ({
  entity,
  instanceKey,
  fallbackTitle,
  missingTitle = fallbackTitle,
  pageRead,
  reserveEyebrow = false,
  reserveToolbar = false,
  resource,
  skeleton,
  titleClassName,
  titleRef,
}: {
  readonly instanceKey: string;
  readonly pageRead: PageRead;
  /** A leaf or group from the detail route or the declared query parameter at an exact page address. */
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
  readonly titleRef?: Ref<HTMLHeadingElement>;
}) => {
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
      titleClassName={
        titleClassName ??
        (ready && ready.source !== "default"
          ? verbatimTitleClassName
          : undefined)
      }
      titleRef={titleRef}
      toolbar={
        ready && hasHeaderArea(ready.definition) ? (
          <WidgetHost
            pageRead={pageRead}
            area="header"
            definition={ready.definition}
            notices={ready.notices}
            shellScope={shellScope}
            source={ready.source}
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
      {ready ? <UpdateNotice updates={ready.updates} /> : null}
    </PageFrame>
  );
};
