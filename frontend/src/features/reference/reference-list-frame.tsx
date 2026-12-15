import { type ReactNode, useContext } from "react";
import { createPortal } from "react-dom";

import { PageHeaderSlotsContext } from "@/features/app-shell";
import { PrimaryWidgetContext } from "@/features/widget-url";

export const ReferenceListFrame = ({
  actions,
  toolbar,
  widgetId,
  children,
}: {
  readonly actions: ReactNode;
  readonly toolbar: ReactNode;
  readonly widgetId: string;
  readonly children: ReactNode;
}) => {
  const slots = useContext(PageHeaderSlotsContext);
  const primary = useContext(PrimaryWidgetContext);
  if (slots && primary === widgetId) {
    return (
      <>
        {slots.actions && createPortal(actions, slots.actions)}
        {slots.toolbar && createPortal(toolbar, slots.toolbar)}
        {children}
      </>
    );
  }
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        {toolbar}
        {actions}
      </div>
      {children}
    </div>
  );
};
