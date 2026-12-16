import {
  getExchangeRateLoadingRun,
  getInflationIndexLoadingRun,
  startExchangeRateLoadingRun,
  startInflationIndexLoadingRun,
} from "@/api";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import { refreshOverview } from "@/features/overview";

const runReadIntervalMs = 1000;
// Consecutive failed run reads tolerated before the follow gives up; the wait
// doubles after each failure, so the follow spans about half a minute of
// unreadable status.
const maxFailedRunReads = 5;

const wait = (milliseconds: number): Promise<void> =>
  new Promise((resolve) => {
    window.setTimeout(resolve, milliseconds);
  });

export const exchangeRateLoadFinishedEvent = "mina:exchange-rate-load-finished";

const followRun = async (
  runId: number,
  readRun:
    typeof getExchangeRateLoadingRun | typeof getInflationIndexLoadingRun,
): Promise<void> => {
  let failedReads = 0;
  for (;;) {
    await wait(runReadIntervalMs * 2 ** failedReads);
    const result = await readRun({
      path: { operation_run_id: runId },
    });
    if (!result.data) {
      failedReads += 1;
      if (failedReads >= maxFailedRunReads) return;
      continue;
    }
    failedReads = 0;
    if (result.data.outcome === "running") continue;
    if (readRun === getExchangeRateLoadingRun) {
      // Backfill can change records even when the provider load failed.
      window.dispatchEvent(new Event(exchangeRateLoadFinishedEvent));
    } else if (result.data.outcome === "succeeded") {
      window.dispatchEvent(new Event(inflationIndexLoadedEvent));
      await refreshOverview();
    }
    return;
  }
};

/**
 * Starts an inflation-index load and, when the run starts, follows it to a
 * terminal state for this browser session.
 */
export const startInflationIndexLoad = async () => {
  const result = await startInflationIndexLoadingRun({
    meta: { skipReportRefresh: true },
  });
  if (result.data) {
    void followRun(result.data.operation_run_id, getInflationIndexLoadingRun);
  }
  return result;
};

export const startExchangeRateLoad = async () => {
  const result = await startExchangeRateLoadingRun({
    meta: { skipReportRefresh: true },
  });
  if (result.data) {
    void followRun(result.data.operation_run_id, getExchangeRateLoadingRun);
  }
  return result;
};
