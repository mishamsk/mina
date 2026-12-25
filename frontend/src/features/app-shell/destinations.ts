import type { DefaultPage, NavigationItem, ShellResponse } from "@/api";
import {
  exactPageAddress,
  pageAddress,
  pageRoutes,
  readEntity,
  scopeUrlKey,
} from "@/models/page-routes";
import { resolvePage, rolesForPage } from "@/store";

import { pageIcon } from "./shell-context";

export const resolveDestination = (
  shell: ShellResponse,
  item: NavigationItem | DefaultPage,
  search = "",
) => {
  const rows = item.page_id
    ? rolesForPage(item.page_id)
    : pageRoutes.filter((row) => row.role === item.role);
  if (rows.length > 1) return;
  const row = rows[0];
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(item.inputs ?? {}))
    query.set(key, String(value));
  let path: string;
  if (row) {
    const key = row.entity && scopeUrlKey(row.entity);
    const fromQuery =
      item.kind === "page" || row.entity?.scope_kind === "group";
    const entity =
      row.entity &&
      readEntity(row.entity, fromQuery ? query.get(key!) : String(item.entity));
    if (row.entity && !entity) return;
    if (key && fromQuery) query.delete(key);
    path = pageAddress(row.role, entity);
    if (row.role === "transactions")
      new URLSearchParams(search).forEach((v, k) => query.append(k, v));
  } else if (item.page_id) path = exactPageAddress(item.page_id);
  else return;
  const to =
    path +
    (query.size ? (path.includes("?") ? "&" : "?") + query.toString() : "");
  const [pathname = "", params = ""] = to.split("?");
  const { pageRead } = resolvePage({ pathname, search: params });
  const page = shell.pages.find((p) => p.id === pageRead?.page_id);
  if (!page) return;
  return {
    page,
    to,
    role: row?.role,
    icon: pageIcon(row?.entity?.listRole ?? row?.role ?? ""),
  };
};

export const commandDestinations = (shell: ShellResponse) => {
  const { order, hidden } = shell.navigation.effective;
  const items = order.filter((item) => item.kind !== "separator");
  const add = (item: NavigationItem) => {
    if (
      ![...items, ...hidden].some(
        (d) => !d.inputs && d.role === item.role && d.page_id === item.page_id,
      )
    )
      items.push(item);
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
