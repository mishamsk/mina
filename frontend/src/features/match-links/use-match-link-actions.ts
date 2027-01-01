import { useRef, useState } from "react";

import {
  apiErrorMessage,
  approveMatchLinks,
  createMatchLink,
  type CreateMatchLinkRequest,
  type MatchLink,
  rejectMatchLink,
  splitMatchLink,
} from "@/api";
import { refreshAfterTransactionWrite } from "@/features/ledger";

import { refreshReview } from "./use-match-links";
import { skipWords } from "./words";

type ConfirmedAction = "approve" | "split";

interface OpenConfirmation {
  readonly action: ConfirmedAction;
  readonly link: MatchLink;
  readonly restoreFocus: () => void;
}

/** A failure's sentence, a link whose approval has to be confirmed first, or nothing once all is done. */
type Outcome = MatchLink | string | undefined;

interface MatchLinkActionsOptions {
  /** Remembers where a control sat and answers how focus returns there. */
  readonly captureFocus: (opener: HTMLElement) => () => void;
  readonly onNotice: (message: string) => void;
  /** Runs when a link was approved or split apart, before anything is read again. */
  readonly onTransactionsChange?: (link: MatchLink) => void;
}

export interface MatchLinkActions {
  /** Approves at once, or asks first when the approval would discard work. */
  readonly approve: (link: MatchLink, opener: HTMLElement) => void;
  readonly cancel: () => void;
  readonly confirm: () => void;
  readonly confirmation: OpenConfirmation | undefined;
  /** The last action's error, which an open confirmation shows instead of the list. */
  readonly failure: string | undefined;
  /** Links two records by hand and approves the link; `onLinked` runs once they are linked. */
  readonly link: (
    records: CreateMatchLinkRequest,
    opener: HTMLElement,
    onLinked: () => void,
  ) => void;
  readonly pending: boolean;
  readonly reject: (link: MatchLink, opener: HTMLElement) => void;
  /** Runs one action at a time. */
  readonly run: (opener: HTMLElement, work: () => Promise<Outcome>) => void;
  /** Asks first, naming what stays in the books. */
  readonly split: (link: MatchLink, opener: HTMLElement) => void;
}

const discardsWork = ({ discards }: MatchLink): boolean =>
  Object.values(discards).some((lost) => lost.length > 0);

export const useMatchLinkActions = ({
  captureFocus,
  onNotice,
  onTransactionsChange,
}: MatchLinkActionsOptions): MatchLinkActions => {
  const runningRef = useRef(false);
  const [pending, setPending] = useState(false);
  const [failure, setFailure] = useState<string>();
  const [confirmation, setConfirmation] = useState<OpenConfirmation>();

  const settle = async (
    restoreFocus: () => void,
    work: () => Promise<Outcome>,
  ) => {
    if (runningRef.current) return;
    runningRef.current = true;
    setPending(true);
    setFailure(undefined);
    const outcome = await work();
    runningRef.current = false;
    setPending(false);
    if (typeof outcome === "object") {
      setConfirmation({ action: "approve", link: outcome, restoreFocus });
      return;
    }
    setFailure(outcome);
    if (outcome && confirmation) return;
    setConfirmation(undefined);
    window.requestAnimationFrame(restoreFocus);
  };

  const changed = async (before: MatchLink, after: MatchLink) => {
    onTransactionsChange?.(after);
    await refreshAfterTransactionWrite(
      [after.transaction, after.other_transaction],
      [before.transaction, before.other_transaction],
    );
  };

  const works: Record<
    ConfirmedAction | "reject",
    (link: MatchLink) => Promise<Outcome>
  > = {
    approve: async (link) => {
      const { data, error } = await approveMatchLinks({
        body: { match_link_ids: [link.match_link_id] },
      });
      const merged = data?.merged[0];
      if (merged) {
        onNotice("Merged.");
        await changed(link, merged);
        return;
      }
      await refreshReview();
      const skipped = data?.skipped[0];
      return skipped
        ? `Not merged: ${skipWords[skipped.reason]}.`
        : apiErrorMessage(error, "The link could not be approved.");
    },
    reject: async (link) => {
      const { data, error } = await rejectMatchLink({
        path: { match_link_id: link.match_link_id },
      });
      if (!data)
        return apiErrorMessage(error, "The link could not be rejected.");
      onNotice("Rejected.");
      await refreshReview();
    },
    split: async (link) => {
      const { data, error } = await splitMatchLink({
        path: { match_link_id: link.match_link_id },
      });
      if (!data)
        return apiErrorMessage(error, "The link could not be split apart.");
      onNotice("Split apart.");
      await changed(link, data);
    },
  };

  const ask = (
    action: ConfirmedAction,
    link: MatchLink,
    opener: HTMLElement,
  ) => {
    setFailure(undefined);
    setConfirmation({ action, link, restoreFocus: captureFocus(opener) });
  };

  return {
    approve: (link, opener) => {
      if (discardsWork(link)) ask("approve", link, opener);
      else void settle(captureFocus(opener), () => works.approve(link));
    },
    cancel: () => {
      if (pending) return;
      setFailure(undefined);
      setConfirmation(undefined);
      if (confirmation) window.requestAnimationFrame(confirmation.restoreFocus);
    },
    confirm: () => {
      if (!confirmation) return;
      const { action, link, restoreFocus } = confirmation;
      void settle(restoreFocus, () => works[action](link));
    },
    confirmation,
    failure,
    link: (records, opener, onLinked) =>
      void settle(captureFocus(opener), async () => {
        const { data, error } = await createMatchLink({ body: records });
        if (!data)
          return apiErrorMessage(error, "The records could not be linked.");
        onLinked();
        if (!discardsWork(data)) return works.approve(data);
        await refreshReview();
        return data;
      }),
    pending,
    reject: (link, opener) =>
      void settle(captureFocus(opener), () => works.reject(link)),
    run: (opener, work) => void settle(captureFocus(opener), work),
    split: (link, opener) => ask("split", link, opener),
  };
};
