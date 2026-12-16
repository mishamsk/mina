import { useLayoutEffect, useState } from "react";
import { matchPath, Navigate, useLocation } from "react-router";

import type { ShellResponse } from "@/api";
import { accountListParamNames, registerParamNames } from "@/features/accounts";
import { pagePath, useShell } from "@/features/app-shell";
import { transactionListParamNames } from "@/features/ledger";
import {
  categoryParamNames,
  referenceParamNames,
  searchParamNames,
} from "@/features/reference";
import { readVisit, type Visit, writeVisit } from "@/services/indexeddb";

const listKeys = (route: string, scope?: string): readonly string[] => {
  switch (route) {
    case "accounts":
      return scope ? registerParamNames : accountListParamNames;
    case "categories":
      return scope ? [] : categoryParamNames;
    case "tags":
      return scope ? [] : referenceParamNames;
    case "members":
      return scope ? transactionListParamNames : referenceParamNames;
    case "transactions":
      return transactionListParamNames;
    case "recurring":
    case "templates":
      return searchParamNames;
    default:
      return [];
  }
};
const staticRoutes = [
  "overview",
  "transactions",
  "recurring",
  "accounts",
  "categories",
  "tags",
  "members",
  "templates",
  "status",
  "settings",
];
const scopes = ["accounts", "categories", "tags", "members"];
const validScope = (route: string, scope?: string, prefix?: string) => {
  if (route === "pages")
    return typeof scope === "string" && /^custom_[a-z][a-z0-9_]*$/.test(scope);
  if (!staticRoutes.includes(route)) return false;
  if (scope === undefined) return true;
  if (!scopes.includes(route) || typeof scope !== "string") return false;
  if (scope === "group")
    return route !== "members" && typeof prefix === "string" && !!prefix.trim();
  return /^[1-9]\d*$/.test(scope) && Number.isSafeInteger(Number(scope));
};

const selected = (params: URLSearchParams, route: string, scope?: string) => {
  const keys = listKeys(route, scope);
  return Array.from(params).filter(([key]) => keys.includes(key));
};

export const RememberVisit = () => {
  const { pathname, search } = useLocation();
  useLayoutEffect(() => {
    const match = matchPath("/:route/:scope?", pathname);
    if (!match) return;
    const route = match.params.route?.toLowerCase();
    if (!route) return;
    const params = new URLSearchParams(search);
    const scope = match.params.scope;
    const prefix = scope === "group" ? params.get("prefix")?.trim() : undefined;
    if (!validScope(route, scope, prefix)) return;
    void writeVisit({
      route,
      scope,
      prefix,
      params: selected(params, route, scope),
    });
  }, [pathname, search]);
  return null;
};

const restore = (visit: Visit | undefined, shell: ShellResponse) => {
  if (!visit) return "/overview";
  const { route, scope, prefix, params } = visit;
  if (!validScope(route, scope, prefix) || !Array.isArray(params))
    return "/overview";
  if (route === "pages") {
    const page = shell.pages.find(
      (p) => p.source === "custom" && p.id === scope,
    );
    return page ? pagePath(page) : "/overview";
  }

  const query = new URLSearchParams(
    selected(new URLSearchParams(params), route, scope),
  );
  if (scope === "group" && prefix) query.set("prefix", prefix);
  return (
    "/" +
    route +
    (scope ? "/" + scope : "") +
    (query.size ? "?" + query.toString() : "")
  );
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
  const target = data?.default_page.effective.target;
  if (data && target === "last") return <LastVisit shell={data} />;
  const page = data?.pages.find((p) => p.id === target);
  return <Navigate to={page ? pagePath(page) : "/overview"} replace />;
};
