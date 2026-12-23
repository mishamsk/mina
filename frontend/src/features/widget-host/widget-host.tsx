import { WarningDiamond } from "pixelarticons/react";
import { type ComponentType, useContext, useMemo } from "react";

import type { PageNotice, PageScope } from "@/api";
import { InPlaceTableControlsContext } from "@/components/mobile-table-controls";
import {
  type PageHeaderSlots,
  PageHeaderSlotsContext,
  PageTitleSlotContext,
} from "@/features/app-shell";
import { WidgetIdContext } from "@/features/overlay-focus";
import { ShellScopeContext } from "@/features/page-scope";
import { WidgetSwitchesContext } from "@/features/widget-frame";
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

/** What the page offers its widgets: header slots for the primary, the title slot for shell-bound widgets. */
interface HostSlots {
  readonly header: PageHeaderSlots | undefined;
  readonly primary: string | undefined;
  readonly title: HTMLElement | null | undefined;
}

/**
 * A `fill` widget shares the leftover height of a roomy screen-height page with every other one and reserves the
 * minimum its table keeps; compact shells use document flow. Other widgets keep their natural height.
 */
const fillClassName =
  "flex min-w-0 flex-col gap-6 roomy-shell:min-h-0 roomy-shell:flex-1 roomy-shell:[--list-min-height:12rem]";
const naturalClassName = "flex min-w-0 shrink-0 flex-col gap-6";

/**
 * Only the primary gets the header slots and live compact Controls; every other widget keeps its controls in place.
 * Every widget sits in one wrapper that names it for overlay focus return, so a warning appearing or clearing never
 * remounts it, and receives its heading and add button switches.
 */
const HostedWidget = ({
  notices,
  pageId,
  shared = false,
  slots,
  widget,
}: {
  readonly shared?: boolean;
  readonly notices: readonly PageNotice[] | undefined;
  readonly pageId: string;
  readonly slots: HostSlots;
  readonly widget: PageWidget;
}) => {
  const Widget = widgetRegistry[widget.kind] as ComponentType<
    WidgetProps<PageWidget["config"]>
  >;
  const primary = widget.id === slots.primary;
  const showAdd = widget.show_add ?? true;
  const showHeader = widget.show_header ?? true;
  const switches = useMemo(
    () => ({ showAdd, showHeader }),
    [showAdd, showHeader],
  );
  const rendered = (
    <PageHeaderSlotsContext value={primary ? slots.header : undefined}>
      <PageTitleSlotContext
        value={widget.scope?.source === "shell" ? slots.title : undefined}
      >
        <InPlaceTableControlsContext value={!primary}>
          <WidgetSwitchesContext value={switches}>
            <Widget
              config={widget.config}
              pageId={pageId}
              scope={widget.scope}
              widgetId={widget.id}
            />
          </WidgetSwitchesContext>
        </InPlaceTableControlsContext>
      </PageTitleSlotContext>
    </PageHeaderSlotsContext>
  );
  const widgetNotices =
    notices?.filter((notice) => notice.widget_id === widget.id) ?? [];
  return (
    <div
      className={
        shared
          ? "flex min-w-0 flex-col gap-3"
          : widget.fill
            ? fillClassName
            : naturalClassName
      }
      data-testid={widgetNotices.length > 0 ? "widget-with-notices" : undefined}
      data-widget-id={widget.id}
      data-widget-primary={primary ? "" : undefined}
    >
      {widgetNotices.length > 0 ? (
        <WidgetNotices notices={widgetNotices} />
      ) : null}
      <WidgetIdContext value={widget.id}>{rendered}</WidgetIdContext>
    </div>
  );
};

const WidgetRows = ({
  definition,
  notices,
  slots,
}: {
  readonly definition: PageDefinition;
  readonly notices: readonly PageNotice[] | undefined;
  readonly slots: HostSlots;
}) =>
  widgetRows(definition.widgets).map((row) => {
    const [first] = row;
    if (row.length === 1 && first && (first.width ?? "full") === "full") {
      return (
        <HostedWidget
          key={first.id}
          notices={notices}
          pageId={definition.id}
          slots={slots}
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
              slots={slots}
              widget={widget}
            />
          </div>
        ))}
      </div>
    );
  });

/** Whether a definition holds a `fill` widget, so its page takes the roomy screen-height frame. */
export const fillsScreen = (definition: PageDefinition): boolean =>
  definition.widgets.some((widget) => widget.fill === true);

/**
 * Renders a page definition's widgets in order, laid out from their width hints, with each widget's reference notices
 * above it. Tells them which widget is primary and what the shell scope is: the route's effective scope when given,
 * otherwise the declared one.
 */
export const WidgetHost = ({
  definition,
  notices,
  shellScope,
}: {
  readonly definition: PageDefinition;
  readonly notices?: readonly PageNotice[];
  readonly shellScope?: PageScope;
}) => {
  const slots = {
    header: useContext(PageHeaderSlotsContext),
    primary: definition.primary_widget,
    title: useContext(PageTitleSlotContext),
  };
  return (
    <PrimaryWidgetContext value={definition.primary_widget}>
      <ShellScopeContext value={shellScope ?? definition.scope}>
        <WidgetRows definition={definition} notices={notices} slots={slots} />
      </ShellScopeContext>
    </PrimaryWidgetContext>
  );
};
