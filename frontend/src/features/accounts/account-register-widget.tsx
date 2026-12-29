import { useCallback, useMemo, useState } from "react";
import { useNavigate, useSearchParams } from "react-router";

import {
  type AccountRegisterWidgetConfig,
  apiErrorMessage,
  getCategory,
  type JournalRecord,
  type Transaction,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import {
  AccountDisplayLabel,
  buildLookupMaps,
  captureTransactionEntryLaunchContext,
  FqnPath,
  normalizeTransactionPageSize,
  parsePositiveInteger,
  refreshLedgerLookups,
  TransactionDetailPanel,
  transactionPageSizeOptions,
  useEntityFilterRequestGuard,
  useLedgerLookupsResource,
  writeTransactionFiltersToSearchParams,
} from "@/features/ledger";
import { useEntryRows } from "@/features/ledger/entry-launch-context";
import {
  isMissingScope,
  MissingScopeNotice,
  useBoundScope,
} from "@/features/page-scope";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls, useWidgetUrl } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import { withTransactionFilterEntityScope } from "@/models/transaction-filters";
import { openTransactionEntryLaunch } from "@/store";

import { AccountRegisterTable } from "./account-register-table";
import {
  refreshAccountRegisterPage,
  refreshGroupRegisterPage,
  useAccountRegisterResource,
  useGroupRegisterResource,
} from "./use-account-register-resource";
import { useAccountRegisterTransactionDetail } from "./use-account-register-transaction-detail";

interface RegisterProps {
  readonly detailKey: string;
  readonly page: number;
  readonly pageSize: number;
  /** Detail offers no write. */
  readonly readOnly: boolean;
  readonly setPage: (page: number, size?: number) => void;
}

/**
 * The `account_register` kind: the single-account register for an Account leaf, the group register for an Account
 * group, each titled by its account's label or group path and keyed by its entity so another account or prefix starts
 * fresh.
 */
export const AccountRegisterWidget = ({
  config,
  pageRead,
  scope,
  widgetId,
}: WidgetProps<AccountRegisterWidgetConfig>) => {
  const resolved = useBoundScope(scope);
  const lookups = useLedgerLookupsResource();
  const controls = useWidgetControls(pageRead, widgetId, resolved);
  const page = parsePositiveInteger(
    controls.read(controls.params, pageKey, [])[0] ?? null,
    1,
  );
  const pageSize = normalizeTransactionPageSize(
    Number(controls.read(controls.params, pageSizeKey, [])[0]),
  );
  const setPage = (page: number, size?: number) => {
    let next = controls.write(
      controls.currentParams(),
      pageKey,
      [String(page)],
      [],
    );
    if (size !== undefined)
      next = controls.write(next, pageSizeKey, [String(size)], []);
    controls.setParams(next);
  };
  const register = {
    detailKey: useWidgetUrl(widgetId).key("transaction"),
    page,
    pageSize,
    readOnly: config.read_only === true,
    setPage,
  };
  if (isMissingScope(resolved)) return <MissingScopeNotice scope={resolved} />;
  if (resolved?.entity_kind !== "account") return null;
  if (resolved.scope_kind === "group")
    return (
      <WidgetFrame
        title={resolved.path}
        heading={
          <FqnPath
            value={resolved.path}
            collapseAncestors={false}
            ancestorClassName="text-[var(--frame-muted)]"
            className="normal-case"
            leafClassName="text-[var(--frame-foreground)]"
          />
        }
        className={frameClassName}
      >
        <GroupRegister
          key={resolved.path}
          prefix={resolved.path}
          {...register}
        />
      </WidgetFrame>
    );
  const account = lookups.snapshot?.accounts.find(
    (candidate) => candidate.account_id === resolved.id,
  );
  return (
    <WidgetFrame
      title={account?.display_label ?? "Register"}
      heading={
        account ? (
          <AccountDisplayLabel
            account={account}
            className="font-bold text-[var(--frame-foreground)] normal-case"
            focusable={false}
          />
        ) : undefined
      }
      className={frameClassName}
    >
      <AccountRegister
        key={resolved.id}
        accountId={resolved.id}
        {...register}
      />
    </WidgetFrame>
  );
};

