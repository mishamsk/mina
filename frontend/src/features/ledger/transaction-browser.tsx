import {
  Calendar,
  CardText,
  Check,
  CheckDouble,
  Close,
  Copy,
  Pencil,
  Reload,
  Repeat,
  Scissors,
  Trash,
} from "pixelarticons/react";
import {
  type ComponentProps,
  type FocusEvent,
  Fragment,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import type {
  JournalRecord,
  RecurringDefinition,
  RecurringDefinitionDeferRequest,
  Tag,
  Transaction,
} from "@/api";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { isInteractiveTarget } from "@/components/link-activation";
import { MobileTableControls } from "@/components/mobile-table-controls";
import {
  MobileTableEditPanel,
  useOpenMobileTableEditPanel,
} from "@/components/mobile-table-edit-panel";
import { fillScrollerClassName } from "@/components/reference-table-frame";
import { RowActions } from "@/components/row-actions";
import { focusWithoutTooltip, Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { useTableEntryFocus } from "@/features/app-shell";
import {
  useWidgetShortcutGroup,
  WidgetIdContext,
  widgetIdFor,
} from "@/features/overlay-focus";
import {
  RecurringDefinitionDeferDialog,
  recurringDefinitionRecordsFromTransaction,
} from "@/features/recurring";
import { transactionTemplateRecordsFromTransaction } from "@/features/templates";
import { useElementOverflow } from "@/hooks/use-element-overflow";
import { scrollRowIntoView, useRovingRows } from "@/hooks/use-roving-rows";
import { cn } from "@/lib/utils";
import type { LedgerLookupsSnapshot } from "@/store";
import {
  openNewRecurringDefinitionEditor,
  openNewTemplateEditor,
  setTransactionAmountDraftInvalid,
  setTransactionAmountSavePending,
  type ShortcutGroup,
  useTransactionEditModeStore,
} from "@/store";
import { localTodayISODate } from "@/utils/date";

import { AmountText, UnavailableUsdAmountChip } from "./amount-text";
import { bankLineAction } from "./bank-line";
import {
  type EditModeSkipSummary,
  summarizeEditModeSkips,
} from "./edit-mode-prediction";
import { ExpectedTransactionConfirmDialog } from "./expected-transaction-confirm-dialog";
import {
  buildLookupMaps,
  displayAmountKey,
  formatInitiatedDate,
  formatInitiatedDateParts,
  isMaterializedExpectedRecurringTransaction,
  isProjectedRecurringTransaction,
  lineCategory,
  lineDisplayAmounts,
  lineMember,
  lineMemo,
  lineStatus,
  lineTags,
  simpleTransactionAmountRecords,
  transactionAccountFqnContext,
  transactionHasMoreParts,
} from "./format";
import { FqnPath } from "./fqn-path";
import { ClassIcon, OverdueMarker, StatusIcon } from "./line-icons";
import { MemberChip } from "./member-chip";
import { MixedSentinel, MorePartsIndicator } from "./mixed-sentinel";
import {
  defaultPostSettlementDateTimeValue,
  settlementDateTimeToISO,
} from "./settlement-date";
import { TagChip, tagChipMicroHeightClass } from "./tag-chip";
import {
  type DefinitionActionsState,
  definitionActionsWait,
  transactionActionApplicability,
} from "./transaction-action-applicability";
import { TransactionAmountInput } from "./transaction-amount-input";
import type { AmountSavePageRefresh } from "./transaction-amount-update";
import { TransactionDeleteDescription } from "./transaction-delete-description";
import {
  type EditDockAction,
  type EditDockUpdate,
  TransactionEditDock,
} from "./transaction-edit-dock";
import {
  transactionDefaultsLoadingLabel,
  transactionPageSizeOptions,
} from "./transaction-page-position";
import { TransactionPostDialog } from "./transaction-post-dialog";
import {
  focusTransactionRowFallback,
  transactionRowSelector,
} from "./transaction-row-focus";
import type { TransactionAmountDisplayMode } from "./use-transaction-browser-page";

/** What stands in for the rows of a list that has none. */
export interface EmptyTransactions {
  readonly heading: string;
  readonly explanation: string;
  readonly action?: ReactNode;
}

interface TransactionBrowserProps {
  /** A table that never shows without rows passes none. */
  readonly empty?: EmptyTransactions;
  readonly amountDisplayMode: TransactionAmountDisplayMode;
  readonly dateJumpAnchor?: { readonly date: string };
  readonly errorMessage?: string | undefined;
  /** What a failed read says in place of its usual heading. */
  readonly failure?: string;
  readonly filterError?: string;
  readonly loading?: boolean;
  readonly lookups: LedgerLookupsSnapshot | undefined;
  readonly onFilterCategory?: (categoryId: number) => void;
  readonly onFilterMember?: (memberId: number) => void;
  readonly onFilterTag?: (tagId: number) => void;
  readonly onOpenTransaction: (
    transaction: Transaction,
    opener?: HTMLElement,
  ) => void;
  readonly ready?: boolean;
  readonly onRetryRefresh?: () => void;
  readonly pageStale?: boolean;
  readonly refreshErrorMessage?: string | undefined;
  readonly transactions: readonly Transaction[] | undefined;
  readonly paging?: {
    readonly widgetId: string;
    readonly onPageChange: (page: number) => void;
    readonly pagingDisabledReason?: string;
    readonly onPageSizeChange: (pageSize: number) => void;
    readonly page: number;
    readonly pageSize: number;
    readonly totalCount: number | undefined;
  };
  readonly editor?: {
    readonly definitionActions: DefinitionActionsState;
    readonly editMode: boolean;
    readonly onConfirmExpectedTransaction: (
      transaction: Transaction,
      actualDate: string,
    ) => Promise<void>;
    readonly onConfirmNextRecurringProjection?: (
      transaction: Transaction,
      origin?: "detail" | "row",
    ) => Promise<number>;
    readonly onDeferRecurringProjection?: (
      transaction: Transaction,
      request: RecurringDefinitionDeferRequest,
    ) => Promise<number | undefined>;
    readonly onChangeTransactionLifecycle: (
      transaction: Transaction,
      action: "cancel" | "restore",
    ) => Promise<void>;
    readonly onClearSelection: () => void;
    readonly onDeleteTransaction: (transaction: Transaction) => Promise<void>;
    readonly onDismissExpectedTransaction: (
      transaction: Transaction,
    ) => Promise<void>;
    readonly onLoadRecurringDefinitionForProjection?: (
      transaction: Transaction,
    ) => Promise<RecurringDefinition>;
    readonly onDuplicateTransaction?: (
      transaction: Transaction,
      opener: HTMLElement,
    ) => void;
    readonly onEditTransaction?: (
      transaction: Transaction,
      opener: HTMLElement,
    ) => void;
    readonly onPostTransaction: (
      transaction: Transaction,
      postedDate?: string,
    ) => Promise<void>;
    readonly onSetEditMode: (enabled: boolean) => void;
    /** Present where the rows carry category suggestions: accepts one, or confirms a categorized bank line. */
    readonly onSettleBankLine?: (
      transaction: Transaction,
      action: "accept" | "confirm",
    ) => Promise<void>;
    readonly onRecoverTransactionAmountConflict?: (
      transaction: Transaction,
      records: readonly [JournalRecord, JournalRecord],
      amount: string,
      opener: HTMLElement,
    ) => void;
    readonly onDiscardTransactionAmountConflict?: (
      transaction: Transaction,
      onPageRefresh?: AmountSavePageRefresh,
    ) => Promise<void>;
    readonly onSplitTransaction?: (
      transaction: Transaction,
      opener: HTMLElement,
    ) => void;
    /** Selects the selectable rows from the anchor, or from the fallback row without one, to the target. */
    readonly onExtendSelection: (
      transactionId: number,
      fallbackAnchorId?: number,
    ) => void;
    readonly onSelectPage: () => void;
    readonly onTogglePageSelection: () => void;
    readonly onToggleSelection: (transactionId: number) => void;
    readonly onUpdateTransactionAmount: (
      transaction: Transaction,
      amount: string,
      onPageRefresh?: AmountSavePageRefresh,
    ) => Promise<void>;
    readonly onUpdateTransactionsEditReferences?: (
      update: EditDockUpdate,
    ) => Promise<void>;
    readonly onUpdateTransactionsEditRecordState: (
      update:
        | {
            readonly kind: "reconciliation";
            readonly value: "reconciled" | "unreconciled";
          }
        | { readonly kind: "settlement"; readonly value: "pending" | "posted" },
    ) => Promise<void>;
    readonly amountEditPage?: string;
    readonly selectableTransactions: ReadonlyMap<number, Transaction>;
    readonly selectedTransactionIds: ReadonlySet<number>;
    readonly selectedTransactions: readonly Transaction[];
    readonly selectionAnchorId?: number;
  };
}

type RowBusyAction = "accept" | "cancel" | "confirm" | "post" | "restore";

const rowBusyReasons: Record<RowBusyAction, string> = {
  accept: "Accepting the suggestion.",
  cancel: "Cancelling transaction.",
  confirm: "Confirming the bank line.",
  post: "Posting transaction.",
  restore: "Restoring transaction.",
};

const unavailableCheckboxClassName =
  "aria-disabled:cursor-not-allowed aria-disabled:opacity-50 aria-disabled:shadow-none aria-disabled:active:translate-x-0 aria-disabled:active:translate-y-0";

const dateJumpTargetTransaction = (
  transactions: readonly Transaction[],
  anchorDate: string,
): Transaction | undefined =>
  transactions.find(
    (transaction) => transaction.initiated_date <= anchorDate,
  ) ?? transactions.at(-1);

const pastEnd: EmptyTransactions = {
  heading: "No transactions on this page",
  explanation: "This page is past the end of the list.",
};

const EmptyStateSprite = () => (
  <svg
    aria-hidden="true"
    className="text-primary mx-auto size-16"
    viewBox="0 0 64 64"
    fill="none"
  >
    <path fill="currentColor" d="M12 12h40v8H12zM8 20h48v32H8z" />
    <path fill="var(--background)" d="M16 28h32v4H16zM16 38h20v4H16z" />
    <path fill="var(--color-class-income-bright)" d="M44 36h8v8h-8z" />
    <path fill="var(--border-ink)" d="M8 52h48v4H8zM52 20h4v32h-4z" />
  </svg>
);

/** The transactions table before its first rows; only a table with row actions reserves their column. */
export const TransactionTableSkeleton = ({
  actions = false,
  rows,
}: {
  readonly actions?: boolean;
  readonly rows: number;
}) => (
  <div
    aria-label="Loading transactions"
    className="bg-card border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
  >
    <div className="h-[34px] border-b-2 border-[var(--border-ink)] bg-[var(--table-header)]" />
    {Array.from({ length: rows }).map((_, index) => (
      <div
        key={index}
        className={cn(
          "transaction-loading-row grid border-b border-[var(--hairline)] last:border-b-0 sm:gap-3 sm:p-3",
          actions
            ? "sm:grid-cols-[5fr_10fr_31fr_13fr_15fr_7fr_14fr_5fr]"
            : "transaction-loading-row--preview sm:grid-cols-[5fr_10fr_31fr_13fr_15fr_7fr_14fr]",
        )}
      >
        <Skeleton className="transaction-loading-class h-7" />
        <Skeleton className="transaction-loading-date h-7" />
        <Skeleton className="transaction-loading-description h-7" />
        <Skeleton className="transaction-loading-category h-7" />
        <Skeleton className="transaction-loading-tags h-7" />
        <Skeleton className="transaction-loading-member h-7" />
        <Skeleton className="transaction-loading-amount h-7" />
        {actions ? (
          <Skeleton className="transaction-loading-actions h-7" />
        ) : null}
      </div>
    ))}
  </div>
);

const TransactionErrorCard = ({
  heading,
  message,
  onRetry,
  summary,
}: {
  readonly heading: string;
  readonly message: string;
  readonly onRetry?: () => void;
  readonly summary: string;
}) => (
  <div className="border-destructive bg-card border-2 p-4" role="alert">
    <p className="text-destructive font-semibold">{heading}</p>
    <details className="text-muted-foreground mt-3 text-sm">
      <summary className="text-foreground cursor-pointer">{summary}</summary>
      <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
        {message}
      </pre>
    </details>
    {onRetry ? (
      <Button className="mt-3" type="button" onClick={onRetry}>
        Retry
      </Button>
    ) : null}
  </div>
);

/** Marks where focus returns while the browser shows no rows; the empty state's own button takes the mark instead. */
const noRowsRestoreTarget = {
  "data-widget-restore-target": "",
  tabIndex: -1,
};

/**
 * The browser's layout in every state: the rows or what stands in for them, with paging, and the Edit dock beside them
 * or, when the widget is too narrow for both minimums, under them. Its container is the width everything here follows.
 */
const BrowserFrame = ({
  children,
  dock,
  paged,
  ...root
}: ComponentProps<"div"> & {
  readonly dock: ReactNode;
  readonly paged: boolean;
}) => (
  <div className="@container/browser flex min-h-0 min-w-0 flex-1 flex-col">
    <div
      {...root}
      className={cn(
        "grid min-h-0 min-w-0 flex-1 gap-3",
        paged ? "paper:overflow-visible overflow-x-auto" : "overflow-visible",
        dock &&
          "roomy-shell:@max-[39.75rem]/browser:grid-rows-[minmax(0,1fr)_fit-content(40%)] roomy-shell:@min-[39.75rem]/browser:grid-cols-[minmax(23rem,1fr)_minmax(16rem,20rem)]",
      )}
      data-transaction-browser="true"
    >
      <div className="flex min-h-0 min-w-0 flex-col gap-3">{children}</div>
      {dock}
    </div>
  </div>
);

const clippedTagChipSlopPx = 0.5;
const emptyClippedTagIds: ReadonlySet<number> = new Set();

const sameTagIdSet = (
  left: ReadonlySet<number>,
  right: ReadonlySet<number>,
): boolean =>
  left.size === right.size && Array.from(left).every((id) => right.has(id));

const useClippedTagIds = (
  element: HTMLDivElement | null,
  isOverflowing: boolean,
  tagIdsKey: string,
): ReadonlySet<number> => {
  const [clippedTagIds, setClippedTagIds] = useState<ReadonlySet<number>>(
    () => new Set(),
  );

  useLayoutEffect(() => {
    if (!element || !isOverflowing) {
      return;
    }

    let frame = 0;
    const measure = () => {
      window.cancelAnimationFrame(frame);
      frame = window.requestAnimationFrame(() => {
        const clipRect = element.getBoundingClientRect();
        const overflowTrigger = element.parentElement
          ?.querySelector<HTMLElement>(
            "[data-testid='transaction-tags-overflow']",
          )
          ?.closest<HTMLElement>("[tabindex]");
        const overflowRect = overflowTrigger?.getBoundingClientRect();
        const nextClippedTagIds = new Set<number>();

        for (const child of element.children) {
          if (!(child instanceof HTMLElement)) {
            continue;
          }
          const tagId = Number(child.dataset.tagId);
          if (!Number.isFinite(tagId)) {
            continue;
          }

          const rect = child.getBoundingClientRect();
          const overlapsOverflowChip =
            overflowRect !== undefined &&
            rect.left < overflowRect.right + clippedTagChipSlopPx &&
            rect.right > overflowRect.left - clippedTagChipSlopPx &&
            rect.top < overflowRect.bottom + clippedTagChipSlopPx &&
            rect.bottom > overflowRect.top - clippedTagChipSlopPx;
          if (
            rect.left < clipRect.left - clippedTagChipSlopPx ||
            rect.right > clipRect.right + clippedTagChipSlopPx ||
            rect.top < clipRect.top - clippedTagChipSlopPx ||
            rect.bottom > clipRect.bottom + clippedTagChipSlopPx ||
            overlapsOverflowChip
          ) {
            nextClippedTagIds.add(tagId);
          }
        }

        setClippedTagIds((current) =>
          sameTagIdSet(current, nextClippedTagIds)
            ? current
            : nextClippedTagIds,
        );
      });
    };

    const resizeObserver = new ResizeObserver(measure);
    resizeObserver.observe(element);
    for (const child of element.children) {
      if (child instanceof HTMLElement) {
        resizeObserver.observe(child);
      }
    }
    window.addEventListener("resize", measure);
    measure();

    return () => {
      window.cancelAnimationFrame(frame);
      window.removeEventListener("resize", measure);
      resizeObserver.disconnect();
    };
  }, [element, isOverflowing, tagIdsKey]);

  return element && isOverflowing ? clippedTagIds : emptyClippedTagIds;
};

const TagChipsLine = ({
  onFilterTag,
  tags,
}: {
  readonly onFilterTag?: (tagId: number) => void;
  readonly tags: readonly Tag[];
}) => {
  const { isOverflowing, ref } = useElementOverflow<HTMLDivElement>();
  const rootRef = useRef<HTMLDivElement>(null);
  const focusedTagIdRef = useRef<number | null>(null);
  const [tagListElement, setTagListElement] = useState<HTMLDivElement | null>(
    null,
  );
  const fullLabel = tags.map((tag) => tag.fqn).join(", ");
  const tagIdsKey = tags.map((tag) => tag.tag_id).join(":");
  const clippedTagIds = useClippedTagIds(
    tagListElement,
    isOverflowing,
    tagIdsKey,
  );
  const setTagListRef = useCallback(
    (nextElement: HTMLDivElement | null) => {
      ref(nextElement);
      setTagListElement(nextElement);
    },
    [ref],
  );
  const handleTagListFocusCapture = useCallback(
    (event: FocusEvent<HTMLDivElement>) => {
      const focusedTagElement = Array.from(tagListElement?.children ?? []).find(
        (child): child is HTMLElement =>
          child instanceof HTMLElement && child.contains(event.target),
      );
      const focusedTagId = Number(focusedTagElement?.dataset.tagId);
      focusedTagIdRef.current = Number.isFinite(focusedTagId)
        ? focusedTagId
        : null;
    },
    [tagListElement],
  );

  useLayoutEffect(() => {
    if (!tagListElement || clippedTagIds.size === 0) {
      return;
    }

    const focusedTagId = focusedTagIdRef.current;
    if (focusedTagId === null || !clippedTagIds.has(focusedTagId)) {
      return;
    }

    const overflowContent = rootRef.current?.querySelector<HTMLElement>(
      "[data-testid='transaction-tags-overflow']",
    );
    const overflowTrigger = overflowContent?.closest<HTMLElement>("[tabindex]");
    const firstVisibleTagTrigger = Array.from(tagListElement.children)
      .filter(
        (child): child is HTMLElement =>
          child instanceof HTMLElement &&
          !clippedTagIds.has(Number(child.dataset.tagId)),
      )
      .map((child) => child.querySelector<HTMLElement>("[tabindex]"))
      .find((trigger): trigger is HTMLElement => Boolean(trigger));

    focusWithoutTooltip(overflowTrigger ?? firstVisibleTagTrigger, {
      preventScroll: true,
    });
  }, [clippedTagIds, tagListElement]);

  return (
    <div
      ref={rootRef}
      className={cn(
        tagChipMicroHeightClass,
        "relative flex min-h-6 max-w-full min-w-0 items-center overflow-visible",
      )}
    >
      <div
        ref={setTagListRef}
        data-testid="transaction-tag-chips-list"
        onFocusCapture={handleTagListFocusCapture}
        className={cn(
          // Two micro chip rows: chip height, one row gap, and room for chip shadow.
          tagChipMicroHeightClass,
          "flex max-h-[calc(var(--tag-chip-micro-height)+var(--tag-chip-micro-height)+var(--tag-chip-row-gap)+var(--tag-chip-shadow-room))] min-h-[var(--tag-chip-micro-height)] w-full max-w-full min-w-0 flex-wrap gap-x-1 gap-y-[var(--tag-chip-row-gap)] overflow-hidden pr-[var(--tag-chip-shadow-room)] pb-[var(--tag-chip-shadow-room)] [--tag-chip-row-gap:0.25rem] [--tag-chip-shadow-room:2px]",
        )}
      >
        {tags.map((tag) => {
          const isClipped = clippedTagIds.has(tag.tag_id);
          return (
            <span
              key={tag.tag_id}
              aria-hidden={isClipped ? true : undefined}
              className={cn("inline-flex shrink-0", isClipped && "invisible")}
              data-tag-id={tag.tag_id}
            >
              <TagChip
                label={tag.name}
                micro
                tooltip={tag.fqn}
                onActivate={
                  onFilterTag
                    ? () => {
                        onFilterTag(tag.tag_id);
                      }
                    : undefined
                }
              />
            </span>
          );
        })}
      </div>
      {isOverflowing ? (
        <Tooltip
          label={fullLabel}
          className="bg-card text-foreground absolute right-0 bottom-0 inline-flex h-[var(--tag-chip-micro-height)] w-4 items-center justify-center border border-[var(--border-ink)] font-mono text-[11px] leading-none shadow-[var(--shadow-chip)]"
        >
          <span data-testid="transaction-tags-overflow">…</span>
        </Tooltip>
      ) : null}
    </div>
  );
};

interface AmountEditorRetention {
  readonly page: string | undefined;
  readonly records: readonly [JournalRecord, JournalRecord];
  readonly transaction: Transaction;
}

const transactionBrowseShortcuts: ShortcutGroup = {
  id: "transactions",
  title: "Transactions",
  order: 10,
  shortcuts: [
    {
      id: "transactions-ends",
      keys: ["Home", "End"],
      label: "Focus first or last row",
    },
    {
      id: "transactions-0",
      keys: ["↑", "↓"],
      label: "Move row focus",
    },
    {
      id: "transactions-1",
      keys: ["Enter", "Space"],
      label: "Open transaction detail",
    },
  ],
};

const transactionRowShortcuts: ShortcutGroup = {
  id: "transactions",
  title: "Transactions",
  order: 10,
  shortcuts: [
    {
      id: "transactions-ends",
      keys: ["Home", "End"],
      label: "Focus first or last row",
    },
    { id: "transactions-0", keys: ["↑", "↓"], label: "Move row focus" },
  ],
};

const transactionEditShortcuts: ShortcutGroup = {
  id: "transaction-edit",
  title: "Transactions · Edit mode",
  order: 11,
  shortcuts: [
    {
      id: "edit-0",
      keys: ["Mod", "A"],
      label: "Select all",
    },
    {
      id: "edit-1",
      keys: ["Shift", "↑", "↓"],
      label: "Extend selection",
    },
    {
      id: "edit-2",
      keys: ["Shift", "Space"],
      label: "Extend selection to this row",
    },
    {
      id: "edit-3",
      keys: ["Enter", "Space"],
      label: "Toggle selection",
    },
    {
      id: "edit-4",
      keys: ["a"],
      label: "Open Account dock",
      detail: "From a selected row.",
    },
    {
      id: "edit-5",
      keys: ["c"],
      label: "Open Category dock",
      detail: "From a selected row.",
    },
    {
      id: "edit-6",
      keys: ["m"],
      label: "Open Member dock",
      detail: "From a selected row.",
    },
    {
      id: "edit-7",
      keys: ["t"],
      label: "Open Tags dock",
      detail: "From a selected row.",
    },
    {
      id: "edit-8",
      keys: ["Esc"],
      label: "Close dock, clear selection, then leave Edit mode",
    },
  ],
};

export const TransactionBrowser = ({
  amountDisplayMode,
  dateJumpAnchor,
  empty,
  errorMessage,
  failure,
  filterError,
  loading,
  lookups,
  onFilterCategory,
  onFilterMember,
  onFilterTag,
  onOpenTransaction,
  ready = true,
  onRetryRefresh,
  pageStale = false,
  refreshErrorMessage,
  transactions,
  paging,
  editor,
}: TransactionBrowserProps) => {
  const {
    definitionActions,
    editMode = false,
    onConfirmExpectedTransaction,
    onConfirmNextRecurringProjection,
    onDeferRecurringProjection,
    onChangeTransactionLifecycle,
    onClearSelection,
    onDeleteTransaction,
    onDismissExpectedTransaction,
    onLoadRecurringDefinitionForProjection,
    onDuplicateTransaction,
    onEditTransaction,
    onPostTransaction,
    onSetEditMode,
    onSettleBankLine,
    onRecoverTransactionAmountConflict,
    onDiscardTransactionAmountConflict,
    onSplitTransaction,
    onExtendSelection,
    onSelectPage,
    onTogglePageSelection,
    onToggleSelection,
    onUpdateTransactionAmount,
    onUpdateTransactionsEditReferences,
    onUpdateTransactionsEditRecordState,
    amountEditPage,
    selectableTransactions = new Map<number, Transaction>(),
    selectedTransactionIds = new Set<number>(),
    selectedTransactions = [],
    selectionAnchorId,
  } = editor ?? {};
  const page = paging?.page ?? 1;
  const { pageSize = 1, totalCount, pagingDisabledReason } = paging ?? {};
  const hasNextPage =
    transactions &&
    (totalCount === undefined
      ? transactions.length === pageSize
      : page * pageSize < totalCount);
  const widgetId = useContext(WidgetIdContext);
  useWidgetShortcutGroup(transactionEditShortcuts, editMode);
  useWidgetShortcutGroup(
    editMode ? transactionRowShortcuts : transactionBrowseShortcuts,
  );
  const openMobileTableEditPanel = useOpenMobileTableEditPanel();
  const [deleteDialog, setDeleteDialog] = useState<{
    readonly opener: HTMLElement;
    readonly rowIndex: number;
    readonly transaction: Transaction;
  }>();
  const [deleteErrorMessage, setDeleteErrorMessage] = useState<
    string | undefined
  >();
  const [postDialog, setPostDialog] = useState<{
    readonly opener: HTMLElement;
    readonly postedDateTime: string;
    readonly rowIndex: number;
    readonly sourcePostedDate: string;
    readonly transaction: Transaction;
  }>();
  const [postErrorMessage, setPostErrorMessage] = useState<
    string | undefined
  >();
  const [dismissDialog, setDismissDialog] = useState<{
    readonly opener: HTMLElement;
    readonly rowIndex: number;
    readonly transaction: Transaction;
  }>();
  const [confirmDialog, setConfirmDialog] = useState<{
    readonly opener: HTMLElement;
    readonly rowIndex: number;
    readonly transaction: Transaction;
  }>();
  const [deferDialog, setDeferDialog] = useState<{
    readonly opener: HTMLElement;
    readonly rowIndex: number;
    readonly transaction: Transaction;
  }>();
  const [deferDefinition, setDeferDefinition] = useState<RecurringDefinition>();
  const [deferErrorMessage, setDeferErrorMessage] = useState<string>();
  const [deferLoading, setDeferLoading] = useState(false);
  const [deferring, setDeferring] = useState(false);
  const [projectionConfirmError, setProjectionConfirmError] = useState<
    | {
        readonly message: string;
        readonly transactionId: Transaction["transaction_id"];
      }
    | undefined
  >();
  const [dismissErrorMessage, setDismissErrorMessage] = useState<
    string | undefined
  >();
  const [deleting, setDeleting] = useState(false);
  const [dismissing, setDismissing] = useState(false);
  const [confirmingExpectedTransactionId, setConfirmingExpectedTransactionId] =
    useState<number | undefined>();
  const [expectedActionErrorMessage, setExpectedActionErrorMessage] = useState<
    string | undefined
  >();
  const [lifecycleActionsBusy, setLifecycleActionsBusy] = useState<
    ReadonlyMap<number, RowBusyAction>
  >(() => new Map());
  const [lifecycleActionErrorMessage, setLifecycleActionErrorMessage] =
    useState<string>();
  const [dateJumpHighlight, setDateJumpHighlight] = useState<{
    readonly date: string;
    readonly transactionId: number;
  }>();
  const [activeEditDock, setActiveEditDock] = useState<EditDockAction>();
  const [editDockOpenedFromRow, setEditDockOpenedFromRow] = useState(false);
  const [pendingDockTransactionIds, setPendingDockTransactionIds] = useState<
    ReadonlyMap<number, number>
  >(() => new Map());
  const [amountEditorRecords, setAmountEditorRecords] = useState<
    ReadonlyMap<number, AmountEditorRetention>
  >(() => new Map());
  const [renderedEditMode, setRenderedEditMode] = useState(editMode);
  if (renderedEditMode !== editMode) {
    setRenderedEditMode(editMode);
    setActiveEditDock(undefined);
    setEditDockOpenedFromRow(false);
  }
  const previousEditModeRef = useRef(editMode);
  const rootRef = useRef<HTMLDivElement | null>(null);
  const deletedRowFocusIndexRef = useRef<number | undefined>(undefined);
  const retainedRowFocusTransactionIdRef = useRef<number | undefined>(
    undefined,
  );
  const consumedDateJumpAnchorRef =
    useRef<TransactionBrowserProps["dateJumpAnchor"]>(undefined);
  const deferLoadGenerationRef = useRef(0);

  const maps = useMemo(() => buildLookupMaps(lookups), [lookups]);
  const amountDraftRetained = amountEditorRecords.size > 0;
  const paginationTooltip = {
    disabled: ready && !amountDraftRetained,
    focusable: amountDraftRetained,
    label: ready
      ? "Resolve or discard the inline amount conflict before changing pagination."
      : transactionDefaultsLoadingLabel,
    redispatchEscape: !amountDraftRetained,
  };
  const pagingPending = !ready || Boolean(pagingDisabledReason);
  const pageButtonTooltip = {
    ...paginationTooltip,
    asChild: !amountDraftRetained,
    disabled: !pagingPending && !amountDraftRetained,
    label:
      paginationTooltip.disabled && pagingDisabledReason
        ? pagingDisabledReason
        : paginationTooltip.label,
  };
  const visibleTransactions = useMemo(() => {
    const current = [...(transactions ?? [])];
    const currentIDs = new Set(
      current.map((transaction) => transaction.transaction_id),
    );
    for (const retained of amountEditorRecords.values()) {
      if (!currentIDs.has(retained.transaction.transaction_id)) {
        current.push(retained.transaction);
      }
    }
    return current;
  }, [amountEditorRecords, transactions]);
  // Every active row of the displayed result keeps its checkbox in Edit; it works only while the row is selectable.
  const checkableTransactionIds = useMemo(
    () =>
      new Set(
        (transactions ?? [])
          .filter((transaction) => transaction.lifecycle_status === "active")
          .map((transaction) => transaction.transaction_id),
      ),
    [transactions],
  );
  const entryFocusRowIndex = useMemo(() => {
    const entryFocusTransaction = dateJumpAnchor
      ? dateJumpTargetTransaction(visibleTransactions, dateJumpAnchor.date)
      : undefined;
    return entryFocusTransaction
      ? visibleTransactions.findIndex(
          (transaction) =>
            transaction.transaction_id === entryFocusTransaction.transaction_id,
        )
      : undefined;
  }, [dateJumpAnchor, visibleTransactions]);
  const entryFocus = useTableEntryFocus({
    // A stale page waits for revalidation so entry focus never lands on a row the refresh removes.
    initialResultReady:
      !loading &&
      (transactions !== undefined || errorMessage !== undefined) &&
      (!pageStale || refreshErrorMessage !== undefined),
    rowIndex: entryFocusRowIndex === -1 ? undefined : entryFocusRowIndex,
  });
  const projectionConfirmErrorMessage = visibleTransactions.some(
    (transaction) =>
      transaction.transaction_id === projectionConfirmError?.transactionId,
  )
    ? projectionConfirmError?.message
    : undefined;

  useEffect(() => {
    const previousEditMode = previousEditModeRef.current;
    previousEditModeRef.current = editMode;
    if (!previousEditMode || editMode) {
      return;
    }
    const abandonedAmountConflict = visibleTransactions.find((transaction) =>
      amountEditorRecords.has(transaction.transaction_id),
    );
    setAmountEditorRecords(new Map());
    if (abandonedAmountConflict && onDiscardTransactionAmountConflict) {
      void onDiscardTransactionAmountConflict(abandonedAmountConflict).catch(
        () => undefined,
      );
    }
  }, [
    amountEditorRecords,
    editMode,
    onDiscardTransactionAmountConflict,
    visibleTransactions,
  ]);

  const today = localTodayISODate();
  const selectedCount = selectedTransactionIds.size;
  const [selectedRowFocusIndex, setSelectedRowFocusIndex] = useState(-1);
  const currentSelectedRowIndex = visibleTransactions.findIndex((transaction) =>
    selectedTransactionIds.has(transaction.transaction_id),
  );
  const changeActiveEditDock = (action: EditDockAction | undefined) => {
    if (action && currentSelectedRowIndex >= 0) {
      setSelectedRowFocusIndex(currentSelectedRowIndex);
    }
    setEditDockOpenedFromRow(false);
    setActiveEditDock(action);
  };
  const skipSummaryByAction = useMemo<
    Record<Exclude<EditDockAction, "account">, EditModeSkipSummary>
  >(() => {
    return {
      category: summarizeEditModeSkips(
        selectedTransactions,
        "category",
        maps.accountsById,
      ),
      member: summarizeEditModeSkips(
        selectedTransactions,
        "member",
        maps.accountsById,
      ),
      tags: summarizeEditModeSkips(
        selectedTransactions,
        "tags",
        maps.accountsById,
      ),
    };
  }, [maps, selectedTransactions]);
  const setDockTransactionsPending = (
    transactionIds: readonly number[],
    pending: boolean,
  ) => {
    setPendingDockTransactionIds((current) => {
      const next = new Map(current);
      for (const transactionId of transactionIds) {
        if (pending) {
          next.set(transactionId, (next.get(transactionId) ?? 0) + 1);
        } else {
          const pendingCount = next.get(transactionId) ?? 0;
          if (pendingCount <= 1) {
            next.delete(transactionId);
          } else {
            next.set(transactionId, pendingCount - 1);
          }
        }
      }
      return next;
    });
  };
  const runDockMutation = async (
    targetTransactions: readonly Transaction[],
    mutation: () => Promise<void>,
  ) => {
    const transactionIds = targetTransactions.map(
      (transaction) => transaction.transaction_id,
    );
    setDockTransactionsPending(transactionIds, true);
    try {
      await mutation();
    } finally {
      setDockTransactionsPending(transactionIds, false);
    }
  };
  const applyEditDockUpdate = async (update: EditDockUpdate) => {
    if (!onUpdateTransactionsEditReferences) {
      throw new Error("Edit mode is unavailable in this view.");
    }
    await runDockMutation(selectedTransactions, () =>
      onUpdateTransactionsEditReferences(update),
    );
  };
  const amountSaveBlocksDock = useTransactionEditModeStore((state) =>
    selectedTransactions.some((transaction) =>
      state.pendingAmountTransactionIds.has(transaction.transaction_id),
    ),
  );
  // The checkmark follows the displayed rows; availability follows the editable result.
  const allCheckableTransactionsSelected =
    checkableTransactionIds.size > 0 &&
    Array.from(checkableTransactionIds).every((id) =>
      selectedTransactionIds.has(id),
    );
  const headerSelectionState = allCheckableTransactionsSelected
    ? true
    : selectedCount > 0
      ? "indeterminate"
      : false;

  const rowProps = useRovingRows({
    containerRef: rootRef,
    rowSelector: transactionRowSelector,
    entryFocus: paging ? entryFocus : undefined,
    onKeyDown: (transactionIndex, _row, event) => {
      const transaction = visibleTransactions[transactionIndex];
      if (!transaction) return;
      const editShortcut = {
        a: "account",
        c: "category",
        m: "member",
        t: "tags",
      }[event.key.toLowerCase()] as EditDockAction | undefined;
      if (
        editMode &&
        selectedTransactionIds.has(transaction.transaction_id) &&
        editShortcut &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey
      ) {
        event.preventDefault();
        setSelectedRowFocusIndex(transactionIndex);
        setEditDockOpenedFromRow(true);
        if (openMobileTableEditPanel()) {
          window.requestAnimationFrame(() => {
            setActiveEditDock(editShortcut);
          });
        } else {
          setActiveEditDock(editShortcut);
        }
        return;
      }
    },
    onActivate: (index, row, event) => {
      const transaction = visibleTransactions[index];
      if (!transaction) return;
      if (!editMode) onOpenTransaction(transaction, row);
      else if (selectableTransactions.has(transaction.transaction_id)) {
        if (event.key === " " && event.shiftKey)
          onExtendSelection?.(transaction.transaction_id);
        else onToggleSelection?.(transaction.transaction_id);
      }
    },
    onActiveChange: (index, _row, event) => {
      if (
        !editMode ||
        !event.shiftKey ||
        !["ArrowUp", "ArrowDown"].includes(event.key)
      )
        return;
      const previous = visibleTransactions.find(
        (transaction) =>
          String(transaction.transaction_id) ===
          event.currentTarget.dataset.transactionId,
      );
      const next = visibleTransactions[index];
      if (next)
        onExtendSelection?.(next.transaction_id, previous?.transaction_id);
    },
  });

  useEffect(() => {
    if (!editMode) {
      return;
    }
    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      const activeElement = document.activeElement;
      const pressedIn =
        event.target instanceof Element ? widgetIdFor(event.target) : undefined;
      const textEntryTarget =
        event.target instanceof HTMLElement &&
        event.target.matches(
          "input, textarea, select, [contenteditable='true']",
        );
      if (
        event.key.toLowerCase() === "a" &&
        (event.metaKey || event.ctrlKey) &&
        !event.altKey &&
        !textEntryTarget &&
        pressedIn === widgetId
      ) {
        event.preventDefault();
        onSelectPage?.();
        return;
      }
      // Outside every widget, as with nothing focused or on the compact Edit button, Escape is Edit mode's too.
      if (
        event.key === "Escape" &&
        !event.defaultPrevented &&
        (pressedIn === undefined || pressedIn === widgetId)
      ) {
        event.preventDefault();
        if (activeEditDock) {
          setActiveEditDock(undefined);
        } else if (selectedCount > 0) {
          if (activeElement instanceof HTMLElement) {
            const activeRow = activeElement.closest<HTMLTableRowElement>(
              transactionRowSelector,
            );
            const selectionAnchorRow =
              selectionAnchorId === undefined
                ? null
                : rootRef.current?.querySelector<HTMLTableRowElement>(
                    `[data-transaction-id="${selectionAnchorId}"]`,
                  );
            const focusTarget =
              activeRow ??
              selectionAnchorRow ??
              document.querySelector<HTMLElement>("[data-edit-mode-done]");
            focusTarget?.focus({ preventScroll: true });
          }
          onClearSelection?.();
        } else {
          onSetEditMode?.(false);
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [
    editMode,
    activeEditDock,
    onClearSelection,
    onSetEditMode,
    onSelectPage,
    selectedCount,
    selectionAnchorId,
    widgetId,
  ]);

  useEffect(() => {
    if (selectedCount === 0) {
      const frame = window.requestAnimationFrame(() => {
        setActiveEditDock(undefined);
      });
      return () => {
        window.cancelAnimationFrame(frame);
      };
    }
  }, [selectedCount]);

  // A reread can move the focused amount, such as a conflict that left the filter or a retry that returned; keep its
  // row, warning included, in view and clear of the compact toolbar.
  useLayoutEffect(() => {
    const active = document.activeElement;
    const row =
      active instanceof HTMLInputElement &&
      active.matches("input[data-testid$='-amount-input']") &&
      rootRef.current?.contains(active)
        ? active.closest<HTMLTableRowElement>(transactionRowSelector)
        : null;
    if (row) scrollRowIntoView(row);
  }, [visibleTransactions]);

  const closeDeleteConfirmation = () => {
    if (deleting) {
      return;
    }
    const opener = deleteDialog?.opener;
    setDeleteErrorMessage(undefined);
    setDeleteDialog(undefined);
    window.requestAnimationFrame(() => {
      focusWithoutTooltip(opener, { preventScroll: true });
    });
  };

  const confirmDelete = useCallback(async () => {
    if (!deleteDialog || !onDeleteTransaction) {
      return;
    }

    setDeleting(true);
    setDeleteErrorMessage(undefined);
    try {
      await onDeleteTransaction(deleteDialog.transaction);
      deletedRowFocusIndexRef.current = deleteDialog.rowIndex;
      setDeleteDialog(undefined);
    } catch (error) {
      setDeleteErrorMessage(
        error instanceof Error ? error.message : "The API request failed.",
      );
    } finally {
      setDeleting(false);
    }
  }, [deleteDialog, onDeleteTransaction]);

  const closeDismissConfirmation = () => {
    if (dismissing) {
      return;
    }
    const opener = dismissDialog?.opener;
    setDismissErrorMessage(undefined);
    setDismissDialog(undefined);
    window.requestAnimationFrame(() => {
      focusWithoutTooltip(opener, { preventScroll: true });
    });
  };

  const closeConfirmExpected = () => {
    if (confirmingExpectedTransactionId !== undefined) {
      return;
    }
    const opener = confirmDialog?.opener;
    setExpectedActionErrorMessage(undefined);
    setConfirmDialog(undefined);
    window.requestAnimationFrame(() => {
      focusWithoutTooltip(opener, { preventScroll: true });
    });
  };

  const confirmExpected = useCallback(
    async (actualDate: string) => {
      if (!confirmDialog || !onConfirmExpectedTransaction) {
        return;
      }
      const { rowIndex, transaction } = confirmDialog;
      if (!isMaterializedExpectedRecurringTransaction(transaction)) {
        return;
      }

      setConfirmingExpectedTransactionId(transaction.transaction_id);
      setExpectedActionErrorMessage(undefined);
      deletedRowFocusIndexRef.current = rowIndex;
      retainedRowFocusTransactionIdRef.current = transaction.transaction_id;
      try {
        await onConfirmExpectedTransaction(transaction, actualDate);
        setConfirmDialog(undefined);
      } catch (error) {
        deletedRowFocusIndexRef.current = undefined;
        retainedRowFocusTransactionIdRef.current = undefined;
        setExpectedActionErrorMessage(
          error instanceof Error ? error.message : "The API request failed.",
        );
      } finally {
        setConfirmingExpectedTransactionId(undefined);
      }
    },
    [confirmDialog, onConfirmExpectedTransaction],
  );

  const closeDeferProjection = () => {
    if (deferring) {
      return;
    }
    deferLoadGenerationRef.current += 1;
    const opener = deferDialog?.opener;
    setDeferDialog(undefined);
    setDeferDefinition(undefined);
    setDeferErrorMessage(undefined);
    setDeferLoading(false);
    window.requestAnimationFrame(() => {
      focusWithoutTooltip(opener, { preventScroll: true });
    });
  };

  const openDeferProjection = (
    transaction: Transaction,
    rowIndex: number,
    opener: HTMLElement,
  ) => {
    if (!onLoadRecurringDefinitionForProjection) {
      return;
    }
    const generation = deferLoadGenerationRef.current + 1;
    deferLoadGenerationRef.current = generation;
    setDeferDefinition(undefined);
    setDeferErrorMessage(undefined);
    setDeferLoading(true);
    setDeferDialog({ opener, rowIndex, transaction });
    void onLoadRecurringDefinitionForProjection(transaction)
      .then((definition) => {
        if (deferLoadGenerationRef.current === generation) {
          setDeferDefinition(definition);
        }
      })
      .catch((error: unknown) => {
        if (deferLoadGenerationRef.current === generation) {
          setDeferErrorMessage(
            error instanceof Error ? error.message : "The API request failed.",
          );
        }
      })
      .finally(() => {
        if (deferLoadGenerationRef.current === generation) {
          setDeferLoading(false);
        }
      });
  };

  const confirmNextProjection = async (
    transaction: Transaction,
    rowIndex: number,
  ) => {
    const definitionId = transaction.recurring_definition_id;
    if (definitionId == null || !onConfirmNextRecurringProjection) {
      return;
    }
    setProjectionConfirmError(undefined);
    deletedRowFocusIndexRef.current = rowIndex;
    try {
      retainedRowFocusTransactionIdRef.current =
        await onConfirmNextRecurringProjection(transaction, "row");
    } catch (error) {
      deletedRowFocusIndexRef.current = undefined;
      retainedRowFocusTransactionIdRef.current = undefined;
      setProjectionConfirmError({
        message:
          error instanceof Error ? error.message : "The API request failed.",
        transactionId: transaction.transaction_id,
      });
    }
  };

  const confirmDeferProjection = async (
    request: RecurringDefinitionDeferRequest,
  ) => {
    if (!deferDialog || !onDeferRecurringProjection) {
      return;
    }
    setDeferring(true);
    setDeferErrorMessage(undefined);
    deletedRowFocusIndexRef.current = deferDialog.rowIndex;
    try {
      retainedRowFocusTransactionIdRef.current =
        await onDeferRecurringProjection(deferDialog.transaction, request);
      setDeferDialog(undefined);
      setDeferDefinition(undefined);
    } catch (error) {
      deletedRowFocusIndexRef.current = undefined;
      retainedRowFocusTransactionIdRef.current = undefined;
      setDeferErrorMessage(
        error instanceof Error ? error.message : "The API request failed.",
      );
    } finally {
      setDeferring(false);
    }
  };

  const runRowAction = useCallback(
    async (
      transaction: Transaction,
      action: Exclude<RowBusyAction, "post">,
      opener: HTMLElement,
      run: () => Promise<void>,
    ) => {
      focusWithoutTooltip(opener, { preventScroll: true });
      setLifecycleActionsBusy((current) =>
        new Map(current).set(transaction.transaction_id, action),
      );
      setLifecycleActionErrorMessage(undefined);
      try {
        await run();
      } catch (error) {
        deletedRowFocusIndexRef.current = undefined;
        retainedRowFocusTransactionIdRef.current = undefined;
        setLifecycleActionErrorMessage(
          error instanceof Error ? error.message : "The API request failed.",
        );
      } finally {
        setLifecycleActionsBusy((current) => {
          const next = new Map(current);
          next.delete(transaction.transaction_id);
          return next;
        });
      }
    },
    [],
  );

  const changeLifecycle = (
    transaction: Transaction,
    action: "cancel" | "restore",
    opener: HTMLElement,
  ) => {
    if (!onChangeTransactionLifecycle) return;
    void runRowAction(transaction, action, opener, () =>
      onChangeTransactionLifecycle(transaction, action),
    );
  };

  const settleBankLine = (
    transaction: Transaction,
    action: "accept" | "confirm",
    rowIndex: number,
    opener: HTMLElement,
  ) => {
    if (!onSettleBankLine) return;
    deletedRowFocusIndexRef.current = rowIndex;
    retainedRowFocusTransactionIdRef.current = transaction.transaction_id;
    void runRowAction(transaction, action, opener, () =>
      onSettleBankLine(transaction, action),
    );
  };

  const restorePostFocus = useCallback(
    (transaction: Transaction, rowIndex: number, opener: HTMLElement) => {
      window.requestAnimationFrame(() => {
        window.requestAnimationFrame(() => {
          const activeElement = document.activeElement;
          const activeElementIsClosingDialog =
            activeElement instanceof HTMLElement &&
            activeElement.closest(
              "[data-slot='confirmation-dialog-content']",
            ) !== null;
          if (
            activeElement instanceof HTMLElement &&
            activeElement !== opener &&
            activeElement !== document.body &&
            !activeElementIsClosingDialog &&
            activeElement.matches(
              "a, button, input, select, textarea, [contenteditable='true'], " +
                "[tabindex]:not([tabindex='-1'])",
            )
          ) {
            return;
          }
          const row = rootRef.current?.querySelector<HTMLElement>(
            `[data-transaction-id="${transaction.transaction_id}"]`,
          );
          const liveOpener = opener.classList.contains("row-actions-overflow")
            ? row?.querySelector<HTMLElement>(".row-actions-overflow")
            : opener;
          if (
            liveOpener?.isConnected &&
            liveOpener.getClientRects().length > 0
          ) {
            focusWithoutTooltip(liveOpener, { preventScroll: true });
            return;
          }
          if (row) {
            row.focus({ preventScroll: true });
          } else {
            focusTransactionRowFallback(rootRef.current, rowIndex);
          }
        });
      });
    },
    [],
  );

  const closePostConfirmation = () => {
    if (
      postDialog &&
      lifecycleActionsBusy.get(postDialog.transaction.transaction_id) === "post"
    ) {
      return;
    }
    const dialog = postDialog;
    setPostErrorMessage(undefined);
    setPostDialog(undefined);
    if (dialog) {
      restorePostFocus(dialog.transaction, dialog.rowIndex, dialog.opener);
    }
  };

  const confirmPost = async () => {
    if (!postDialog || !onPostTransaction) {
      return;
    }
    const postedDate = settlementDateTimeToISO(
      postDialog.postedDateTime,
      postDialog.sourcePostedDate,
    );
    if (!postedDate) {
      setPostErrorMessage("Enter a valid posted date.");
      return;
    }
    const { opener, rowIndex, transaction } = postDialog;
    setPostDialog(undefined);
    setLifecycleActionsBusy((current) =>
      new Map(current).set(transaction.transaction_id, "post"),
    );
    setPostErrorMessage(undefined);
    setLifecycleActionErrorMessage(undefined);
    try {
      await onPostTransaction(transaction, postedDate);
    } catch (error) {
      setLifecycleActionErrorMessage(
        error instanceof Error ? error.message : "The API request failed.",
      );
    } finally {
      setLifecycleActionsBusy((current) => {
        const next = new Map(current);
        next.delete(transaction.transaction_id);
        return next;
      });
      restorePostFocus(transaction, rowIndex, opener);
    }
  };

  const confirmDismiss = useCallback(async () => {
    if (!dismissDialog || !onDismissExpectedTransaction) {
      return;
    }

    setDismissing(true);
    setDismissErrorMessage(undefined);
    deletedRowFocusIndexRef.current = dismissDialog.rowIndex;
    try {
      await onDismissExpectedTransaction(dismissDialog.transaction);
      setDismissDialog(undefined);
    } catch (error) {
      deletedRowFocusIndexRef.current = undefined;
      setDismissErrorMessage(
        error instanceof Error ? error.message : "The API request failed.",
      );
    } finally {
      setDismissing(false);
    }
  }, [dismissDialog, onDismissExpectedTransaction]);

  useLayoutEffect(() => {
    if (
      deleteDialog ||
      confirmDialog ||
      deferDialog ||
      dismissDialog ||
      deletedRowFocusIndexRef.current === undefined
    ) {
      return;
    }

    const rowIndex = deletedRowFocusIndexRef.current;
    const transactionId = retainedRowFocusTransactionIdRef.current;
    deletedRowFocusIndexRef.current = undefined;
    retainedRowFocusTransactionIdRef.current = undefined;
    focusTransactionRowFallback(
      rootRef.current,
      rowIndex,
      undefined,
      transactionId,
    );
  }, [confirmDialog, deferDialog, deleteDialog, dismissDialog, transactions]);

  useEffect(() => {
    if (!dateJumpAnchor) {
      consumedDateJumpAnchorRef.current = undefined;
      const timeout = window.setTimeout(() => {
        setDateJumpHighlight(undefined);
      });
      return () => {
        window.clearTimeout(timeout);
      };
    }

    if (consumedDateJumpAnchorRef.current === dateJumpAnchor || !transactions) {
      return;
    }

    const transaction = dateJumpTargetTransaction(
      transactions,
      dateJumpAnchor.date,
    );
    if (!transaction) {
      return;
    }

    const frame = window.requestAnimationFrame(() => {
      const row = rootRef.current?.querySelector<HTMLElement>(
        `[data-transaction-id="${transaction.transaction_id}"]`,
      );
      if (!row) {
        return;
      }

      consumedDateJumpAnchorRef.current = dateJumpAnchor;
      row.scrollIntoView({ block: "center" });
      setDateJumpHighlight({
        date: dateJumpAnchor.date,
        transactionId: transaction.transaction_id,
      });
    });

    return () => {
      window.cancelAnimationFrame(frame);
    };
  }, [dateJumpAnchor, transactions]);

  // The outline expires on its own clock, so a reread of the same rows cannot keep it.
  useEffect(() => {
    if (!dateJumpHighlight) return;
    const timeout = window.setTimeout(() => {
      setDateJumpHighlight(undefined);
    }, 2_000);
    return () => {
      window.clearTimeout(timeout);
    };
  }, [dateJumpHighlight]);

  const editDockSurface =
    editMode && onUpdateTransactionsEditRecordState ? (
      <MobileTableEditPanel>
        <TransactionEditDock
          activeEditor={activeEditDock}
          accountReplaceBlocked={amountDraftRetained}
          // Nothing is selectable until an editable result exists, so a visible selection waits for it.
          blocked={
            amountSaveBlocksDock ||
            pendingDockTransactionIds.size > 0 ||
            selectableTransactions.size === 0
          }
          blockedReason={
            selectableTransactions.size === 0 && refreshErrorMessage
              ? "Transactions could not be refreshed"
              : undefined
          }
          maps={maps}
          onApply={applyEditDockUpdate}
          onEditorChange={changeActiveEditDock}
          onSetReconciliation={(value) =>
            runDockMutation(selectedTransactions, () =>
              onUpdateTransactionsEditRecordState({
                kind: "reconciliation",
                value,
              }),
            )
          }
          onSetSettlement={(value) =>
            runDockMutation(selectedTransactions, () =>
              onUpdateTransactionsEditRecordState({
                kind: "settlement",
                value,
              }),
            )
          }
          selectedCount={selectedCount}
          selectedTransactions={selectedTransactions}
          selectedRowIndex={selectedRowFocusIndex}
          restoreFocusToRow={editDockOpenedFromRow}
          skipSummary={skipSummaryByAction}
        />
      </MobileTableEditPanel>
    ) : null;

  const scrollerClassName = paging && fillScrollerClassName;
  if (filterError) {
    return (
      <BrowserFrame
        {...noRowsRestoreTarget}
        dock={editDockSurface}
        paged={Boolean(paging)}
      >
        <div className={cn(scrollerClassName)}>
          <div className="border-destructive bg-card border-2 p-4" role="alert">
            {filterError}
          </div>
        </div>
      </BrowserFrame>
    );
  }

  const paginationFooter = paging ? (
    <MobileTableControls order="pagination">
      <div
        className="bg-card flex shrink-0 items-center justify-between gap-3 border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)] max-sm:flex-col max-sm:items-stretch @max-lg/browser:flex-col @max-lg/browser:items-stretch"
        data-testid="transactions-pagination-footer"
        tabIndex={-1}
      >
        <div className="flex items-center gap-2 text-sm">
          <label
            htmlFor={`${paging.widgetId}-page-size`}
            className="font-medium"
          >
            Rows
          </label>
          <Tooltip {...paginationTooltip}>
            <Select
              disabled={amountDraftRetained}
              value={String(pageSize)}
              onValueChange={(value) => {
                if (ready) paging.onPageSizeChange(Number(value));
              }}
            >
              <SelectTrigger
                aria-disabled={!ready || undefined}
                className="aria-disabled:border-muted-foreground aria-disabled:bg-muted aria-disabled:text-muted-foreground aria-disabled:cursor-not-allowed aria-disabled:shadow-none aria-disabled:active:translate-x-0 aria-disabled:active:translate-y-0"
                onPointerDown={(event) => {
                  if (!ready) event.preventDefault();
                }}
                onClick={(event) => {
                  if (!ready) event.preventDefault();
                }}
                onKeyDown={(event) => {
                  if (!ready && event.key !== "Tab" && event.key !== "Escape")
                    event.preventDefault();
                }}
                id={`${paging.widgetId}-page-size`}
                size="compact"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {transactionPageSizeOptions.map((option) => (
                  <SelectItem key={option} value={String(option)}>
                    {option}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Tooltip>
        </div>
        <div className="flex items-center gap-3">
          {loading ? (
            <span
              className="text-muted-foreground font-mono text-xs"
              data-testid="transactions-page-busy"
              role="status"
            >
              Loading
            </span>
          ) : null}
          <span className="text-muted-foreground font-mono text-sm">
            Page {page}
            {totalCount === undefined
              ? ""
              : ` of ${Math.max(1, Math.ceil(totalCount / pageSize))}`}
          </span>
          <Tooltip {...pageButtonTooltip}>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={
                pagingPending ? undefined : () => paging.onPageChange(page - 1)
              }
              aria-disabled={pagingPending || undefined}
              disabled={amountDraftRetained || (!pagingPending && page <= 1)}
            >
              Previous
            </Button>
          </Tooltip>
          <Tooltip {...pageButtonTooltip}>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={
                pagingPending ? undefined : () => paging.onPageChange(page + 1)
              }
              aria-disabled={pagingPending || undefined}
              disabled={amountDraftRetained || (!pagingPending && !hasNextPage)}
            >
              Next
            </Button>
          </Tooltip>
        </div>
      </div>
    </MobileTableControls>
  ) : null;

  if (loading && !transactions) {
    return (
      <BrowserFrame
        {...noRowsRestoreTarget}
        dock={editDockSurface}
        paged={Boolean(paging)}
      >
        <div className={cn(scrollerClassName)}>
          <TransactionTableSkeleton actions={Boolean(editor)} rows={6} />
        </div>
      </BrowserFrame>
    );
  }

  if (errorMessage) {
    return (
      <BrowserFrame
        {...noRowsRestoreTarget}
        dock={editDockSurface}
        paged={Boolean(paging)}
      >
        <div className={cn(scrollerClassName)}>
          <TransactionErrorCard
            heading={failure ?? "Transactions could not be loaded."}
            message={errorMessage}
            onRetry={onRetryRefresh}
            summary="API error"
          />
        </div>
      </BrowserFrame>
    );
  }

  if (visibleTransactions.length === 0) {
    const shown = page > 1 && totalCount ? pastEnd : empty;
    return (
      <BrowserFrame
        {...(shown?.action ? undefined : noRowsRestoreTarget)}
        ref={rootRef}
        dock={editDockSurface}
        paged={Boolean(paging)}
      >
        {refreshErrorMessage ? (
          <TransactionErrorCard
            heading={failure ?? "Transactions may be stale."}
            message={refreshErrorMessage}
            onRetry={onRetryRefresh}
            summary="Refresh error"
          />
        ) : null}
        <div
          className={cn(
            scrollerClassName,
            "border-border bg-card border p-10 text-center",
          )}
        >
          <EmptyStateSprite />
          <h2 className="text-pixel mt-4 text-base">{shown?.heading}</h2>
          <p className="text-muted-foreground mx-auto mt-2 max-w-md text-sm">
            {shown?.explanation}
          </p>
          {shown?.action ? <div className="mt-5">{shown.action}</div> : null}
        </div>
        {/* A reread can leave a later page past the end; Previous still leads back. */}
        {page > 1 ? paginationFooter : null}
      </BrowserFrame>
    );
  }

  return (
    <BrowserFrame
      ref={rootRef}
      aria-busy={loading ? "true" : undefined}
      data-transaction-refresh-pending={
        pageStale && !refreshErrorMessage ? "true" : undefined
      }
      dock={editDockSurface}
      paged={Boolean(paging)}
    >
      {refreshErrorMessage ? (
        <TransactionErrorCard
          heading={failure ?? "Transactions may be stale."}
          message={refreshErrorMessage}
          onRetry={onRetryRefresh}
          summary="Refresh error"
        />
      ) : null}
      <div
        className={cn(
          "transactions-table-scroll bg-card border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]",
          scrollerClassName,
        )}
        data-testid="transactions-table-scroll"
      >
        <table
          aria-multiselectable={editMode ? true : undefined}
          className={cn(
            "transactions-table w-full table-fixed border-collapse text-sm",
            editMode && "transactions-table--edit-mode",
            !editor && "transactions-table--preview",
            onSettleBankLine && "transactions-table--review",
          )}
        >
          <colgroup>
            {editMode ? (
              <col className="transactions-selection-column" />
            ) : null}
            <col className="transactions-class-column" />
            <col className="transactions-date-column" />
            <col className="transactions-description-column" />
            <col className="transactions-category-column" />
            <col className="transactions-tags-column" />
            <col className="transactions-member-column" />
            <col className="transactions-amount-column" />
            {editor ? <col className="transactions-actions-column" /> : null}
          </colgroup>
          <thead
            className={cn(
              "bg-[var(--table-header)]",
              paging && "roomy-shell:sticky roomy-shell:top-0 roomy-shell:z-10",
            )}
          >
            <tr className="font-heading text-foreground border-b-2 border-[var(--border-ink)] text-left text-xs font-semibold uppercase">
              {editMode ? (
                <th className="transactions-selection-column px-3 py-2">
                  {checkableTransactionIds.size > 0 ? (
                    <Checkbox
                      aria-disabled={
                        selectableTransactions.size === 0 || undefined
                      }
                      aria-label="Select page transactions"
                      className={unavailableCheckboxClassName}
                      checked={headerSelectionState}
                      onCheckedChange={
                        selectableTransactions.size > 0
                          ? onTogglePageSelection
                          : undefined
                      }
                    />
                  ) : null}
                </th>
              ) : null}
              <th className="transactions-class-column px-3 py-2">
                <span className="sr-only @min-[76rem]/transactions-table:not-sr-only">
                  Class
                </span>
              </th>
              <th className="transactions-date-column px-3 py-2">Date</th>
              <th className="transactions-description-column px-3 py-2">
                Description
              </th>
              <th className="transactions-category-column px-3 py-2">
                Category
              </th>
              <th className="transactions-tags-column px-3 py-2">Tags</th>
              <th className="transactions-member-column px-3 py-2">Member</th>
              <th className="transactions-amount-column px-3 py-2 text-right">
                Amount
              </th>
              {editor ? (
                <th className="transactions-actions-column px-3 py-2 text-right" />
              ) : null}
            </tr>
          </thead>
          <tbody>
            {visibleTransactions.map((transaction, transactionIndex) => {
              const title = transaction.display_title;
              const initiatedDate = formatInitiatedDateParts(
                transaction.initiated_date,
              );
              const memo = lineMemo(transaction);
              const category = lineCategory(transaction, maps);
              const tags = lineTags(transaction, maps);
              const member = lineMember(transaction, maps);
              const suggestion = onSettleBankLine
                ? transaction.category_suggestion
                : undefined;
              const suggestedCategory =
                suggestion && maps.categoriesById.get(suggestion.category_id);
              const settleAction =
                onSettleBankLine && bankLineAction(transaction, maps);
              const simpleAmountRecords =
                simpleTransactionAmountRecords(transaction);
              const retainedAmountEditorRecords = amountEditorRecords.get(
                transaction.transaction_id,
              );
              const editableAmountRecords =
                simpleAmountRecords ?? retainedAmountEditorRecords?.records;
              const displayStatus = lineStatus(transaction);
              const amounts = lineDisplayAmounts(transaction);
              const hasMoreParts = transactionHasMoreParts(transaction);
              const amountDeemphasized =
                displayStatus === "expected" ||
                displayStatus === "pending" ||
                displayStatus === "mixed" ||
                displayStatus === "cancelled";
              const lineInactive = displayStatus === "cancelled";
              const overdueExpected =
                displayStatus === "expected" &&
                transaction.initiated_date < today;
              const actionApplicability =
                transactionActionApplicability(transaction);
              const materializedExpected = actionApplicability.confirmExpected;
              const whollyPending = actionApplicability.post;
              const projectedRecurring =
                isProjectedRecurringTransaction(transaction);
              const projectionDeferAvailable =
                actionApplicability.deferProjection &&
                onDeferRecurringProjection !== undefined &&
                onLoadRecurringDefinitionForProjection !== undefined;
              const projectionConfirmAvailable =
                actionApplicability.confirmNextProjection &&
                onConfirmNextRecurringProjection !== undefined;
              const projectionWait =
                definitionActions &&
                definitionActionsWait(transaction, definitionActions);
              const lifecycleBusyAction = lifecycleActionsBusy.get(
                transaction.transaction_id,
              );
              const selectable = selectableTransactions.has(
                transaction.transaction_id,
              );
              const selected = selectedTransactionIds.has(
                transaction.transaction_id,
              );
              const canRetryAmount =
                amountEditPage !== undefined &&
                retainedAmountEditorRecords?.page === amountEditPage &&
                transaction.lifecycle_status === "active";
              const amountEditable =
                editableAmountRecords !== undefined &&
                (retainedAmountEditorRecords !== undefined ||
                  (transaction.lifecycle_status === "active" &&
                    amounts.length === 1));
              const expectedActionBusy =
                confirmingExpectedTransactionId !== undefined || dismissing;
              const categoryEditValue =
                category === "mixed" ? (
                  <MixedSentinel />
                ) : category ? (
                  <FqnPath value={category.fqn} variant="leaf-chip" />
                ) : null;
              const tagsEditValue =
                tags === "mixed" ? (
                  <MixedSentinel />
                ) : (
                  <TagChipsLine tags={tags} />
                );
              const memberEditValue =
                member === "mixed" ? (
                  <MixedSentinel />
                ) : member ? (
                  <MemberChip name={member.name} />
                ) : null;
              const rowHoverFill =
                transactionIndex % 2 === 0
                  ? "hover:bg-[color-mix(in_srgb,var(--card),var(--table-header)_28%)] data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--card),var(--table-header)_28%)]"
                  : "hover:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)] data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]";
              return (
                <tr
                  key={transaction.transaction_id}
                  className={cn(
                    "compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] border-b border-[var(--hairline)] align-middle",
                    dateJumpHighlight?.transactionId !==
                      transaction.transaction_id &&
                      "focus-visible:outline-none",
                    transactionIndex % 2 === 0 ? "bg-card" : "bg-[var(--band)]",
                    editMode
                      ? selectable
                        ? "cursor-pointer hover:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)] data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]"
                        : "cursor-default data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]"
                      : `cursor-pointer ${rowHoverFill}`,
                    editMode &&
                      selected &&
                      "bg-[color-mix(in_srgb,var(--band),var(--color-interactive-bright)_12%)] hover:bg-[color-mix(in_srgb,var(--band),var(--color-interactive-bright)_15%)] data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--color-interactive-bright)_15%)]",
                    dateJumpHighlight?.transactionId ===
                      transaction.transaction_id &&
                      "outline-2 outline-offset-[-2px] outline-[var(--ring)]",
                    lineInactive && "text-muted-foreground line-through",
                  )}
                  aria-disabled={
                    editMode &&
                    !selectable &&
                    retainedAmountEditorRecords === undefined
                      ? true
                      : undefined
                  }
                  aria-selected={editMode ? selected : undefined}
                  data-date-jump-anchor={
                    dateJumpHighlight?.transactionId ===
                    transaction.transaction_id
                      ? dateJumpHighlight.date
                      : undefined
                  }
                  data-transaction-id={transaction.transaction_id}
                  data-recurring-projection={
                    projectedRecurring ? "true" : undefined
                  }
                  data-transaction-row="true"
                  {...rowProps(transactionIndex, transaction.transaction_id)}
                  onClick={(event) => {
                    if (
                      isInteractiveTarget(event.target, event.currentTarget)
                    ) {
                      return;
                    }
                    if (editMode) {
                      if (!selectable) {
                        return;
                      }
                      if (event.shiftKey) {
                        onExtendSelection?.(transaction.transaction_id);
                      } else {
                        onToggleSelection?.(transaction.transaction_id);
                      }
                      return;
                    }
                    onOpenTransaction(transaction, event.currentTarget);
                  }}
                >
                  {editMode ? (
                    <td className="transactions-selection-column px-3 py-2">
                      {checkableTransactionIds.has(
                        transaction.transaction_id,
                      ) ? (
                        <Checkbox
                          aria-disabled={!selectable || undefined}
                          aria-label={`Select ${title}`}
                          className={unavailableCheckboxClassName}
                          checked={selected}
                          onClick={(event) => {
                            event.stopPropagation();
                            if (!selectable) return;
                            if (event.shiftKey) {
                              onExtendSelection?.(transaction.transaction_id);
                            } else {
                              onToggleSelection?.(transaction.transaction_id);
                            }
                          }}
                        />
                      ) : null}
                    </td>
                  ) : null}
                  <td className="transactions-class-column roomy-shell:@max-[26rem]/transactions-table:px-1 px-3 py-2">
                    <ClassIcon
                      transactionClass={transaction.transaction_class}
                    />
                  </td>
                  <td className="transactions-date-column px-3 py-2 font-mono">
                    <div>{initiatedDate.day}</div>
                    <div className="text-muted-foreground text-xs">
                      {initiatedDate.year}
                    </div>
                  </td>
                  <td className="transactions-description-column px-3 py-2">
                    <div className="transaction-description-layout min-w-0 items-center gap-1 min-[40rem]:flex">
                      <div
                        className="transaction-description-text min-w-0 flex-1"
                        data-testid="transaction-description-text"
                      >
                        <Tooltip
                          label={transactionAccountFqnContext(
                            transaction,
                            maps,
                          )}
                          className="block min-w-0"
                        >
                          <div
                            className="truncate font-medium"
                            data-testid="transaction-line-title"
                          >
                            {title}
                          </div>
                        </Tooltip>
                        {memo ? (
                          <>
                            <span
                              className="transaction-description-separator text-[var(--muted-foreground)] min-[40rem]:hidden"
                              aria-hidden="true"
                            >
                              ·
                            </span>
                            <Tooltip label={memo} className="block min-w-0">
                              <div
                                className="text-muted-foreground truncate text-xs"
                                data-testid="transaction-line-memo"
                              >
                                {memo}
                              </div>
                            </Tooltip>
                          </>
                        ) : null}
                        {suggestion && suggestedCategory ? (
                          <p className="transaction-description-suggestion text-xs wrap-anywhere">
                            Suggested: {suggestedCategory.fqn}, as on{" "}
                            {formatInitiatedDate(suggestion.initiated_date)}
                          </p>
                        ) : null}
                      </div>
                      {displayStatus ? (
                        <div
                          className="transaction-status-indicators flex shrink-0 items-center gap-1 whitespace-nowrap"
                          data-display-status={displayStatus}
                          data-testid="transaction-status-indicators"
                        >
                          <StatusIcon status={displayStatus} />
                          {overdueExpected ? <OverdueMarker /> : null}
                        </div>
                      ) : null}
                    </div>
                  </td>
                  <td className="transactions-category-column px-3 py-2">
                    {editMode ? (
                      categoryEditValue
                    ) : category === "mixed" ? (
                      <MixedSentinel />
                    ) : category ? (
                      <FqnPath
                        value={category.fqn}
                        variant="leaf-chip"
                        onActivate={
                          onFilterCategory
                            ? () => {
                                onFilterCategory(category.category_id);
                              }
                            : undefined
                        }
                      />
                    ) : null}
                  </td>
                  <td className="transactions-tags-column px-3 py-1">
                    <div className="min-w-0 overflow-visible pb-0.5">
                      {editMode ? (
                        tagsEditValue
                      ) : tags === "mixed" ? (
                        <MixedSentinel />
                      ) : (
                        <TagChipsLine tags={tags} onFilterTag={onFilterTag} />
                      )}
                    </div>
                  </td>
                  <td className="transactions-member-column px-3 py-2">
                    <div className="overflow-visible pb-0.5">
                      {editMode ? (
                        memberEditValue
                      ) : member === "mixed" ? (
                        <MixedSentinel />
                      ) : member ? (
                        <MemberChip
                          name={member.name}
                          onActivate={
                            onFilterMember
                              ? () => {
                                  onFilterMember(member.member_id);
                                }
                              : undefined
                          }
                        />
                      ) : null}
                    </div>
                  </td>
                  <td className="transactions-amount-column px-3 py-2 text-right align-middle">
                    <div
                      className={cn(
                        "flex min-w-0 items-end justify-end gap-1 overflow-visible",
                        amounts.length > 1
                          ? "flex-col"
                          : "flex-row flex-nowrap",
                      )}
                    >
                      {hasMoreParts ? (
                        <MorePartsIndicator transaction={transaction} />
                      ) : null}
                      {editMode &&
                      amountEditable &&
                      onUpdateTransactionAmount ? (
                        <TransactionAmountInput
                          disabled={
                            (!selectable && !canRetryAmount) ||
                            simpleAmountRecords === undefined ||
                            pendingDockTransactionIds.has(
                              transaction.transaction_id,
                            )
                          }
                          records={editableAmountRecords}
                          testIdPrefix={`transaction-${transaction.transaction_id}`}
                          transaction={transaction}
                          onInvalidChange={(invalid) => {
                            setTransactionAmountDraftInvalid(
                              transaction.transaction_id,
                              invalid,
                            );
                          }}
                          onPendingChange={(
                            pending,
                            successful,
                            staleConflict,
                          ) => {
                            setAmountEditorRecords((current) => {
                              const next = new Map(current);
                              if (successful || staleConflict === false) {
                                next.delete(transaction.transaction_id);
                              } else if (pending && simpleAmountRecords) {
                                next.set(transaction.transaction_id, {
                                  page: amountEditPage,
                                  records: simpleAmountRecords,
                                  transaction,
                                });
                              } else if (
                                staleConflict &&
                                retainedAmountEditorRecords
                              ) {
                                next.set(transaction.transaction_id, {
                                  ...retainedAmountEditorRecords,
                                  transaction,
                                });
                              }
                              return next;
                            });
                            setTransactionAmountSavePending(
                              transaction.transaction_id,
                              pending,
                              successful,
                            );
                          }}
                          onRecoverConflict={onRecoverTransactionAmountConflict}
                          onDiscardConflict={
                            onDiscardTransactionAmountConflict
                              ? async (current, onPageRefresh) => {
                                  await onDiscardTransactionAmountConflict(
                                    current,
                                    (visible) => {
                                      setAmountEditorRecords((records) => {
                                        const next = new Map(records);
                                        next.delete(current.transaction_id);
                                        return next;
                                      });
                                      window.requestAnimationFrame(() => {
                                        onPageRefresh?.(visible);
                                      });
                                    },
                                  );
                                }
                              : undefined
                          }
                          onSave={onUpdateTransactionAmount}
                        />
                      ) : (
                        <>
                          {amounts.map((amount, index) => (
                            <Fragment
                              key={`${displayAmountKey(amount)}:${index}`}
                            >
                              {!editMode && amountDisplayMode === "usd" ? (
                                amount.amount_usd === null ? (
                                  <UnavailableUsdAmountChip />
                                ) : (
                                  <AmountText
                                    amount={{
                                      amount: amount.amount_usd,
                                      currency: "USD",
                                    }}
                                    chip
                                    overflowTooltip
                                    className={cn(
                                      "max-w-full",
                                      hasMoreParts && "min-w-0",
                                      amountDeemphasized &&
                                        "text-muted-foreground bg-card",
                                    )}
                                    positiveSign={
                                      transaction.transaction_class !==
                                        "transfer" &&
                                      transaction.transaction_class !==
                                        "currency_exchange"
                                    }
                                    tone="neutral"
                                    truncate
                                  />
                                )
                              ) : (
                                <AmountText
                                  amount={amount}
                                  chip
                                  overflowTooltip={hasMoreParts || !editMode}
                                  className={cn(
                                    "max-w-full",
                                    hasMoreParts && "min-w-0",
                                    amountDeemphasized &&
                                      "text-muted-foreground bg-card",
                                  )}
                                  positiveSign={
                                    transaction.transaction_class !==
                                      "transfer" &&
                                    transaction.transaction_class !==
                                      "currency_exchange"
                                  }
                                  tone="neutral"
                                  truncate={hasMoreParts}
                                />
                              )}
                            </Fragment>
                          ))}
                        </>
                      )}
                    </div>
                  </td>
                  {editor ? (
                    <td className="transactions-actions-column px-3 py-2 text-right align-middle">
                      {editMode ||
                      (projectedRecurring &&
                        !projectionConfirmAvailable &&
                        !projectionDeferAvailable) ? null : (
                        <RowActions
                          foldable
                          actions={
                            materializedExpected
                              ? [
                                  {
                                    disabled: expectedActionBusy,
                                    disabledReason: expectedActionBusy
                                      ? "Expected transaction action in progress."
                                      : undefined,
                                    icon: <Check aria-hidden="true" />,
                                    label: expectedActionBusy
                                      ? "Confirming"
                                      : "Confirm expected",
                                    onSelect: (opener) => {
                                      setExpectedActionErrorMessage(undefined);
                                      setConfirmDialog({
                                        opener,
                                        rowIndex: transactionIndex,
                                        transaction,
                                      });
                                    },
                                  },
                                  {
                                    disabled: expectedActionBusy,
                                    disabledReason: expectedActionBusy
                                      ? "Expected transaction action in progress."
                                      : undefined,
                                    icon: <Close aria-hidden="true" />,
                                    label: "Dismiss expected",
                                    onSelect: (opener) => {
                                      setExpectedActionErrorMessage(undefined);
                                      setDismissErrorMessage(undefined);
                                      setDismissDialog({
                                        opener,
                                        rowIndex: transactionIndex,
                                        transaction,
                                      });
                                    },
                                  },
                                ]
                              : projectionConfirmAvailable ||
                                  projectionDeferAvailable
                                ? [
                                    ...(projectionConfirmAvailable
                                      ? [
                                          {
                                            disabled:
                                              projectionWait !== undefined,
                                            disabledReason:
                                              projectionWait?.reason,
                                            id: "confirm-next",
                                            icon: <Check aria-hidden="true" />,
                                            label: projectionWait?.confirming
                                              ? "Confirming"
                                              : "Confirm next",
                                            onSelect: () => {
                                              void confirmNextProjection(
                                                transaction,
                                                transactionIndex,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(projectionDeferAvailable
                                      ? [
                                          {
                                            disabled:
                                              projectionWait !== undefined,
                                            disabledReason:
                                              projectionWait?.reason,
                                            icon: (
                                              <Calendar aria-hidden="true" />
                                            ),
                                            label: "Defer",
                                            onSelect: (opener: HTMLElement) => {
                                              openDeferProjection(
                                                transaction,
                                                transactionIndex,
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                  ]
                                : [
                                    ...(settleAction
                                      ? [
                                          {
                                            disabled:
                                              Boolean(lifecycleBusyAction),
                                            disabledReason:
                                              lifecycleBusyAction &&
                                              rowBusyReasons[
                                                lifecycleBusyAction
                                              ],
                                            id: "settle-bank-line",
                                            icon: (
                                              <CheckDouble aria-hidden="true" />
                                            ),
                                            label:
                                              settleAction === "accept"
                                                ? "Accept"
                                                : "Confirm",
                                            onSelect: (opener: HTMLElement) => {
                                              settleBankLine(
                                                transaction,
                                                settleAction,
                                                transactionIndex,
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.edit &&
                                    onEditTransaction
                                      ? [
                                          {
                                            disabled:
                                              lifecycleBusyAction === "post",
                                            disabledReason:
                                              lifecycleBusyAction === "post"
                                                ? "Posting transaction."
                                                : undefined,
                                            icon: <Pencil aria-hidden="true" />,
                                            label: "Edit transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              onEditTransaction(
                                                transaction,
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.duplicate &&
                                    onDuplicateTransaction
                                      ? [
                                          {
                                            icon: <Copy aria-hidden="true" />,
                                            label: "Duplicate transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              onDuplicateTransaction(
                                                transaction,
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.createTemplate
                                      ? [
                                          {
                                            alwaysOverflow: true,
                                            icon: (
                                              <CardText aria-hidden="true" />
                                            ),
                                            label: "Create template",
                                            onSelect: (opener: HTMLElement) => {
                                              openNewTemplateEditor(
                                                opener,
                                                transactionTemplateRecordsFromTransaction(
                                                  transaction,
                                                ),
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.createRecurring
                                      ? [
                                          {
                                            alwaysOverflow: true,
                                            icon: <Repeat aria-hidden="true" />,
                                            label: "Create recurring",
                                            onSelect: (opener: HTMLElement) => {
                                              window.setTimeout(() => {
                                                openNewRecurringDefinitionEditor(
                                                  opener,
                                                  recurringDefinitionRecordsFromTransaction(
                                                    transaction,
                                                  ),
                                                );
                                              }, 0);
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.split &&
                                    onSplitTransaction
                                      ? [
                                          {
                                            alwaysOverflow: true,
                                            disabled:
                                              lifecycleBusyAction === "post",
                                            disabledReason:
                                              lifecycleBusyAction === "post"
                                                ? "Posting transaction."
                                                : undefined,
                                            icon: (
                                              <Scissors aria-hidden="true" />
                                            ),
                                            label: "Split transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              onSplitTransaction(
                                                transaction,
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(whollyPending
                                      ? [
                                          {
                                            disabled:
                                              Boolean(lifecycleBusyAction),
                                            disabledReason:
                                              lifecycleBusyAction &&
                                              lifecycleBusyAction !== "post"
                                                ? rowBusyReasons[
                                                    lifecycleBusyAction
                                                  ]
                                                : undefined,
                                            id: "post-transaction",
                                            icon: <Check aria-hidden="true" />,
                                            label:
                                              lifecycleBusyAction === "post"
                                                ? "Posting transaction"
                                                : "Post transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              setPostErrorMessage(undefined);
                                              const postedDate =
                                                defaultPostSettlementDateTimeValue();
                                              const openPostDialog = () => {
                                                setPostDialog({
                                                  opener,
                                                  postedDateTime:
                                                    postedDate.dateTime,
                                                  rowIndex: transactionIndex,
                                                  sourcePostedDate:
                                                    postedDate.sourceDate,
                                                  transaction,
                                                });
                                              };
                                              if (
                                                opener.classList.contains(
                                                  "row-actions-overflow",
                                                )
                                              ) {
                                                window.setTimeout(
                                                  openPostDialog,
                                                  0,
                                                );
                                              } else {
                                                openPostDialog();
                                              }
                                            },
                                          },
                                          {
                                            disabled:
                                              Boolean(lifecycleBusyAction),
                                            disabledReason:
                                              lifecycleBusyAction &&
                                              lifecycleBusyAction !== "cancel"
                                                ? rowBusyReasons[
                                                    lifecycleBusyAction
                                                  ]
                                                : undefined,
                                            id: "cancel-transaction",
                                            icon: <Close aria-hidden="true" />,
                                            label:
                                              lifecycleBusyAction === "cancel"
                                                ? "Cancelling transaction"
                                                : "Cancel transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              changeLifecycle(
                                                transaction,
                                                "cancel",
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.restore
                                      ? [
                                          {
                                            disabled:
                                              Boolean(lifecycleBusyAction),
                                            id: "restore-transaction",
                                            icon: <Reload aria-hidden="true" />,
                                            label:
                                              lifecycleBusyAction === "restore"
                                                ? "Restoring transaction"
                                                : "Restore transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              changeLifecycle(
                                                transaction,
                                                "restore",
                                                opener,
                                              );
                                            },
                                          },
                                        ]
                                      : []),
                                    ...(actionApplicability.delete
                                      ? [
                                          {
                                            alwaysOverflow: true,
                                            disabled:
                                              lifecycleBusyAction === "post",
                                            disabledReason:
                                              lifecycleBusyAction === "post"
                                                ? "Posting transaction."
                                                : undefined,
                                            icon: <Trash aria-hidden="true" />,
                                            label: "Delete transaction",
                                            onSelect: (opener: HTMLElement) => {
                                              setDeleteErrorMessage(undefined);
                                              setDeleteDialog({
                                                opener,
                                                rowIndex: transactionIndex,
                                                transaction,
                                              });
                                            },
                                          },
                                        ]
                                      : []),
                                  ]
                          }
                        />
                      )}
                    </td>
                  ) : null}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      {expectedActionErrorMessage && !confirmDialog ? (
        <div
          className="border-destructive bg-card border-2 p-3 text-sm shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">
            Expected transaction could not be confirmed.
          </p>
          <p className="text-muted-foreground mt-1">
            {expectedActionErrorMessage}
          </p>
        </div>
      ) : null}
      {projectionConfirmErrorMessage ? (
        <div
          className="border-destructive bg-card border-2 p-3 text-sm shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <p className="text-destructive font-semibold">
            Next occurrence could not be confirmed.
          </p>
          <p className="text-muted-foreground mt-1">
            {projectionConfirmErrorMessage}
          </p>
        </div>
      ) : null}
      {lifecycleActionErrorMessage ? (
        <div
          className="border-destructive bg-card text-destructive border-2 p-3 text-sm shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          {lifecycleActionErrorMessage}
        </div>
      ) : null}

      {paginationFooter}
      {editor ? (
        <>
          {postDialog ? (
            <TransactionPostDialog
              errorMessage={postErrorMessage}
              onConfirm={() => {
                void confirmPost();
              }}
              onOpenChange={(open) => {
                if (!open) {
                  closePostConfirmation();
                }
              }}
              onPostedDateTimeChange={(postedDateTime) => {
                setPostDialog((current) =>
                  current ? { ...current, postedDateTime } : current,
                );
                setPostErrorMessage(undefined);
              }}
              pending={
                lifecycleActionsBusy.get(
                  postDialog.transaction.transaction_id,
                ) === "post"
              }
              postedDateTime={postDialog.postedDateTime}
              transaction={postDialog.transaction}
            />
          ) : null}
          <ConfirmationDialog
            confirmIcon={<Trash aria-hidden="true" />}
            confirmLabel="Delete transaction"
            errorMessage={deleteErrorMessage}
            onConfirm={() => {
              void confirmDelete();
            }}
            onOpenChange={(open) => {
              if (!open) {
                closeDeleteConfirmation();
              }
            }}
            open={Boolean(deleteDialog)}
            pending={deleting}
            pendingLabel="Deleting"
            title="Delete transaction"
          >
            {deleteDialog ? (
              <TransactionDeleteDescription
                transaction={deleteDialog.transaction}
              />
            ) : null}
          </ConfirmationDialog>
          <ExpectedTransactionConfirmDialog
            errorMessage={expectedActionErrorMessage}
            onConfirm={(actualDate) => {
              void confirmExpected(actualDate);
            }}
            onOpenChange={(open) => {
              if (!open) closeConfirmExpected();
            }}
            open={Boolean(confirmDialog)}
            pending={confirmingExpectedTransactionId !== undefined}
            transaction={confirmDialog?.transaction}
          />
          <RecurringDefinitionDeferDialog
            definition={deferDefinition}
            errorMessage={deferErrorMessage}
            loading={deferLoading}
            onConfirm={(request) => {
              void confirmDeferProjection(request);
            }}
            onOpenChange={(open) => {
              if (!open) closeDeferProjection();
            }}
            open={Boolean(deferDialog)}
            pending={deferring}
          />
          <ConfirmationDialog
            confirmIcon={<Close aria-hidden="true" />}
            confirmLabel="Dismiss expected transaction"
            errorMessage={dismissErrorMessage}
            onConfirm={() => {
              void confirmDismiss();
            }}
            onOpenChange={(open) => {
              if (!open) {
                closeDismissConfirmation();
              }
            }}
            open={Boolean(dismissDialog)}
            pending={dismissing}
            pendingLabel="Dismissing"
            title="Dismiss expected transaction"
          >
            <p>
              {dismissDialog
                ? `${dismissDialog.transaction.display_title} scheduled ${formatInitiatedDate(
                    dismissDialog.transaction.initiated_date,
                  )}`
                : ""}
            </p>
            <p>This skips only this expected transaction.</p>
          </ConfirmationDialog>
        </>
      ) : null}
    </BrowserFrame>
  );
};
