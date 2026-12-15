import { type ReactNode, useContext } from "react";
import { createPortal } from "react-dom";

import { PageHeaderSlotsContext } from "@/features/app-shell";
import { PrimaryWidgetContext } from "@/features/widget-url";

export const ReferenceListFrame = ({
  actions,
  title,
  toolbar,
  widgetId,
  children,
}: {
  readonly actions: ReactNode;
  readonly title: string;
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
      <h2 className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase">
        {title}
      </h2>
      <div className="flex flex-wrap items-end justify-between gap-3">
        {toolbar}
        {actions}
      </div>
      {children}
    </div>
  );
};
