import { PageHelp } from "@/components/page-help";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const ReferenceListPage = ({
  fallbackTitle,
  help,
  pageId,
}: {
  readonly fallbackTitle: string;
  readonly help: string;
  readonly pageId: string;
}) => {
  const page = usePageDefinition(pageId, pageId);
  const title = page.status === "ready" ? page.definition.title : fallbackTitle;
  return (
    <StoredPage
      resource={page}
      layout="fixed"
      reserveToolbar
      fallbackTitle={fallbackTitle}
      titleId={`${pageId}-title`}
      eyebrow="Reference data"
      help={<PageHelp label={`${title} help`}>{help}</PageHelp>}
      skeleton={
        <ReferenceDrilldownSkeleton
          compact={pageId === "tags" || pageId === "members"}
        />
      }
    />
  );
};
