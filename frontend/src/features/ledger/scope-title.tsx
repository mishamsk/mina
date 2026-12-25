import type { ReactNode } from "react";

import type { Account } from "@/api";
import { cn } from "@/lib/utils";
import type { ResolvedScope } from "@/models/page-definition";
import type { LedgerLookupsSnapshot } from "@/store";

import { AccountDisplayLabel } from "./account-display-label";
import { FqnPath } from "./fqn-path";
import { useLedgerLookupsResource } from "./use-transactions-resource";

/** A path in frame colors; `full` shows every ancestor and keeps the leaf whole, as account group titles do. */
const path = (value: string, full = false) => (
  <FqnPath
    value={value}
    ancestorClassName="text-[var(--frame-muted)]"
    className="text-2xl"
    collapseAncestors={!full}
    leafClassName={cn(
      "text-[var(--frame-foreground)]",
      full && value.includes(":") && "max-w-[calc(100%-2ch)] shrink-0",
    )}
  />
);

/** A saved path can name a leaf at the path itself or a group containing live leaves. */
export const scopeEntity = (
  scope: ResolvedScope | undefined,
  lookups: LedgerLookupsSnapshot | undefined,
): { name: string; account?: Account } | undefined => {
  if (!scope || !lookups) return;
  if (scope.scope_kind === "group") {
    const leaves = {
      account: lookups.accounts,
      category: lookups.categories,
      tag: lookups.tags,
    }[scope.entity_kind];
    if (
      leaves.some(
        ({ fqn, tombstoned_at }) =>
          !tombstoned_at &&
          (fqn === scope.path || fqn.startsWith(`${scope.path}:`)),
      )
    )
      return { name: scope.path };
    return;
  }
  const id = scope.id;
  switch (scope.entity_kind) {
    case "account": {
      const account = lookups.accounts.find((item) => item.account_id === id);
      if (account && !account.tombstoned_at)
        return { name: account.fqn, account };
      return;
    }
    case "category": {
      const category = lookups.categories.find(
        (item) => item.category_id === id,
      );
      if (category && !category.tombstoned_at) return { name: category.fqn };
      return;
    }
    case "tag": {
      const tag = lookups.tags.find((item) => item.tag_id === id);
      if (tag && !tag.tombstoned_at) return { name: tag.fqn };
      return;
    }
    case "member": {
      const member = lookups.members.find((item) => item.member_id === id);
      if (member && !member.tombstoned_at) return { name: member.name };
    }
  }
};

export const ScopeTitle = ({
  fallback,
  scope,
}: {
  readonly fallback: ReactNode;
  readonly scope: ResolvedScope | undefined;
}) => {
  const lookups = useLedgerLookupsResource(Boolean(scope));
  const entity = scopeEntity(scope, lookups.snapshot);
  if (!entity || !scope || lookups.errorMessage) return fallback;
  if (entity.account)
    return (
      <AccountDisplayLabel
        account={entity.account}
        className="text-2xl font-bold text-[var(--frame-foreground)]"
        focusable={false}
      />
    );
  return scope.entity_kind === "member"
    ? entity.name
    : path(entity.name, scope.entity_kind === "account");
};
