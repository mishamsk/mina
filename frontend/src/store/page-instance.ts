import { matchRoutes } from "react-router";
import { create } from "zustand";
import { devtools } from "zustand/middleware";

import type { PageRolesEffective } from "@/api";
import type { PageRead, ResolvedScope } from "@/models/page-definition";
import {
  exactPagePath,
  type PageRoute,
  pageRoutes,
  readEntity,
  scopeUrlKey,
} from "@/models/page-routes";

import { getPagesSnapshot, pageReadKey } from "./page-definitions";

export interface PageInstance {
  readonly key: string;
  readonly pageRead?: PageRead;
  readonly entity?: ResolvedScope;
}

interface PageInstanceState {
  readonly instance: PageInstance | undefined;
  readonly roles?: PageRolesEffective;
}

export const usePageInstanceStore = create<PageInstanceState>()(
  devtools(() => ({ instance: undefined }), { name: "PageInstanceStore" }),
);

export const usePageInstanceKey = (): string | undefined =>
  usePageInstanceStore((state) => state.instance?.key);

export const getPageInstance = (): PageInstance | undefined =>
  usePageInstanceStore.getState().instance;

export const setPageInstance = (instance: PageInstance): void =>
  usePageInstanceStore.setState(
    { instance },
    false,
    "PageInstanceStore/setPageInstance",
  );

/** Clears the showing instance unless another page has published its own. */
export const clearPageInstance = (instance: PageInstance): void => {
  if (getPageInstance() !== instance) return;
  usePageInstanceStore.setState(
    { instance: undefined },
    false,
    "PageInstanceStore/clearPageInstance",
  );
};

interface Address {
  readonly pathname: string;
  readonly search: string;
}

export const setPageRoles = (roles: PageRolesEffective | undefined) =>
  usePageInstanceStore.setState(
    { roles },
    false,
    "PageInstanceStore/setPageRoles",
  );

interface ShowingPage extends PageInstance {
  readonly row?: PageRoute;
  /** A malformed canonical address uses only the mapped page's placeholder title. */
  readonly invalidTarget?: PageRead;
}

const routes: (PageRoute | { path: string })[] = [
  ...pageRoutes,
  { path: exactPagePath },
];

export const rolesForPage = (id: string) => {
  const { roles } = usePageInstanceStore.getState();
  return pageRoutes.filter(({ role }) => {
    const target = roles?.[role];
    return target?.page_id === id && !target.view;
  });
};

export const resolvePage = (
  { pathname, search }: Address,
  records = getPagesSnapshot().records,
): ShowingPage => {
  const match = matchRoutes(routes, { pathname })?.[0];
  const row = match && "role" in match.route ? match.route : undefined;
  const empty = { key: pathname, row };
  const params = new URLSearchParams(search);
  let pageRead: PageRead;
  let entity: ResolvedScope | undefined;
  if (row) {
    const target = usePageInstanceStore.getState().roles?.[row.role];
    if (!target) return empty;
    if (row.entity) {
      entity = readEntity(
        row.entity,
        row.entity.scope_kind === "leaf"
          ? match?.params.id
          : params.get(scopeUrlKey(row.entity)),
      );
      if (!entity) return { ...empty, invalidTarget: target };
    }
    pageRead = target;
  } else {
    const id = match?.params.pageId;
    if (!id) return empty;
    pageRead = { page_id: id };
    const scope = records[pageReadKey(pageRead)]?.record?.definition.scope;
    if (scope?.source === "url")
      entity = readEntity(scope, params.get(scopeUrlKey(scope)));
  }
  return {
    key: JSON.stringify([pageReadKey(pageRead), entity]),
    pageRead,
    entity,
    row,
  };
};

export const leavesPageInstance = (current: Address, next: Address): boolean =>
  resolvePage(current).key !== resolvePage(next).key;
