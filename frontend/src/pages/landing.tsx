import { useLayoutEffect, useState } from "react";
import { Navigate, useLocation, useMatches } from "react-router";

import type { ShellResponse } from "@/api";
import { accountListParamNames, registerParamNames } from "@/features/accounts";
import { pagePath, useShell } from "@/features/app-shell";
import { transactionListParamNames } from "@/features/ledger";
import { scopeUrlKeys } from "@/features/page-scope";
import {
  categoryParamNames,
  referenceParamNames,
  searchParamNames,
} from "@/features/reference";
import { readVisit, type Visit, writeVisit } from "@/services/indexeddb";

const routeKeys = (route: string, scope?: string): readonly string[] => {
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
/** A route's list keys and every URL input key; a group route stores its prefix once, as its scope. */
const listKeys = (route: string, scope?: string): readonly string[] => [
  ...routeKeys(route, scope),
  ...scopeUrlKeys.filter((key) => scope !== "group" || key !== "prefix"),
];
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
  const { search } = useLocation();
  const match = useMatches().at(-1);
  useLayoutEffect(() => {
    if (!match || "*" in match.params) return;
    const [, section, segment] = match.pathname.split("/");
    const route = section?.toLowerCase();
    if (!route) return;
    const id = Object.values(match.params)[0];
    const scope =
      id === undefined
        ? segment?.toLowerCase() || undefined
        : scopes.includes(route)
          ? String(Number(id))
          : id;
    const params = new URLSearchParams(search);
    const prefix = scope === "group" ? params.get("prefix")?.trim() : undefined;
    if (!validScope(route, scope, prefix)) return;
    const visit = {
      route,
      scope,
      prefix,
      params: selected(params, route, scope),
    };
    void writeVisit(visit);
    const restored = (event: PageTransitionEvent) => {
      if (event.persisted) void writeVisit(visit);
    };
    window.addEventListener("pageshow", restored);
    return () => window.removeEventListener("pageshow", restored);
  }, [match, search]);
  return null;
};

const restore = (visit: Visit | undefined, shell: ShellResponse) => {
  if (!visit) return "/overview";
  const { route, scope, prefix, params } = visit;
  if (!validScope(route, scope, prefix) || !Array.isArray(params))
    return "/overview";
  const query = new URLSearchParams(
    selected(new URLSearchParams(params), route, scope),
  );
  if (route === "pages") {
    const page = shell.pages.find(
      (p) => p.source === "custom" && p.id === scope,
    );
    if (!page) return "/overview";
    return query.size > 0
      ? `${pagePath(page)}?${query.toString()}`
      : pagePath(page);
  }

  // Match group links exactly so reselecting the command preserves history.
  const search = [
    scope === "group" && prefix ? "prefix=" + encodeURIComponent(prefix) : "",
    query.toString(),
  ]
    .filter(Boolean)
    .join("&");
  return (
    "/" + route + (scope ? "/" + scope : "") + (search ? "?" + search : "")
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
