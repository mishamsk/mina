import { WarningDiamond } from "pixelarticons/react";

import type { PageScopeEntityKind } from "@/api";

import type { MissingScope } from "./page-scope";

export const entityLabel: Record<
  PageScopeEntityKind,
  { article: string; name: string; list: string }
> = {
  account: { article: "an", name: "Account", list: "accounts" },
  category: { article: "a", name: "Category", list: "categories" },
  member: { article: "a", name: "Member", list: "members" },
  tag: { article: "a", name: "Tag", list: "tags" },
};

/** Stands in for a widget whose URL input the page address lacks, naming the query key that supplies it. */
export const MissingScopeNotice = ({
  scope,
}: {
  readonly scope: MissingScope;
}) => (
  <p
    className="flex gap-2 border-2 border-[var(--border-ink)] bg-[var(--card)] p-3 text-sm"
    data-testid="missing-scope-notice"
  >
    <WarningDiamond className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
    <span className="min-w-0 wrap-anywhere">
      Add {entityLabel[scope.entity_kind].article}{" "}
      {entityLabel[scope.entity_kind].name.toLowerCase()}{" "}
      {scope.scope_kind === "group" ? "group path" : "ID"} to the page address
      as <code className="font-mono">?{scope.key}=</code> to show this widget.
    </span>
  </p>
);
