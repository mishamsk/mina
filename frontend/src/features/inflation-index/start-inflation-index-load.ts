import {
  getInflationIndexLoadingRun,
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

// Reads the started run until it leaves `running`. A succeeded run changed the
// index, so flow reports re-read it; a failed run wrote nothing. A failed read
// is retried; after `maxFailedRunReads` in a row the follow ends, and open
// reports see the load at their next refetch, as for loads started elsewhere.
const followInflationIndexRun = async (runId: number): Promise<void> => {
  let failedReads = 0;
  for (;;) {
    await wait(runReadIntervalMs * 2 ** failedReads);
    const result = await getInflationIndexLoadingRun({
      path: { operation_run_id: runId },
    });
    if (!result.data) {
      failedReads += 1;
      if (failedReads >= maxFailedRunReads) return;
      continue;
    }
    failedReads = 0;
    if (result.data.outcome === "running") continue;
    if (result.data.outcome === "succeeded") {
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
    void followInflationIndexRun(result.data.operation_run_id);
  }
  return result;
};
