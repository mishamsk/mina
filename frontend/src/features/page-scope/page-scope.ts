import { createContext, useContext } from "react";
import { useSearchParams } from "react-router";

import type {
  PageScope,
  PageScopeEntityKind,
  PageUrlScope,
  PageWidgetScope,
} from "@/api";
import type { ResolvedScope } from "@/models/page-definition";

/** A URL input the page address lacks or holds in an invalid form; the widget that needs it renders only a notice. */
export interface MissingScope {
  readonly missing: true;
  readonly entity_kind: PageScopeEntityKind;
  readonly scope_kind: PageUrlScope["scope_kind"];
  /** The standard query key the input reads. */
  readonly key: string;
}

/** The page's declared shell scope, supplied by the widget host to the widgets it renders. */
export const ShellScopeContext = createContext<PageScope | undefined>(
  undefined,
);

/**
 * True on routes whose page address supplies URL inputs through standard query keys, Overview and custom pages.
 * Detail routes supply their entity through their own context instead.
 */
export const UrlInputsContext = createContext(false);

/** Every standard query key a URL input may read: leaf IDs by entity kind, then the shared group path key. */
export const scopeUrlKeys: readonly string[] = [
  "account",
  "category",
  "tag",
  "member",
  "prefix",
] satisfies readonly (PageScopeEntityKind | "prefix")[];

/** The standard query key a URL input reads: the entity kind for a leaf ID, `prefix` for a group path. */
export const scopeUrlKey = (
  scope: Pick<PageUrlScope, "entity_kind" | "scope_kind">,
): string => (scope.scope_kind === "group" ? "prefix" : scope.entity_kind);

const readUrlInput = (
  scope: PageUrlScope,
  params: URLSearchParams,
): MissingScope | ResolvedScope => {
  const { entity_kind, scope_kind } = scope;
  const key = scopeUrlKey(scope);
  const value = params.get(key) ?? "";
  if (scope_kind === "leaf" && /^[1-9]\d*$/.test(value)) {
    const id = Number(value);
    if (Number.isSafeInteger(id)) return { entity_kind, scope_kind, id };
  }
  if (
    scope_kind === "group" &&
    entity_kind !== "member" &&
    value !== "" &&
    value.split(":").every((part) => part !== "" && part.trim() === part)
  ) {
    return { entity_kind, scope_kind, path: value };
  }
  return { missing: true, entity_kind, scope_kind, key };
};

export const isMissingScope = (
  scope: MissingScope | ResolvedScope | undefined,
): scope is MissingScope => scope !== undefined && "missing" in scope;

/**
 * The entity a binding names: its own fixed scope or URL input, or the shell scope it inherits. URL inputs resolve only
 * when `urlInputs` is given. A binding that resolves to no entity here, such as a detail route's shell, returns
 * undefined, and a missing URL input returns a {@link MissingScope}; either way the widget must not widen to its
 * default.
 */
export const boundScope = (
  binding: PageWidgetScope | undefined,
  shell: PageScope | undefined,
  urlInputs?: URLSearchParams,
): MissingScope | ResolvedScope | undefined => {
  const scope = binding?.source === "shell" ? shell : binding;
  if (scope?.source === "fixed") return scope;
  if (scope?.source === "url" && urlInputs)
    return readUrlInput(scope, urlInputs);
  return undefined;
};

/** {@link boundScope} against the hosting page's shell scope and, where the route supplies them, its URL inputs. */
export const useBoundScope = (
  binding: PageWidgetScope | undefined,
): MissingScope | ResolvedScope | undefined => {
  const shell = useContext(ShellScopeContext);
  const urlInputs = useContext(UrlInputsContext);
  const [params] = useSearchParams();
  return boundScope(binding, shell, urlInputs ? params : undefined);
};
