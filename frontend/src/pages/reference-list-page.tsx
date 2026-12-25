import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPage } from "./page-shell";

export const ReferenceListPage = ({
  fallbackTitle,
  pageId,
}: {
  readonly fallbackTitle: string;
  readonly pageId: string;
}) => (
  <StoredPage
    pageId={pageId}
    resource={usePageDefinition({ page_id: pageId }, pageId)}
    reserveEyebrow
    reserveToolbar
    fallbackTitle={fallbackTitle}
    titleId={`${pageId}-title`}
    skeleton={
      <ReferenceDrilldownSkeleton
        compact={pageId === "tags" || pageId === "members"}
      />
    }
  />
);
