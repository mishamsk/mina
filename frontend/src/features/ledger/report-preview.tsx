import { Plus } from "pixelarticons/react";
import {
  type ComponentProps,
  type ReactNode,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { useNavigate, useSearchParams } from "react-router";

import {
  type Account,
  apiErrorMessage,
  getCategory,
  getMember,
  getTag,
  type Transaction,
} from "@/api";
import { ErrorState } from "@/components/error-state";
import { MobileTableControls } from "@/components/mobile-table-controls";
import { Toast, toastDurationMs } from "@/components/toast";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import { usePageNames, useVariableFailure } from "@/features/page-names";
import { NamesControlsContext } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import {
  addRequiredInitiatedRange,
  addRequiredTransactionFilterMembership,
  filterReadsNames,
  type InitiatedRange,
  transactionFilterRows,
  type TransactionFilters,
} from "@/models/transaction-filters";
import type { LedgerLookupsSnapshot } from "@/store";

import { AccountDisplayLabel } from "./account-display-label";
import { useEntryRows } from "./entry-launch-context";
import { formatInitiatedDate, transactionClassLabel } from "./format";
import { useKnownEntity } from "./known-entity";
import {
  type EmptyTransactions,
  TransactionBrowser,
} from "./transaction-browser";
import { TransactionDetailPanel } from "./transaction-detail-panel";
import { writeTransactionFiltersToSearchParams } from "./transaction-page-position";
import { useEntityFilterRequestGuard } from "./use-entity-filter-request-guard";
import { useFilterPresentation } from "./use-filter-presentation";
import { useTransactionDetail } from "./use-transaction-detail";
import {
  transactionListRequest,
  useTransactionListResource,
} from "./use-transaction-list-resource";
import type { TransactionListActions } from "./use-transaction-list-url";
import {
  refreshLedgerLookups,
  useLedgerLookupsResource,
} from "./use-transactions-resource";

export const previewDestination = (filters: TransactionFilters) =>
  `/transactions?${writeTransactionFiltersToSearchParams(new URLSearchParams(), filters)}`;

/** Only a paged table with a filter bar can accept a chip in place. */
export const useTransactionChips = (
  destination: TransactionFilters,
  warn: (message: string) => void,
  list?: {
    filters: TransactionFilters;
    actions: TransactionListActions;
    range?: InitiatedRange;
  },
) => {
  const local = useContext(NamesControlsContext) ? list : undefined;
  const navigate = useNavigate();

  const {
    beginEntityFilterRequest,
    cancelEntityFilterRequests,
    completeEntityFilterRequest,
  } = useEntityFilterRequestGuard();
  const activate = async (
    kind: "category" | "member" | "tag",
    id: number,
  ): Promise<void> => {
    if (list && !list.actions.canChange()) return;
    if (!local) cancelEntityFilterRequests();
    const controller = beginEntityFilterRequest();
    let error: unknown;
    let value: string | undefined;
    if (kind === "category") {
      const response = await getCategory({
        path: { category_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.fqn;
    } else if (kind === "tag") {
      const response = await getTag({
        path: { tag_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.fqn;
    } else {
      const response = await getMember({
        path: { member_id: id },
        signal: controller.signal,
      });
      error = response.error;
      value = response.data?.name;
    }
    if (!completeEntityFilterRequest(controller)) {
      return;
    }
    if (!value) {
      warn(
        apiErrorMessage(
          error,
          `The ${kind} could not be loaded for filtering.`,
        ),
      );
      return;
    }
    if (local) return local.actions.addEntity(kind, value);
    const filters = addRequiredTransactionFilterMembership(
      destination,
      kind,
      value,
    );
    void navigate(
      previewDestination(
        list?.range ? addRequiredInitiatedRange(filters, list.range) : filters,
      ),
    );
  };

  // The Transactions page cannot read another page's names, so a chip has nowhere to go.
  const enabled = local
    ? transactionFilterRows(local.filters) !== undefined
    : !filterReadsNames(destination.filterText);
  return {
    onClearFilterChips: () => {
      cancelEntityFilterRequests();
      list?.actions.clear();
    },
    onClearFilters: () => {
      cancelEntityFilterRequests();
      list?.actions.clearAll();
    },
    chips: {
      onFilterCategory: enabled
        ? (id: number) => void activate("category", id)
        : undefined,
      onFilterMember: enabled
        ? (id: number) => void activate("member", id)
        : undefined,
      onFilterTag: enabled
        ? (id: number) => void activate("tag", id)
        : undefined,
    },
  };
};

/** Its press takes the button away, and focus it still holds then falls back inside the widget. */
const VanishingButton = ({
  label,
  onPress,
  tooltip,
  ...button
}: ComponentProps<typeof Button> & {
  readonly label: string;
  readonly onPress: () => void;
  readonly tooltip: string;
}) => {
  const pressed = useRef<OverlayOpener | undefined>(undefined);
  useLayoutEffect(
    () => () => {
      const opener = pressed.current;
      if (opener && document.activeElement === opener.element)
        queueMicrotask(() => restoreOverlayOpener(opener));
    },
    [],
  );
  return (
    <Tooltip asChild label={tooltip}>
      <Button
        type="button"
        variant="outline"
        size="lg"
        {...button}
        onClick={(event) => {
          pressed.current = captureOverlayOpener(event.currentTarget);
          onPress();
        }}
      >
        {label}
      </Button>
    </Tooltip>
  );
};

/**
 * What a paged table shows in place of rows when its list has none: filters that match nothing, a scope without
 * activity, or, only in an unrestricted and unbound full browser, the first-run invitation to add a transaction.
 */
export const useEmptyTransactions = ({
  filters,
  onClearFilters,
  onNewTransaction,
  scoped,
}: {
  readonly filters: TransactionFilters;
  /** Omitted while the filters cannot change. */
  readonly onClearFilters?: () => void;
  readonly onNewTransaction?: (opener: HTMLElement) => void;
  readonly scoped: boolean;
}): EmptyTransactions => {
  const filterBar = useContext(NamesControlsContext);
  if (filters.filterText || filters.search || filters.classes.length > 0)
    return {
      heading: "No matching transactions",
      explanation: filterBar
        ? "No transactions match the current search and filters."
        : "No transactions match this view's filters.",
      action:
        filterBar && onClearFilters ? (
          <VanishingButton
            data-transaction-empty-action
            data-widget-restore-target
            variant="default"
            label="Clear filters"
            tooltip="Clear the search, classes and filters and return to page 1."
            onPress={onClearFilters}
          />
        ) : undefined,
    };
  if (scoped || !onNewTransaction)
    return {
      heading: "No transactions",
      explanation: scoped
        ? "No activity in this scope yet."
        : "No activity yet.",
    };
  return {
    heading: "No transactions",
    explanation:
      "Transaction lines appear here after activity is created or demo data is seeded.",
    action: (
      <Tooltip
        asChild
        hoverOnly
        label="New transaction · n (outside text fields and overlays)"
      >
        <Button
          type="button"
          data-transaction-empty-action
          data-widget-restore-target
          onClick={(event) => {
            onNewTransaction(event.currentTarget);
          }}
        >
          <Plus aria-hidden="true" />
          New transaction
        </Button>
      </Tooltip>
    ),
  };
};

const captionCodeClassName =
  "font-mono wrap-anywhere whitespace-pre-wrap text-[var(--frame-foreground)]";

/** While a paged table keeps an earlier list's rows on screen, its caption keeps describing that list. */
export const useDescribedFilters = (
  filters: TransactionFilters,
  rowsKept: boolean,
) => {
  const [described, setDescribed] = useState(filters);
  if (!rowsKept && described !== filters) setDescribed(filters);
  return rowsKept ? described : filters;
};

/**
 * The line above a transactions table's rows: which rows they are, then Reset list and the Edit controls of a full
 * browser when given them. A table with a filter bar passes no filters, because its bar shows them.
 */
export const TransactionsCaption = ({
  edit,
  entity,
  filters,
  limit,
  lookups,
  onReset,
  range,
}: {
  readonly edit?: ReactNode;
  readonly entity?: ResolvedScope & {
    readonly name: string;
    readonly account?: Account;
  };
  readonly filters?: TransactionFilters;
  /** Only a preview has one. */
  readonly limit?: number;
  readonly lookups: LedgerLookupsSnapshot | undefined;
  readonly onReset?: () => void;
  readonly range?: InitiatedRange;
}) => {
  const { classes = [], filterText, search } = filters ?? {};
  const { formatSource } = useFilterPresentation(
    filterText,
    filterText ? lookups : undefined,
  );
  const caption =
    entity || range || filterText || search || classes.length > 0 ? (
      <p
        className="min-w-0 flex-[1_1_16rem] text-xs break-words text-[var(--frame-muted)]"
        data-testid={
          limit === undefined
            ? "transactions-caption"
            : "transactions-preview-scope"
        }
      >
        {limit === undefined ? "Transactions" : `Newest ${limit}`}
        {entity ? (
          <>
            {" "}
            for {entity.entity_kind}
            {entity.scope_kind === "group" ? " group" : ""}{" "}
            {entity.account ? (
              <AccountDisplayLabel
                account={entity.account}
                className="align-bottom text-xs text-[var(--frame-foreground)]"
              />
            ) : (
              <code className={captionCodeClassName}>{entity.name}</code>
            )}
          </>
        ) : null}
        {range
          ? ` · ${formatInitiatedDate(range.from)} – ${formatInitiatedDate(range.to)}`
          : null}
        {filterText ? (
          <>
            {" "}
            matching{" "}
            <code className={captionCodeClassName}>{formatSource()}</code>
          </>
        ) : null}
        {search ? ` · search “${search}”` : null}
        {classes.length > 0
          ? ` · classes ${classes.map(transactionClassLabel).join(", ")}`
          : null}
      </p>
    ) : null;
  const actions = Boolean(onReset || edit);
  if (!caption && !actions) return null;
  return (
    <div
      className={cn(
        "flex flex-wrap items-center gap-3",
        // Compact shells draw the Edit controls in the Controls sheet.
        !caption && !onReset && "compact-shell:hidden",
      )}
    >
      {caption}
      {actions ? (
        <div className="ml-auto flex min-w-0 flex-wrap items-center justify-end gap-3">
          {onReset ? (
            <VanishingButton
              label="Reset list"
              tooltip="Restore this table's defaults and return to page 1."
              onPress={onReset}
            />
          ) : null}
          {edit ? <MobileTableControls>{edit}</MobileTableControls> : null}
        </div>
      ) : null}
    </div>
  );
};

/** The entity a transactions table is bound to. Until `ready` the table reads no rows and shows `notice`, if any. */
export const useBoundEntity = (
  scope: ResolvedScope | undefined,
  filters: TransactionFilters,
) => {
  const lookups = useLedgerLookupsResource();
  const answer = useKnownEntity(scope);
  const entity =
    scope && answer?.state === "known"
      ? { ...scope, name: answer.name, account: answer.account }
      : undefined;
  // An earlier failure says nothing about an entity this table has only started to ask about.
  const notice =
    lookups.errorMessage && answer?.state !== "loading" ? (
      <ErrorState
        message="Reference data could not be loaded."
        details={lookups.errorMessage}
        onRetry={() => void refreshLedgerLookups()}
      />
    ) : scope && answer?.state === "gone" ? (
      <p
        className="bg-card border-2 border-[var(--border-ink)] p-3 text-sm"
        role="status"
      >
        {scope.entity_kind[0]!.toUpperCase() + scope.entity_kind.slice(1)} not
        found. It may have been deleted.
      </p>
    ) : null;
  return {
    /** Where a link or chip that leaves the table goes: its filters with the entity required by name. */
    destination: entity
      ? addRequiredTransactionFilterMembership(
          filters,
          entity.entity_kind,
          entity.name,
          entity.scope_kind === "group",
        )
      : filters,
    entity,
    lookups: lookups.snapshot,
    notice,
    ready: !scope || entity !== undefined,
  };
};

/** Both read-only forms wait for the bound entity before fetching or publishing rows. */
export const useReadOnlyTransactions = (
  pageRead: PageRead,
  scope: ResolvedScope | undefined,
  filters: TransactionFilters,
  position: Parameters<typeof transactionListRequest>[2],
  enabled = true,
  range?: InitiatedRange,
) => {
  const { destination, entity, lookups, notice, ready } = useBoundEntity(
    scope,
    filters,
  );
  const resource = useTransactionListResource(
    transactionListRequest(
      filters,
      scope,
      position,
      usePageNames(pageRead),
      range,
    ),
    enabled && ready,
    range,
  );
  const failure = useVariableFailure(pageRead, resource.errorMessage);
  const preview = "limit" in position;
  const transactions =
    enabled && ready && lookups && (!preview || resource.matching)
      ? resource.snapshot?.transactions
      : undefined;
  useEntryRows(transactions);
  const caption = ready
    ? {
        entity,
        filters: preview ? filters : undefined,
        limit: preview ? position.limit : undefined,
        lookups,
        range,
      }
    : undefined;
  return {
    caption,
    destination,
    failure,
    lookups,
    notice,
    ready,
    resource,
    transactions,
  };
};

export const useReadOnlyTable = (
  widgetId: string,
  transactions: readonly Transaction[] | undefined,
  lookups: LedgerLookupsSnapshot | undefined,
  destination: TransactionFilters,
  list?: Parameters<typeof useTransactionChips>[2],
) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const [filterNotice, setFilterNotice] = useState<string>();
  const { chips, onClearFilterChips, onClearFilters } = useTransactionChips(
    destination,
    setFilterNotice,
    list,
  );
  const detailKey = useWidgetUrl(widgetId).key("transaction");
  const detail = useTransactionDetail({
    detailKey,
    lookupsLoaded: Boolean(lookups),
    searchParams,
    setSearchParams,
    transactions,
  });
  const panel = (
    <>
      <Toast
        key={filterNotice ?? "empty"}
        className="text-[var(--color-class-adjustment-ink)]"
        durationMs={toastDurationMs}
        message={filterNotice}
        onDismiss={() => {
          setFilterNotice(undefined);
        }}
      />
      {detail.selectedTransactionId ? (
        <TransactionDetailPanel
          readOnly
          errorMessage={detail.errorMessage}
          loading={detail.loading}
          lookups={lookups}
          {...chips}
          onClose={detail.closeTransactionDetail}
          onRestoreFocus={detail.restoreDetailFocus}
          transaction={detail.transaction}
          transactionId={detail.selectedTransactionId}
        />
      ) : null}
    </>
  );
  return {
    panel,
    onClearFilterChips,
    onClearFilters,
    table: {
      ...chips,
      lookups,
      transactions,
      onOpenTransaction: detail.openTransactionDetail,
    },
  };
};

/** A preview's table and the panel of its open transaction, which stays while the rows are read again. */
export const ReportPreview = ({
  filters,
  lookups,
  transactions,
  widgetId,
}: {
  readonly filters: TransactionFilters;
  readonly lookups: LedgerLookupsSnapshot;
  readonly transactions: readonly Transaction[] | undefined;
  readonly widgetId: string;
}) => {
  const { panel, table } = useReadOnlyTable(
    widgetId,
    transactions,
    lookups,
    filters,
  );
  return (
    <>
      {transactions?.length ? (
        <TransactionBrowser amountDisplayMode="native" {...table} />
      ) : null}
      {panel}
    </>
  );
};
