import { DollarSign } from "lucide-react";
import {
  ArrowDown,
  ArrowUp,
  Calendar,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Close,
  Coins,
  Filter,
} from "pixelarticons/react";
import {
  type MouseEvent,
  type ReactNode,
  useContext,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import {
  focusWithoutTooltip,
  Tooltip as AppTooltip,
} from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { WidgetIdContext } from "@/features/overlay-focus";
import {
  transactionClasses,
  type TransactionFilters,
} from "@/models/transaction-filters";
import {
  type TransactionSort,
  type TransactionSortDirection,
  transactionSortOptions,
} from "@/models/transaction-sorting";
import type { LedgerLookupsSnapshot } from "@/store";

import { transactionClassLabel } from "./format";
import {
  hasActiveTransactionFilterChips,
  TransactionFilterControls,
} from "./transaction-filter-controls";
import { transactionDefaultsLoadingLabel } from "./transaction-page-position";
import { TransactionSearchInput } from "./transaction-search-input";
import type { TransactionAmountDisplayMode } from "./use-transaction-browser-page";
import type {
  TransactionListActions,
  useTransactionListUrl,
} from "./use-transaction-list-url";

export const transactionToolbarProps = (
  { filters, ready, bare, position }: ReturnType<typeof useTransactionListUrl>,
  actions: TransactionListActions,
  lookups: LedgerLookupsSnapshot | undefined,
) => ({
  bare,
  ready,
  filters,
  sort: position.sort,
  sortDirection: position.sortDirection,
  hasActiveFilterChips: hasActiveTransactionFilterChips(filters),
  filterControls: (
    <TransactionFilterControls
      filters={filters}
      lookups={lookups}
      onChange={actions.onChange}
    />
  ),
  onSearchChange: actions.onSearchChange,
  onTransactionClassesChange: actions.onTransactionClassesChange,
  onSortChange: actions.onSortChange,
  onSortDirectionChange: actions.onSortDirectionChange,
});

export interface TransactionEditControlsProps {
  readonly amountSavePending: boolean;
  readonly editMode: boolean;
  readonly onClearSelection: () => void;
  readonly onSelectPage: () => void;
  readonly onSetEditMode: (enabled: boolean) => void;
  readonly ready: boolean;
  readonly selectableCount: number;
  readonly selectedCount: number;
}

const pendingButtonProps = (ready: boolean) =>
  ready
    ? {}
    : {
        "aria-disabled": true,
        onClickCapture: (event: MouseEvent<HTMLButtonElement>) => {
          event.preventDefault();
          event.stopPropagation();
        },
      };

/** The Edit mode button, or in Edit mode the header that takes its place, with focus handed from one to the other. */
const useEditControls = (edit: TransactionEditControlsProps | undefined) => {
  const widgetId = useContext(WidgetIdContext);
  const editModeButtonRef = useRef<HTMLButtonElement>(null);
  const doneButtonRef = useRef<HTMLButtonElement>(null);
  const selectPageButtonRef = useRef<HTMLButtonElement>(null);
  const editMode = edit?.editMode;
  const previousEditModeRef = useRef(editMode);
  useLayoutEffect(() => {
    if (previousEditModeRef.current === editMode) return;
    previousEditModeRef.current = editMode;
    const frame = window.requestAnimationFrame(() => {
      (editMode
        ? (selectPageButtonRef.current ?? doneButtonRef.current)
        : editModeButtonRef.current
      )?.focus({ preventScroll: true });
    });
    return () => {
      window.cancelAnimationFrame(frame);
    };
  }, [editMode]);
  const clearSelectionAndRestoreFocus = () => {
    edit?.onClearSelection();
    window.requestAnimationFrame(() => {
      doneButtonRef.current?.focus({ preventScroll: true });
    });
  };

  if (!edit) return {};
  if (edit.editMode)
    return {
      header: (
        <div
          data-transaction-browser-edit-controls
          data-widget-slot-for={widgetId}
          data-testid="transaction-browser-edit-mode-header"
          className="flex min-h-10 animate-[toolbar-mode-swap_120ms_steps(2)] flex-wrap items-center gap-3 motion-reduce:animate-none"
        >
          <span className="font-heading text-foreground inline-flex min-h-7 items-center border-2 border-[var(--border-ink)] bg-[var(--color-interactive-bright)] px-2 text-xs font-semibold uppercase shadow-[var(--shadow-chip)]">
            Edit mode
          </span>
          <span
            className="font-heading text-sm font-semibold text-[var(--frame-foreground)] uppercase"
            aria-live="polite"
          >
            <span
              key={edit.selectedCount}
              className="inline-block animate-[score-pop_150ms_steps(2)] motion-reduce:animate-none"
            >
              {edit.selectedCount}
            </span>{" "}
            selected
          </span>
          {/* Stays mounted so focus survives a reread that leaves nothing selectable. */}
          <AppTooltip
            asChild
            hoverOnly
            label={
              edit.selectableCount > 0
                ? "Select page · Cmd/Ctrl+A (outside text fields, in the transaction table or dock)"
                : "No selectable transactions on this page"
            }
          >
            <Button
              ref={selectPageButtonRef}
              type="button"
              variant="outline"
              size="sm"
              aria-disabled={edit.selectableCount === 0 || undefined}
              onClick={edit.selectableCount > 0 ? edit.onSelectPage : undefined}
            >
              <Check aria-hidden="true" />
              Select page
            </Button>
          </AppTooltip>
          {edit.selectedCount > 0 ? (
            <AppTooltip
              asChild
              hoverOnly
              label="Clear selection · Esc after closing the dock editor"
            >
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={clearSelectionAndRestoreFocus}
              >
                <Close aria-hidden="true" />
                Clear
              </Button>
            </AppTooltip>
          ) : null}
          <AppTooltip
            className="ml-auto"
            label={
              edit.amountSavePending
                ? "Exit after the amount update finishes"
                : "Done · Esc after closing the dock editor and clearing selection"
            }
            hoverOnly={!edit.amountSavePending}
            focusable={false}
          >
            <Button
              ref={doneButtonRef}
              type="button"
              size="sm"
              data-edit-mode-done
              onClick={() => {
                edit.onSetEditMode(false);
              }}
            >
              Done
            </Button>
          </AppTooltip>
        </div>
      ),
    };
  return {
    button: (
      <AppTooltip
        asChild
        disabled={edit.ready}
        label={transactionDefaultsLoadingLabel}
      >
        <Button
          ref={editModeButtonRef}
          {...pendingButtonProps(edit.ready)}
          type="button"
          variant="outline"
          size="lg"
          aria-pressed="false"
          onClick={() => edit.onSetEditMode(true)}
        >
          <Check aria-hidden="true" />
          Edit mode
        </Button>
      </AppTooltip>
    ),
  };
};

/** The Edit controls of a full browser that names no controls widget, apart from any search and filter row. */
export const TransactionEditControls = (
  props: TransactionEditControlsProps,
) => {
  const { button, header } = useEditControls(props);
  return header ?? button;
};

interface TransactionBrowserToolbarProps {
  readonly bare: boolean;
  readonly ready: boolean;
  readonly amountDisplayMode: TransactionAmountDisplayMode;
  readonly dateJumpLoading?: boolean;
  readonly dateJumpEnabled?: boolean;
  readonly dateJumpError?: string;
  readonly dateJumpValue?: string;
  /** Only a table that writes offers Edit mode. */
  readonly editControls?: TransactionEditControlsProps;
  readonly extraControls?: ReactNode;
  readonly filterControls: ReactNode;
  readonly filterError?: string;
  readonly hasActiveFilterChips: boolean;
  readonly filters: TransactionFilters;
  readonly idPrefix: string;
  readonly onClearFilterChips: () => void;
  readonly onDateJumpNext?: (trigger: HTMLButtonElement) => void;
  readonly onDateJumpPrevious?: (trigger: HTMLButtonElement) => void;
  readonly onDateJumpToday?: (trigger: HTMLButtonElement) => void;
  readonly onDateJumpValueChange?: (value: string) => void;
  readonly onSearchChange: (value: string) => void;
  readonly onSortChange: (sort: TransactionSort) => void;
  readonly onSortDirectionChange: (direction: TransactionSortDirection) => void;
  readonly onToggleAmountDisplayMode: () => void;
  readonly onTransactionClassesChange: (
    classes: TransactionFilters["classes"],
  ) => void;
  readonly sort: TransactionSort;
  readonly sortDirection: TransactionSortDirection;
}

export const TransactionBrowserToolbar = ({
  ready,
  bare,
  amountDisplayMode,
  dateJumpLoading,
  dateJumpEnabled: dateSortEnabled,
  dateJumpError,
  filterError,
  dateJumpValue,
  editControls,
  extraControls,
  filterControls,
  hasActiveFilterChips,
  filters,
  idPrefix,
  onClearFilterChips,
  onDateJumpNext,
  onDateJumpPrevious,
  onDateJumpToday,
  onDateJumpValueChange,
  onSearchChange,
  onSortChange,
  onSortDirectionChange,
  onToggleAmountDisplayMode,
  onTransactionClassesChange,
  sort,
  sortDirection,
}: TransactionBrowserToolbarProps) => {
  const [filterBarOpen, setFilterBarOpen] = useState(false);
  const [sortPopoverOpen, setSortPopoverOpen] = useState(false);
  const sortFieldLabel =
    sort === "initiated_date"
      ? "Date"
      : sort === "created_at"
        ? "Created"
        : "Updated";
  const classFilterLabel =
    filters.classes.length === 0
      ? "All classes"
      : filters.classes.map(transactionClassLabel).join(", ");
  const pendingProps = pendingButtonProps(ready);
  const dateJumpDisabledReason = !ready
    ? transactionDefaultsLoadingLabel
    : (filterError ??
      (!dateSortEnabled
        ? "Date jumping requires Date sorting with newest first"
        : dateJumpLoading
          ? "A date jump is in progress"
          : null));
  const dateJumpDisabled = dateJumpDisabledReason !== null;
  const edit = useEditControls(editControls);
  const editMode = edit.header !== undefined;
  const classTriggerRef = useRef<HTMLButtonElement>(null);
  const sortTriggerRef = useRef<HTMLButtonElement>(null);
  const sortOutsideFocusTargetRef = useRef<HTMLElement>(null);
  const restoreSortTriggerFocusRef = useRef(true);
  const previousEditModeRef = useRef(editMode);
  const showFilterBar = !editMode && (filterBarOpen || hasActiveFilterChips);

  useLayoutEffect(() => {
    if (previousEditModeRef.current === editMode) return;
    previousEditModeRef.current = editMode;
    const frame = window.requestAnimationFrame(() => {
      setFilterBarOpen(!editMode && hasActiveFilterChips);
    });
    return () => {
      window.cancelAnimationFrame(frame);
    };
  }, [editMode, hasActiveFilterChips]);

  useLayoutEffect(() => {
    if (!hasActiveFilterChips) return;
    const frame = window.requestAnimationFrame(() => {
      setFilterBarOpen(true);
    });
    return () => {
      window.cancelAnimationFrame(frame);
    };
  }, [hasActiveFilterChips]);

  return (
    <div className="flex flex-col gap-3">
      {edit.header ?? (
        <div
          data-testid="transaction-browser-toolbar-row"
          className="flex animate-[toolbar-mode-swap_120ms_steps(2)] flex-wrap items-end gap-3 motion-reduce:animate-none"
        >
          <div className="flex min-w-[11rem] flex-col gap-1">
            <label
              htmlFor={`${idPrefix}-search`}
              className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
            >
              Search
            </label>
            <TransactionSearchInput
              bare={bare}
              ready={ready}
              id={`${idPrefix}-search`}
              onSearchChange={onSearchChange}
              value={filters.search ?? ""}
            />
          </div>
          {onDateJumpValueChange ? (
            <div className="flex flex-col gap-1">
              <label
                htmlFor={`${idPrefix}-date-jump`}
                className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
              >
                Go to day
              </label>
              <div className="flex items-center gap-1">
                <AppTooltip
                  asChild
                  label={dateJumpDisabledReason ?? "Previous day"}
                >
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-lg"
                    aria-label="Previous day"
                    aria-disabled={dateJumpDisabled || undefined}
                    onClick={(event) => {
                      if (dateJumpDisabled) return;
                      onDateJumpPrevious?.(event.currentTarget);
                    }}
                  >
                    <ChevronLeft aria-hidden="true" />
                  </Button>
                </AppTooltip>
                <AppTooltip
                  asChild
                  label={dateJumpDisabledReason ?? "Choose a day"}
                >
                  <input
                    id={`${idPrefix}-date-jump`}
                    type="date"
                    className="bg-card text-foreground aria-disabled:bg-muted aria-disabled:text-muted-foreground h-9 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)] aria-disabled:cursor-not-allowed aria-disabled:border-[var(--muted-foreground)] aria-disabled:shadow-none"
                    value={dateJumpValue}
                    aria-busy={dateJumpLoading}
                    aria-describedby={
                      dateJumpError ? `${idPrefix}-date-jump-error` : undefined
                    }
                    aria-invalid={dateJumpError ? true : undefined}
                    aria-disabled={dateJumpDisabled || undefined}
                    readOnly={dateJumpDisabled}
                    onChange={(event) => {
                      onDateJumpValueChange(event.target.value);
                    }}
                    onKeyDown={(event) => {
                      if (event.key !== "Enter" || dateJumpDisabled) {
                        return;
                      }
                      event.preventDefault();
                      onDateJumpValueChange(event.currentTarget.value);
                    }}
                  />
                </AppTooltip>
                <AppTooltip
                  asChild
                  label={dateJumpDisabledReason ?? "Next day"}
                >
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-lg"
                    aria-label="Next day"
                    aria-disabled={dateJumpDisabled || undefined}
                    onClick={(event) => {
                      if (dateJumpDisabled) return;
                      onDateJumpNext?.(event.currentTarget);
                    }}
                  >
                    <ChevronRight aria-hidden="true" />
                  </Button>
                </AppTooltip>
                <AppTooltip asChild label={dateJumpDisabledReason ?? "Today"}>
                  <Button
                    type="button"
                    variant="outline"
                    size="lg"
                    aria-label="Today"
                    aria-disabled={dateJumpDisabled || undefined}
                    onClick={(event) => {
                      if (dateJumpDisabled) return;
                      onDateJumpToday?.(event.currentTarget);
                    }}
                  >
                    <Calendar data-icon="inline-start" aria-hidden="true" />
                    <span className="hidden sm:inline">Today</span>
                  </Button>
                </AppTooltip>
              </div>
              {dateJumpError ? (
                <p
                  id={`${idPrefix}-date-jump-error`}
                  className="bg-card text-destructive border-destructive max-w-72 border-2 px-2 py-1 text-xs"
                  role="alert"
                >
                  {dateJumpError}
                </p>
              ) : null}
            </div>
          ) : null}
          <div className="flex flex-col gap-1">
            <label
              htmlFor={`${idPrefix}-class`}
              className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
            >
              Class
            </label>
            <Popover modal>
              <AppTooltip
                label={
                  ready ? classFilterLabel : transactionDefaultsLoadingLabel
                }
                asChild
              >
                <PopoverTrigger asChild>
                  <Button
                    ref={classTriggerRef}
                    {...pendingProps}
                    id={`${idPrefix}-class`}
                    type="button"
                    variant="outline"
                    size="lg"
                    aria-label={`Class: ${classFilterLabel}`}
                    className="min-w-32 justify-between"
                  >
                    <span className="max-w-48 truncate">
                      {classFilterLabel}
                    </span>
                    <ChevronDown aria-hidden="true" data-icon="inline-end" />
                  </Button>
                </PopoverTrigger>
              </AppTooltip>
              <PopoverContent
                compactBack
                aria-label="Transaction classes"
                className="compact-shell:p-3 w-56 space-y-1 p-2"
                onCloseAutoFocus={(event) => {
                  event.preventDefault();
                  focusWithoutTooltip(classTriggerRef.current);
                }}
              >
                {transactionClasses.map((transactionClass) => {
                  const selected = filters.classes.includes(transactionClass);
                  return (
                    <label
                      key={transactionClass}
                      className="flex min-h-8 cursor-pointer items-center gap-3 px-2 font-mono text-sm hover:bg-[var(--color-interactive-bright)]"
                    >
                      <Checkbox
                        checked={selected}
                        onCheckedChange={() => {
                          const selectedClasses = new Set(filters.classes);
                          if (selected) {
                            selectedClasses.delete(transactionClass);
                          } else {
                            selectedClasses.add(transactionClass);
                          }
                          onTransactionClassesChange(
                            transactionClasses.filter((candidate) =>
                              selectedClasses.has(candidate),
                            ),
                          );
                        }}
                      />
                      {transactionClassLabel(transactionClass)}
                    </label>
                  );
                })}
              </PopoverContent>
            </Popover>
          </div>
          {extraControls}
          <div className="flex h-9 items-end gap-2">
            <Popover
              open={sortPopoverOpen}
              onOpenChange={(open) => {
                if (open) {
                  sortOutsideFocusTargetRef.current = null;
                  restoreSortTriggerFocusRef.current = true;
                }
                setSortPopoverOpen(open);
              }}
            >
              <AppTooltip
                asChild
                disabled={sortPopoverOpen}
                label={
                  ready ? "Sort transactions" : transactionDefaultsLoadingLabel
                }
              >
                <PopoverTrigger asChild>
                  <Button
                    ref={sortTriggerRef}
                    {...pendingProps}
                    type="button"
                    variant="outline"
                    size="icon-lg"
                    aria-label={`Sort transactions: ${sort === "initiated_date" ? "initiated" : sort === "created_at" ? "created" : "updated"}, ${sortDirection === "desc" ? "newest first" : "oldest first"}`}
                  >
                    {sortDirection === "desc" ? (
                      <ArrowDown aria-hidden="true" />
                    ) : (
                      <ArrowUp aria-hidden="true" />
                    )}
                    <span
                      aria-hidden="true"
                      className="font-mono text-[0.65rem] leading-none"
                    >
                      {sortFieldLabel.charAt(0)}
                    </span>
                  </Button>
                </PopoverTrigger>
              </AppTooltip>
              <PopoverContent
                compactBack
                aria-label="Sort transactions"
                className="w-60 space-y-3"
                align="end"
                onCloseAutoFocus={(event) => {
                  if (!restoreSortTriggerFocusRef.current) {
                    event.preventDefault();
                    restoreSortTriggerFocusRef.current = true;
                    const outsideFocusTarget =
                      sortOutsideFocusTargetRef.current;
                    sortOutsideFocusTargetRef.current = null;
                    if (outsideFocusTarget?.isConnected) {
                      focusWithoutTooltip(outsideFocusTarget);
                    }
                    return;
                  }
                  event.preventDefault();
                  focusWithoutTooltip(sortTriggerRef.current);
                }}
                onInteractOutside={(event) => {
                  if (
                    !(event.target instanceof Node) ||
                    !sortTriggerRef.current?.contains(event.target)
                  ) {
                    const outsideTarget = event.detail.originalEvent.target;
                    const outsideFocusTarget =
                      outsideTarget instanceof HTMLElement
                        ? outsideTarget.closest<HTMLElement>(
                            "button, a[href], input, textarea, select, [tabindex]:not([tabindex='-1'])",
                          )
                        : null;
                    sortOutsideFocusTargetRef.current = outsideFocusTarget;
                    restoreSortTriggerFocusRef.current =
                      outsideFocusTarget === null;
                  }
                }}
              >
                <div className="space-y-2">
                  <p className="text-muted-foreground font-heading text-xs font-semibold uppercase">
                    Sort field
                  </p>
                  <div className="grid grid-cols-3 gap-1">
                    {transactionSortOptions.map((option) => (
                      <Button
                        key={option}
                        type="button"
                        variant="outline"
                        size="sm"
                        aria-pressed={sort === option}
                        className="aria-pressed:bg-[var(--table-header)]"
                        onClick={() => {
                          onSortChange(option);
                        }}
                      >
                        {option === "initiated_date"
                          ? "Date"
                          : option === "created_at"
                            ? "Created"
                            : "Updated"}
                      </Button>
                    ))}
                  </div>
                </div>
                <div className="space-y-2">
                  <p className="text-muted-foreground font-heading text-xs font-semibold uppercase">
                    Order
                  </p>
                  <div className="grid grid-cols-2 gap-1">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      aria-pressed={sortDirection === "desc"}
                      className="aria-pressed:bg-[var(--table-header)]"
                      onClick={() => {
                        onSortDirectionChange("desc");
                      }}
                    >
                      Newest first
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      aria-pressed={sortDirection === "asc"}
                      className="aria-pressed:bg-[var(--table-header)]"
                      onClick={() => {
                        onSortDirectionChange("asc");
                      }}
                    >
                      Oldest first
                    </Button>
                  </div>
                </div>
              </PopoverContent>
            </Popover>
            <AppTooltip
              asChild
              label={
                amountDisplayMode === "usd"
                  ? "Show native values"
                  : "Show values in USD"
              }
            >
              <Button
                type="button"
                variant="outline"
                size="icon-lg"
                aria-label="USD display mode"
                aria-pressed={amountDisplayMode === "usd"}
                className="aria-pressed:bg-[var(--table-header)]"
                data-testid="transaction-amount-display-toggle"
                onClick={onToggleAmountDisplayMode}
              >
                {amountDisplayMode === "usd" ? (
                  <DollarSign aria-hidden="true" />
                ) : (
                  <Coins aria-hidden="true" />
                )}
              </Button>
            </AppTooltip>
            {edit.button}
            <AppTooltip
              asChild
              label={
                !ready
                  ? transactionDefaultsLoadingLabel
                  : showFilterBar
                    ? "Close filters"
                    : "Open filters"
              }
            >
              <Button
                type="button"
                variant="outline"
                size="icon-lg"
                {...pendingProps}
                aria-label={showFilterBar ? "Close filters" : "Open filters"}
                onClick={() => {
                  if (showFilterBar) {
                    if (hasActiveFilterChips) {
                      onClearFilterChips();
                    }
                    setFilterBarOpen(false);
                    return;
                  }

                  setFilterBarOpen(true);
                }}
              >
                {showFilterBar ? (
                  <Close aria-hidden="true" />
                ) : (
                  <Filter aria-hidden="true" />
                )}
              </Button>
            </AppTooltip>
          </div>
        </div>
      )}
      {showFilterBar ? (
        <div
          data-testid="transaction-browser-filter-bar"
          className="bg-card text-foreground relative max-h-[min(20svh,12rem)] overflow-y-auto border-2 border-[var(--border-ink)] p-3 shadow-[var(--shadow-pixel)]"
        >
          <div inert={!ready} className={ready ? undefined : "invisible"}>
            {filterControls}
          </div>
          {!ready ? (
            <span
              role="status"
              className="text-muted-foreground absolute inset-3 flex items-center text-sm"
            >
              {transactionDefaultsLoadingLabel}
            </span>
          ) : null}
        </div>
      ) : null}
    </div>
  );
};
