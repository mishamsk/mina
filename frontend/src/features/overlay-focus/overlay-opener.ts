import { focusWithoutTooltip } from "@/components/tooltip";
import { scrollRowIntoView } from "@/hooks/use-roving-rows";
import { getPageInstance } from "@/store";

import { primaryWidget, widgetIdFor } from "./shortcut-widget";

/** The widget and transaction an address names for the detail it opens. */
interface AddressedRow {
  readonly transactionId: number;
  readonly widgetId: string | undefined;
}

/** Where an overlay was opened from: the control plus the page, widget and row it sat in. */
export interface OverlayOpener {
  /** The control's accessible label, used to find the same control in a re-rendered row. */
  readonly control: string | undefined;
  readonly element: HTMLElement | undefined;
  /** The overlay outside every widget it sat in, such as transaction entry under keyboard help. */
  readonly overlay: HTMLElement | undefined;
  /** The page instance it opened on; closing on another one skips the control and its widget. */
  readonly pageKey: string | undefined;
  /** The row's position among its widget's rows at launch, or -1 outside a row. */
  readonly rowIndex: number;
  readonly rowKey: string | undefined;
  /** Names the row instead of `rowKey` for a detail opened from the address, whose row may not have loaded. */
  readonly transactionId: number | undefined;
  /** Undefined outside every widget, which leaves the page's primary one. */
  readonly widgetId: string | undefined;
}

interface RestoreOptions {
  /** Hands the opener to the overlay that the closing one opens through the address, as a palette result does. */
  readonly handOn?: boolean;
  /** The closing overlay; focus still inside it has not moved on. */
  readonly overlay?: Element | null;
}

const rowSelector = "[data-focus-row]";
const headingSelector = "main h1[tabindex='-1']";
export const overlaySelector =
  "[role='dialog'], [role='alertdialog'], [data-recurring-definition-editor]";
const busySelector =
  "[aria-busy='true'], [data-transaction-refresh-pending='true']";
// Focus on one of these, outside the closing overlay, was moved there on purpose.
const interactiveSelector =
  "a[href], button, input, select, summary, textarea, [contenteditable='true'], [tabindex]:not([tabindex='-1'])";

/** Ends the latest restore's watch over its widget. */
let stopFollowing: (() => void) | undefined;
/** The opener the latest closed overlay handed on, until the next capture or restore. */
let handedOn: OverlayOpener | undefined;

const isFocusable = (element: Element | null | undefined) =>
  element instanceof HTMLElement &&
  element.isConnected &&
  element.getClientRects().length > 0 &&
  !element.matches(":disabled") &&
  !element.closest("[inert]");

const widgetElement = (widgetId: string) =>
  document.querySelector<HTMLElement>(
    `[data-widget-id="${CSS.escape(widgetId)}"]`,
  );

const widgetRows = (widget: Element) =>
  Array.from(widget.querySelectorAll<HTMLElement>(rowSelector));

/**
 * Records the opener of an overlay that is opening now. Without a source the overlay belongs to the opener handed on to
 * it, else to the row its address names, else to the page's primary widget.
 */
export const captureOverlayOpener = (
  source: Element | null | undefined,
  addressed?: AddressedRow,
): OverlayOpener => {
  // A new overlay owns focus now, so an earlier close stops following its widget.
  stopFollowing?.();
  const handed = handedOn;
  handedOn = undefined;
  const element =
    source instanceof HTMLElement && source !== document.body
      ? source
      : undefined;
  if (!element && handed?.element) return handed;
  const row = element?.closest<HTMLElement>(rowSelector);
  // Controls inside a panel opened from a row, such as detail footer actions, belong to that row.
  const rowKey =
    row?.dataset.focusRow ??
    element?.closest<HTMLElement>("[data-focus-row-source]")?.dataset
      .focusRowSource;
  const widgetId = widgetIdFor(element) ?? addressed?.widgetId;
  const widget = widgetId ? widgetElement(widgetId) : null;
  const rows = widget ? widgetRows(widget) : [];
  return {
    control:
      element && element !== row
        ? (element.getAttribute("aria-label") ?? undefined)
        : undefined,
    element,
    overlay: widgetId
      ? undefined
      : (element?.closest<HTMLElement>(overlaySelector) ?? undefined),
    pageKey: getPageInstance()?.key,
    rowIndex: rows.findIndex((candidate) =>
      row ? candidate === row : candidate.dataset.focusRow === rowKey,
    ),
    rowKey,
    transactionId: addressed?.transactionId,
    widgetId,
  };
};

