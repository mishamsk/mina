import { Plus } from "pixelarticons/react";
import { useContext, useId, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useSearchParams } from "react-router";

import {
  type Account,
  apiErrorMessage,
  restructureLedgerAccounts,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { PageHeaderSlotsContext } from "@/features/app-shell";
import {
  RestructureDialog,
  type RestructureSubmitInput,
} from "@/features/hierarchy";
import { PrimaryWidgetContext, useWidgetUrl } from "@/features/widget-url";
import type {
  AccountListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import { widgetStateKey } from "@/store";

import { readAccountListFilters } from "./account-list-filters";
import { AccountsSidePanel } from "./accounts-side-panel";
import { AccountsToolbar } from "./accounts-toolbar";
import { AccountsTree } from "./accounts-tree";
import {
  refreshAccountsAfterMutation,
  refreshAccountsPage,
  useAccountsResource,
} from "./use-accounts-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
}

/**
 * The chart of accounts as a page widget: toolbar, tree, editor, restructure
 * dialog and notices. As the page's primary widget it renders its New account
 * action and toolbar into the route's header slots when offered, otherwise
 * inline in its own block.
 */
export const AccountListWidget = ({
  config,
  pageId,
  widgetId,
}: WidgetProps<AccountListWidgetConfig>) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const widgetUrl = useWidgetUrl(widgetId);
  const offeredHeaderSlots = useContext(PageHeaderSlotsContext);
  // Only the primary widget on a page that offers slots renders into the header; a slot still null waits for its first commit.
  const headerSlots =
    useContext(PrimaryWidgetContext) === widgetId
      ? offeredHeaderSlots
      : undefined;
  const filters = readAccountListFilters(searchParams, widgetUrl, config);
  const { hideZeroBalances, includeHidden, search, typeFilter } = filters;
  const chartConsumer = widgetStateKey(pageId, widgetId);
  const accountsPage = useAccountsResource(chartConsumer, {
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
  const [restructurePath, setRestructurePath] = useState<string | undefined>();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
  const createAccountButtonRef = useRef<HTMLButtonElement | null>(null);
  const panelOpenerRef = useRef<HTMLElement | null>(null);
  const restructureOpenerRef = useRef<HTMLElement | null>(null);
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

  const restorePanelOpenerFocus = () => {
    const opener = panelOpenerRef.current;
    panelOpenerRef.current = null;
    const target = opener?.isConnected
      ? opener
      : createAccountButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        target.focus({ preventScroll: true });
      });
    }
  };

  const openCreatePanel = (opener: HTMLElement) => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (account: Account, opener: HTMLElement) => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedAccountId(account.account_id);
    setOpenedAccount(account);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
    restorePanelOpenerFocus();
  };

  const openRestructureDialog = (fqn: string, opener: HTMLElement) => {
    setPanelMode(undefined);
    setSelectedAccountId(undefined);
    setOpenedAccount(undefined);
    panelOpenerRef.current = null;
    restructureOpenerRef.current = opener;
    setRestructureError(undefined);
    setRestructurePath(fqn);
  };

  const restoreRestructureOpenerFocus = () => {
    const opener = restructureOpenerRef.current;
    restructureOpenerRef.current = null;
    if (opener?.isConnected) {
      window.requestAnimationFrame(() => {
        focusWithoutTooltip(opener, { preventScroll: true });
      });
    }
  };

  const closeRestructureDialog = () => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restoreRestructureOpenerFocus();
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

  const showNotice = (message: string) => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
    }));
  };

  const newAccountAction = (
    <Button
      ref={createAccountButtonRef}
      type="button"
      onClick={(event) => {
        openCreatePanel(event.currentTarget);
      }}
    >
      <Plus aria-hidden="true" />
      New account
    </Button>
  );
  const toolbar = (
    <AccountsToolbar
      config={config}
      filters={filters}
      searchInputId={searchInputId}
      setSearchParams={setSearchParams}
      typeInputId={`${idPrefix}type`}
      widgetUrl={widgetUrl}
    />
  );

  return (
    <>
      {headerSlots ? (
        <>
          {headerSlots.actions
            ? createPortal(newAccountAction, headerSlots.actions)
            : null}
          {headerSlots.toolbar
            ? createPortal(toolbar, headerSlots.toolbar)
            : null}
        </>
      ) : (
        <div className="flex flex-wrap items-end justify-between gap-3">
          {toolbar}
          {newAccountAction}
        </div>
      )}

      <div className="min-h-0 flex-1">
        <AccountsTree
          accounts={accountsPage.snapshot?.accounts}
          balances={accountsPage.snapshot?.balances}
          errorMessage={accountsPage.errorMessage}
          filtered={
            hideZeroBalances || search.trim() !== "" || typeFilter.length > 0
          }
          hideZeroBalances={hideZeroBalances}
          loading={accountsPage.loading}
          groups={accountsPage.snapshot?.groups}
          onCreateAccount={openCreatePanel}
          onEditAccount={openEditPanel}
          onNotice={showNotice}
          onRestructurePath={openRestructureDialog}
          onRetry={() => {
            void refreshAccountsPage(chartConsumer);
          }}
          searchInputId={searchInputId}
        />
      </div>
      <Toast
        key={notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      <AccountsSidePanel
        account={selectedAccount}
        currencies={currencies}
        mode={panelMode ?? "create"}
        open={Boolean(panelMode)}
        onClose={closePanel}
        onNotice={showNotice}
      />
      {restructurePath ? (
        <RestructureDialog
          key={restructurePath}
          entityLabel="Account path"
          errorMessage={restructureError}
          fromFqn={restructurePath}
          hint="The whole account subtree moves with this path."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
        />
      ) : null}
    </>
  );
};
