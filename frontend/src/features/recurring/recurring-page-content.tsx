import {
  Calendar,
  Check,
  Close,
  MagicEdit,
  Play,
  Power,
  Reload,
  Repeat,
} from "pixelarticons/react";
import { useCallback, useMemo, useRef, useState } from "react";

import {
  apiErrorMessage,
  type RecurringDefinition,
  type RecurringScheduleRule,
} from "@/api";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { isInteractiveTarget } from "@/components/link-activation";
import {
  fillScrollerClassName,
  fillStateClassName,
  referenceTableFrameClassName,
} from "@/components/reference-table-frame";
import { type RowAction, RowActions } from "@/components/row-actions";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useTableEntryFocus } from "@/features/app-shell";
import { refreshFeaturedBalances } from "@/features/featured-balances";
import {
  AmountText,
  displayAmountKey,
  FqnPath,
  MixedAmounts,
  publishRecurringDefinitionMutation,
  refreshTransactionLists,
} from "@/features/ledger";
import { refreshReview } from "@/features/match-links";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
  useWidgetShortcutGroup,
} from "@/features/overlay-focus";
import { refreshOverview } from "@/features/overview";
import { refreshProviderStatus } from "@/features/provider-status";
import { useRovingRows } from "@/hooks/use-roving-rows";
import { cn } from "@/lib/utils";
import {
  invalidateAccountHeaders,
  invalidateAllAccountRegisterPages,
  invalidateAllAccountTransactionCache,
  invalidateGroupRegisterPages,
  refreshManagementLists,
  type ShortcutGroup,
} from "@/store";
import { formatLocalCivilDate } from "@/utils/date";

import {
  cancelDefinition,
  confirmNextDefinition,
  deferDefinition,
  type DefinitionActionResult,
  setDefinitionPaused,
  useClearOnDefinitionEditorClose,
  useConfirmingDefinitionIds,
} from "./recurring-definition-actions";
import {
  RecurringDefinitionDeferDialog,
  type RecurringDefinitionIntervalCadence,
  recurringDefinitionIntervalCadence,
} from "./recurring-definition-defer-dialog";
import type { useRecurringDefinitionsResource } from "./use-recurring-definitions-resource";

interface RecurringPageContentProps {
  readonly errorMessage: string | undefined;
  readonly filtered: boolean;
  readonly loading: boolean;
  readonly onClearFilter: () => void;
  readonly editor?: {
    readonly onEdit: (
      definition: RecurringDefinition,
      opener: HTMLElement,
    ) => void;
    readonly onNotice: (message: string, tone?: "error" | "success") => void;
  };
  readonly retry: () => void;
  readonly whenSettled: (apply: () => void) => void;
  readonly snapshot: ReturnType<
    typeof useRecurringDefinitionsResource
  >["snapshot"];
}

interface ActionTarget {
  readonly definition: RecurringDefinition;
  readonly opener: OverlayOpener;
}

type DefinitionAction = "cancel" | "confirm" | "defer" | "pause" | "resume";

const ruleValue = (rule: RecurringScheduleRule, key: string): unknown =>
  rule[key];

const scheduleKind = (rule: RecurringScheduleRule): string | undefined => {
  const kind = ruleValue(rule, "kind");
  return typeof kind === "string" ? kind : undefined;
};

const pluralUnit = (
  unit: RecurringDefinitionIntervalCadence["unit"],
  every: number,
): string => {
  const label = unit.toLowerCase();
  return every === 1 ? label : `${label}s`;
};

const scheduleSummary = (definition: RecurringDefinition): string => {
  const rule = definition.schedule_rule;
  if (definition.schedule_class === "interval") {
    const cadence = recurringDefinitionIntervalCadence(definition);
    return cadence
      ? `Every ${cadence.every} ${pluralUnit(cadence.unit, cadence.every)}`
      : "Interval schedule";
  }
  if (scheduleKind(rule) === "last_day_of_month") {
    return "Last day of month";
  }
  const day = ruleValue(rule, "day");
  return typeof day === "number" &&
    Number.isInteger(day) &&
    day >= 1 &&
    day <= 31
    ? `Monthly on the ${day}${ordinalSuffix(day)}`
    : "Monthly schedule";
};

const ordinalSuffix = (day: number): string => {
  if (day % 100 >= 11 && day % 100 <= 13) {
    return "th";
  }
  switch (day % 10) {
    case 1:
      return "st";
    case 2:
      return "nd";
    case 3:
      return "rd";
    default:
      return "th";
  }
};

