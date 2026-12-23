import { useEffect, useState } from "react";
import { type Location, useParams, useSearchParams } from "react-router";

import { apiErrorMessage, getMember, type Member } from "@/api";
import { PageHelp } from "@/components/page-help";
import { PageHeader } from "@/features/app-shell";
import { MemberScopeContext } from "@/features/ledger";
import {
  ReferenceDrilldownError,
  ReferenceDrilldownNotFound,
  ReferenceDrilldownSkeleton,
} from "@/features/reference";

import { PageHeaderAction } from "./page-header-action";
import {
  screenPageClassName,
  StoredPageWidgets,
  useBrowserPageDefinition,
} from "./stored-page-widgets";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

interface MemberLoadState {
  readonly errorMessage?: string;
  readonly member?: Member;
  readonly visit?: Location;
  readonly notFound?: boolean;
}

export const MemberPage = () => {
  const { memberId } = useParams();
  return (
    <MemberDetail key={memberId} memberId={parsePositiveInteger(memberId)} />
  );
};

const MemberDetail = ({
  memberId,
}: {
  readonly memberId: number | undefined;
}) => {
  const [searchParams] = useSearchParams();
  const { page, visit } = useBrowserPageDefinition("member", searchParams);
  const [retryToken, setRetryToken] = useState(0);
  const [current, setCurrent] = useState<MemberLoadState>();

  const memberReady = Boolean(
    current?.member && (!visit || current.visit === visit),
  );
  useEffect(() => {
    if (!memberId || memberReady) return;
    const controller = new AbortController();
    void getMember({
      path: { member_id: memberId },
      signal: controller.signal,
    }).then((result) => {
      if (controller.signal.aborted) return;
      if (result.data) {
        setCurrent({ member: result.data, visit });
      } else if (result.response?.status === 404) {
        setCurrent({ notFound: true });
      } else {
        setCurrent({
          errorMessage: apiErrorMessage(result.error),
        });
      }
    });
    return () => {
      controller.abort();
    };
  }, [memberId, memberReady, retryToken, visit]);

  const member = current?.member;
  const action =
    page.status === "ready" ? page.definition.header?.action : undefined;
  return (
    <section className={screenPageClassName} aria-labelledby="member-title">
      <PageHeader
        actions={action ? <PageHeaderAction action={action} /> : undefined}
        title={member?.name ?? "Member"}
        titleId="member-title"
        titleClassName="normal-case"
        eyebrow="Reference drill-down"
        help={
          <PageHelp label="Member help">
            Member pages show transactions attributed to that household member.
          </PageHelp>
        }
      />

      {memberId && !current ? <ReferenceDrilldownSkeleton /> : null}
      {current?.errorMessage ? (
        <ReferenceDrilldownError
          message={current.errorMessage}
          title="Member could not be loaded."
          onRetry={() => {
            setRetryToken((value) => value + 1);
          }}
        />
      ) : null}
      {!memberId || current?.notFound ? (
        <ReferenceDrilldownNotFound
          backHref="/members"
          backLabel="Back to members"
          entityKindLabel="Member"
        />
      ) : null}
      {member ? (
        <MemberScopeContext value={member}>
          <StoredPageWidgets
            resource={
              page.status === "ready" && !memberReady
                ? { ...page, pendingFreshRead: true }
                : page
            }
            skeleton={<ReferenceDrilldownSkeleton />}
          />
        </MemberScopeContext>
      ) : null}
    </section>
  );
};
