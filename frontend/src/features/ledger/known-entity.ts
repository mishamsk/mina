import { useCallback, useEffect, useState } from "react";

import type { Account } from "@/api";
import type { ResolvedScope } from "@/models/page-definition";
import {
  getTransactionsSnapshot,
  type LedgerLookupsSnapshot,
  useLedgerLookupsView,
} from "@/store";

import { refreshLedgerLookups } from "./use-transactions-resource";

interface HeldEntity {
  readonly name: string;
  readonly account?: Account;
}

/** An entity the lookups do not know keeps the name of a deleted leaf they still hold. */
export type EntityAnswer =
  | (HeldEntity & { readonly state: "known" })
  | (Partial<HeldEntity> & {
      readonly state: "loading" | "failed" | "gone";
    });

/** What one lookups snapshot holds of an entity: a leaf or Member, deleted ones included, or a path with a live leaf at or under it. */
const heldEntity = (
  scope: ResolvedScope,
  lookups: LedgerLookupsSnapshot | undefined,
): (HeldEntity & { readonly live: boolean }) | undefined => {
  if (!lookups) return;
  if (scope.scope_kind === "group") {
    const leaves = {
      account: lookups.accounts,
      category: lookups.categories,
      tag: lookups.tags,
    }[scope.entity_kind];
    return leaves.some(
      ({ fqn, tombstoned_at }) =>
        !tombstoned_at &&
        (fqn === scope.path || fqn.startsWith(`${scope.path}:`)),
    )
      ? { name: scope.path, live: true }
      : undefined;
  }
  const { id } = scope;
  switch (scope.entity_kind) {
    case "account": {
      const account = lookups.accounts.find((item) => item.account_id === id);
      return (
        account && {
          name: account.fqn,
          account,
          live: !account.tombstoned_at,
        }
      );
    }
    case "category": {
      const category = lookups.categories.find(
        (item) => item.category_id === id,
      );
      return category && { name: category.fqn, live: !category.tombstoned_at };
    }
    case "tag": {
      const tag = lookups.tags.find((item) => item.tag_id === id);
      return tag && { name: tag.fqn, live: !tag.tombstoned_at };
    }
    case "member": {
      const member = lookups.members.find((item) => item.member_id === id);
      return member && { name: member.name, live: !member.tombstoned_at };
    }
  }
};

const entityKey = (scope: ResolvedScope) =>
  JSON.stringify([
    scope.entity_kind,
    scope.scope_kind,
    scope.scope_kind === "group" ? scope.path : scope.id,
  ]);

/**
 * Answers whether entities exist, for every reader that names one. Mounting, or asking about other entities, asks the
 * shared lookups afresh, and only that read or a newer one can say that an entity is gone.
 */
export const useKnownEntities = (scopes: readonly ResolvedScope[]) => {
  const { errorMessage, loading, reads, snapshot } = useLedgerLookupsView();
  const key = [...new Set(scopes.map(entityKey))].join();
  const [question, setQuestion] = useState({ key, reads });
  if (question.key !== key) setQuestion({ key, reads });
  useEffect(() => {
    // Readers that ask in one commit share the read the first of them starts.
    if (
      question.key &&
      getTransactionsSnapshot().lookupsReads === question.reads
    )
      void refreshLedgerLookups();
  }, [question]);
  const unknown =
    loading || reads === question.reads
      ? "loading"
      : errorMessage
        ? "failed"
        : "gone";
  return useCallback(
    (scope: ResolvedScope): EntityAnswer => {
      const held = heldEntity(scope, snapshot);
      return held?.live
        ? { ...held, state: "known" }
        : { ...held, state: unknown };
    },
    [snapshot, unknown],
  );
};

export const useKnownEntity = (scope: ResolvedScope | undefined) => {
  const answer = useKnownEntities(scope ? [scope] : []);
  return scope && answer(scope);
};
