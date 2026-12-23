import { useSearchParams } from "react-router";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import {
  AccountDetailContext,
  GroupSubtotalsSkeleton,
} from "@/features/accounts";
import { PageHeader } from "@/features/app-shell";
import { FqnPath } from "@/features/ledger";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { PageHeaderAction } from "./page-header-action";
import { screenPageClassName, StoredPageWidgets } from "./stored-page-widgets";

const AccountGroupPageError = ({ message }: { readonly message: string }) => (
  <section className={fixedPageClassName}>
    <PageHeader title="Account group" eyebrow="Group register" />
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
    return <AccountGroupPageError message="The group prefix is missing." />;
  }

  return (
    <section
      className={screenPageClassName}
      aria-labelledby="account-group-title"
    >
      <PageHeader
        actions={
          page.status === "ready" && page.definition.header?.action ? (
            <PageHeaderAction action={page.definition.header.action} />
          ) : undefined
        }
        title={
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
        }
        titleId="account-group-title"
        titleClassName="normal-case"
        eyebrow="Group register"
        help={
          <PageHelp label="Group help">
            Group registers show records for every account under this FQN
            prefix, including balance and flow accounts. Subtotals show each
            account separately.
          </PageHelp>
        }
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
