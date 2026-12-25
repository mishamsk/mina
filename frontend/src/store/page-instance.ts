import { create } from "zustand";
import { devtools } from "zustand/middleware";

import type { PageRead } from "@/models/page-definition";

/** The page showing now: its page id plus the shell entity its address names. */
export interface PageInstance {
  /** The query input the entity is read from; undefined when the address path or the definition alone decides it. */
  readonly entityParam: string | undefined;
  /** Differs between any two pages, and between two entities on one page. */
  readonly key: string;
  readonly pageRead: PageRead;
}

interface PageInstanceState {
  readonly instance: PageInstance | undefined;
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

/**
 * Whether going from the showing page's address to another leaves its instance: the path differs, or the query input its
 * entity is read from holds another value.
 */
export const leavesPageInstance = (
  current: Address,
  next: Address,
): boolean => {
  if (current.pathname !== next.pathname) return true;
  const param = getPageInstance()?.entityParam;
  return (
    param !== undefined &&
    new URLSearchParams(current.search).get(param) !==
      new URLSearchParams(next.search).get(param)
  );
};
