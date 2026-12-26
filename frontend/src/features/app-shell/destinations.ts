import type {
  DefaultPage,
  NavigationItem,
  PageScopeEntityKind,
  ShellResponse,
} from "@/api";
import { buildLookupMaps, scopeEntity } from "@/features/ledger";
import { entityLabel } from "@/features/page-scope";
import type { ResolvedScope } from "@/models/page-definition";
import {
  exactPageAddress,
  pageAddress,
  pageRoutes,
  readEntity,
  scopeUrlKey,
} from "@/models/page-routes";
import { type LedgerLookupsSnapshot, resolvePage, rolesForPage } from "@/store";

import { pageIcon } from "./shell-context";

type Choice = NavigationItem | DefaultPage;
export type PathLabel = "full" | "compact";
export const needsLookups = (shell?: ShellResponse) => {
  const namesEntity = (item: Choice) => !!(item.entity || item.inputs);
  return (
    !!shell &&
    (shell.navigation.effective.order.some(namesEntity) ||
      namesEntity(shell.default_page.effective))
  );
};

const kindWords = (
  scope: Pick<ResolvedScope, "entity_kind" | "scope_kind">,
) => {
  const { article, name } = entityLabel[scope.entity_kind];
  const kind = name + (scope.scope_kind === "group" ? " group" : "");
  return { kind, phrase: article + " " + kind.toLowerCase() };
};

const missingEntity = (
  scope: ResolvedScope,
  lookups: LedgerLookupsSnapshot,
) => {
  const { kind, phrase } = kindWords(scope);
  if (scope.scope_kind === "leaf") {
    const maps = buildLookupMaps(lookups);
    const name = {
      account: maps.accountsById.get(scope.id)?.display_label,
      category: maps.categoriesById.get(scope.id)?.fqn,
      tag: maps.tagsById.get(scope.id)?.fqn,
      member: maps.membersById.get(scope.id)?.name,
    }[scope.entity_kind];
    if (name) return kind + " " + name + " no longer exists.";
  }
  return (
    phrase.charAt(0).toUpperCase() +
    phrase.slice(1) +
    " listed here no longer exists."
  );
};

const leafInput = (key: string, value: string | null) =>
  readEntity(
    { entity_kind: key as PageScopeEntityKind, scope_kind: "leaf" },
    value,
  );

export const resolveDestination = (
  shell: ShellResponse,
  item: Choice,
  search = "",
  lookups?: LedgerLookupsSnapshot,
) => {
  const exact = shell.pages.find((page) => page.id === item.page_id);
  const rows = item.page_id
    ? rolesForPage(item.page_id)
    : pageRoutes.filter((row) => row.role === item.role);
  if (rows.length > 1 && exact)
    return {
      warning: exact.title + " serves several roles. Navigation must name one.",
    };
  const row = rows[0];
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(item.inputs ?? {}))
    query.set(key, String(value));
  const scope =
    row?.entity ?? exact?.address_inputs.find((input) => input.required);
  let entity: ResolvedScope | undefined;
  if (scope) {
    const key = scopeUrlKey(scope);
    entity = readEntity(
      scope,
      item.entity !== undefined ? String(item.entity) : query.get(key),
    );
    if (!entity && exact)
      return {
        warning:
          exact.title +
          " now needs " +
          kindWords(scope).phrase +
          ". Navigation must name one.",
      };
    if (row && item.entity === undefined) query.delete(key);
  }
  const path = row
    ? pageAddress(row.role, entity)
    : exact && exactPageAddress(exact.id);
  const missing = { warning: "A page listed here no longer exists." };
  if (!path) return missing;
  const address =
    path +
    (query.size ? (path.includes("?") ? "&" : "?") + query.toString() : "");
  const [pathname = "", fixed = ""] = address.split("?");
  const instance = resolvePage({ pathname, search: fixed });
  const page =
    exact ?? shell.pages.find((p) => p.id === instance.pageRead?.page_id);
  if (!page) return missing;
  const name = scopeEntity(entity, lookups);
  if (lookups) {
    if (entity && !name) return { warning: missingEntity(entity, lookups) };
    for (const [key, value] of query) {
      if (key === "prefix") continue;
      const input = leafInput(key, value);
      if (input && !scopeEntity(input, lookups))
        return { warning: missingEntity(input, lookups) };
    }
  }
  const to =
    row?.role === "transactions" && search
      ? address + (fixed ? "&" + search.slice(1) : search)
      : address;
  let pathLabel: PathLabel | undefined;
  if (name && !name.account && entity?.entity_kind !== "member")
    pathLabel = entity?.entity_kind === "account" ? "full" : "compact";
  return {
    link: {
      label: name?.account?.display_label ?? name?.name ?? page.title,
      accountPath: name?.account?.fqn,
      pathLabel,
      customTitle: !!entity || page.source !== "default",
      to,
      params: new URLSearchParams(fixed),
      instance,
      role: row?.role,
      icon: pageIcon(row?.entity?.listRole ?? row?.role),
    },
  };
};

