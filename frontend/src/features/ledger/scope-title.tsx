import type { ReactNode } from "react";

import type { ResolvedScope } from "@/models/page-definition";

import { AccountDisplayLabel } from "./account-display-label";
import { FqnPath } from "./fqn-path";
import { useLedgerLookupsResource } from "./use-transactions-resource";

const path = (value: string) => (
  <FqnPath
    value={value}
    ancestorClassName="text-[var(--frame-muted)]"
    className="text-2xl"
    leafClassName="text-[var(--frame-foreground)]"
  />
);

/**
 * A page scope entity's name as its title, from the shared lookups: an account's display label, a group path, a
 * Category or Tag FQN, or a Member name. `fallback` shows until the entity resolves or when it is unknown.
 */
export const ScopeTitle = ({
  fallback,
  scope,
}: {
  readonly fallback: ReactNode;
  readonly scope: ResolvedScope | undefined;
}) => {
  const lookups = useLedgerLookupsResource(scope?.scope_kind === "leaf");
  if (!scope) return fallback;
  if (scope.scope_kind === "group") return path(scope.path);
  const snapshot = lookups.snapshot;
  const id = scope.id;
  switch (scope.entity_kind) {
    case "account": {
      const account = snapshot?.accounts.find(
        (candidate) => candidate.account_id === id,
      );
      return account ? (
        <AccountDisplayLabel
          account={account}
          className="text-2xl font-bold text-[var(--frame-foreground)]"
          focusable={false}
        />
      ) : (
        fallback
      );
    }
    case "category": {
      const fqn = snapshot?.categories.find(
        (category) => category.category_id === id,
      )?.fqn;
      return fqn ? path(fqn) : fallback;
    }
    case "tag": {
      const fqn = snapshot?.tags.find((tag) => tag.tag_id === id)?.fqn;
      return fqn ? path(fqn) : fallback;
    }
    case "member":
      return (
        snapshot?.members.find((member) => member.member_id === id)?.name ??
        fallback
      );
  }
};
