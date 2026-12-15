import { WarningDiamond } from "pixelarticons/react";
import type { ComponentType, CSSProperties } from "react";

import type { PageNotice } from "@/api";
import { PrimaryWidgetContext } from "@/features/widget-url";
import type {
  PageDefinition,
  PageWidget,
  WidgetProps,
  WidgetWidth,
} from "@/models/page-definition";

import { widgetRegistry } from "./widget-registry";

const rowShares: Readonly<Record<Exclude<WidgetWidth, "full">, number>> = {
  narrow: 2,
  wide: 3,
};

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
const WidgetNotices = ({
  notices,
}: {
  readonly notices: readonly PageNotice[];
}) => (
  <ul
    className="flex flex-col gap-1 border-2 border-[var(--border-ink)] bg-[var(--card)] p-3 text-sm"
    aria-label="Saved configuration warnings"
    data-testid="widget-notices"
  >
    {notices.map((notice) => (
      <li key={`${notice.field}:${notice.message}`} className="flex gap-2">
        <WarningDiamond className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        <span className="min-w-0 wrap-anywhere">
          Saved configuration <code className="font-mono">{notice.field}</code>:{" "}
          {notice.message}
        </span>
      </li>
    ))}
  </ul>
);

const HostedWidget = ({
  notices,
  pageId,
  widget,
}: {
  readonly notices: readonly PageNotice[];
  readonly pageId: string;
  readonly widget: PageWidget;
}) => {
  const Widget = widgetRegistry[widget.kind] as ComponentType<
    WidgetProps<PageWidget["config"]>
  >;
  const widgetNotices = notices.filter(
    (notice) => notice.widget_id === widget.id,
  );
  const rendered = (
    <Widget config={widget.config} pageId={pageId} widgetId={widget.id} />
  );
  return widgetNotices.length > 0 ? (
    <div
      className="flex min-w-0 flex-col gap-3"
      data-testid="widget-with-notices"
    >
      <WidgetNotices notices={widgetNotices} />
      {rendered}
    </div>
  ) : (
    rendered
  );
};

const WidgetRows = ({
  definition,
  notices,
}: {
  readonly definition: PageDefinition;
  readonly notices: readonly PageNotice[];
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
        className="grid gap-6 xl:grid-cols-[var(--widget-row-columns)]"
        style={
          {
            "--widget-row-columns": row
              .map(
                (widget) =>
                  `minmax(0,${rowShares[widget.width === "narrow" ? "narrow" : "wide"]}fr)`,
              )
              .join(" "),
          } as CSSProperties
        }
      >
        {row.map((widget) => (
          <HostedWidget
            key={widget.id}
            notices={notices}
            pageId={definition.id}
            widget={widget}
          />
        ))}
      </div>
    );
  });

/** Renders a page definition's widgets in order, laid out from their width hints, with each widget's reference notices above it, and tells them which widget is primary. */
export const WidgetHost = ({
  definition,
  notices = [],
}: {
  readonly definition: PageDefinition;
  readonly notices?: readonly PageNotice[];
}) => (
  <PrimaryWidgetContext value={definition.primary_widget}>
    <WidgetRows definition={definition} notices={notices} />
  </PrimaryWidgetContext>
);
