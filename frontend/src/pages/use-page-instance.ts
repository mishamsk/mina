import { useLayoutEffect } from "react";

import type { PageRead, ResolvedScope } from "@/models/page-definition";
import { clearPageInstance, pageReadKey, setPageInstance } from "@/store";

/**
 * Publishes the route's page instance while it shows and returns its key. `entity` is the shell entity the address
 * names, and `entityParam` the query input it is read from, given even while the address lacks it.
 */
export const usePageInstance = (
  pageId: string,
  {
    entity,
    entityParam,
    view,
  }: {
    readonly entity?: ResolvedScope;
    readonly entityParam?: string;
    readonly view?: PageRead["view"];
  } = {},
): string => {
  const id = pageReadKey({ page_id: pageId, view });
  const key = entity
    ? `${id}/${entity.entity_kind}/${entity.scope_kind === "leaf" ? entity.id : entity.path}`
    : id;
  useLayoutEffect(() => {
    const instance = { entityParam, key, pageRead: { page_id: pageId, view } };
    setPageInstance(instance);
    return () => clearPageInstance(instance);
  }, [entityParam, key, pageId, view]);
  return key;
};
