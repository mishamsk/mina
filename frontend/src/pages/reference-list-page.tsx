import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPageWidgets } from "./stored-page-widgets";

export const ReferenceListPage = ({
  fallbackTitle,
  help,
  pageId,
}: {
  readonly fallbackTitle: string;
  readonly help: string;
  readonly pageId: string;
}) => {
  const page = usePageDefinition(pageId);
  const definition = page.status === "ready" ? page.definition : undefined;
  const title = definition?.title ?? fallbackTitle;
  const titleId = `${pageId}-title`;
  const offersHeaderSlots = definition?.primary_widget !== undefined;
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );

  return (
    <section className={fixedPageClassName} aria-labelledby={titleId}>
      <PageHeader
        title={title}
        titleClassName={
          page.status === "ready" && page.source === "override"
            ? "wrap-anywhere normal-case!"
            : undefined
        }
        titleId={titleId}
        eyebrow="Reference data"
        help={<PageHelp label={`${title} help`}>{help}</PageHelp>}
        actions={
          offersHeaderSlots ? (
            <div ref={setActionsSlot} className="contents" />
          ) : undefined
        }
        toolbarLoading={page.status === "loading"}
        toolbar={
          offersHeaderSlots ? (
            <div ref={setToolbarSlot} className="contents" />
          ) : undefined
        }
      />

      <PageHeaderSlotsContext
        value={offersHeaderSlots ? headerSlots : undefined}
      >
        <StoredPageWidgets
          resource={page}
          skeleton={
            <ReferenceDrilldownSkeleton
              compact={pageId === "tags" || pageId === "members"}
            />
          }
        />
      </PageHeaderSlotsContext>
    </section>
  );
};
