import type { ReactNode } from "react";

import {
  type AuditLogCompactionRun,
  type BackgroundOperationId,
  type ConnectionLoad,
  type ConnectionLoadFromStartReason,
  type ConnectionLoadLeftOutLine,
  type ConnectionLoadSkipReason,
  type DatabaseBackupRun,
  type ExchangeRateLoadingRun,
  getAuditLogCompactionRun,
  getAuditLogCompactionStatus,
  getDatabaseBackupRun,
  getDatabaseBackupStatus,
  getExchangeRateLoadingRun,
  getExchangeRateLoadingStatus,
  getInflationIndexLoadingRun,
  getInflationIndexLoadingStatus,
  getPlaidTransactionLoadingRun,
  getPlaidTransactionLoadingStatus,
  getRecurringCatchUpRun,
  getRecurringCatchUpStatus,
  type InflationIndexLoadingRun,
  type PlaidTransactionLoadingRun,
  type RecurringCatchUpRun,
  startAuditLogCompactionRun,
  startDatabaseBackupRun,
} from "@/api";
import {
  startExchangeRateLoad,
  startInflationIndexLoad,
  startPlaidTransactionLoad,
  startRecurringCatchUp,
} from "@/features/report-loads";

export interface OperationStatusSummary {
  readonly enabled: boolean;
  readonly runCount: number;
  readonly schedule: string;
  readonly state: string;
}

export type ConcreteOperationRun =
  | ExchangeRateLoadingRun
  | DatabaseBackupRun
  | AuditLogCompactionRun
  | RecurringCatchUpRun
  | InflationIndexLoadingRun
  | PlaidTransactionLoadingRun;

export interface OperationModule {
  readonly label: string;
  readonly loadRun: (runID: number) => Promise<{
    readonly error?: unknown;
    readonly run?: ConcreteOperationRun;
  }>;
  readonly loadStatus: () => Promise<{
    readonly error?: unknown;
    readonly status?: OperationStatusSummary;
  }>;
  readonly renderRunDetail: (run: ConcreteOperationRun) => ReactNode;
  /** Label of a choice beside Run now; `start` receives whether it was made. */
  readonly startChoice?: string;
  readonly start: (choice: boolean) => Promise<{
    readonly error?: unknown;
    readonly runId?: number;
  }>;
}

const DefinitionList = ({ children }: { readonly children: ReactNode }) => (
  <dl className="grid gap-3 text-sm sm:grid-cols-2">{children}</dl>
);

const DefinitionField = ({
  label,
  value,
}: {
  readonly label: string;
  readonly value: ReactNode;
}) => (
  <div className="border-l-2 border-[var(--hairline)] pl-3">
    <dt className="text-muted-foreground font-heading text-xs uppercase">
      {label}
    </dt>
    <dd className="mt-1 font-mono text-sm">{value}</dd>
  </div>
);

