import { useId, useMemo, useState } from "react";

import {
  type Account,
  type AccountListWidgetConfig,
  apiErrorMessage,
  restructureLedgerAccounts,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { WidgetToolbar } from "@/features/app-shell";
import {
  RestructureDialog,
  type RestructureSubmitInput,
  type RestructureTarget,
} from "@/features/hierarchy";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import { canLaunchEditor } from "@/store";

import { readAccountListFilters } from "./account-list-filters";
import { AccountsSidePanel } from "./accounts-side-panel";
import { AccountsToolbar } from "./accounts-toolbar";
import { AccountsTree } from "./accounts-tree";
import {
  refreshAccountsAfterMutation,
  useAccountsResource,
} from "./use-accounts-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
  readonly tone: "error" | "success";
}

/** The chart of accounts as a page widget: toolbar, tree, editor, restructure dialog and notices. */
export const AccountListWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<AccountListWidgetConfig>) => {
  const controls = useWidgetControls(pageId, widgetId);
  const filters = readAccountListFilters(controls.params, controls, config);
  const { hideZeroBalances, includeHidden, search, typeFilter } = filters;
  const accountsPage = useAccountsResource({
    accountTypes: typeFilter,
    includeHidden,
    q: search,
  });
  const idPrefix = useId();
  const searchInputId = `${idPrefix}search`;
  const [panelMode, setPanelMode] = useState<"create" | "edit" | undefined>();
  const [selectedAccountId, setSelectedAccountId] = useState<
    number | undefined
  >();
  const [openedAccount, setOpenedAccount] = useState<Account | undefined>();
  const [panelOpener, setPanelOpener] = useState<HTMLElement | undefined>();
  const [restructure, setRestructure] = useState<
    RestructureTarget | undefined
  >();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
  const snapshotAccount = accountsPage.snapshot?.accounts.find(
    (account) => account.account_id === selectedAccountId,
  );
  const selectedAccount =
    snapshotAccount ??
    (openedAccount?.account_id === selectedAccountId
      ? openedAccount
      : undefined);
  const currencies = useMemo(
    () => [
      ...new Set([
        ...(accountsPage.snapshot?.accounts.flatMap((account) =>
          account.currency ? [account.currency] : [],
        ) ?? []),
        ...(accountsPage.snapshot?.balances.map(
          (balance) => balance.currency,
        ) ?? []),
        "USD",
      ]),
    ],
    [accountsPage.snapshot],
  );

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (account: Account, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedAccountId(account.account_id);
    setOpenedAccount(account);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
  };

  const openRestructureDialog = (fqn: string, opener: HTMLElement) => {
    setPanelMode(undefined);
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
    setRestructureError(undefined);
    setRestructure({ fqn, opener });
  };

  const closeRestructureDialog = () => {
    setRestructure(undefined);
    setRestructureError(undefined);
  };

  const submitRestructure = async ({
    fromFqn,
    toFqn,
  }: RestructureSubmitInput) => {
    setRestructureError(undefined);
    const result = await restructureLedgerAccounts({
      from_fqn: fromFqn,
      to_fqn: toFqn,
    });

    if (result.data) {
      closeRestructureDialog();
      await refreshAccountsAfterMutation({ bulk: true });
      showNotice(`Moved ${result.data.moved_count} account(s).`);
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Account path could not be moved."),
    );
  };

  const showNotice = (message: string, tone: Notice["tone"] = "success") => {
    const publish = () =>
      setNotice((current) => ({ id: (current?.id ?? 0) + 1, message, tone }));
    if (tone === "error") publish();
    else accountsPage.whenSettled(publish);
  };

  const toolbar = (
    <AccountsToolbar
      config={config}
      filters={filters}
      searchInputId={searchInputId}
      typeInputId={`${idPrefix}type`}
      controls={controls}
    />
  );

  return (
    <WidgetFrame
      title="Accounts"
      add={
        config.read_only
          ? undefined
          : {
              label: "New account",
              onAdd: openCreatePanel,
            }
      }
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      <AccountsTree
        focusIdentity={JSON.stringify(config)}
        whenSettled={accountsPage.whenSettled}
        accounts={accountsPage.snapshot?.accounts}
        balances={accountsPage.snapshot?.balances}
        errorMessage={accountsPage.errorMessage}
        filtered={
          hideZeroBalances || search.trim() !== "" || typeFilter.length > 0
        }
        hideZeroBalances={hideZeroBalances}
        loading={accountsPage.loading}
        groups={accountsPage.snapshot?.groups}
        editor={
          config.read_only
            ? undefined
            : {
                onCreateAccount: openCreatePanel,
                onEditAccount: openEditPanel,
                onNotice: showNotice,
                onRestructurePath: openRestructureDialog,
              }
        }
        onRetry={accountsPage.retry}
      />
      <Toast
        key={notice?.id ?? "empty"}
        className={
          notice?.tone === "error"
            ? "text-destructive"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      {!config.read_only && (
        <AccountsSidePanel
          account={selectedAccount}
          currencies={currencies}
          mode={panelMode ?? "create"}
          open={Boolean(panelMode)}
          onClose={closePanel}
          onNotice={showNotice}
          opener={panelOpener}
        />
      )}
      {!config.read_only && restructure ? (
        <RestructureDialog
          key={restructure.fqn}
          entityLabel="Account path"
          errorMessage={restructureError}
          hint="The whole account subtree moves with this path."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
          target={restructure}
        />
      ) : null}
    </WidgetFrame>
  );
};
