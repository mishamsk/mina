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
import { pageAddress } from "@/models/page-routes";
import {
  pageReadKey,
  resolvePage,
  setLastTransactionsPageSearch,
  usePagesStore,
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
const list = (fallbackTitle: string, skeleton = table) => ({
  fallbackTitle,
  skeleton,
  reserveToolbar: true,
});
interface Placeholder {
  fallbackTitle: string;
  skeleton?: ReactNode;
  reserveToolbar?: boolean;
}
// A map, because a page id comes from the address and may name an object's inherited property.
const placeholders = new Map<string, Placeholder>(
  Object.entries({
    overview: { fallbackTitle: "Overview" },
    transactions: list("Transactions"),
    recurring: list("Recurring"),
    accounts: list("Accounts"),
    categories: list("Categories"),
    tags: list("Tags", compact),
    members: list("Members", compact),
    templates: list("Templates"),
    account: {
      fallbackTitle: "Account",
      skeleton: (
        <>
          <AccountHeaderSkeleton />
          {table}
        </>
      ),
    },
    account_group: {
      fallbackTitle: "Account group",
      skeleton: (
        <>
          <GroupSubtotalsSkeleton />
          {table}
        </>
      ),
    },
    category: { fallbackTitle: "Category", skeleton: report },
    category_group: { fallbackTitle: "Category", skeleton: report },
    tag: { fallbackTitle: "Tag", skeleton: report },
    tag_group: { fallbackTitle: "Tag", skeleton: report },
    member: { fallbackTitle: "Member", skeleton: table },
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
  const placeholder = placeholders.get(pageRead.page_id);
  return (
    <StoredPage
      {...(placeholder ?? custom)}
      reserveEyebrow={!!placeholder}
      pageRead={pageRead}
      entity={entity}
      instanceKey={instanceKey}
      resource={resource}
      titleId="page-title"
    />
  );
};

export const PageScreen = () => {
  const location = useLocation();
  const shell = useShell();
  const records = usePagesStore((state) => state.records);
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
          placeholders.get(invalidTarget.page_id)?.fallbackTitle ??
          custom.fallbackTitle
        }
        titleId="page-title"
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
    <PageFrame key={key} title={custom.fallbackTitle} titleId="page-title">
      <ErrorState
        message="This page could not be loaded."
        details={shell.errorDetails ?? ""}
        pending={shell.pending}
        onRetry={shell.retry}
      />
    </PageFrame>
  );
};
