import { createContext } from "react";

/** Elements in a page header that the page's primary widget may portal its header actions and toolbar into; each is null until mounted. */
export interface PageHeaderSlots {
  readonly actions: HTMLElement | null;
  readonly toolbar: HTMLElement | null;
}

/** Undefined for every widget but a primary whose page offers header slots. */
export const PageHeaderSlotsContext = createContext<
  PageHeaderSlots | undefined
>(undefined);

/**
 * The page title element a header widget bound to the shell may fill with its entity's identity, null until mounted.
 * Undefined unless the route asks for an entity title.
 */
export const PageTitleSlotContext = createContext<
  HTMLElement | null | undefined
>(undefined);
