import { useMemo } from "react";
import { useSearchParams } from "react-router";

import { GroupSubtotalsSkeleton } from "@/features/accounts";
import { pageHeaderProps } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import type { ResolvedScope } from "@/models/page-definition";

import { PageShell, StoredPage } from "./page-shell";

export const AccountGroupPage = () => {
  const page = usePageDefinition({ page_id: "account_group" });
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim() ?? "";
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      prefix
        ? { entity_kind: "account", scope_kind: "group", path: prefix }
        : undefined,
    [prefix],
  );

  if (!entity) {
    return (
      <PageShell
        {...pageHeaderProps(page)}
        reserveEyebrow={page.status === "loading"}
        pageId="account_group"
        entityParam="prefix"
        title="Account group"
        titleId="account-group-title"
      >
        <div
          className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">
            The group prefix is missing.
          </p>
        </div>
      </PageShell>
    );
  }

  return (
    <StoredPage
      pageId="account_group"
      entity={entity}
      entityParam="prefix"
      fallbackTitle="Account group"
      reserveEyebrow
      resource={page}
      skeleton={
        <>
          <GroupSubtotalsSkeleton />
          <ReferenceDrilldownSkeleton />
        </>
      }
      titleId="account-group-title"
    />
  );
};