const invalidateRecurringDefinitionMutationCaches = () => {
  publishRecurringDefinitionMutation();
  invalidateAllAccountRegisterPages();
  invalidateAllAccountTransactionCache();
  invalidateGroupRegisterPages();
};

export const refreshAfterRecurringDefinitionMutation = async () => {
  invalidateRecurringDefinitionMutationCaches();
  await Promise.all([refreshManagementLists(), refreshTransactionLists()]);
};

export const refreshAfterRecurringDefinitionConfirmation = async () => {
  invalidateAccountHeaders();
  invalidateRecurringDefinitionMutationCaches();
  await Promise.all([
    refreshFeaturedBalances(),
    refreshOverview(),
    refreshManagementLists(),
    refreshProviderStatus(),
    refreshReview(),
  ]);
};

export const revealRecurringDefinitionActionRow = (opener: HTMLElement) => {
  const row = opener.closest("tr");
  row?.scrollIntoView({ block: "nearest" });

  const table = row?.closest("table");
  const scrollContainer = table?.parentElement;
  const header = table?.querySelector("thead");
  if (!row || !scrollContainer || !header) {
    return;
  }

  const revealBelowStickyHeader = () => {
    if (!row.isConnected) {
      return;
    }
    const rowBounds = row.getBoundingClientRect();
    const containerBounds = scrollContainer.getBoundingClientRect();
    const headerBounds = header.getBoundingClientRect();
    const visibleTop = Math.max(containerBounds.top, headerBounds.bottom);
    if (rowBounds.top < visibleTop) {
      scrollContainer.scrollTop += Math.floor(rowBounds.top - visibleTop) - 1;
    } else if (rowBounds.bottom > containerBounds.bottom) {
      scrollContainer.scrollTop +=
        Math.ceil(rowBounds.bottom - containerBounds.bottom) + 1;
    }
  };
  revealBelowStickyHeader();
  window.requestAnimationFrame(revealBelowStickyHeader);
};

/**
 * Below 48rem of its own width the table drops its header band and each row becomes two tiers of the same cells: status,
 * next date, amount and folded actions, then the definition path and its schedule.
 */
const tableContainerClassName = "@container/definitions";
const rowClassName = (actions: boolean) =>
  cn(
    "@max-3xl/definitions:grid @max-3xl/definitions:items-center @max-3xl/definitions:py-1",
    actions
      ? "@max-3xl/definitions:grid-cols-[auto_minmax(min-content,1fr)_auto_2.5rem]"
      : "@max-3xl/definitions:grid-cols-[auto_minmax(min-content,1fr)_auto]",
  );
const cellClassName = {
  definition:
    "min-w-0 px-3 py-2 align-middle @max-3xl/definitions:order-1 @max-3xl/definitions:col-span-full @max-3xl/definitions:pb-0.5",
  schedule:
    "px-3 py-2 align-middle font-mono @max-3xl/definitions:order-1 @max-3xl/definitions:text-muted-foreground @max-3xl/definitions:col-span-full @max-3xl/definitions:pt-0",
  status: "px-3 py-2 align-middle @max-3xl/definitions:pr-2",
  next: "px-3 py-2 align-middle font-mono @max-3xl/definitions:px-0",
  amount: "px-3 py-2 text-right align-middle @max-3xl/definitions:pl-1",
  actions: "px-3 py-2 align-middle @max-3xl/definitions:pl-0",
};
/** On the compact first tier a long amount wraps inside its chip, so the actions keep their column. */
const amountChipClassName =
  "@max-3xl/definitions:h-auto @max-3xl/definitions:min-h-7 @max-3xl/definitions:flex-wrap @max-3xl/definitions:wrap-anywhere @max-3xl/definitions:whitespace-normal";

