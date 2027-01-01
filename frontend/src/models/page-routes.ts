import type { PageRolesEffective, PageUrlScope } from "@/api";

import type { ResolvedScope } from "./page-definition";

export type PageRole = keyof PageRolesEffective;
type EntityInput = Pick<PageUrlScope, "entity_kind" | "scope_kind">;

export const builtinPageTitles = new Map<string, string>(
  Object.entries({
    overview: "Overview",
    transactions: "Transactions",
    review: "Review",
    recurring: "Recurring",
    accounts: "Accounts",
    categories: "Categories",
    tags: "Tags",
    members: "Members",
    templates: "Templates",
    account: "Account",
    account_group: "Account group",
    category: "Category",
    category_group: "Category",
    tag: "Tag",
    tag_group: "Tag",
    member: "Member",
  } satisfies Record<PageRole, string>),
);

export interface PageRoute {
  readonly role: PageRole;
  readonly path: string;
  readonly entity?: EntityInput & { readonly listRole: PageRole };
}

const detail = (
  role: PageRole,
  path: string,
  entity_kind: EntityInput["entity_kind"],
  scope_kind: EntityInput["scope_kind"],
  listRole: PageRole,
): PageRoute => ({ role, path, entity: { entity_kind, scope_kind, listRole } });

export const pageRoutes: PageRoute[] = [
  { role: "overview", path: "/overview" },
  { role: "transactions", path: "/transactions" },
  { role: "review", path: "/review" },
  { role: "recurring", path: "/recurring" },
  { role: "accounts", path: "/accounts" },
  { role: "categories", path: "/categories" },
  { role: "tags", path: "/tags" },
  { role: "members", path: "/members" },
  { role: "templates", path: "/templates" },
  detail("account", "/accounts/:id", "account", "leaf", "accounts"),
  detail("account_group", "/accounts/group", "account", "group", "accounts"),
  detail("category", "/categories/:id", "category", "leaf", "categories"),
  detail(
    "category_group",
    "/categories/group",
    "category",
    "group",
    "categories",
  ),
  detail("tag", "/tags/:id", "tag", "leaf", "tags"),
  detail("tag_group", "/tags/group", "tag", "group", "tags"),
  detail("member", "/members/:id", "member", "leaf", "members"),
];

export const exactPagePath = "/pages/:pageId";

export const exactPageAddress = (id: string) =>
  exactPagePath.replace(":pageId", encodeURIComponent(id));

export const pageAddress = (role: PageRole, entity?: ResolvedScope) => {
  const { path } = pageRoutes.find((row) => row.role === role)!;
  if (!entity) return path;
  return entity.scope_kind === "leaf"
    ? path.replace(":id", String(entity.id))
    : path + "?prefix=" + encodeURIComponent(entity.path);
};

export const scopeUrlKey = (scope: EntityInput): string =>
  scope.scope_kind === "group" ? "prefix" : scope.entity_kind;

export const readEntity = (
  { entity_kind, scope_kind }: EntityInput,
  value: string | null | undefined,
): ResolvedScope | undefined => {
  if (!value) return;
  if (scope_kind === "leaf" && /^\d+$/.test(value)) {
    const id = Number(value);
    if (Number.isSafeInteger(id) && id > 0)
      return { entity_kind, scope_kind, id };
  }
  if (
    scope_kind === "group" &&
    entity_kind !== "member" &&
    value.split(":").every((part) => part !== "" && part.trim() === part)
  )
    return { entity_kind, scope_kind, path: value };
};
