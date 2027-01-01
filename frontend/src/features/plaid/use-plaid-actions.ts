import { useRef, useState } from "react";

import { apiErrorMessage } from "@/api";
import { refreshProviderStatus } from "@/features/provider-status";

interface ActionResult<Data> {
  readonly data?: Data;
  readonly error?: unknown;
  /** What kept the call from asking the server at all. */
  readonly failure?: string;
}

export interface PlaidAction<Data> {
  /** The block that shows the action's error: a connection's or a sign-in's handle, or the head without one. */
  readonly at?: string;
  readonly call: () => Promise<ActionResult<Data>>;
  /** Names what was not done, when the server gives no sentence of its own. */
  readonly failure: string;
  /** The notice of a success; nothing when the tab shows the result by itself. */
  readonly notice: (data: Data) => string | undefined;
}

export interface PlaidActions {
  readonly failureAt: (at?: string) => string | undefined;
  readonly notice:
    { readonly id: number; readonly message: string } | undefined;
  readonly pending: boolean;
  /** Runs one action at a time, then reads the status again. Answers whether it succeeded. */
  readonly run: <Data>(action: PlaidAction<Data>) => Promise<boolean>;
  readonly dismissNotice: () => void;
  readonly showNotice: (message: string) => void;
}

export const usePlaidActions = (): PlaidActions => {
  const runningRef = useRef(false);
  const [pending, setPending] = useState(false);
  const [failure, setFailure] = useState<{ at?: string; message: string }>();
  const [notice, setNotice] = useState<PlaidActions["notice"]>();

  const showNotice = (message: string) =>
    setNotice((current) => ({ id: (current?.id ?? 0) + 1, message }));

  return {
    dismissNotice: () => setNotice(undefined),
    failureAt: (at) => (failure?.at === at ? failure?.message : undefined),
    notice,
    pending,
    run: async (action) => {
      if (runningRef.current) return false;
      runningRef.current = true;
      setPending(true);
      setFailure(undefined);
      const result = await action.call();
      await refreshProviderStatus();
      runningRef.current = false;
      setPending(false);
      if (!result.data) {
        setFailure({
          at: action.at,
          message:
            result.failure ?? apiErrorMessage(result.error, action.failure),
        });
        return false;
      }
      const message = action.notice(result.data);
      if (message) showNotice(message);
      return true;
    },
    showNotice,
  };
};