const RecurringDefinitionsSkeleton = ({
  actions,
}: {
  readonly actions: boolean;
}) => {
  const columns = actions
    ? "@3xl/definitions:grid-cols-[minmax(12rem,1.2fr)_minmax(10rem,1fr)_6rem_8rem_10rem_11rem]"
    : "@3xl/definitions:grid-cols-[minmax(12rem,1.2fr)_minmax(10rem,1fr)_6rem_8rem_10rem]";
  const cells = Object.entries(cellClassName).filter(
    ([name]) => actions || name !== "actions",
  );
  return (
    <div
      className={cn(
        tableContainerClassName,
        "bg-card border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]",
      )}
      aria-label="Loading recurring definitions"
    >
      <div
        className={cn(
          "grid bg-[var(--table-header)] py-2 @max-3xl/definitions:hidden",
          columns,
        )}
      >
        {cells.map(([name]) => (
          <div key={name} className="px-3">
            <Skeleton className="h-5" />
          </div>
        ))}
      </div>
      {Array.from({ length: 6 }).map((_, index) => (
        <div
          key={index}
          className={cn(
            "grid py-1",
            rowClassName(actions),
            columns,
            index % 2 === 0 ? "bg-card" : "bg-[var(--band)]",
          )}
        >
          {cells.map(([name, className]) => (
            <div key={name} className={className}>
              <Skeleton
                className={cn("h-5", name !== "actions" && "min-w-14")}
              />
            </div>
          ))}
        </div>
      ))}
    </div>
  );
};

const recurringNavigation: ShortcutGroup = {
  id: "recurring",
  title: "Recurring",
  order: 10,
  shortcuts: [
    { id: "recurring-move", keys: ["↑", "↓"], label: "Move row focus" },
    {
      id: "recurring-ends",
      keys: ["Home", "End"],
      label: "Focus first or last row",
    },
  ],
};

const recurringShortcuts: ShortcutGroup = {
  ...recurringNavigation,
  shortcuts: [
    ...recurringNavigation.shortcuts,
    {
      id: "recurring-0",
      keys: ["Enter", "Space"],
      label: "Open a definition",
    },
  ],
};

