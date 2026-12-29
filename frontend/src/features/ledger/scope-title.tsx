import type { ReactNode } from "react";

import { cn } from "@/lib/utils";
import type { ResolvedScope } from "@/models/page-definition";

import { AccountDisplayLabel } from "./account-display-label";
import { FqnPath } from "./fqn-path";
import { useKnownEntity } from "./known-entity";

/** A path in frame colors; `full` shows every ancestor and keeps the leaf whole, as account group titles do. */
const path = (value: string, full = false) => (
  <FqnPath
    value={value}
    ancestorClassName="text-[var(--frame-muted)]"
    className="text-2xl normal-case"
    collapseAncestors={!full}
    leafClassName={cn(
      "text-[var(--frame-foreground)]",
      full && value.includes(":") && "max-w-[calc(100%-2ch)] shrink-0",
    )}
  />
);

/** The page scope entity's name in its own case, or the fallback until it is known. */
export const ScopeTitle = ({
  fallback,
  scope,
}: {
  readonly fallback: ReactNode;
  readonly scope: ResolvedScope | undefined;
}) => {
  const entity = useKnownEntity(scope);
  if (!scope || entity?.state !== "known") return fallback;
  if (entity.account)
    return (
      <AccountDisplayLabel
        account={entity.account}
        className="text-2xl font-bold text-[var(--frame-foreground)] normal-case"
        focusable={false}
      />
    );
  return scope.entity_kind === "member" ? (
    <span className="normal-case">{entity.name}</span>
  ) : (
    path(entity.name, scope.entity_kind === "account")
  );
};
