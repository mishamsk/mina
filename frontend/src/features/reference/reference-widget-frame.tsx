import type { ReactNode } from "react";

import { WidgetActions, WidgetToolbar } from "@/features/app-shell";

/**
 * A management list widget's frame. As its page's primary it hands its action and toolbar to `WidgetActions` and
 * `WidgetToolbar`, and its body fills the page. Otherwise it is one block at its natural height: its own heading, then
 * its toolbar and action in one wrapping row, then its body.
 */
export const ReferenceWidgetFrame = ({
  action,
  children,
  primary,
  title,
  toolbar,
}: {
  readonly action: ReactNode;
  readonly children: ReactNode;
  readonly primary: boolean;
  readonly title: string;
  readonly toolbar: ReactNode;
}) =>
  primary ? (
    <>
      <WidgetActions>{action}</WidgetActions>
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      {children}
    </>
  ) : (
    <div className="flex min-w-0 flex-col gap-3">
      <h2 className="font-heading text-base font-bold text-[var(--frame-foreground)] uppercase">
        {title}
      </h2>
      <div className="flex flex-wrap items-end justify-between gap-3">
        <WidgetToolbar>{toolbar}</WidgetToolbar>
        {action}
      </div>
      {children}
    </div>
  );
