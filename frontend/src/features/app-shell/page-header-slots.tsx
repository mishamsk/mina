import { createContext, type ReactNode, useContext } from "react";

/** Elements in a route's page header that a widget may portal its header actions and toolbar into. */
export interface PageHeaderSlots {
  readonly actions: HTMLElement | null;
  readonly toolbar: HTMLElement | null;
}

const PageHeaderSlotsContext = createContext<PageHeaderSlots>({
  actions: null,
  toolbar: null,
});

export const PageHeaderSlotsProvider = ({
  children,
  slots,
}: {
  readonly children: ReactNode;
  readonly slots: PageHeaderSlots;
}) => <PageHeaderSlotsContext value={slots}>{children}</PageHeaderSlotsContext>;

/** The enclosing route's header slots; both are null outside a route that provides them. */
export const usePageHeaderSlots = (): PageHeaderSlots =>
  useContext(PageHeaderSlotsContext);
