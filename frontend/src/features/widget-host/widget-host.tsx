import { WarningDiamond } from "pixelarticons/react";
import { type ComponentType, type CSSProperties, useContext } from "react";

import type {
  GroupWidgetConfig,
  PageDefinition,
  PageNotice,
  PageRecord,
  PageScope,
  PageWidget,
} from "@/api";
import { WidgetIdContext } from "@/features/overlay-focus";
import { ShellScopeContext } from "@/features/page-scope";
import { WidgetReadsContext } from "@/features/period-control";
import {
  ControlsTargetContext,
  ControlsTargetsContext,
  NamesControlsContext,
  PageCommandsContext,
  useControlsTargets,
  WidgetSwitchesContext,
} from "@/features/widget-frame";
import { PrimaryWidgetContext } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { PageRead, WidgetProps } from "@/models/page-definition";

import { widgetPlacement, widgetRegistry } from "./widget-registry";

type FieldOf<TWidget> = TWidget extends unknown ? keyof TWidget : never;
type FieldValue<TWidget, TField> = TWidget extends unknown
  ? TField extends keyof TWidget
    ? TWidget[TField]
    : never
  : never;

/** A widget read without knowing its kind: a field its kind does not take is undefined. */
type HostWidget = Pick<PageWidget, keyof PageWidget> & {
  readonly [TField in FieldOf<PageWidget>]?: FieldValue<PageWidget, TField>;
};

const isFull = ({ width = "full" }: HostWidget) => width === "full";