/** The element nearest the opener inside a widget; the primary widget of an opener outside every widget has no opener. */
const resolveInWidget = (
  widget: HTMLElement,
  opener: OverlayOpener | undefined,
): HTMLElement | undefined => {
  const rows = widgetRows(widget).filter(isFocusable);
  const row = rows.find((candidate) =>
    opener?.transactionId === undefined
      ? candidate.dataset.focusRow === opener?.rowKey
      : candidate.dataset.transactionId === String(opener.transactionId),
  );
  if (row) {
    const control = opener?.control
      ? Array.from(row.querySelectorAll<HTMLElement>("[aria-label]")).find(
          (candidate) =>
            candidate.getAttribute("aria-label") === opener.control &&
            isFocusable(candidate),
        )
      : undefined;
    return control ?? row;
  }
  if (opener && opener.rowIndex >= 0 && rows.length > 0) {
    return rows[Math.min(opener.rowIndex, rows.length - 1)];
  }
  return (
    Array.from(
      widget.querySelectorAll<HTMLElement>("[data-widget-restore-target]"),
    ).find(isFocusable) ??
    rows[0] ??
    Array.from(
      document.querySelectorAll<HTMLElement>(
        `button[data-widget-slot-for="${CSS.escape(widget.dataset.widgetId ?? "")}"]`,
      ),
    ).find(isFocusable)
  );
};

const openerWidget = (opener: OverlayOpener | undefined) =>
  opener?.widgetId && opener.pageKey === getPageInstance()?.key
    ? widgetElement(opener.widgetId)
    : null;

/** The element a closing overlay should focus; see `restoreOverlayOpener`. */
const resolveOverlayOpener = (
  opener: OverlayOpener | undefined,
): HTMLElement | undefined => {
  if (opener && opener.pageKey === getPageInstance()?.key) {
    if (isFocusable(opener.element)) return opener.element;
    if (isFocusable(opener.overlay)) return opener.overlay;
  }
  const own = openerWidget(opener);
  const widget = own ?? primaryWidget();
  return (
    (widget ? resolveInWidget(widget, own ? opener : undefined) : undefined) ??
    document.querySelector<HTMLElement>(headingSelector) ??
    undefined
  );
};

const focusTarget = (target: HTMLElement) => {
  focusWithoutTooltip(target, { preventScroll: true });
  // The heading is a resting place, not a destination: reaching it never scrolls the page.
  if (target.matches(headingSelector)) return;
  const row = target.closest("tr");
  if (row) scrollRowIntoView(row);
  else target.scrollIntoView({ block: "nearest" });
};

/**
 * Returns focus to the opener, else the same control or row in its widget, the row now at its index, the widget's
 * restore target, a row, the widget's add control, and finally the page heading. An opener outside every widget, none,
 * and one from another page instance leave the page's primary widget. Nothing happens once focus has moved on to another
 * control or into another open overlay. Until the user acts, a change in the widget that removes the restored element,
 * or brings back a row where only a fallback was left, resolves the opener again.
 */
export const restoreOverlayOpener = (
  opener: OverlayOpener | undefined,
  { handOn = false, overlay }: RestoreOptions = {},
): void => {
  stopFollowing?.();
  handedOn = handOn ? opener : undefined;
  let restored: HTMLElement | undefined;
  const focusIsFree = () => {
    const active = document.activeElement;
    return (
      !(active instanceof HTMLElement) ||
      active === restored ||
      active === opener?.element ||
      Boolean(overlay?.contains(active)) ||
      !(active.matches(interactiveSelector) || active.closest(overlaySelector))
    );
  };
  if (!focusIsFree()) return;
  restored = resolveOverlayOpener(opener);
  if (restored) focusTarget(restored);

  const widget = openerWidget(opener) ?? primaryWidget();
  if (!widget) return;
  // The opener or a live row is final once a refresh in its widget settles; a weaker target may still give way to one.
  const isFinal = (target: HTMLElement | undefined) =>
    Boolean(
      target?.isConnected &&
      (target === opener?.element || target.closest(rowSelector)),
    );
  let refreshing = Boolean(widget.querySelector(busySelector));
  const observer = new MutationObserver(() => {
    if (!focusIsFree()) {
      stop();
      return;
    }
    if (widget.querySelector(busySelector)) {
      refreshing = true;
      return;
    }
    if (isFinal(restored)) {
      if (refreshing) stop();
      return;
    }
    const next = resolveOverlayOpener(opener);
    if (next && next !== restored) {
      restored = next;
      focusTarget(next);
    }
    if (isFinal(restored)) stop();
  });
  const stop = () => {
    observer.disconnect();
    window.removeEventListener("pointerdown", stop, true);
    window.removeEventListener("keydown", stop, true);
    if (stopFollowing === stop) stopFollowing = undefined;
  };
  observer.observe(widget, {
    attributeFilter: ["aria-busy", "data-transaction-refresh-pending"],
    attributes: true,
    childList: true,
    subtree: true,
  });
  window.addEventListener("pointerdown", stop, true);
  window.addEventListener("keydown", stop, true);
  stopFollowing = stop;
};