const frameClassName =
  "flex min-h-0 min-w-0 flex-1 flex-col gap-3 [&_h2]:min-w-0";

const AccountRegister = ({
  accountId,
  ...paging
}: RegisterProps & { readonly accountId: number }) => {
  const { page, pageSize } = paging;
  const params = useMemo(
    () => ({
      accountId,
      includeRunningBalance: true,
      limit: pageSize,
      offset: (page - 1) * pageSize,
    }),
    [accountId, page, pageSize],
  );
  const resource = useAccountRegisterResource(params);
  return (
    <Register
      {...paging}
      resource={resource}
      retry={() => void refreshAccountRegisterPage(params)}
    />
  );
};

const GroupRegister = ({
  prefix,
  ...paging
}: RegisterProps & { readonly prefix: string }) => {
  const { page, pageSize } = paging;
  const params = useMemo(
    () => ({
      accountFqnPrefix: prefix,
      limit: pageSize,
      offset: (page - 1) * pageSize,
    }),
    [page, pageSize, prefix],
  );
  const resource = useGroupRegisterResource(params);
  return (
    <Register
      {...paging}
      prefix={prefix}
      resource={resource}
      retry={() => void refreshGroupRegisterPage(params)}
    />
  );
};

/** One register instance with its own filter warning, detail notice and detail panel. */
const Register = ({
  detailKey,
  page,
  pageSize,
  prefix,
  readOnly,
  setPage,
  resource,
  retry,
}: RegisterProps & {
  /** The group's path; a single-account register has none. */
  readonly prefix?: string;
  readonly resource: ReturnType<typeof useAccountRegisterResource>;
  readonly retry: () => void;
}) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [filterNotice, setFilterNotice] = useState<string>();
  const { beginEntityFilterRequest, completeEntityFilterRequest } =
    useEntityFilterRequestGuard();

  const registerDetail = useAccountRegisterTransactionDetail({
    detailKey,
    lookupsLoaded: Boolean(
      resource.lookups.snapshot || resource.lookups.errorMessage,
    ),
    searchParams,
    setSearchParams,
    transactions: resource.transactions,
  });
  const maps = useMemo(
    () => buildLookupMaps(resource.lookups.snapshot),
    [resource.lookups.snapshot],
  );
  const registerSnapshot = resource.register.displayedSnapshot;
  useEntryRows(
    resource.register.errorMessage ? undefined : registerSnapshot?.records,
  );
  const pageCount =
    registerSnapshot?.totalCount === undefined
      ? 1
      : Math.max(1, Math.ceil(registerSnapshot.totalCount / pageSize));
  const openRecordDetail = (record: JournalRecord, opener: HTMLElement) => {
    registerDetail.detail.openTransactionDetail(record.transaction_id, opener, {
      toggle: false,
    });
  };
  const openTransactionsEntityFilter = useCallback(
    async (categoryId: number) => {
      const controller = beginEntityFilterRequest();
      const response = await getCategory({
        path: { category_id: categoryId },
        signal: controller.signal,
      });
      if (!completeEntityFilterRequest(controller)) {
        return;
      }
      if (!response.data?.fqn) {
        const message = apiErrorMessage(
          response.error,
          "The category could not be loaded for filtering.",
        );
        setFilterNotice(message);
        return;
      }
      const filters = withTransactionFilterEntityScope(
        { classes: [] },
        "category",
        response.data.fqn,
        false,
      );
      const next = writeTransactionFiltersToSearchParams(
        new URLSearchParams(),
        filters,
        { resetPage: false },
      );
      void navigate(`/transactions?${next.toString()}`);
    },
    [beginEntityFilterRequest, completeEntityFilterRequest, navigate],
  );
  const openEntry = (
    transaction: Transaction,
    type: "duplicate" | "edit" | "split",
    opener: HTMLElement,
  ) => {
    openTransactionEntryLaunch(
      opener,
      { transaction, type },
      captureTransactionEntryLaunchContext(),
    );
  };
  return (
    <div
      className="flex min-h-0 flex-1 flex-col"
      data-transaction-detail-restore-target
      tabIndex={-1}
    >
      <AccountRegisterTable
        entryIdentity={prefix}
        errorMessage={resource.register.errorMessage}
        loading={resource.register.loading}
        lookupErrorMessage={resource.lookups.errorMessage}
        lookupsLoaded={Boolean(resource.lookups.snapshot)}
        maps={maps}
        onNextPage={() => setPage(Math.min(page + 1, pageCount))}
        onOpenRecord={openRecordDetail}
        onPageSizeChange={(size) => setPage(1, size)}
        onPreviousPage={() => setPage(Math.max(1, page - 1))}
        onRetry={retry}
        onRetryLookups={() => {
          void refreshLedgerLookups();
        }}
        page={page}
        pageSize={pageSize}
        pageSizeOptions={transactionPageSizeOptions}
        records={registerSnapshot?.records}
        selectedTransactionId={registerDetail.detail.selectedTransactionId}
        showAccount={prefix !== undefined}
        showRunningBalance={prefix === undefined}
        totalCount={registerSnapshot?.totalCount}
      />
      <Toast
        key={filterNotice ?? "empty-filter-notice"}
        className="text-[var(--color-class-adjustment-ink)]"
        containerClassName={
          registerDetail.notice
            ? "compact-shell:bottom-[calc(7.75rem+env(safe-area-inset-bottom))] bottom-16"
            : undefined
        }
        durationMs={toastDurationMs}
        message={filterNotice}
        onDismiss={() => {
          setFilterNotice(undefined);
        }}
      />
      <Toast
        key={registerDetail.notice?.id ?? "empty"}
        className="text-[var(--color-money-in)]"
        durationMs={toastDurationMs}
        message={registerDetail.notice?.message}
        onDismiss={registerDetail.dismissNotice}
      />
      {registerDetail.detail.selectedTransactionId ? (
        <TransactionDetailPanel
          autoFocusOnTransactionChange={
            registerDetail.detail.autoFocusOnTransactionChange
          }
          errorMessage={registerDetail.detail.errorMessage}
          loading={registerDetail.detail.loading}
          lookups={resource.lookups.snapshot}
          onChangeLifecycle={registerDetail.changeTransactionLifecycle}
          onClose={registerDetail.detail.closeTransactionDetail}
          onConfirmExpected={registerDetail.confirmExpectedTransaction}
          onDelete={registerDetail.deleteTransaction}
          onDismissExpected={registerDetail.dismissExpectedTransaction}
          onDuplicate={(transaction, opener) => {
            openEntry(transaction, "duplicate", opener);
          }}
          onEdit={(transaction, opener) => {
            openEntry(transaction, "edit", opener);
          }}
          onFilterCategory={(categoryId) => {
            void openTransactionsEntityFilter(categoryId);
          }}
          onPost={registerDetail.postTransaction}
          readOnly={readOnly}
          onRestoreFocus={registerDetail.detail.restoreDetailFocus}
          sourceRow={registerDetail.detail.sourceRow}
          onSplit={(transaction, opener) => {
            openEntry(transaction, "split", opener);
          }}
          transaction={registerDetail.detail.transaction}
          transactionId={registerDetail.detail.selectedTransactionId}
        />
      ) : null}
    </div>
  );
};
const pageKey = "page";
const pageSizeKey = "pageSize";
export const registerParamNames = [pageKey, pageSizeKey];
