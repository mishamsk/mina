import {
  getInflationIndexLoadingRun,
  startInflationIndexLoadingRun,
} from "@/api";
import { inflationIndexLoadedEvent } from "@/features/entity-overviews";
import { refreshOverview } from "@/features/overview";

const runReadIntervalMs = 1000;

const wait = (milliseconds: number): Promise<void> =>
  new Promise((resolve) => {
    window.setTimeout(resolve, milliseconds);
  });

// Reads the started run until it leaves `running`. A succeeded run changed the
// index, so flow reports re-read it; a failed run wrote nothing. A failed read
// ends the follow, leaving Status to show the run.
const followInflationIndexRun = async (runId: number): Promise<void> => {
  for (;;) {
    await wait(runReadIntervalMs);
    const result = await getInflationIndexLoadingRun({
      path: { operation_run_id: runId },
    });
    if (!result.data) return;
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
  const result = await startInflationIndexLoadingRun();
  if (result.data) {
    void followInflationIndexRun(result.data.operation_run_id);
  }
  return result;
};
