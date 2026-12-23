import { Reload } from "pixelarticons/react";
import { useRef, useState } from "react";

import { apiErrorMessage, updateLedgerAccount } from "@/api";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { AccountDisplayLabel } from "@/features/ledger";
import { WidgetFrame } from "@/features/widget-frame";

import { type AccountDetail, useAccountDetail } from "./account-detail-context";
import { AccountGroupSummary } from "./account-group-summary";
import { AccountHeader } from "./account-header";
import { refreshAccountsAfterMutation } from "./use-accounts-resource";

export const AccountHeaderSkeleton = () => (
  <div
    className="bg-card border-2 border-[var(--border-ink)] p-4 shadow-[var(--shadow-pixel)]"
    aria-hidden="true"
  >
    <div className="flex flex-col gap-4 lg:flex-row lg:justify-between">
      <div className="space-y-3">
        <Skeleton className="h-7 w-72 max-w-full" />
        <Skeleton className="h-5 w-52 max-w-full" />
      </div>
      <div className="grid gap-3 sm:grid-cols-2 lg:min-w-[28rem]">
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
      </div>
    </div>
  </div>
);

export const AccountPageError = ({
  message,
  onRetry,
}: {
  readonly onRetry?: () => void;
  readonly message: string;
}) => (
  <div
    className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
    role="alert"
  >
    <p className="text-destructive font-semibold">
      Account could not be loaded.
    </p>
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">API error</summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {message}
      </pre>
    </details>
    {onRetry ? (
      <Button
        type="button"
        variant="outline"
        className="mt-4"
        onClick={onRetry}
      >
        <Reload aria-hidden="true" />
        Retry
      </Button>
    ) : null}
  </div>
);

export const AccountSummaryWidget = () => {
  const scope = useAccountDetail();
  return "prefix" in scope ? (
    <AccountGroupSummary prefix={scope.prefix} />
  ) : (
    <AccountSummary {...scope} />
  );
};

const AccountSummary = ({
  header,
  setNotice: setToggleNotice,
}: Extract<AccountDetail, { accountId: number }>) => {
  const [favoriteTogglePending, setFavoriteTogglePending] = useState(false);
  const favoriteTogglePendingRef = useRef(false);

  const account = header.snapshot?.account;
  const toggleAccountFeatured = async () => {
    if (!account || favoriteTogglePendingRef.current) {
      return;
    }
    favoriteTogglePendingRef.current = true;
    setFavoriteTogglePending(true);
    setToggleNotice(undefined);
    try {
      const result = await updateLedgerAccount(account.account_id, {
        is_featured: !account.is_featured,
      });
      if (!result.data) {
        setToggleNotice({
          message: apiErrorMessage(
            result.error,
            "Featured state was not saved.",
          ),
          tone: "error",
        });
        return;
      }
      await refreshAccountsAfterMutation({
        account: result.data,
        preserveAccountHeader: true,
      });
      setToggleNotice({
        message: result.data.is_featured
          ? "Account featured."
          : "Account unfeatured.",
        tone: "success",
      });
    } finally {
      favoriteTogglePendingRef.current = false;
      setFavoriteTogglePending(false);
    }
  };

  if (!header.loading && !header.errorMessage && !header.snapshot) return null;
  const shown =
    header.snapshot && !account?.tombstoned_at ? header.snapshot : undefined;
  // The account's label is the summary's heading, drawn inside its card.
  return (
    <WidgetFrame
      title="Account summary"
      heading={
        shown ? (
          <AccountDisplayLabel
            account={shown.account}
            className="text-lg font-semibold sm:text-xl"
          />
        ) : null
      }
      className="roomy-shell:-m-1 roomy-shell:max-h-[calc(40svh-1rem)] roomy-shell:shrink-0 roomy-shell:overflow-auto roomy-shell:p-1 roomy-shell:focus-visible:outline-offset-[-2px] grid auto-rows-max gap-6"
      tabIndex={0}
    >
      {(heading) => (
        <>
          {header.loading && !header.snapshot ? (
            <AccountHeaderSkeleton />
          ) : null}
          {header.errorMessage ? (
            <AccountPageError
              message={header.errorMessage}
              onRetry={header.retry}
            />
          ) : null}
          {account?.tombstoned_at ? (
            <AccountPageError message="This account has been deleted." />
          ) : null}
          {shown ? (
            <AccountHeader
              account={shown.account}
              balances={shown.balances}
              creditLimitHistory={shown.creditLimitHistory}
              featuredTogglePending={favoriteTogglePending}
              heading={heading}
              onToggleFeatured={() => {
                void toggleAccountFeatured();
              }}
            />
          ) : null}
        </>
      )}
    </WidgetFrame>
  );
};
