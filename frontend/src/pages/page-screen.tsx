import { type ReactNode, useEffect } from "react";
import { Navigate, useLocation } from "react-router";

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
const placeholders: Record<
  string,
  { fallbackTitle: string; skeleton?: ReactNode; reserveToolbar?: boolean }
> = {
  overview: { fallbackTitle: "Overview" },
  transactions: {
    fallbackTitle: "Transactions",
    skeleton: table,
    reserveToolbar: true,
  },
  recurring: {
    fallbackTitle: "Recurring",
    skeleton: table,
    reserveToolbar: true,
  },
  accounts: {
    fallbackTitle: "Accounts",
    skeleton: table,
    reserveToolbar: true,
  },
  categories: {
    fallbackTitle: "Categories",
    skeleton: table,
    reserveToolbar: true,
  },
  tags: { fallbackTitle: "Tags", skeleton: compact, reserveToolbar: true },
  members: {
    fallbackTitle: "Members",
    skeleton: compact,
    reserveToolbar: true,
  },
  templates: {
    fallbackTitle: "Templates",
    skeleton: table,
    reserveToolbar: true,
  },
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
};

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
  const definition = usePagesStore(
    (state) => state.records[pageReadKey(pageRead)]?.record?.definition,
  );
  const resource = useBrowserPageDefinition(
    pageRead,
    definition && addressOwner(definition),
  );
  const placeholder = placeholders[pageRead.page_id];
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
  const showing = resolvePage(
    location,
    usePagesStore((state) => state.records),
  );
  const { row, invalidTarget } = showing;
  const { key, entity, pageRead } = usePageInstance(showing);

  useEffect(() => {
    if (row?.role === "transactions")
      setLastTransactionsPageSearch(location.search);
  }, [row, location.search]);

  if (pageRead)
    return (
      <PageContent
        key={pageReadKey(pageRead)}
        pageRead={pageRead}
        instanceKey={key}
        entity={entity}
      />
    );
  if (!row) return <Navigate to="/overview" replace />;
  if (invalidTarget && row.entity) {
    const { name, list } = entityLabel[row.entity.entity_kind];
    return (
      <PageFrame
        key={key}
        title={
          placeholders[invalidTarget.page_id]?.fallbackTitle ??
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
