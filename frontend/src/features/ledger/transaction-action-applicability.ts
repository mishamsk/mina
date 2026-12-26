import type { Transaction } from "@/api";

import {
  canSplitTransaction,
  isActiveWhollyPendingTransaction,
  isMaterializedExpectedRecurringTransaction,
  isProjectedRecurringTransaction,
} from "./format";

export interface TransactionActionApplicability {
  readonly confirmNextProjection: boolean;
  readonly confirmExpected: boolean;
  readonly createRecurring: boolean;
  readonly createTemplate: boolean;
  readonly delete: boolean;
  readonly deferProjection: boolean;
  readonly duplicate: boolean;
  readonly edit: boolean;
  readonly post: boolean;
  readonly restore: boolean;
  readonly split: boolean;
}

/** The definition actions address a definition, so they wait until the row's read follows the last write. */
export interface DefinitionActionsState {
  readonly confirmingIds: ReadonlySet<number>;
  readonly readAfterWrites: boolean;
}

/** Undefined when Confirm next and Defer may run from this projected row. */
export const definitionActionsWait = (
  { recurring_definition_id: definitionId }: Transaction,
  { confirmingIds, readAfterWrites }: DefinitionActionsState,
): { readonly confirming: boolean; readonly reason: string } | undefined => {
  if (readAfterWrites) return;
  if (definitionId != null && confirmingIds.has(definitionId))
    return {
      confirming: true,
      reason: "Next occurrence confirmation in progress.",
    };
  return {
    confirming: false,
    reason: confirmingIds.size
      ? "Another next occurrence confirmation is in progress."
      : "Transactions have not refreshed since the last change.",
  };
};

export const transactionActionApplicability = (
  transaction: Transaction,
): TransactionActionApplicability => {
  const materializedExpected =
    isMaterializedExpectedRecurringTransaction(transaction);
  const projectedRecurring = isProjectedRecurringTransaction(transaction);
  const active = transaction.lifecycle_status === "active";
  const cancelled = transaction.lifecycle_status === "cancelled";
  const reusable = !materializedExpected && (active || cancelled);
  const whollyPending =
    !materializedExpected && isActiveWhollyPendingTransaction(transaction);

  return {
    confirmNextProjection:
      projectedRecurring && transaction.recurring_projection_is_next === true,
    confirmExpected: materializedExpected,
    createRecurring: reusable && transaction.recurring_definition_id == null,
    createTemplate: reusable,
    delete: reusable,
    deferProjection:
      projectedRecurring && transaction.recurring_projection_is_next === true,
    duplicate: reusable,
    edit: !materializedExpected && active,
    post: whollyPending,
    restore: cancelled,
    split: !materializedExpected && active && canSplitTransaction(transaction),
  };
};
