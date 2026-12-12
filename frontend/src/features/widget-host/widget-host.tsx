import type { ComponentType, CSSProperties } from "react";

import type {
  PageDefinition,
  PageWidget,
  WidgetProps,
  WidgetWidth,
} from "@/models/page-definition";

import { WidgetBoundary } from "./widget-boundary";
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

const RegisteredWidget = ({
  pageId,
  widget,
}: {
  readonly pageId: string;
  readonly widget: PageWidget;
}) => {
  if (!Object.hasOwn(widgetRegistry, widget.kind)) {
    throw new Error(`Unknown widget kind "${widget.kind}".`);
  }
  const Widget = widgetRegistry[widget.kind] as ComponentType<
    WidgetProps<PageWidget["config"]>
  >;
  return <Widget config={widget.config} pageId={pageId} widgetId={widget.id} />;
};

const HostedWidget = ({
  pageId,
  widget,
}: {
  readonly pageId: string;
  readonly widget: PageWidget;
}) => (
  <WidgetBoundary>
    <RegisteredWidget pageId={pageId} widget={widget} />
  </WidgetBoundary>
);

/** Renders a page definition's widgets in order, laid out from their width hints. */
export const WidgetHost = ({
  definition,
}: {
  readonly definition: PageDefinition;
}) =>
  widgetRows(definition.widgets).map((row) => {
    const [first] = row;
    if (row.length === 1 && first && (first.width ?? "full") === "full") {
      return (
        <HostedWidget key={first.id} pageId={definition.id} widget={first} />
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
            pageId={definition.id}
            widget={widget}
          />
        ))}
      </div>
    );
  });
