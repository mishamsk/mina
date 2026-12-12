import { useCallback, useEffect, useRef, useState } from "react";

import type { InflationIndexReadiness } from "@/api";
import { getInflationIndex } from "@/api";

/** Window event dispatched after a browser-followed inflation-index load succeeds. */
export const inflationIndexLoadedEvent = "mina:inflation-index-loaded";

export type InflationIndexReadinessState =
  | { readonly status: "loading" }
  | { readonly status: "failed" }
  | { readonly status: "read"; readonly readiness: InflationIndexReadiness };

/**
 * Reads the household's inflation-index readiness on mount and after each
 * followed load succeeds; `retry` reads it again. Only the newest read may
 * update the state.
 */
export const useInflationIndexReadiness = () => {
  const [state, setState] = useState<InflationIndexReadinessState>({
    status: "loading",
  });
  const generation = useRef(0);

  const read = useCallback(async (): Promise<void> => {
    const current = ++generation.current;
    const result = await getInflationIndex();
    if (current !== generation.current) return;
    setState(
      result.data
        ? { status: "read", readiness: result.data.readiness }
        : { status: "failed" },
    );
  }, []);

  useEffect(() => {
    void read();
    const reread = (): void => {
      void read();
    };
    window.addEventListener(inflationIndexLoadedEvent, reread);
    return () => {
      window.removeEventListener(inflationIndexLoadedEvent, reread);
      generation.current += 1;
    };
  }, [read]);

  // The previous state stays while the retry reads, so the hint does not
  // flicker.
  const retry = useCallback((): void => {
    void read();
  }, [read]);

  return { retry, state };
};
