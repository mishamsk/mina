import { useCallback, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";

import {
  apiErrorMessage,
  getCategory,
  type JournalRecord,
  type Transaction,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import { useControlsInHeader, WidgetActions } from "@/features/app-shell";
import {
  accountTransactionsUrl,
  buildLookupMaps,
  captureTransactionEntryLaunchContext,
  normalizeTransactionPageSize,
  parsePositiveInteger,
  readLiveSearchParams,
  refreshLedgerLookups,
  TransactionDetailPanel,
  transactionPageSizeOptions,
  useEntityFilterRequestGuard,
  writeTransactionFiltersToSearchParams,
} from "@/features/ledger";
import { useWidgetUrl } from "@/features/widget-url";
import type { EmptyWidgetConfig, WidgetProps } from "@/models/page-definition";
import { withTransactionFilterEntityScope } from "@/models/transaction-filters";
import { openTransactionEntryLaunch } from "@/store";

import { useAccountDetail } from "./account-detail-context";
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
  readonly setPage: (page: number, size?: number) => void;
}

export const AccountRegisterWidget = ({
  widgetId,
}: WidgetProps<EmptyWidgetConfig>) => {
  const scope = useAccountDetail();
  const [searchParams, setSearchParams] = useSearchParams();
  const url = useWidgetUrl(widgetId);
  const controlsInHeader = useControlsInHeader();
  const page = parsePositiveInteger(
    url.read(searchParams, pageKey, [])[0] ?? null,
    1,
  );
  const pageSize = normalizeTransactionPageSize(
    Number(url.read(searchParams, pageSizeKey, [])[0]),
  );
  const setPage = (page: number, size?: number) => {
    let next = url.write(readLiveSearchParams(), pageKey, [String(page)], []);
    if (size !== undefined)
      next = url.write(next, pageSizeKey, [String(size)], []);
    setSearchParams(next);
  };
  const paging = { detailKey: url.key("transaction"), page, pageSize, setPage };
  if ("prefix" in scope) return <GroupRegister {...scope} {...paging} />;
  const account = scope.header.snapshot?.account;
  const action =
    account && !account.tombstoned_at ? (
      <Button asChild variant="outline">
        <Link to={accountTransactionsUrl(scope.accountId)}>Transactions</Link>
      </Button>
    ) : null;
  const register = <AccountRegister accountId={scope.accountId} {...paging} />;
  if (controlsInHeader) {
    return (
      <>
        <WidgetActions>{action}</WidgetActions>
        {register}
      </>
    );
  }
  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
      {action}
      {register}
    </div>
  );
};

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
  showRegister,
  ...paging
}: RegisterProps & {
  readonly prefix: string;
  readonly showRegister: boolean;
}) => {
  const { page, pageSize } = paging;
  const params = useMemo(
    () => ({
      accountFqnPrefix: prefix,
      limit: pageSize,
      offset: (page - 1) * pageSize,
    }),
    [page, pageSize, prefix],
  );
  const resource = useGroupRegisterResource(params, showRegister);
  if (!showRegister) return null;

  return (
    <Register
      {...paging}
      resource={resource}
      retry={() => void refreshGroupRegisterPage(params)}
    />
  );
};

const Register = ({
  detailKey,
  page,
  pageSize,
  setPage,
  resource,
  retry,
}: RegisterProps & {
  readonly resource: ReturnType<typeof useAccountRegisterResource>;
  readonly retry: () => void;
}) => {
  const scope = useAccountDetail();
  const prefix = "prefix" in scope ? scope.prefix : undefined;
  const setNotice = "accountId" in scope ? scope.setNotice : undefined;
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
        if (setNotice) setNotice({ message, tone: "warning" });
        else setFilterNotice(message);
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
    [
      beginEntityFilterRequest,
      completeEntityFilterRequest,
      navigate,
      setNotice,
    ],
  );
  const openEntry = (
    transaction: Transaction,
    type: "duplicate" | "edit" | "split",
    opener?: HTMLElement,
  ) => {
    openTransactionEntryLaunch(
      { opener, transaction, type },
      captureTransactionEntryLaunchContext(),
    );
  };
  return (
    <div
      className="min-h-0 flex-1"
      data-transaction-detail-restore-target
      data-widget-restore-target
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
      {prefix !== undefined && (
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
      )}
      <Toast
        containerClassName={
          "notice" in scope && scope.notice
            ? "compact-shell:bottom-[calc(7.75rem+env(safe-area-inset-bottom))] bottom-16"
            : undefined
        }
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
          onRestoreFocus={registerDetail.detail.restoreDetailFocus}
          sourceRowKey={registerDetail.detail.sourceRowKey}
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
