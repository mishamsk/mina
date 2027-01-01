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
  /** What shows the action's error: a connection's handle or a dialog's id, or the head without one. */
  readonly at?: string;
  /** Mina starts it by itself, so the error of the person's last action stays. */
  readonly automatic?: boolean;
  readonly call: () => Promise<ActionResult<Data>>;
  /** Names what was not done, when the server gives no sentence of its own. */
  readonly failure: string;
  /** The notice of a success; nothing when the tab shows the result by itself. */
  readonly notice: (data: Data) => string | undefined;
  /** The handle of the sign-in that the action checks or answers, which keeps an error of its own. */
  readonly signIn?: string;
}

export interface PlaidActions {
  readonly failureAt: (at?: string) => string | undefined;
  readonly notice:
    { readonly id: number; readonly message: string } | undefined;
  readonly pending: boolean;
  /** Runs one action at a time, then reads the status again. Answers whether it succeeded. */
  readonly run: <Data>(action: PlaidAction<Data>) => Promise<boolean>;
  readonly dismissNotice: () => void;
  readonly dismissSignInFailure: (signIn: string) => void;
  /** The latest error of each sign-in by its handle, until a later check or answer works or the person dismisses it. */
  readonly signInFailures: ReadonlyMap<string, string>;
  readonly showNotice: (message: string) => void;
}

export const usePlaidActions = (): PlaidActions => {
  const runningRef = useRef(false);
  const [pending, setPending] = useState(false);
  const [failure, setFailure] = useState<{ at?: string; message: string }>();
  const [signInFailures, setSignInFailures] = useState<
    PlaidActions["signInFailures"]
  >(new Map());
  const [notice, setNotice] = useState<PlaidActions["notice"]>();

  const showNotice = (message: string) =>
    setNotice((current) => ({ id: (current?.id ?? 0) + 1, message }));
  const setSignInFailure = (signIn: string, message?: string) =>
    setSignInFailures((current) => {
      const next = new Map(current);
      if (message) next.set(signIn, message);
      else next.delete(signIn);
      return next;
    });

  return {
    dismissNotice: () => setNotice(undefined),
    dismissSignInFailure: setSignInFailure,
    failureAt: (at) => (failure?.at === at ? failure?.message : undefined),
    notice,
    pending,
    run: async (action) => {
      if (runningRef.current) return false;
      runningRef.current = true;
      setPending(true);
      if (!action.automatic) setFailure(undefined);
      const result = await action.call();
      await refreshProviderStatus();
      runningRef.current = false;
      setPending(false);
      if (!result.data) {
        const message =
          result.failure ?? apiErrorMessage(result.error, action.failure);
        if (action.signIn) setSignInFailure(action.signIn, message);
        else setFailure({ at: action.at, message });
        return false;
      }
      if (action.signIn) setSignInFailure(action.signIn);
      const message = action.notice(result.data);
      if (message) showNotice(message);
      return true;
    },
    showNotice,
    signInFailures,
  };
};
