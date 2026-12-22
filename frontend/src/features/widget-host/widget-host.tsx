import { WarningDiamond } from "pixelarticons/react";
import type { ComponentType } from "react";

import type { PageNotice } from "@/api";
import { ShellScopeContext } from "@/features/page-scope";
import { PrimaryWidgetContext } from "@/features/widget-url";
import type {
  PageDefinition,
  PageWidget,
  WidgetProps,
} from "@/models/page-definition";

import { widgetRegistry } from "./widget-registry";

/** Splits widgets into rows: a `full` widget alone, adjacent other widgets together. */
const widgetRows = (
  widgets: readonly PageWidget[],
): readonly (readonly PageWidget[])[] => {
  const rows: PageWidget[][] = [];
  let sharedRow: PageWidget[] | undefined;
  for (const widget of widgets) {
    if ((widget.width ?? "full") === "full") {
      rows.push([widget]);
      sharedRow = undefined;
    } else if (sharedRow) {
      sharedRow.push(widget);
    } else {
      sharedRow = [widget];
      rows.push(sharedRow);
    }
  }
  return rows;
};

/** Saved references that no longer resolve, above the widget's usual result or error. */
export const WidgetNotices = ({
  notices,
}: {
  readonly notices: readonly PageNotice[];
}) => (
  // A capped, scrollable list leaves room for the widget below on fixed-height pages.
  <ul
    className="flex max-h-32 shrink-0 flex-col gap-1 overflow-y-auto border-2 border-[var(--border-ink)] bg-[var(--card)] p-3 text-sm sm:max-md:max-h-16"
    aria-label="Saved configuration warnings"
    data-testid="widget-notices"
    tabIndex={0}
  >
    {notices.map((notice) => (
      <li key={`${notice.field}:${notice.message}`} className="flex gap-2">
        <WarningDiamond className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        <span className="min-w-0 wrap-anywhere">
          Saved configuration <code className="font-mono">{notice.field}</code>:{" "}
          <span className="whitespace-pre-wrap">{notice.message}</span>
        </span>
      </li>
    ))}
  </ul>
);

/**
 * On a page with notices the widget always sits in the notices wrapper, so a warning appearing or clearing never
 * remounts it. A full-width wrapper leaves layout to the page, so fixed-height pages still size their table.
 */
const HostedWidget = ({
  notices,
  pageId,
  shared = false,
  widget,
}: {
  readonly shared?: boolean;
  readonly notices: readonly PageNotice[] | undefined;
  readonly pageId: string;
  readonly widget: PageWidget;
}) => {
  const Widget = widgetRegistry[widget.kind] as ComponentType<
    WidgetProps<PageWidget["config"]>
  >;
  const rendered = (
    <Widget
      config={widget.config}
      pageId={pageId}
      scope={widget.scope}
      widgetId={widget.id}
    />
  );
  if (!notices) return rendered;
  const widgetNotices = notices.filter(
    (notice) => notice.widget_id === widget.id,
  );
  return (
    <div
      className={shared ? "flex min-w-0 flex-col gap-3" : "contents"}
      data-testid={widgetNotices.length > 0 ? "widget-with-notices" : undefined}
    >
      {widgetNotices.length > 0 ? (
        <WidgetNotices notices={widgetNotices} />
      ) : null}
      {rendered}
    </div>
  );
};

const WidgetRows = ({
  definition,
  notices,
}: {
  readonly definition: PageDefinition;
  readonly notices: readonly PageNotice[] | undefined;
}) =>
  widgetRows(definition.widgets).map((row) => {
    const [first] = row;
    if (row.length === 1 && first && (first.width ?? "full") === "full") {
      return (
        <HostedWidget
          key={first.id}
          notices={notices}
          pageId={definition.id}
          widget={first}
        />
      );
    }
    return (
      <div
        key={row.map((widget) => widget.id).join(" ")}
        className="flex flex-col gap-6 xl:flex-row xl:flex-wrap"
      >
        {row.map((widget) => (
          <div
            key={widget.id}
            className={
              widget.width === "narrow"
                ? "min-w-0 xl:flex-[2_1_18rem]"
                : "min-w-0 xl:flex-[3_1_27rem]"
            }
          >
            <HostedWidget
              notices={notices}
              pageId={definition.id}
              shared
              widget={widget}
            />
          </div>
        ))}
      </div>
    );
  });

/** Renders a page definition's widgets in order, laid out from their width hints, with each widget's reference notices above it, and tells them which widget is primary and what the shell scope is. */
export const WidgetHost = ({
  definition,
  notices,
}: {
  readonly definition: PageDefinition;
  readonly notices?: readonly PageNotice[];
}) => (
  <PrimaryWidgetContext value={definition.primary_widget}>
    <ShellScopeContext value={definition.scope}>
      <WidgetRows definition={definition} notices={notices} />
    </ShellScopeContext>
  </PrimaryWidgetContext>
);
