import { useSearchParams } from "react-router";

import { fixedPageClassName } from "@/components/reference-table-frame";
import {
  AccountDetailContext,
  GroupSubtotalsSkeleton,
} from "@/features/accounts";
import { PageHeader, pageHeaderProps } from "@/features/app-shell";
import { FqnPath } from "@/features/ledger";
import {
  type PageResource,
  usePageDefinition,
} from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

const AccountGroupPageError = ({
  message,
  page,
}: {
  readonly message: string;
  readonly page: PageResource;
}) => (
  <section className={fixedPageClassName}>
    <PageHeader
      title="Account group"
      {...pageHeaderProps(
        page.status === "ready" ? page.definition.header : undefined,
        page.status === "ready" ? page.definition.title : undefined,
      )}
      reserveEyebrow={page.status === "loading"}
    />
    <div
      className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
      role="alert"
    >
      <p className="text-destructive font-semibold">{message}</p>
    </div>
  </section>
);

export const AccountGroupPage = () => {
  const page = usePageDefinition("account_group");
  const [searchParams] = useSearchParams();
  const prefix = searchParams.get("prefix")?.trim() ?? "";

  if (!prefix) {
    return (
      <AccountGroupPageError
        message="The group prefix is missing."
        page={page}
      />
    );
  }

  const definition = page.status === "ready" ? page.definition : undefined;
  return (
    <section
      className={screenPageClassName}
      aria-labelledby="account-group-title"
    >
      <PageHeader
        {...pageHeaderProps(definition?.header, definition?.title)}
        reserveEyebrow={page.status === "loading"}
        title={
          definition && !definition.header?.entity_title ? (
            definition.title
          ) : (
            <FqnPath
              value={prefix}
              ancestorClassName="text-[var(--frame-muted)]"
              className="text-2xl"
              collapseAncestors={false}
              leafClassName={
                prefix.includes(":")
                  ? "max-w-[calc(100%-2ch)] shrink-0 text-[var(--frame-foreground)]"
                  : "text-[var(--frame-foreground)]"
              }
            />
          )
        }
        titleId="account-group-title"
        titleClassName="normal-case"
      />

      <AccountDetailContext value={{ prefix }}>
        <StoredPageWidgets
          resource={page}
          skeleton={
            <>
              <GroupSubtotalsSkeleton />
              <ReferenceDrilldownSkeleton />
            </>
          }
        />
      </AccountDetailContext>
    </section>
  );
};
