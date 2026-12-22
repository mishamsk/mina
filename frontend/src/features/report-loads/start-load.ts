import {
  getExchangeRateLoadingRun,
  getInflationIndexLoadingRun,
  getRecurringCatchUpRun,
  startExchangeRateLoadingRun,
  startInflationIndexLoadingRun,
  startRecurringCatchUpRun,
} from "@/api";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import { refreshOverview } from "@/features/overview";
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

type ReadRun =
  | typeof getExchangeRateLoadingRun
  | typeof getInflationIndexLoadingRun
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
    // Exchange-rate backfill can change records even when the provider load failed.
    if (
      result.data.outcome === "succeeded" ||
      readRun === getExchangeRateLoadingRun
    ) {
      window.dispatchEvent(new Event(reportDataChangedEvent));
      if (readRun === getInflationIndexLoadingRun) {
        window.dispatchEvent(new Event(inflationIndexLoadedEvent));
        await refreshOverview();
      }
    }
    return;
  }
};

const startLoad = async (
  start:
    | typeof startExchangeRateLoadingRun
    | typeof startInflationIndexLoadingRun
    | typeof startRecurringCatchUpRun,
  readRun: ReadRun,
) => {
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

export const startRecurringCatchUp = () =>
  startLoad(startRecurringCatchUpRun, getRecurringCatchUpRun);
