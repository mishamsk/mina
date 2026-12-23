import { createContext } from "react";

/** The page header's toolbar element that the page's primary widget may portal its toolbar into; null until mounted. */
export interface PageHeaderSlots {
  readonly toolbar: HTMLElement | null;
}

/** Undefined for every widget but a primary whose page offers the toolbar slot. */
export const PageHeaderSlotsContext = createContext<
  PageHeaderSlots | undefined
>(undefined);
