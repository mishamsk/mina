import { type ReactNode, useContext } from "react";
import { createPortal } from "react-dom";

import { PageHeaderSlotsContext } from "@/features/app-shell";
import { PrimaryWidgetContext } from "@/features/widget-url";

export const ReferenceWidgetFrame = ({
  action,
  children,
  title,
  toolbar,
  widgetId,
}: {
  readonly action: ReactNode;
  readonly children: ReactNode;
  readonly title: string;
  readonly toolbar: ReactNode;
  readonly widgetId: string;
}) => {
  const slots = useContext(PageHeaderSlotsContext);
  const primary = useContext(PrimaryWidgetContext);
  if (slots && widgetId === primary) {
    return (
      <>
        {slots.actions && createPortal(action, slots.actions)}
        {slots.toolbar && createPortal(toolbar, slots.toolbar)}
        {children}
      </>
    );
  }
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 className="font-heading">{title}</h2>
        {toolbar}
        {action}
      </div>
      {children}
    </div>
  );
};
