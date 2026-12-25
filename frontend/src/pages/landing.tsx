import { useLayoutEffect, useState } from "react";
import { matchPath, Navigate, useLocation } from "react-router";

import type { ShellResponse } from "@/api";
import { resolveDestination, useShell } from "@/features/app-shell";
import { pageUrlInputs } from "@/features/page-scope";
import { addressOwner } from "@/features/widget-host";
import {
  exactPageAddress,
  pageAddress,
  pageRoutes,
  readEntity,
  scopeUrlKey,
} from "@/models/page-routes";
import { readVisit, type Visit, writeVisit } from "@/services/indexeddb";
import { pageReadKey, resolvePage, usePagesStore } from "@/store";

const systemPaths = ["/status", "/settings"] as const;

export const RememberVisit = () => {
  const location = useLocation();
  const records = usePagesStore((state) => state.records);
  useLayoutEffect(() => {
    const path = systemPaths.find((path) => matchPath(path, location.pathname));
    let visit: Visit;
    if (path) visit = { kind: "system", path };
    else {
      const { pageRead, entity, row } = resolvePage(location, records);
      if (!pageRead) return;
      const definition = records[pageReadKey(pageRead)]?.record?.definition;
      if (!definition) return;
      const keys = [
        ...pageUrlInputs(definition),
        ...addressOwner(definition).params,
      ];
      const params = [...new URLSearchParams(location.search)].filter(([key]) =>
        keys.includes(key),
      );
      // The canonical group address supplies the first prefix. Keep any repeats.
      if (row && entity?.scope_kind === "group") {
        const index = params.findIndex(([key]) => key === scopeUrlKey(entity));
        if (index >= 0) params.splice(index, 1);
      }
      visit = row
        ? {
            kind: "role",
            role: row.role,
            entity: entity?.scope_kind === "leaf" ? entity.id : entity?.path,
            params,
          }
        : { kind: "page", pageId: pageRead.page_id, params };
    }
    void writeVisit(visit);
    const restored = (event: PageTransitionEvent) => {
      if (event.persisted) void writeVisit(visit);
    };
    window.addEventListener("pageshow", restored);
    return () => window.removeEventListener("pageshow", restored);
  }, [location, records]);
  return null;
};

const restore = (visit: Visit | undefined, shell: ShellResponse) => {
  if (!visit) return "/overview";
  if (visit.kind === "system")
    return systemPaths.includes(visit.path) ? visit.path : "/overview";
  if (
    !Array.isArray(visit.params) ||
    !visit.params.every(
      (pair) =>
        Array.isArray(pair) &&
        pair.length === 2 &&
        pair.every((value) => typeof value === "string"),
    )
  )
    return "/overview";
  let path: string;
  if (visit.kind === "page") {
    const page = shell.pages.find(
      (p) => p.source === "custom" && p.id === visit.pageId,
    );
    if (!page) return "/overview";
    path = exactPageAddress(page.id);
  } else if (visit.kind === "role") {
    const row = pageRoutes.find((row) => row.role === visit.role);
    if (!row) return "/overview";
    const input = visit.entity;
    const entity =
      row.entity && input !== undefined
        ? readEntity(row.entity, String(input))
        : undefined;
    if (
      row.entity
        ? !entity ||
          (entity.scope_kind === "leaf" ? entity.id : entity.path) !== input
        : input !== undefined
    )
      return "/overview";
    path = pageAddress(row.role, entity);
  } else return "/overview";
  const query = new URLSearchParams(visit.params);
  return query.size
    ? path + (path.includes("?") ? "&" : "?") + query.toString()
    : path;
};

const LastVisit = ({ shell }: { shell: ShellResponse }) => {
  const [path, setPath] = useState<string>();
  useLayoutEffect(() => {
    let active = true;
    void readVisit()
      .then((visit) => restore(visit, shell))
      .catch(() => "/overview")
      .then((result) => {
        if (active) setPath(result);
      });
    return () => {
      active = false;
    };
  }, [shell]);
  return path ? <Navigate to={path} replace /> : null;
};
export const Landing = () => {
  const { data } = useShell();
  const target = data?.default_page.effective;
  if (data && target?.kind === "last") return <LastVisit shell={data} />;
  const link = data && target && resolveDestination(data, target).link;
  return <Navigate to={link?.to ?? "/overview"} replace />;
};
