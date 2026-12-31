import { type ReactNode, useEffect } from "react";
import { useLocation } from "react-router";

import { ErrorState } from "@/components/error-state";
import {
  AccountHeaderSkeleton,
  GroupSubtotalsSkeleton,
} from "@/features/accounts";
import { useShell } from "@/features/app-shell";
import { FlowReportSkeleton } from "@/features/entity-overviews";
import { entityLabel } from "@/features/page-scope";
import {
  ReferenceDrilldownNotFound,
  ReferenceDrilldownSkeleton,
} from "@/features/reference";
import { addressOwner } from "@/features/widget-host";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import { builtinPageTitles, pageAddress } from "@/models/page-routes";
import {
  pageReadKey,
  resolvePage,
  setLastTransactionsPageSearch,
  usePageRecords,
} from "@/store";

import { PageFrame, StoredPage } from "./page-shell";
import { useBrowserPageDefinition } from "./stored-page-widgets";
import { usePageInstance } from "./use-page-instance";

const table = <ReferenceDrilldownSkeleton />;
const compact = <ReferenceDrilldownSkeleton compact />;
const report = (
  <>
    <FlowReportSkeleton selected />
    {table}
  </>
);
const list = (skeleton = table) => ({
  skeleton,
  reserveToolbar: true,
});
interface Placeholder {
  skeleton?: ReactNode;
  reserveToolbar?: boolean;
}
// A map, because a page id comes from the address and may name an object's inherited property.
const placeholders = new Map<string, Placeholder>(
  Object.entries({
    transactions: list(),
    recurring: list(),
    accounts: list(),
    categories: list(),
    tags: list(compact),
    members: list(compact),
    templates: list(),
    account: {
      skeleton: (
        <>
          <AccountHeaderSkeleton />
          {table}
        </>
      ),
    },
    account_group: {
      skeleton: (
        <>
          <GroupSubtotalsSkeleton />
          {table}
        </>
      ),
    },
    category: { skeleton: report },
    category_group: { skeleton: report },
    tag: { skeleton: report },
    tag_group: { skeleton: report },
    member: { skeleton: table },
  }),
);

const focusHeading = (heading: HTMLHeadingElement | null) => {
  if (
    document.activeElement === document.body &&
    !new URLSearchParams(window.location.search).get("entry")
  )
    heading?.focus();
};

const custom = {
  fallbackTitle: "Page",
  missingTitle: "Page not found",
  titleClassName: "wrap-anywhere normal-case!",
  titleRef: focusHeading,
};

const PageContent = ({
  pageRead,
  entity,
  instanceKey,
}: {
  pageRead: PageRead;
  entity?: ResolvedScope;
  instanceKey: string;
}) => {
  const resource = useBrowserPageDefinition(pageRead);
  const fallbackTitle = builtinPageTitles.get(pageRead.page_id);
  return (
    <StoredPage
      {...(fallbackTitle
        ? { fallbackTitle, ...placeholders.get(pageRead.page_id) }
        : custom)}
      reserveEyebrow={!!fallbackTitle}
      pageRead={pageRead}
      entity={entity}
      instanceKey={instanceKey}
      resource={resource}
    />
  );
};

export const PageScreen = () => {
  const location = useLocation();
  const shell = useShell();
  const records = usePageRecords();
  const showing = resolvePage(location, records);
  const { row, invalidTarget } = showing;
  const { key, entity, pageRead } = usePageInstance(showing);

  const definition =
    pageRead && records[pageReadKey(pageRead)]?.record?.definition;

  useEffect(() => {
    if (row?.role !== "transactions" || !definition) return;
    const { params } = addressOwner(definition);
    const list = new URLSearchParams(
      [...new URLSearchParams(location.search)].filter(([key]) =>
        params.includes(key),
      ),
    );
    setLastTransactionsPageSearch(list.size ? `?${list.toString()}` : "");
  }, [definition, row, location.search]);

  if (pageRead)
    return (
      <PageContent
        key={pageReadKey(pageRead)}
        pageRead={pageRead}
        instanceKey={key}
        entity={entity}
      />
    );
  if (invalidTarget && row?.entity) {
    const { name, list } = entityLabel[row.entity.entity_kind];
    return (
      <PageFrame
        key={key}
        title={
          builtinPageTitles.get(invalidTarget.page_id) ?? custom.fallbackTitle
        }
      >
        <ReferenceDrilldownNotFound
          backHref={pageAddress(row.entity.listRole)}
          backLabel={`Back to ${list}`}
          entityKindLabel={
            row.entity.scope_kind === "group" ? name + " group" : name
          }
        />
      </PageFrame>
    );
  }
  return (
    <PageFrame key={key} title={custom.fallbackTitle}>
      <ErrorState
        message="This page could not be loaded."
        details={shell.errorDetails ?? ""}
        pending={shell.pending}
        onRetry={shell.retry}
      />
    </PageFrame>
  );
};
