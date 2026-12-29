import { createContext } from "react";

import type {
  DefaultPage,
  NavigationItem,
  PageScopeEntityKind,
  ShellResponse,
} from "@/api";
import type { EntityAnswer } from "@/features/ledger";
import { entityLabel } from "@/features/page-scope";
import type { ResolvedScope } from "@/models/page-definition";
import {
  builtinPageTitles,
  exactPageAddress,
  pageAddress,
  pageRoutes,
  readEntity,
  scopeUrlKey,
} from "@/models/page-routes";
import { resolvePage, rolesForPage } from "@/store";

import { pageIcon } from "./shell-context";

type Choice = NavigationItem | DefaultPage;
export type PathLabel = "full" | "compact";
type AnswerEntity = (scope: ResolvedScope) => EntityAnswer;

/** The shell's answer for each entity its destinations name, for the places that resolve one. */
export const DestinationEntitiesContext = createContext<AnswerEntity>(() => ({
  state: "loading",
}));

const kindWords = (
  scope: Pick<ResolvedScope, "entity_kind" | "scope_kind">,
) => {
  const { article, name } = entityLabel[scope.entity_kind];
  const kind = name + (scope.scope_kind === "group" ? " group" : "");
  return { kind, phrase: article + " " + kind.toLowerCase() };
};

const entityLabelText = ({ account, name }: EntityAnswer) =>
  account?.display_label ?? name;

const missingEntity = (scope: ResolvedScope, answer: EntityAnswer) => {
  const { kind, phrase } = kindWords(scope);
  const name = entityLabelText(answer);
  if (name) return kind + " " + name + " no longer exists.";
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

/** The page, role and entities a destination names. Its own entity comes first, then each id in its inputs. */
const readDestination = (shell: ShellResponse, item: Choice) => {
  const exact = shell.pages.find((page) => page.id === item.page_id);
  const rows = item.page_id
    ? rolesForPage(item.page_id)
    : pageRoutes.filter((row) => row.role === item.role);
  const row = rows[0];
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(item.inputs ?? {}))
    query.set(key, String(value));
  const scope =
    row?.entity ?? exact?.address_inputs.find((input) => input.required);
  const key = scope && scopeUrlKey(scope);
  const entity =
    scope &&
    readEntity(
      scope,
      item.entity !== undefined
        ? String(item.entity)
        : query.get(scopeUrlKey(scope)),
    );
  if (row && key && item.entity === undefined) query.delete(key);
  const entities = [
    entity,
    ...[...query].map(([key, value]) =>
      key === "prefix" ? undefined : leafInput(key, value),
    ),
  ].filter((named) => named !== undefined);
  return { exact, rows, row, query, scope, entity, entities };
};

export const destinationEntities = (shell: ShellResponse | undefined) =>
  shell
    ? [
        ...shell.navigation.effective.order,
        shell.default_page.effective,
      ].flatMap((item) => readDestination(shell, item).entities)
    : [];

export const resolveDestination = (
  shell: ShellResponse,
  item: Choice,
  answerEntity: AnswerEntity,
  search = "",
) => {
  const { exact, rows, row, query, scope, entity, entities } = readDestination(
    shell,
    item,
  );
  if (rows.length > 1 && exact)
    return {
      warning: exact.title + " serves several roles. Navigation must name one.",
    };
  if (scope && !entity && exact)
    return {
      warning:
        exact.title +
        " now needs " +
        kindWords(scope).phrase +
        ". Navigation must name one.",
    };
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
  const { pageRead } = instance;
  const page = exact ?? shell.pages.find((p) => p.id === pageRead?.page_id);
  const title =
    pageRead?.view === "default"
      ? builtinPageTitles.get(pageRead.page_id)
      : page?.title;
  if (!title) return missing;
  for (const named of entities) {
    const answer = answerEntity(named);
    if (answer.state === "gone")
      return { warning: missingEntity(named, answer) };
  }
  const answer = entity && answerEntity(entity);
  const known = answer?.state === "known" ? answer : undefined;
  const to =
    row?.role === "transactions" && search
      ? address + (fixed ? "&" + search.slice(1) : search)
      : address;
  let pathLabel: PathLabel | undefined;
  if (known && !known.account && entity?.entity_kind !== "member")
    pathLabel = entity?.entity_kind === "account" ? "full" : "compact";
  return {
    link: {
      label: (known && entityLabelText(known)) ?? title,
      accountPath: known?.account?.fqn,
      pathLabel,
      customTitle: !!entity || (!pageRead?.view && page?.source !== "default"),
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
  answerEntity: AnswerEntity,
) => {
  const items = shell.navigation.effective.order.map((item) =>
    item.kind === "separator"
      ? { item, link: undefined, warning: undefined }
      : { item, ...resolveDestination(shell, item, answerEntity, search) },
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
  answerEntity: AnswerEntity,
) => {
  const { order, hidden } = shell.navigation.effective;
  const items = menuItems(shell, search, answerEntity);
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
      items.push({
        item,
        ...resolveDestination(shell, item, answerEntity, search),
      });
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
