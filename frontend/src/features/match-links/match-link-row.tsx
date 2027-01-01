import { type ComponentProps, Fragment, type ReactNode } from "react";

import type { MatchLink } from "@/api";
import { ActionButton } from "@/components/action-button";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { Badge } from "@/components/ui/badge";
import {
  AccountDisplayLabel,
  type LookupMaps,
  TransactionSummaryLine,
} from "@/features/ledger";
import { cn } from "@/lib/utils";

import type { MatchLinkActions } from "./use-match-link-actions";
import { fitWords, kindWords, splitWords } from "./words";

/** One link: its kind, what the pair rests on, both records, and the actions its state leaves. */
export const MatchLinkRow = ({
  actions,
  className,
  link,
  maps,
  openTransactionId,
  readOnly = false,
  ...row
}: Omit<ComponentProps<"li">, "children"> & {
  readonly actions: MatchLinkActions;
  readonly link: MatchLink;
  readonly maps: LookupMaps;
  /** The transaction whose detail holds the row, which leads nowhere else. */
  readonly openTransactionId?: number;
  readonly readOnly?: boolean;
}) => {
  const transactions = [link.transaction, link.other_transaction].filter(
    ({ transaction_id: id }, index, pair) =>
      pair.findIndex((other) => other.transaction_id === id) === index,
  );
  return (
    <li
      {...row}
      className={cn(
        "@container border-b border-[var(--hairline)] p-3 last:border-b-0",
        className,
      )}
      data-testid="match-link"
    >
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <p className="font-heading text-sm font-semibold">
          {kindWords[link.kind]}
        </p>
        {link.state === "proposed"
          ? fitWords(link).map((words) => (
              <Badge
                key={words}
                variant="outline"
                className="h-auto min-h-5 max-w-full whitespace-normal"
              >
                {words}
              </Badge>
            ))
          : null}
        {readOnly ? null : (
          <span className="ml-auto flex flex-wrap gap-2">
            {link.state === "proposed" ? (
              <>
                <ActionButton
                  pending={actions.pending}
                  variant="default"
                  onClick={(opener) => actions.approve(link, opener)}
                >
                  Approve
                </ActionButton>
                <ActionButton
                  pending={actions.pending}
                  onClick={(opener) => actions.reject(link, opener)}
                >
                  Reject
                </ActionButton>
              </>
            ) : null}
            {link.state === "approved" ? (
              <ActionButton
                pending={actions.pending}
                onClick={(opener) => actions.split(link, opener)}
              >
                Split apart
              </ActionButton>
            ) : null}
          </span>
        )}
      </div>
      <div className="mt-1">
        {transactions.map((transaction) => (
          <TransactionSummaryLine
            key={transaction.transaction_id}
            className="min-h-12 py-1.5"
            maps={maps}
            to={
              transaction.tombstoned_at ||
              transaction.transaction_id === openTransactionId
                ? undefined
                : `/transactions?transaction=${transaction.transaction_id}`
            }
            transaction={transaction}
          />
        ))}
      </div>
    </li>
  );
};

const DiscardedWork = ({
  link: { discards },
  maps,
}: {
  readonly link: MatchLink;
  readonly maps: LookupMaps;
}) => {
  const names = <T,>(
    ids: readonly number[],
    byId: ReadonlyMap<number, T>,
    name: (entity: T) => ReactNode,
  ): readonly ReactNode[] =>
    ids.map((id) => {
      const entity = byId.get(id);
      return entity ? name(entity) : "deleted";
    });
  const lost: readonly (readonly [string, readonly ReactNode[]])[] = [
    [
      "Accounts",
      names(discards.account_ids, maps.accountsById, (account) => (
        <AccountDisplayLabel account={account} className="align-bottom" />
      )),
    ],
    [
      "Categories",
      names(discards.category_ids, maps.categoriesById, ({ fqn }) => fqn),
    ],
    ["Tags", names(discards.tag_ids, maps.tagsById, ({ fqn }) => fqn)],
    [
      "Members",
      names(discards.member_ids, maps.membersById, ({ name }) => name),
    ],
    ["Memos", discards.memos],
  ];
  return (
    <>
      <p>
        Approving merges the two transactions into one and discards this work:
      </p>
      <ul className="list-disc pl-5">
        {lost.map(([label, values]) =>
          values.length > 0 ? (
            <li key={label} className="wrap-anywhere">
              {label}:{" "}
              {values.map((value, index) => (
                <Fragment key={index}>
                  {index > 0 ? ", " : null}
                  {value}
                </Fragment>
              ))}
            </li>
          ) : null,
        )}
      </ul>
    </>
  );
};

/** The confirmations of an approval that discards work and of every split. */
export const MatchLinkConfirmation = ({
  actions,
  maps,
}: {
  readonly actions: MatchLinkActions;
  readonly maps: LookupMaps;
}) => {
  const { action, link } = actions.confirmation ?? {};
  const split = action === "split";
  return (
    <ConfirmationDialog
      confirmLabel={split ? "Split apart" : "Approve"}
      confirmVariant={split ? "default" : "destructive"}
      errorMessage={actions.failure}
      open={link !== undefined}
      pending={actions.pending}
      pendingLabel={split ? "Splitting" : "Approving"}
      title={split ? "Split apart?" : "Approve and discard?"}
      onConfirm={actions.confirm}
      onOpenChange={actions.cancel}
    >
      {link && split ? (
        <>
          <p>{splitWords[link.kind]}</p>
          <p>Mina does not propose this pair again.</p>
        </>
      ) : null}
      {link && !split ? <DiscardedWork link={link} maps={maps} /> : null}
    </ConfirmationDialog>
  );
};
