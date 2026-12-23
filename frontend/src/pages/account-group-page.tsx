import { useMemo } from "react";
import { useSearchParams } from "react-router";

import { GroupSubtotalsSkeleton } from "@/features/accounts";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import type { ResolvedScope } from "@/models/page-definition";

import { PageShell, StoredPage } from "./page-shell";

export const AccountGroupPage = () => {
  const page = usePageDefinition("account_group");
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
    const definition = page.status === "ready" ? page.definition : undefined;
    return (
      <PageShell
        header={definition?.header}
        name={definition?.title}
        reserveEyebrow={page.status === "loading"}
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
      key={prefix}
      entity={entity}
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
