import { Link } from "pixelarticons/react";
import { useRef, useState } from "react";

import {
  apiErrorMessage,
  fetchTransactionPage,
  type JournalRecord,
  type Transaction,
} from "@/api";
import { ActionButton, ActionFailure } from "@/components/action-button";
import { ErrorState } from "@/components/error-state";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Card } from "@/components/ui/card";
import {
  bankLines,
  type EntityOption,
  type EntityOptionLoader,
  EntityPicker,
  formatDecimalAmount,
  formatInitiatedDate,
  type LookupMaps,
  transactionEntrySavedEvent,
} from "@/features/ledger";
import { currencyDisplayMarker } from "@/utils/currency";

import { MatchLinkConfirmation, MatchLinkRow } from "./match-link-row";
import { useMatchLinkActions } from "./use-match-link-actions";
import { useMatchLinks } from "./use-match-links";

const linkLimit = 50;
const pickerLimit = 6;

/** Finds the records that could be the other side of a link, one choice for each account a transaction settles on; without a search, those up to the bank line's day. */
const recordLoader =
  (
    { initiated_date: day, transaction_id: transactionId }: Transaction,
    maps: LookupMaps,
    onLoaded: (records: readonly JournalRecord[]) => void,
  ): EntityOptionLoader =>
  async ({ query }) => {
    const { data, error } = await fetchTransactionPage({
      filters: {
        filterText: `(lifecycle:active or lifecycle:expected)${query ? "" : ` and initiated<=${day}`}`,
        search: query,
      },
      limit: pickerLimit,
      offset: 0,
      sort: "initiated_date",
      sortDirection: "desc",
    });
    if (!data)
      throw new Error(
        apiErrorMessage(error, "Transactions could not be loaded."),
      );
    onLoaded(data.transactions.flatMap(({ records }) => records));
    const rows = data.transactions
      // A future occurrence is no record yet.
      .filter(({ transaction_id: id }) => id > 0 && id !== transactionId)
      .flatMap((transaction) =>
        transaction.records.flatMap((record) => {
          const account = maps.accountsById.get(record.account_id);
          if (
            account?.account_type !== "owned" &&
            account?.account_type !== "party"
          )
            return [];
          const label = `${formatInitiatedDate(transaction.initiated_date)} · ${transaction.display_title}`;
          const amount = `${formatDecimalAmount(record.amount, record.currency)} ${currencyDisplayMarker(record.currency)}`;
          return [
            {
              kind: "leaf" as const,
              option: {
                detail: `${amount} on ${account.display_label}`,
                detailTooltip: `${amount} on ${account.fqn}`,
                id: record.record_id,
                label,
                searchLabel: label,
              },
            },
          ];
        }),
      );
    return {
      hasMore: data.total_count > pickerLimit || rows.length > pickerLimit,
      rows: rows.slice(0, pickerLimit),
    };
  };

/** The match links of the open bank line, and Link to another record. */
export const TransactionMatchLinks = ({
  maps,
  onClose,
  onNotice,
  readOnly = false,
  transaction,
}: {
  readonly maps: LookupMaps;
  /** Closes the detail when its transaction was merged into another one. */
  readonly onClose: () => void;
  readonly onNotice?: (message: string) => void;
  readonly readOnly?: boolean;
  readonly transaction: Transaction;
}) => {
  const headingRef = useRef<HTMLHeadingElement>(null);
  const { transaction_id: transactionId } = transaction;
  const { errorMessage, retry, snapshot } = useMatchLinks({
    limit: linkLimit,
    transactionId,
  });
  const [picking, setPicking] = useState(false);
  const [loaded, setLoaded] = useState<readonly JournalRecord[]>([]);
  const [picked, setPicked] = useState<{
    readonly option: EntityOption;
    readonly record: JournalRecord;
  }>();
  const closePicker = () => {
    setPicking(false);
    setPicked(undefined);
  };
  const actions = useMatchLinkActions({
    captureFocus: (opener) => {
      const panel = opener.closest<HTMLElement>("[data-focus-row-source]");
      return () =>
        focusWithoutTooltip(
          // A split takes this section away when the entry holds no bank line any more.
          opener.isConnected ? opener : (headingRef.current ?? panel),
          { preventScroll: true },
        );
    },
    onNotice: (message) => onNotice?.(message),
    onTransactionsChange: (link) => {
      const current = [link.transaction, link.other_transaction].find(
        ({ tombstoned_at: deletedAt, transaction_id: id }) =>
          id === transactionId && !deletedAt,
      );
      if (current)
        window.dispatchEvent(
          new CustomEvent(transactionEntrySavedEvent, { detail: current }),
        );
      else onClose();
    },
  });
  const bankRecords = bankLines(transaction);
  const links = (snapshot?.links ?? []).filter(
    ({ state }) => state !== "rejected",
  );

  const linkPicked = (opener: HTMLElement) => {
    const own =
      bankRecords.find(
        ({ account_id: accountId }) => accountId === picked?.record.account_id,
      ) ?? bankRecords[0];
    if (!picked || !own) return;
    actions.link(
      {
        other_record_id: picked.record.record_id,
        record_id: own.record_id,
      },
      opener,
      closePicker,
    );
  };

  return (
    <section aria-labelledby="transaction-detail-links" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h3
          ref={headingRef}
          id="transaction-detail-links"
          className="font-heading text-sm font-semibold uppercase"
          tabIndex={-1}
        >
          Match links
        </h3>
        {readOnly || picking ? null : (
          <ActionButton
            pending={actions.pending}
            onClick={() => setPicking(true)}
          >
            <Link aria-hidden="true" />
            Link to another record
          </ActionButton>
        )}
      </div>
      {picking ? (
        <div className="space-y-3 border-2 border-[var(--border-ink)] bg-[var(--band)] p-3">
          <EntityPicker
            autoFocus
            disabled={actions.pending}
            hierarchical={false}
            id="match-link-record"
            label="Record to link"
            loadKey={transactionId}
            loadOptions={recordLoader(transaction, maps, setLoaded)}
            options={picked ? [picked.option] : []}
            value={picked?.option.id}
            onChange={(recordId, option) => {
              const record = loaded.find(
                ({ record_id: id }) => id === recordId,
              );
              setPicked(option && record && { option, record });
            }}
          />
          <div className="flex gap-2">
            <ActionButton
              pending={actions.pending}
              unavailable={picked ? undefined : "Choose a record first"}
              variant="default"
              onClick={linkPicked}
            >
              Link
            </ActionButton>
            <ActionButton
              pending={actions.pending}
              onClick={() => {
                closePicker();
                headingRef.current?.focus({ preventScroll: true });
              }}
            >
              Cancel
            </ActionButton>
          </div>
        </div>
      ) : null}
      <ActionFailure
        message={actions.confirmation ? undefined : actions.failure}
      />
      {errorMessage ? (
        <ErrorState
          message="Match links could not be loaded."
          details={errorMessage}
          onRetry={retry}
        />
      ) : links.length > 0 ? (
        <Card className="py-0">
          <ul aria-label="Match links of this transaction">
            {links.map((link) => (
              <MatchLinkRow
                key={link.match_link_id}
                actions={actions}
                link={link}
                maps={maps}
                openTransactionId={transactionId}
                readOnly={readOnly}
              />
            ))}
          </ul>
        </Card>
      ) : snapshot ? (
        <p className="text-muted-foreground text-sm">No match links.</p>
      ) : null}
      <MatchLinkConfirmation actions={actions} maps={maps} />
    </section>
  );
};