/** Splits widgets into rows: a `full` widget alone, adjacent other widgets together. */
const widgetRows = (
  widgets: readonly HostWidget[],
): readonly (readonly HostWidget[])[] => {
  const rows: HostWidget[][] = [];
  let sharedRow: HostWidget[] | undefined;
  for (const widget of widgets) {
    if (isFull(widget)) {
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
  widget,
}: {
  readonly notices: readonly PageNotice[];
  readonly widget?: HostWidget;
}) => {
  const commands = useContext(PageCommandsContext)?.commands;
  const name = widget && (commands?.get(widget.id)?.name ?? widget.title);
  const subject = !widget ? "This page" : name ? `“${name}”` : "This widget";
  return (
    // A capped, scrollable list leaves room for the widget below on fixed-height pages.
    <ul
      className="flex max-h-32 shrink-0 flex-col gap-1 overflow-y-auto border-2 border-[var(--border-ink)] bg-[var(--card)] p-3 text-sm sm:max-md:max-h-16"
      aria-label="Saved configuration warnings"
      data-testid="widget-notices"
      tabIndex={0}
    >
      {[...new Set(notices.map(({ reference }) => reference))].map(
        (reference) => (
          <li key={reference} className="flex gap-2">
            <WarningDiamond
              className="mt-0.5 size-4 shrink-0"
              aria-hidden="true"
            />
            <span className="min-w-0 wrap-anywhere whitespace-pre-wrap">
              {subject} refers to {reference}
            </span>
          </li>
        ),
      )}
    </ul>
  );
};

/**
 * What every hosted widget learns from its page: the primary, the elements of the page's controls widgets, what its
 * groups hold and whether the household wrote the definition.
 */
interface HostPage {
  readonly controls: ReadonlyMap<string, HTMLElement>;
  /** The widgets each group holds, in the page's order. */
  readonly groups: ReadonlyMap<string | undefined, readonly HostWidget[]>;
  readonly primary: string | undefined;
  readonly stored: boolean;
}

/**
 * A `fill` widget shares the leftover height of a roomy screen-height page with every other one and never shrinks
 * below what its content reserves, `--list-min-height` for its table beyond its heading and notices; compact shells
 * use document flow. Other widgets keep their natural height.
 */
const fillClassName =
  "flex min-w-0 flex-col gap-6 roomy-shell:flex-1 roomy-shell:[--list-min-height:12rem] paper:[--list-min-height:0px]";
const naturalClassName = "flex min-w-0 shrink-0 flex-col gap-6";
/**
 * On paper a row keeps to one sheet, and a taller one breaks between its lines. Its margin sits below it, so none opens
 * the next sheet.
 */
const paperRowClassName = "paper:mb-2.5 paper:break-inside-avoid";

/**
 * Every widget sits in one wrapper that names it for overlay focus return, so a warning appearing or clearing never
 * remounts it, and receives its title, heading and add button switches and the element of the controls widget it names.
 */
const HostedWidget = ({
  notices,
  pageRead,
  page,
  shared = false,
  widget,
}: {
  readonly shared?: boolean;
  readonly notices: readonly PageNotice[] | undefined;
  readonly page: HostPage;
  readonly pageRead: PageRead;
  readonly widget: HostWidget;
}) => {
  const Widget = widgetRegistry[widget.kind].render as ComponentType<
    WidgetProps<PageWidget["config"]>
  >;
  const primary = widget.id === page.primary;
  const rendered = (
    <ControlsTargetContext
      value={
        widget.controls === undefined
          ? undefined
          : page.controls.get(widget.controls)
      }
    >
      <WidgetSwitchesContext
        value={{
          grouped: widget.group !== undefined,
          showAdd: widget.show_add ?? true,
          showHeader: widget.show_header ?? true,
          title: widget.title,
          verbatimTitle: page.stored,
        }}
      >
        <WidgetReadsContext value={widget.reads}>
          <Widget
            config={widget.config}
            pageRead={pageRead}
            scope={widget.scope}
            widgetId={widget.id}
          >
            {widget.kind === "group" ? (
              <GroupRows
                group={widget}
                notices={notices}
                page={page}
                pageRead={pageRead}
              />
            ) : undefined}
          </Widget>
        </WidgetReadsContext>
      </WidgetSwitchesContext>
    </ControlsTargetContext>
  );
  const widgetNotices =
    notices?.filter((notice) => notice.widget_id === widget.id) ?? [];
  return (
    <div
      className={cn(
        shared
          ? "flex min-w-0 grow flex-col gap-3"
          : [
              widget.fill ? fillClassName : naturalClassName,
              paperRowClassName,
              widgetPlacement[widget.kind],
            ],
      )}
      data-testid={widgetNotices.length > 0 ? "widget-with-notices" : undefined}
      data-widget-fill={widget.fill ? "" : undefined}
      data-widget-id={widget.id}
      data-widget-primary={primary ? "" : undefined}
    >
      {widgetNotices.length > 0 ? (
        <WidgetNotices notices={widgetNotices} widget={widget} />
      ) : null}
      <WidgetIdContext value={widget.id}>
        <NamesControlsContext value={widget.controls !== undefined}>
          {rendered}
        </NamesControlsContext>
      </WidgetIdContext>
    </div>
  );
};

// The card stacks sooner than 32rem when its columns could not each get 11rem.
const splitClassNames = [
  "@lg:grid-cols-(--split)",
  "@min-[35rem]:grid-cols-(--split)",
  "@min-[47rem]:grid-cols-(--split)",
];

/**
 * The rows inside a group's card, with a rule between them. Narrow and wide widgets share one 2:3 from 32rem of card
 * width, or fill the columns of the group's split in order.
 */
const GroupRows = ({
  group,
  notices,
  page,
  pageRead,
}: {
  readonly group: HostWidget;
  readonly notices: readonly PageNotice[] | undefined;
  readonly page: HostPage;
  readonly pageRead: PageRead;
}) => {
  const { split } = group.config as GroupWidgetConfig;
  return widgetRows(page.groups.get(group.id) ?? []).map((row) => {
    const shares = split && row[0] && !isFull(row[0]) ? split : undefined;
    return (
      <div
        key={row.map(({ id }) => id).join(" ")}
        className={cn(
          "paper:gap-3.5 paper:not-first:mt-2 paper:not-first:pt-2 gap-4 not-first:mt-4 not-first:border-t not-first:border-[var(--hairline)] not-first:pt-4",
          shares
            ? ["grid", splitClassNames[shares.length - 2]]
            : "flex flex-col @lg:flex-row @lg:flex-wrap",
        )}
        style={
          {
            "--split": shares
              ?.map((share) => `minmax(11rem, ${share}fr)`)
              .join(" "),
          } as CSSProperties
        }
      >
        {row.map((widget) => (
          <div
            key={widget.id}
            className={cn(
              "paper:break-inside-avoid flex min-w-0 flex-col",
              !shares &&
                (isFull(widget)
                  ? "@lg:w-full"
                  : widget.width === "narrow"
                    ? "@lg:min-w-44 @lg:flex-[2_1_0]"
                    : "@lg:min-w-44 @lg:flex-[3_1_0]"),
            )}
          >
            <HostedWidget
              notices={notices}
              page={page}
              pageRead={pageRead}
              shared
              widget={widget}
            />
          </div>
        ))}
      </div>
    );
  });
};

const WidgetRows = ({
  notices,
  page,
  pageRead,
  widgets,
}: {
  readonly notices: readonly PageNotice[] | undefined;
  readonly page: HostPage;
  readonly pageRead: PageRead;
  readonly widgets: readonly HostWidget[];
}) =>
  widgetRows(widgets).map((row) => {
    const [first] = row;
    if (first && isFull(first)) {
      return (
        <HostedWidget
          key={first.id}
          notices={notices}
          page={page}
          pageRead={pageRead}
          widget={first}
        />
      );
    }
    return (
      <div
        key={row.map((widget) => widget.id).join(" ")}
        className={cn(
          "paper:flex-row paper:flex-wrap paper:gap-3.5 flex flex-col gap-6 xl:flex-row xl:flex-wrap",
          paperRowClassName,
        )}
      >
        {row.map((widget) => (
          <div
            key={widget.id}
            className={cn(
              "paper:break-inside-avoid flex min-w-0 flex-col",
              widget.width === "narrow"
                ? "paper:flex-[2_1_16rem] xl:flex-[2_1_18rem]"
                : "paper:flex-[3_1_24rem] xl:flex-[3_1_27rem]",
              widgetPlacement[widget.kind],
            )}
          >
            <HostedWidget
              notices={notices}
              page={page}
              pageRead={pageRead}
              shared
              widget={widget}
            />
          </div>
        ))}
      </div>
    );
  });

/** Whether a definition holds widgets for the header band's toolbar row. */
export const hasHeaderArea = (definition: PageDefinition): boolean =>
  definition.widgets.some((widget: HostWidget) => widget.area === "header");

/** Whether a definition holds a `fill` widget, so its page takes the roomy screen-height frame. */
export const fillsScreen = (definition: PageDefinition): boolean =>
  definition.widgets.some((widget: HostWidget) => widget.fill === true);

/**
 * Renders a page definition's widgets in order, laid out from their width hints, with each widget's reference notices
 * above it. Tells them which widget is primary and what the page's effective shell scope is.
 */
export const WidgetHost = ({
  area,
  pageRead,
  definition,
  notices,
  shellScope,
  source,
}: {
  /** `header` hosts only the widgets the header band holds; omitted, every other widget. */
  readonly area?: "header";
  readonly pageRead: PageRead;
  readonly definition: PageDefinition;
  readonly notices?: readonly PageNotice[];
  /** The page's effective shell scope; none when the page declares none. */
  readonly shellScope?: PageScope;
  readonly source: PageRecord["source"];
}) => {
  const pageNotice = notices?.find((notice) => notice.field === "scope");
  const widgetNotices = notices?.filter((notice) => notice.field !== "scope");
  const ownRegistry = useControlsTargets();
  // A page that hosts its header band separately shares one registry across both hosts.
  const registry = useContext(ControlsTargetsContext) ?? ownRegistry;
  const page = {
    controls: registry.targets,
    groups: Map.groupBy(
      definition.widgets,
      (widget: HostWidget) => widget.group,
    ),
    primary: definition.primary_widget,
    stored: source !== "default",
  };
  return (
    <ControlsTargetsContext value={registry}>
      <PrimaryWidgetContext value={definition.primary_widget}>
        <ShellScopeContext value={shellScope}>
          {!area && pageNotice ? (
            <WidgetNotices notices={[pageNotice]} />
          ) : null}
          <WidgetRows
            notices={widgetNotices}
            page={page}
            pageRead={pageRead}
            widgets={definition.widgets.filter(
              (widget: HostWidget) =>
                widget.area === area && widget.group === undefined,
            )}
          />
        </ShellScopeContext>
      </PrimaryWidgetContext>
    </ControlsTargetsContext>
  );
};
