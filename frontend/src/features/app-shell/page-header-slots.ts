import { createContext } from "react";

/** Elements in a route's page header that the page's primary widget may portal its header actions and toolbar into; each is null until mounted. */
export interface PageHeaderSlots {
  readonly actions: HTMLElement | null;
  readonly toolbar: HTMLElement | null;
}

/** Undefined when the route offers no header slots. */
export const PageHeaderSlotsContext = createContext<
  PageHeaderSlots | undefined
>(undefined);
