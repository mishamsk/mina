import { useMemo } from "react";
import { useParams, useSearchParams } from "react-router";

import { pageHeaderProps } from "@/features/app-shell";
import {
  ReferenceDrilldownNotFound,
  ReferenceDrilldownSkeleton,
} from "@/features/reference";
import type { ResolvedScope } from "@/models/page-definition";

import { PageShell, StoredPage } from "./page-shell";
import { useBrowserPageDefinition } from "./stored-page-widgets";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

export const MemberPage = () => {
  const { memberId } = useParams();
  return (
    <MemberDetail key={memberId} memberId={parsePositiveInteger(memberId)} />
  );
};

/** One Member's visit: its page definition bound to the address's Member, or the invalid-address message. */
const MemberDetail = ({
  memberId,
}: {
  readonly memberId: number | undefined;
}) => {
  const [searchParams] = useSearchParams();
  const page = useBrowserPageDefinition("member", searchParams);
  const entity = useMemo<ResolvedScope | undefined>(
    () =>
      memberId === undefined
        ? undefined
        : { entity_kind: "member", scope_kind: "leaf", id: memberId },
    [memberId],
  );

  if (!entity) {
    return (
      <PageShell
        {...pageHeaderProps(page)}
        reserveEyebrow={page.status === "loading"}
        title="Member"
        titleId="member-title"
      >
        <ReferenceDrilldownNotFound
          backHref="/members"
          backLabel="Back to members"
          entityKindLabel="Member"
        />
      </PageShell>
    );
  }

  return (
    <StoredPage
      entity={entity}
      fallbackTitle="Member"
      reserveEyebrow
      resource={page}
      skeleton={<ReferenceDrilldownSkeleton />}
      titleId="member-title"
    />
  );
};
