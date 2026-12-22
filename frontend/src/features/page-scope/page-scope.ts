import { createContext, useContext } from "react";

import type {
  PageFixedGroupScope,
  PageFixedLeafScope,
  PageScope,
  PageWidgetScope,
} from "@/api";

/** One entity input a widget resolved: a leaf or member by ID, or a group by path. */
export type ResolvedScope = PageFixedGroupScope | PageFixedLeafScope;

/** The page's declared shell scope, supplied by the widget host to the widgets it renders. */
export const ShellScopeContext = createContext<PageScope | undefined>(
  undefined,
);

/**
 * The entity a binding names: its own fixed scope, or a fixed shell scope it inherits. A binding that resolves to no
 * entity here, such as a detail route's shell, returns undefined and its widget must not widen to its default.
 */
export const boundScope = (
  binding: PageWidgetScope | undefined,
  shell: PageScope | undefined,
): ResolvedScope | undefined => {
  const scope = binding?.source === "shell" ? shell : binding;
  return scope?.source === "fixed" ? scope : undefined;
};

/** {@link boundScope} against the shell scope of the hosting page. */
export const useBoundScope = (
  binding: PageWidgetScope | undefined,
): ResolvedScope | undefined =>
  boundScope(binding, useContext(ShellScopeContext));
