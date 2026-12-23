import { type ReactNode, useContext } from "react";
import { createPortal } from "react-dom";

import { MobileTableControls } from "@/components/mobile-table-controls";

import { PageHeaderSlotsContext } from "./page-header-slots";

/** Whether this widget's actions and toolbar render in the page header rather than in its own block. */
export const useControlsInHeader = (): boolean =>
  useContext(PageHeaderSlotsContext) !== undefined;

/** A widget's header actions: in the page header when it is offered the slots, otherwise in place. */
export const WidgetActions = ({
  children,
}: {
  readonly children: ReactNode;
}) => {
  const slots = useContext(PageHeaderSlotsContext);
  if (!slots) return children;
  // A slot still null waits for its first commit.
  return slots.actions ? createPortal(children, slots.actions) : null;
};

/**
 * A widget's toolbar: in the page header when it is offered the slots, otherwise in place. Either way it joins compact
 * Controls unless its widget's controls stay in place.
 */
export const WidgetToolbar = ({
  children,
}: {
  readonly children: ReactNode;
}) => {
  const slots = useContext(PageHeaderSlotsContext);
  const toolbar = <MobileTableControls>{children}</MobileTableControls>;
  if (!slots) return toolbar;
  return slots.toolbar ? createPortal(toolbar, slots.toolbar) : null;
};
