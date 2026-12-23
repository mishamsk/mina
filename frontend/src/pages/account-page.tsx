import { useState } from "react";
import { useParams } from "react-router";

import { fixedPageClassName } from "@/components/reference-table-frame";
import { Toast, toastDurationMs } from "@/components/toast";
import {
  AccountDetailContext,
  AccountHeaderSkeleton,
  AccountPageError,
  type ToggleNotice,
  useAccountHeaderResource,
} from "@/features/accounts";
import { PageHeader, pageHeaderProps } from "@/features/app-shell";
import { AccountDisplayLabel } from "@/features/ledger";
import {
  type PageResource,
  usePageDefinition,
} from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

const parsePositiveInteger = (
  value: string | undefined,
): number | undefined => {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
};

const AccountPageContent = ({
  accountId,
  page,
}: {
  readonly accountId: number;
  readonly page: PageResource;
}) => {
  const definition = page.status === "ready" ? page.definition : undefined;
  const header = useAccountHeaderResource(accountId);
  const account = header.snapshot?.account;
  const [toggleNotice, setToggleNotice] = useState<ToggleNotice | undefined>();

  return (
    <section className={screenPageClassName} aria-labelledby="account-title">
      <PageHeader
        {...pageHeaderProps(definition?.header, definition?.title)}
        reserveEyebrow={page.status === "loading"}
        scopeId={accountId}
        title={
          account && (!definition || definition.header?.entity_title) ? (
            <AccountDisplayLabel
              account={account}
              className="text-2xl font-bold text-[var(--frame-foreground)]"
              focusable={false}
            />
          ) : (
            (definition?.title ?? "Account")
          )
        }
        titleClassName="normal-case!"
        titleId="account-title"
      />

      <AccountDetailContext
        value={{
          accountId,
          header,
          notice: toggleNotice,
          setNotice: setToggleNotice,
        }}
      >
        <StoredPageWidgets
          resource={page}
          skeleton={
            <>
              <AccountHeaderSkeleton />
              <ReferenceDrilldownSkeleton />
            </>
          }
        />
      </AccountDetailContext>
      <Toast
        key={
          toggleNotice
            ? `${toggleNotice.tone}:${toggleNotice.message}`
            : "empty"
        }
        className={
          toggleNotice?.tone === "error"
            ? "text-destructive"
            : toggleNotice?.tone === "warning"
              ? "text-[var(--color-class-adjustment-ink)]"
              : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={toggleNotice?.message}
        onDismiss={() => {
          setToggleNotice(undefined);
        }}
      />
    </section>
  );
};

export const AccountPage = () => {
  const page = usePageDefinition("account");
  const { accountId: rawAccountId } = useParams();
  const accountId = parsePositiveInteger(rawAccountId);

  if (!accountId) {
    return (
      <section className={fixedPageClassName}>
        <PageHeader
          title="Account"
          {...pageHeaderProps(
            page.status === "ready" ? page.definition.header : undefined,
            page.status === "ready" ? page.definition.title : undefined,
          )}
          reserveEyebrow={page.status === "loading"}
        />
        <AccountPageError message="The account id in the URL is invalid." />
      </section>
    );
  }

  return (
    <AccountPageContent key={accountId} accountId={accountId} page={page} />
  );
};
