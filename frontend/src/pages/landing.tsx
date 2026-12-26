import { useContext, useLayoutEffect, useState } from "react";
import { matchPath, Navigate, resolvePath, useLocation } from "react-router";

import type { ShellResponse } from "@/api";
import {
  DestinationEntitiesContext,
  resolveDestination,
  useShell,
} from "@/features/app-shell";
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
      const pairs = [...new URLSearchParams(location.search)];
      const select = (keys: readonly string[]) =>
        pairs.filter(([key]) => keys.includes(key));
      const inputs = select(pageUrlInputs(definition));
      const params = select(addressOwner(definition).params);
      // The canonical group address supplies the first prefix. Keep any repeats.
      if (row && entity?.scope_kind === "group") {
        const index = inputs.findIndex(([key]) => key === scopeUrlKey(entity));
        if (index >= 0) inputs.splice(index, 1);
      }
      const saved = { pageRead, inputs, params };
      visit = row
        ? {
            kind: "role",
            role: row.role,
            entity: entity?.scope_kind === "leaf" ? entity.id : entity?.path,
            ...saved,
          }
        : { kind: "page", ...saved };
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
  if (!visit) return pageAddress("overview");
  if (visit.kind === "system")
    return systemPaths.includes(visit.path)
      ? visit.path
      : pageAddress("overview");
  let path: string;
  if (visit.kind === "page") {
    const page = shell.pages.find((p) => p.id === visit.pageRead.page_id);
    if (!page) return pageAddress("overview");
    path = exactPageAddress(page.id);
  } else if (visit.kind === "role") {
    const row = pageRoutes.find((row) => row.role === visit.role);
    if (!row) return pageAddress("overview");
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
      return pageAddress("overview");
    path = pageAddress(row.role, entity);
  } else return pageAddress("overview");
  const { pageRead } = resolvePage(resolvePath(path));
  if (!pageRead) return pageAddress("overview");
  const same = pageReadKey(pageRead) === pageReadKey(visit.pageRead);
  const declared = shell.pages.find(
    (page) => page.id === pageRead.page_id,
  )?.address_inputs;
  const query = new URLSearchParams(
    same
      ? [...visit.inputs, ...visit.params]
      : visit.inputs.filter(([key]) =>
          declared?.some((input) => input.key === key),
        ),
  );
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
      .catch(() => pageAddress("overview"))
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
  const answerEntity = useContext(DestinationEntitiesContext);
  const target = data?.default_page.effective;
  if (data && target?.kind === "last") return <LastVisit shell={data} />;
  const link =
    data && target && resolveDestination(data, target, answerEntity).link;
  return <Navigate to={link?.to ?? pageAddress("overview")} replace />;
};
