import type { ReactNode } from "react";

import {
  useControlsInHeader,
  WidgetActions,
  WidgetToolbar,
} from "@/features/app-shell";

/** A reference list widget's frame: its action and toolbar go to the page header when offered, otherwise beside its own heading. */
export const ReferenceWidgetFrame = ({
  action,
  children,
  title,
  toolbar,
}: {
  readonly action: ReactNode;
  readonly children: ReactNode;
  readonly title: string;
  readonly toolbar: ReactNode;
}) =>
  useControlsInHeader() ? (
    <>
      <WidgetActions>{action}</WidgetActions>
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      {children}
    </>
  ) : (
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 className="font-heading">{title}</h2>
        <WidgetToolbar>{toolbar}</WidgetToolbar>
        {action}
      </div>
      {children}
    </div>
  );