export const RecurringPageContent = ({
  errorMessage,
  filtered,
  loading,
  onClearFilter,
  editor,
  whenSettled,
  retry,
  snapshot,
}: RecurringPageContentProps) => {
  useWidgetShortcutGroup(editor ? recurringShortcuts : recurringNavigation);
  const [actionErrorMessage, setActionErrorMessage] = useState<string>();
  useClearOnDefinitionEditorClose(setActionErrorMessage);
  const [cancelTarget, setCancelTarget] = useState<ActionTarget>();
  const [deferTarget, setDeferTarget] = useState<ActionTarget>();
  const [inFlight, setInFlight] = useState<{
    readonly action: DefinitionAction;
    readonly definitionId: number;
  }>();
  const confirmingIds = useConfirmingDefinitionIds();
  const inFlightRef = useRef<number | undefined>(undefined);

  const actionable = editor && !loading && errorMessage === undefined;
  if (errorMessage !== undefined && (cancelTarget || deferTarget)) {
    setCancelTarget(undefined);
    setDeferTarget(undefined);
  }

  const definitions = snapshot?.definitions ?? [];
  const tableBodyRef = useRef<HTMLTableSectionElement>(null);
  const entryFocus = useTableEntryFocus({
    initialResultReady:
      !loading && (snapshot !== undefined || errorMessage !== undefined),
  });
  const rowProps = useRovingRows({
    containerRef: tableBodyRef,
    rowSelector: "tr[data-active]",
    entryFocus,
    onActivate: (index, opener) => {
      const definition = definitions[index];
      if (actionable && definition) editor.onEdit(definition, opener);
    },
  });
  const runAction = useCallback(
    async (
      action: DefinitionAction,
      definition: RecurringDefinition,
      opener: OverlayOpener,
      run: () => DefinitionActionResult,
      successMessage: string,
      refreshAfter = refreshAfterRecurringDefinitionMutation,
    ) => {
      if (inFlightRef.current !== undefined) {
        return;
      }
      inFlightRef.current = definition.recurring_definition_id;
      setActionErrorMessage(undefined);
      setInFlight({ action, definitionId: definition.recurring_definition_id });
      try {
        const result = await run();
        if (result.data !== undefined || !result.error) {
          await refreshAfter();
          whenSettled(() => editor?.onNotice(successMessage));
          return true;
        }
        setActionErrorMessage(
          apiErrorMessage(
            result.error,
            "Definition action could not be completed.",
          ),
        );
        return false;
      } finally {
        inFlightRef.current = undefined;
        setInFlight(undefined);
        window.requestAnimationFrame(() => {
          whenSettled(() => restoreOverlayOpener(opener));
        });
      }
    },
    [whenSettled, editor],
  );

  const actionByDefinition = useMemo(
    () =>
      new Map<number, DefinitionAction>(
        inFlight ? [[inFlight.definitionId, inFlight.action]] : [],
      ),
    [inFlight],
  );

  const closeCancel = () => {
    if (inFlightRef.current !== undefined) {
      return;
    }
    const opener = cancelTarget?.opener;
    setCancelTarget(undefined);
    setActionErrorMessage(undefined);
    window.requestAnimationFrame(() => restoreOverlayOpener(opener));
  };

  const closeDefer = () => {
    if (inFlightRef.current !== undefined) {
      return;
    }
    const opener = deferTarget?.opener;
    setDeferTarget(undefined);
    setActionErrorMessage(undefined);
    window.requestAnimationFrame(() => restoreOverlayOpener(opener));
  };

  if (loading && !snapshot) {
    return (
      <div className={fillStateClassName}>
        <RecurringDefinitionsSkeleton actions={Boolean(editor)} />
      </div>
    );
  }

  const error = errorMessage ? (
    <div className={snapshot ? undefined : fillStateClassName}>
      <div
        className="border-destructive bg-card border-2 p-4 shadow-[var(--shadow-pixel)]"
        role="alert"
      >
        <p className="text-destructive font-semibold">
          Recurring definitions could not be loaded.
        </p>
        <details className="text-muted-foreground mt-3 text-sm">
          <summary className="text-foreground cursor-pointer">
            API error
          </summary>
          <pre className="mt-2 overflow-auto font-mono text-xs whitespace-pre-wrap">
            {errorMessage}
          </pre>
        </details>
        <Button
          type="button"
          variant="outline"
          className="mt-4"
          onClick={retry}
          data-widget-restore-target
        >
          <Reload aria-hidden="true" />
          Retry
        </Button>
      </div>
    </div>
  ) : null;
  if (error && !snapshot) return error;

  if (definitions.length === 0) {
    return (
      <div
        className={cn(
          fillScrollerClassName,
          "bg-card flex flex-col items-start justify-center-safe gap-3 border-2 border-[var(--border-ink)] p-6 shadow-[var(--shadow-pixel)]",
        )}
      >
        <Repeat
          className="size-8 text-[var(--color-class-transfer-ink)]"
          aria-hidden="true"
        />
        <div className="space-y-1">
          <p className="font-heading text-base font-semibold uppercase">
            {filtered
              ? "No matching recurring definitions"
              : "No recurring definitions"}
          </p>
          <p className="font-body text-muted-foreground max-w-prose text-sm">
            {filtered
              ? "Clear the search to see every scheduled definition."
              : editor
                ? "Create a definition to schedule a complete balanced transaction."
                : "Scheduled transactions will appear here."}
          </p>
        </div>
        {filtered ? (
          <Button
            type="button"
            variant="outline"
            onMouseDown={(event) => {
              event.preventDefault();
            }}
            data-widget-restore-target
            onClick={onClearFilter}
          >
            Clear search
          </Button>
        ) : null}
      </div>
    );
  }

  return (
    <>
      <div className="flex min-h-0 flex-1 flex-col gap-3">
        {error}
        {actionErrorMessage ? (
          <div
            className="border-destructive bg-card border-2 p-3 shadow-[var(--shadow-pixel)]"
            role="alert"
          >
            <p className="text-destructive font-semibold">
              Definition action failed.
            </p>
            <p className="text-muted-foreground mt-1 text-sm">
              {actionErrorMessage}
            </p>
          </div>
        ) : null}
        <div
          className={referenceTableFrameClassName}
          data-testid="recurring-definitions-table"
        >
          <div
            className={cn(tableContainerClassName, fillScrollerClassName)}
            data-testid="recurring-definitions-table-scroll"
          >
            <table className="w-full table-fixed border-collapse text-sm">
              <thead className="text-foreground @3xl/definitions:roomy-shell:sticky @3xl/definitions:roomy-shell:top-0 @3xl/definitions:roomy-shell:z-10 bg-[var(--table-header)] @max-3xl/definitions:sr-only">
                <tr className="font-heading text-left text-xs font-semibold uppercase">
                  <th scope="col" className="w-[22%] px-3 py-2">
                    Definition
                  </th>
                  <th scope="col" className="w-[20%] px-3 py-2">
                    Schedule
                  </th>
                  <th scope="col" className="w-[10%] px-3 py-2">
                    Status
                  </th>
                  <th scope="col" className="w-[12%] px-3 py-2">
                    Next
                  </th>
                  <th scope="col" className="w-[18%] px-3 py-2 text-right">
                    Amount
                  </th>
                  {editor && <th scope="col" className="w-[18%] px-3 py-2" />}
                </tr>
              </thead>
              <tbody ref={tableBodyRef}>
                {definitions.map((definition, index) => {
                  const rowAction = actionByDefinition.get(
                    definition.recurring_definition_id,
                  );
                  const confirmationPending = confirmingIds.has(
                    definition.recurring_definition_id,
                  );
                  const rowBusy =
                    rowAction !== undefined || confirmationPending;
                  const actionDisabled =
                    !actionable ||
                    inFlight !== undefined ||
                    confirmingIds.size > 0;
                  const disabledReason = !actionable
                    ? "Wait for definitions to load."
                    : rowBusy
                      ? "Definition action in progress."
                      : "Another definition action is in progress.";
                  const amounts = definition.display_amounts;
                  const status = definition.paused_at ? "Paused" : "Active";
                  const actions: readonly RowAction[] = !editor
                    ? []
                    : [
                        {
                          disabled: actionDisabled,
                          disabledReason,
                          icon: <MagicEdit aria-hidden="true" />,
                          label: "Edit definition",
                          onSelect: (opener) =>
                            editor.onEdit(definition, opener),
                        },
                        {
                          disabled:
                            actionDisabled || Boolean(definition.paused_at),
                          disabledReason: definition.paused_at
                            ? "Resume the definition before confirming its next occurrence."
                            : disabledReason,
                          id: "confirm-next",
                          icon: <Check aria-hidden="true" />,
                          label:
                            rowAction === "confirm" || confirmationPending
                              ? "Confirming"
                              : "Confirm next",
                          onSelect: (opener) => {
                            void runAction(
                              "confirm",
                              definition,
                              captureOverlayOpener(opener),
                              () =>
                                confirmNextDefinition(
                                  definition.recurring_definition_id,
                                ),
                              "Next occurrence confirmed.",
                              refreshAfterRecurringDefinitionConfirmation,
                            );
                          },
                        },
                        {
                          disabled: actionDisabled,
                          disabledReason,
                          id: "pause-resume",
                          icon: definition.paused_at ? (
                            <Play aria-hidden="true" />
                          ) : (
                            <Power aria-hidden="true" />
                          ),
                          label: definition.paused_at ? "Resume" : "Pause",
                          onSelect: (opener) => {
                            const action = definition.paused_at
                              ? "resume"
                              : "pause";
                            void runAction(
                              action,
                              definition,
                              captureOverlayOpener(opener),
                              () =>
                                setDefinitionPaused(
                                  definition.recurring_definition_id,
                                  action === "pause",
                                ),
                              definition.paused_at
                                ? "Definition resumed."
                                : "Definition paused.",
                            );
                          },
                        },
                        {
                          disabled:
                            actionDisabled || Boolean(definition.paused_at),
                          disabledReason: definition.paused_at
                            ? "Resume the definition before deferring it."
                            : disabledReason,
                          icon: <Calendar aria-hidden="true" />,
                          label: "Defer",
                          onSelect: (opener: HTMLElement) => {
                            setActionErrorMessage(undefined);
                            setDeferTarget({
                              definition,
                              opener: captureOverlayOpener(opener),
                            });
                          },
                        },
                        {
                          disabled: actionDisabled,
                          disabledReason,
                          icon: <Close aria-hidden="true" />,
                          label: "Cancel definition",
                          onSelect: (opener) => {
                            setActionErrorMessage(undefined);
                            setCancelTarget({
                              definition,
                              opener: captureOverlayOpener(opener),
                            });
                          },
                        },
                      ];
                  return (
                    <tr
                      key={definition.recurring_definition_id}
                      className={cn(
                        rowClassName(Boolean(editor)),
                        "compact-shell:scroll-mb-[calc(5.5rem+env(safe-area-inset-bottom))] align-middle focus-visible:outline-none",
                        index % 2 === 0 ? "bg-card" : "bg-[var(--band)]",
                        editor &&
                          "hover:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]",
                        "data-[active=true]:focus-within:bg-[color-mix(in_srgb,var(--band),var(--table-header)_28%)]",
                      )}
                      data-recurring-definition-id={
                        definition.recurring_definition_id
                      }
                      data-testid="recurring-definition-row"
                      id={
                        editor
                          ? `definition-${definition.recurring_definition_id}`
                          : undefined
                      }
                      {...rowProps(index, definition.recurring_definition_id)}
                      onClick={(event) => {
                        if (
                          actionable &&
                          !isInteractiveTarget(
                            event.target,
                            event.currentTarget,
                          )
                        )
                          editor.onEdit(definition, event.currentTarget);
                      }}
                    >
                      <td className={cellClassName.definition}>
                        <FqnPath
                          value={definition.fqn}
                          className="@max-3xl/definitions:hidden"
                        />
                        <FqnPath
                          value={definition.fqn}
                          focusable={false}
                          collapseAncestors={false}
                          truncate={false}
                          className="block @3xl/definitions:hidden"
                          ancestorClassName="break-normal wrap-anywhere"
                          leafClassName="break-normal wrap-anywhere"
                        />
                      </td>
                      <td className={cellClassName.schedule}>
                        {scheduleSummary(definition)}
                      </td>
                      <td className={cellClassName.status}>
                        <span
                          className={cn(
                            "inline-flex h-6 items-center border border-[var(--border-ink)] px-2 font-mono text-xs font-medium uppercase shadow-[var(--shadow-chip)]",
                            definition.paused_at
                              ? "bg-[var(--color-class-adjustment-bright)]"
                              : "bg-[var(--color-money-in-bright)]",
                          )}
                        >
                          {status}
                        </span>
                      </td>
                      <td className={cellClassName.next}>
                        {definition.next_due_date
                          ? formatLocalCivilDate(definition.next_due_date)
                          : "—"}
                      </td>
                      <td className={cellClassName.amount}>
                        {amounts.length > 0 ? (
                          <div className="flex min-w-0 flex-row flex-nowrap items-center justify-end gap-1 overflow-visible @max-3xl/definitions:flex-col @max-3xl/definitions:items-end">
                            {definition.transaction_class === "mixed" ? (
                              <MixedAmounts
                                amounts={amounts}
                                className={amountChipClassName}
                              />
                            ) : (
                              amounts.map((amount) => (
                                <AmountText
                                  key={displayAmountKey(amount)}
                                  amount={amount}
                                  chip
                                  positiveSign={
                                    definition.transaction_class !==
                                      "transfer" &&
                                    definition.transaction_class !==
                                      "currency_exchange"
                                  }
                                  tone="neutral"
                                  className={amountChipClassName}
                                />
                              ))
                            )}
                          </div>
                        ) : (
                          "—"
                        )}
                      </td>
                      {editor && (
                        <td className={cellClassName.actions}>
                          <RowActions
                            actions={actions}
                            className="justify-end"
                            foldable
                          />
                        </td>
                      )}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <ConfirmationDialog
        confirmIcon={<Close aria-hidden="true" />}
        confirmLabel="Cancel definition"
        errorMessage={
          cancelTarget && !inFlight ? actionErrorMessage : undefined
        }
        onConfirm={() => {
          if (!cancelTarget) return;
          void runAction(
            "cancel",
            cancelTarget.definition,
            cancelTarget.opener,
            () =>
              cancelDefinition(cancelTarget.definition.recurring_definition_id),
            "Definition cancelled.",
          ).then((success) => {
            if (success) setCancelTarget(undefined);
          });
        }}
        onOpenChange={(open) => {
          if (!open) closeCancel();
        }}
        open={Boolean(cancelTarget)}
        pending={inFlight?.action === "cancel"}
        pendingLabel="Cancelling"
        title="Cancel recurring definition"
      >
        <p>{cancelTarget?.definition.fqn ?? ""}</p>
        <p>
          This stops future occurrences. Generated transaction history remains
          unchanged.
        </p>
      </ConfirmationDialog>
      <RecurringDefinitionDeferDialog
        definition={deferTarget?.definition}
        errorMessage={deferTarget && !inFlight ? actionErrorMessage : undefined}
        onConfirm={(body) => {
          if (!deferTarget) return;
          void runAction(
            "defer",
            deferTarget.definition,
            deferTarget.opener,
            () =>
              deferDefinition(
                deferTarget.definition.recurring_definition_id,
                body,
              ),
            "Next occurrence deferred.",
          ).then((success) => {
            if (success) setDeferTarget(undefined);
          });
        }}
        onOpenChange={(open) => {
          if (!open) closeDefer();
        }}
        open={Boolean(deferTarget)}
        pending={inFlight?.action === "defer"}
      />
    </>
  );
};
