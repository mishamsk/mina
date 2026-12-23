import { useState } from "react";
import { useParams } from "react-router";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { Toast, toastDurationMs } from "@/components/toast";
import {
  AccountDetailContext,
  AccountHeaderSkeleton,
  AccountPageError,
  type ToggleNotice,
  useAccountHeaderResource,
} from "@/features/accounts";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { AccountDisplayLabel } from "@/features/ledger";
import {
  type PageResource,
  usePageDefinition,
} from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { PageHeaderAction } from "./page-header-action";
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
  const [actions, setActions] = useState<HTMLDivElement | null>(null);
  const [toggleNotice, setToggleNotice] = useState<ToggleNotice | undefined>();

  return (
    <section className={screenPageClassName} aria-labelledby="account-title">
      <PageHeader
        actions={
          definition?.header?.action ||
          (account && !account.tombstoned_at && definition?.primary_widget) ? (
            <>
              {definition?.header?.action ? (
                <PageHeaderAction action={definition.header.action} />
              ) : null}
              {account &&
              !account.tombstoned_at &&
              definition?.primary_widget ? (
                <div
                  className="contents"
                  data-widget-slot-for={definition.primary_widget}
                  ref={setActions}
                />
              ) : null}
            </>
          ) : undefined
        }
        title={
          account ? (
            <AccountDisplayLabel
              account={account}
              className="text-2xl font-bold text-[var(--frame-foreground)]"
              focusable={false}
            />
          ) : (
            "Account"
          )
        }
        titleClassName="normal-case!"
        titleId="account-title"
        eyebrow="Register"
        help={
          <PageHelp label="Account help">
            Account registers show the account's records with signed amounts,
            running balances, and the containing transaction one action away.
          </PageHelp>
        }
      />

      <AccountDetailContext
        value={{
          accountId,
          header,
          notice: toggleNotice,
          setNotice: setToggleNotice,
        }}
      >
        <PageHeaderSlotsContext
          value={
            definition?.primary_widget ? { actions, toolbar: null } : undefined
          }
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
        </PageHeaderSlotsContext>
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
        <PageHeader title="Account" eyebrow="Register" />
        <AccountPageError message="The account id in the URL is invalid." />
      </section>
    );
  }

  return (
    <AccountPageContent key={accountId} accountId={accountId} page={page} />
  );
};
