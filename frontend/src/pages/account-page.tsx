import { useMemo } from "react";
import { useParams } from "react-router";

import { AccountHeaderSkeleton, AccountPageError } from "@/features/accounts";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import type { ResolvedScope } from "@/models/page-definition";

import { PageShell, StoredPage } from "./page-shell";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

export const AccountPage = () => {
  const page = usePageDefinition("account");
  const { accountId: rawAccountId } = useParams();
  const accountId = parsePositiveInteger(rawAccountId);
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      accountId === undefined
        ? undefined
        : { entity_kind: "account", scope_kind: "leaf", id: accountId },
    [accountId],
  );

  if (!entity) {
    const definition = page.status === "ready" ? page.definition : undefined;
    return (
      <PageShell
        header={definition?.header}
        name={definition?.title}
        reserveEyebrow={page.status === "loading"}
        title="Account"
        titleId="account-title"
      >
        <AccountPageError message="The account id in the URL is invalid." />
      </PageShell>
    );
  }

  return (
    <StoredPage
      key={accountId}
      entity={entity}
      fallbackTitle="Account"
      reserveEyebrow
      resource={page}
      skeleton={
        <>
          <AccountHeaderSkeleton />
          <ReferenceDrilldownSkeleton />
        </>
      }
      titleId="account-title"
    />
  );
};
