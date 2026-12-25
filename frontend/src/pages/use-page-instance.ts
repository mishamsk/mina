import { useLayoutEffect } from "react";

import type { ResolvedScope } from "@/models/page-definition";
import { clearPageInstance, setPageInstance } from "@/store";

/**
 * Publishes the route's page instance while it shows and returns its key. `entity` is the shell entity the address
 * names, and `entityParam` the query input it is read from, given even while the address lacks it.
 */
export const usePageInstance = (
  pageId: string,
  {
    entity,
    entityParam,
  }: {
    readonly entity?: ResolvedScope;
    readonly entityParam?: string;
  } = {},
): string => {
  const key = entity
    ? `${pageId}/${entity.entity_kind}/${entity.scope_kind === "leaf" ? entity.id : entity.path}`
    : pageId;
  useLayoutEffect(() => {
    const instance = { entityParam, key, pageId };
    setPageInstance(instance);
    return () => clearPageInstance(instance);
  }, [entityParam, key, pageId]);
  return key;
};
