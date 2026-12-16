import type { ReactNode } from "react";

import {
  type AuditLogCompactionRun,
  type BackgroundOperationId,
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
  getRecurringCatchUpRun,
  getRecurringCatchUpStatus,
  type InflationIndexLoadingRun,
  type RecurringCatchUpRun,
  startAuditLogCompactionRun,
  startDatabaseBackupRun,
  startExchangeRateLoadingRun,
  startRecurringCatchUpRun,
} from "@/api";
import { startInflationIndexLoad } from "@/features/inflation-index";
import { useAuthenticationView } from "@/store";
import { baseCurrency } from "@/store/household";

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
  | InflationIndexLoadingRun;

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
  readonly start: () => Promise<{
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

const ExchangeRateWork = () => {
  const { householdReady } = useAuthenticationView();
  return householdReady ? `Rate load and ${baseCurrency()} backfill` : "—";
};

const ExchangeRateLoadingRunDetail = ({
  run,
}: {
  readonly run: ExchangeRateLoadingRun;
}) => (
  <DefinitionList>
    <DefinitionField label="Operation" value="Exchange-rate loading" />
    <DefinitionField label="Run ID" value={run.operation_run_id} />
    <DefinitionField label="Work" value={<ExchangeRateWork />} />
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
        const result = await startExchangeRateLoadingRun();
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
        const result = await startRecurringCatchUpRun();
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
  };

export const operationLabel = (operationID: BackgroundOperationId): string =>
  operationModules[operationID].label;