export const menuItems = (
  shell: ShellResponse,
  search: string,
  lookups?: LedgerLookupsSnapshot,
) => {
  const items = shell.navigation.effective.order.map((item) =>
    item.kind === "separator"
      ? { item, link: undefined, warning: undefined }
      : { item, ...resolveDestination(shell, item, search, lookups) },
  );
  return items.map((entry) => {
    const { link } = entry;
    if (!link) return entry;
    if (
      link.accountPath &&
      items.some(
        (other) => other.link !== link && other.link?.label === link.label,
      )
    )
      return {
        ...entry,
        link: { ...link, label: link.accountPath, pathLabel: "full" as const },
      };
    if (link.pathLabel === "compact") {
      const leaf = link.label.split(":").at(-1);
      if (
        items.some(
          ({ link: other }) =>
            other?.pathLabel &&
            other.label !== link.label &&
            other.label.split(":").at(-1) === leaf,
        )
      )
        return { ...entry, link: { ...link, pathLabel: "full" as const } };
    }
    return entry;
  });
};

export const activeItems = (
  items: ReturnType<typeof menuItems>,
  location: { pathname: string; search: string },
) => {
  const showing = resolvePage(location);
  const query = new URLSearchParams(location.search);
  const matches = items.map(
    ({ link }) =>
      link?.instance.key === showing.key &&
      [...link.params].every(([key, value]) => {
        if (key === "prefix") return query.get(key) === value;
        const scope = leafInput(key, query.get(key));
        return scope?.scope_kind === "leaf" && scope.id === Number(value);
      }),
  );
  if (matches.some(Boolean)) return matches;
  const row =
    showing.row ??
    (showing.entity &&
      showing.pageRead &&
      rolesForPage(showing.pageRead.page_id)[0]);
  return items.map(
    ({ item }) =>
      !!row?.entity && item.role === row.entity.listRole && !item.inputs,
  );
};

export const commandDestinations = (
  shell: ShellResponse,
  search: string,
  lookups?: LedgerLookupsSnapshot,
) => {
  const { order, hidden } = shell.navigation.effective;
  const items = menuItems(shell, search, lookups);
  const add = (item: NavigationItem) => {
    if (
      ![...order, ...hidden].some(
        (d) =>
          !d.entity &&
          !d.inputs &&
          d.role === item.role &&
          d.page_id === item.page_id,
      )
    )
      items.push({ item, ...resolveDestination(shell, item, search, lookups) });
  };
  for (const row of pageRoutes)
    if (!row.entity) add({ kind: "role", role: row.role });
  for (const page of shell.pages)
    if (
      !rolesForPage(page.id).length &&
      !page.address_inputs.some((a) => a.required)
    )
      add({ kind: "page", page_id: page.id });
  return items;
};
