import { useCallback, useEffect, useRef, useState } from "react";

import type { InflationIndexReadiness } from "@/api";
import { getInflationIndex } from "@/api";

export type InflationIndexReadinessState =
  | { readonly status: "loading" }
  | { readonly status: "failed" }
  | { readonly status: "read"; readonly readiness: InflationIndexReadiness };

/**
 * Reads the household's inflation-index readiness once per mount; `retry`
 * reads it again. Only the newest read may update the state.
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
    return () => {
      generation.current += 1;
    };
  }, [read]);

  const retry = useCallback((): void => {
    setState({ status: "loading" });
    void read();
  }, [read]);

  return { retry, state };
};