const ExchangeRateLoadingRunDetail = ({
  run,
}: {
  readonly run: ExchangeRateLoadingRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="Exchange-rate loading" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField label="Work" value="Rate load and USD backfill" />
    <DefinitionField
      label="Result"
      value={run.error ?? "No operation-specific message was recorded."}
    />
  </DefinitionList>
);

const DatabaseBackupRunDetail = ({
  run,
}: {
  readonly run: DatabaseBackupRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="Database backup" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField label="Work" value="Local database backup" />
    <DefinitionField
      label="Result"
      value={run.error ?? "No operation-specific message was recorded."}
    />
  </DefinitionList>
);

const AuditLogCompactionRunDetail = ({
  run,
}: {
  readonly run: AuditLogCompactionRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="API audit-log compaction" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField label="Work" value="Expired audit-history deletion" />
    <DefinitionField
      label="Result"
      value={run.error ?? "No operation-specific message was recorded."}
    />
  </DefinitionList>
);

const RecurringCatchUpRunDetail = ({
  run,
}: {
  readonly run: RecurringCatchUpRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="Recurring catch-up" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField
      label="Work"
      value="Due recurring occurrence materialization"
    />
    <DefinitionField
      label="Result"
      value={run.error ?? "No operation-specific message was recorded."}
    />
  </DefinitionList>
);

const InflationIndexLoadingRunDetail = ({
  run,
}: {
  readonly run: InflationIndexLoadingRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="Inflation index loading" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField label="Work" value="CPI load for the chosen area" />
    <DefinitionField
      label="Result"
      value={run.error ?? "No operation-specific message was recorded."}
    />
  </DefinitionList>
);

const skipReasons: Record<ConnectionLoadSkipReason, string> = {
  bank_unavailable: "the bank or Plaid could not be reached",
  disconnected: "the bank was disconnected while it was read",
  history_not_ready: "Plaid has not read the bank yet",
  mapping_changed: "a mapping changed while the bank was read",
  needs_repair: "the bank asks for a new sign-in",
  not_configured: "Plaid did not accept its keys",
  position_not_accepted:
    "Plaid cannot continue from the last load; read from the start",
  try_later: "Plaid asks to try later",
};

const fromStartReasons: Record<ConnectionLoadFromStartReason, string> = {
  asked: "asked for",
  mapping_changed: "a mapping or a first day changed",
  no_position: "no earlier load read the whole history",
};

const leftOutReasons: Record<ConnectionLoadLeftOutLine["reason"], string> = {
  account_currency: "the Mina account does not take this currency",
  no_amount: "the line moves no money",
  no_currency: "the bank gives no currency code",
};

const ConnectionLoadDetail = ({
  connection,
}: {
  readonly connection: ConnectionLoad;
}) => (
  <li className="grid gap-3 border-t-2 border-[var(--hairline)] pt-4">
    <p className="font-heading text-sm">{connection.bank_name}</p>
    {connection.skip_reason ? (
      <p>Skipped: {skipReasons[connection.skip_reason]}.</p>
    ) : (
      <DefinitionList>
        <DefinitionField
          label="Read"
          value={
            connection.from_start_reason
              ? `From the start: ${fromStartReasons[connection.from_start_reason]}`
              : "Since the last load"
          }
        />
        <DefinitionField label="Added" value={connection.added} />
        <DefinitionField label="Changed" value={connection.changed} />
        <DefinitionField label="Deleted" value={connection.deleted} />
        <DefinitionField label="Left out" value={connection.left_out.length} />
      </DefinitionList>
    )}
    {connection.left_out.length > 0 ? (
      <ul className="grid gap-2 font-mono">
        {connection.left_out.map((line, index) => (
          <li key={index}>
            {line.day} · {line.description} · {line.amount}
            {line.currency ? ` ${line.currency}` : ""}:{" "}
            {leftOutReasons[line.reason]}
          </li>
        ))}
      </ul>
    ) : null}
  </li>
);

const PlaidTransactionLoadingRunDetail = ({
  run,
}: {
  readonly run: PlaidTransactionLoadingRun;
}) => (
  <div className="grid gap-4 text-sm">
    <DefinitionList>
      <DefinitionField label="Operation" value="Plaid bank loading" />
      <DefinitionField label="Run ID" value={run.operation_run_id} />
      <DefinitionField
        label="Work"
        value="Recurring catch-up, then each bank connection"
      />
      <DefinitionField label="Proposed links" value={run.proposed_links} />
    </DefinitionList>
    {run.connections.length > 0 ? (
      <ul className="grid gap-4" aria-label="Bank connections">
        {run.connections.map((connection) => (
          <ConnectionLoadDetail
            key={connection.connection_handle}
            connection={connection}
          />
        ))}
      </ul>
    ) : (
      <p>
        {run.outcome === "running"
          ? "No bank connection has been read yet."
          : "No bank connection was read."}
      </p>
    )}
  </div>
);

export const operationModules: Record<BackgroundOperationId, OperationModule> =
  {
    "exchange-rate-loading": {
      label: "Exchange-rate loading",
      loadRun: async (runID) => {
        const result = await getExchangeRateLoadingRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getExchangeRateLoadingStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_utc,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <ExchangeRateLoadingRunDetail run={run as ExchangeRateLoadingRun} />
      ),
      start: async () => {
        const result = await startExchangeRateLoad();
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
    "database-backup": {
      label: "Database backup",
      loadRun: async (runID) => {
        const result = await getDatabaseBackupRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getDatabaseBackupStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_utc,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <DatabaseBackupRunDetail run={run as DatabaseBackupRun} />
      ),
      start: async () => {
        const result = await startDatabaseBackupRun();
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
    "audit-log-compaction": {
      label: "API audit-log compaction",
      loadRun: async (runID) => {
        const result = await getAuditLogCompactionRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getAuditLogCompactionStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_utc,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <AuditLogCompactionRunDetail run={run as AuditLogCompactionRun} />
      ),
      start: async () => {
        const result = await startAuditLogCompactionRun();
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
    "recurring-catch-up": {
      label: "Recurring catch-up",
      loadRun: async (runID) => {
        const result = await getRecurringCatchUpRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getRecurringCatchUpStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_local
              ? `${result.data.schedule_local} (server local time)`
              : result.data.schedule_local,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <RecurringCatchUpRunDetail run={run as RecurringCatchUpRun} />
      ),
      start: async () => {
        const result = await startRecurringCatchUp();
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
    "inflation-index-loading": {
      label: "Inflation index loading",
      loadRun: async (runID) => {
        const result = await getInflationIndexLoadingRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getInflationIndexLoadingStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_utc,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <InflationIndexLoadingRunDetail run={run as InflationIndexLoadingRun} />
      ),
      start: async () => {
        const result = await startInflationIndexLoad();
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
    "plaid-transaction-loading": {
      label: "Plaid bank loading",
      loadRun: async (runID) => {
        const result = await getPlaidTransactionLoadingRun({
          path: { operation_run_id: runID },
        });
        return result.data ? { run: result.data } : { error: result.error };
      },
      loadStatus: async () => {
        const result = await getPlaidTransactionLoadingStatus();
        if (!result.data) {
          return { error: result.error };
        }
        return {
          status: {
            enabled: result.data.enabled,
            runCount: result.data.run_count,
            schedule: result.data.schedule_utc,
            state: result.data.state,
          },
        };
      },
      renderRunDetail: (run) => (
        <PlaidTransactionLoadingRunDetail
          run={run as PlaidTransactionLoadingRun}
        />
      ),
      startChoice: "Read from the start",
      start: async (readFromStart) => {
        const result = await startPlaidTransactionLoad(readFromStart);
        return result.data
          ? { runId: result.data.operation_run_id }
          : { error: result.error };
      },
    },
  };

export const operationLabel = (operationID: BackgroundOperationId): string =>
  operationModules[operationID].label;
