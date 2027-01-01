import {
  getExchangeRateLoadingRun,
  getInflationIndexLoadingRun,
  getPlaidTransactionLoadingRun,
  getRecurringCatchUpRun,
  type OperationRunReferenceResponse,
  startExchangeRateLoadingRun,
  startInflationIndexLoadingRun,
  startPlaidTransactionLoadingRun,
  startRecurringCatchUpRun,
} from "@/api";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import { refreshOverview } from "@/features/overview";
import { refreshAfterRecurringDefinitionConfirmation } from "@/features/recurring";
import { getAuthenticationSignal } from "@/store";

const runReadIntervalMs = 1000;
// Consecutive failed run reads tolerated before the follow gives up; the wait
// doubles after each failure, so the follow spans about half a minute of
// unreadable status.
const maxFailedRunReads = 5;

const wait = (milliseconds: number, signal: AbortSignal): Promise<void> =>
  new Promise((resolve) => {
    const finish = () => {
      window.clearTimeout(timer);
      signal.removeEventListener("abort", finish);
      resolve();
    };
    const timer = window.setTimeout(finish, milliseconds);
    signal.addEventListener("abort", finish);
  });

export const reportDataChangedEvent = "mina:report-data-changed";

/** Window event dispatched when a followed run has ended, whatever its outcome. */
export const followedRunEndedEvent = "mina:followed-run-ended";

type ReadRun =
  | typeof getExchangeRateLoadingRun
  | typeof getInflationIndexLoadingRun
  | typeof getPlaidTransactionLoadingRun
  | typeof getRecurringCatchUpRun;

const followRun = async (
  runId: number,
  readRun: ReadRun,
  signal: AbortSignal,
): Promise<void> => {
  let failedReads = 0;
  for (;;) {
    await wait(runReadIntervalMs * 2 ** failedReads, signal);
    if (signal.aborted) return;
    const result = await readRun({
      path: { operation_run_id: runId },
      signal,
    });
    if (signal.aborted) return;
    if (!result.data) {
      failedReads += 1;
      if (failedReads >= maxFailedRunReads) return;
      continue;
    }
    failedReads = 0;
    if (result.data.outcome === "running") continue;
    window.dispatchEvent(new Event(followedRunEndedEvent));
    // Exchange-rate backfill can change records even when the provider load
    // failed, and a bank load that fails keeps what it applied before.
    if (
      result.data.outcome === "succeeded" ||
      readRun === getExchangeRateLoadingRun ||
      readRun === getPlaidTransactionLoadingRun
    ) {
      window.dispatchEvent(new Event(reportDataChangedEvent));
      if (readRun === getInflationIndexLoadingRun) {
        window.dispatchEvent(new Event(inflationIndexLoadedEvent));
        await refreshOverview();
      }
      if (readRun === getPlaidTransactionLoadingRun) {
        await refreshAfterRecurringDefinitionConfirmation();
      }
    }
    return;
  }
};

type StartRun = (options: {
  readonly meta: { readonly skipReportRefresh: true };
  readonly signal: AbortSignal;
}) => Promise<{
  readonly data?: OperationRunReferenceResponse;
  readonly error?: unknown;
}>;

const startLoad = async (start: StartRun, readRun: ReadRun) => {
  const signal = getAuthenticationSignal();
  const result = await start({ meta: { skipReportRefresh: true }, signal });
  if (result.data && !signal.aborted) {
    void followRun(result.data.operation_run_id, readRun, signal);
  }
  return result;
};

export const startInflationIndexLoad = () =>
  startLoad(startInflationIndexLoadingRun, getInflationIndexLoadingRun);

export const startExchangeRateLoad = () =>
  startLoad(startExchangeRateLoadingRun, getExchangeRateLoadingRun);

export const startPlaidTransactionLoad = (readFromStart: boolean) =>
  startLoad(
    (options) =>
      startPlaidTransactionLoadingRun({
        ...options,
        body: { read_from_start: readFromStart },
      }),
    getPlaidTransactionLoadingRun,
  );

export const startRecurringCatchUp = () =>
  startLoad(startRecurringCatchUpRun, getRecurringCatchUpRun);
