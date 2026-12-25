import { focusWithoutTooltip } from "@/components/tooltip";
import { scrollRowIntoView } from "@/hooks/use-roving-rows";
import { getPageInstance } from "@/store";

import { widgetIdFor } from "./shortcut-widget";

/** Where an overlay was opened from: the control plus the page, widget and row it sat in. */
export interface OverlayOpener {
  /** The control's accessible label, used to find the same control in a re-rendered row. */
  readonly control: string | undefined;
  readonly element: HTMLElement | undefined;
  /** The page instance it opened on; closing on another one skips the control and its widget. */
  readonly pageKey: string | undefined;
  /** The row's position among its widget's rows at launch, or -1 outside a row. */
  readonly rowIndex: number;
  readonly rowKey: string | undefined;
  readonly widgetId: string | undefined;
}

interface RestoreOptions {
  /** Tried after the opener's widget and before the page heading, for launches outside every widget. */
  readonly fallback?: () => HTMLElement | null | undefined;
  /** The closing overlay; focus still inside it has not moved on. */
  readonly overlay?: Element | null;
}

const rowSelector = "[data-focus-row]";
const headingSelector = "main h1[tabindex='-1']";
const busySelector =
  "[aria-busy='true'], [data-transaction-refresh-pending='true']";
// Focus on one of these, outside the closing overlay, was moved there on purpose.
const interactiveSelector =
  "a[href], button, input, select, summary, textarea, [contenteditable='true'], [tabindex]:not([tabindex='-1'])";

/** Ends the latest restore's watch over its widget. */
let stopFollowing: (() => void) | undefined;

const isFocusable = (element: Element | null | undefined) =>
  element instanceof HTMLElement &&
  element.isConnected &&
  element.getClientRects().length > 0 &&
  !element.closest("[inert]");

const widgetElement = (widgetId: string) =>
  document.querySelector<HTMLElement>(
    `[data-widget-id="${CSS.escape(widgetId)}"]`,
  );

const widgetRows = (widget: Element) =>
  Array.from(widget.querySelectorAll<HTMLElement>(rowSelector));

/** Records the opener of an overlay that is opening now; `source` defaults to the focused element. */
export const captureOverlayOpener = (
  source: Element | null = document.activeElement,
): OverlayOpener => {
  // A new overlay owns focus now, so an earlier close stops following its widget.
  stopFollowing?.();
  const element =
    source instanceof HTMLElement && source !== document.body
      ? source
      : undefined;
  const row = element?.closest<HTMLElement>(rowSelector);
  // Controls inside a panel opened from a row, such as detail footer actions, belong to that row.
  const rowKey =
    row?.dataset.focusRow ??
    element?.closest<HTMLElement>("[data-focus-row-source]")?.dataset
      .focusRowSource;
  const widgetId = widgetIdFor(element);
  const widget = widgetId ? widgetElement(widgetId) : null;
  const rows = widget ? widgetRows(widget) : [];
  return {
    control:
      element && element !== row
        ? (element.getAttribute("aria-label") ?? undefined)
        : undefined,
    element,
    pageKey: getPageInstance()?.key,
    rowIndex: rows.findIndex((candidate) =>
      row ? candidate === row : candidate.dataset.focusRow === rowKey,
    ),
    rowKey,
    widgetId,
  };
};

/** The live element nearest the opener inside its widget: the same control or row, the replacement row, or the widget's restore target. */
const resolveInWidget = (
  opener: OverlayOpener,
  widget: HTMLElement,
): HTMLElement | undefined => {
  const row = opener.rowKey
    ? Array.from(widget.querySelectorAll<HTMLElement>(rowSelector)).find(
        (candidate) => candidate.dataset.focusRow === opener.rowKey,
      )
    : undefined;
  if (row && isFocusable(row)) {
    const control = opener.control
      ? Array.from(row.querySelectorAll<HTMLElement>("[aria-label]")).find(
          (candidate) =>
            candidate.getAttribute("aria-label") === opener.control &&
            isFocusable(candidate),
        )
      : undefined;
    return control ?? row;
  }
  const rows = widgetRows(widget).filter(isFocusable);
  if (opener.rowIndex >= 0 && rows.length > 0) {
    return rows[Math.min(opener.rowIndex, rows.length - 1)];
  }
  return (
    Array.from(
      widget.querySelectorAll<HTMLElement>("[data-widget-restore-target]"),
    ).find(isFocusable) ?? rows[0]
  );
};

/** The element a closing overlay should focus; see `restoreOverlayOpener`. */
export const resolveOverlayOpener = (
  opener: OverlayOpener | undefined,
  fallback?: RestoreOptions["fallback"],
): HTMLElement | undefined => {
  if (opener && opener.pageKey === getPageInstance()?.key) {
    if (isFocusable(opener.element)) return opener.element;
    const widget = opener.widgetId ? widgetElement(opener.widgetId) : null;
    const inWidget = widget ? resolveInWidget(opener, widget) : undefined;
    if (inWidget) return inWidget;
  }
  const fallbackTarget = fallback?.();
  if (isFocusable(fallbackTarget)) return fallbackTarget ?? undefined;
  return document.querySelector<HTMLElement>(headingSelector) ?? undefined;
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
 * restore target, `fallback`, and finally the page heading. Another page instance skips the opener and its widget. Nothing
 * happens once focus has moved on to another control outside the closing overlay. Until the user acts, a change in the
 * opener's widget that removes the restored element, or brings back a row where only a fallback was left, resolves the
 * opener again.
 */
export const restoreOverlayOpener = (
  opener: OverlayOpener | undefined,
  { fallback, overlay }: RestoreOptions = {},
): void => {
  stopFollowing?.();
  let restored: HTMLElement | undefined;
  const focusIsFree = () => {
    const active = document.activeElement;
    return (
      !(active instanceof HTMLElement) ||
      !active.matches(interactiveSelector) ||
      active === restored ||
      active === opener?.element ||
      Boolean(overlay?.contains(active))
    );
  };
  if (!focusIsFree()) return;
  restored = resolveOverlayOpener(opener, fallback);
  if (restored) focusTarget(restored);

  const widget =
    opener?.widgetId && opener.pageKey === getPageInstance()?.key
      ? widgetElement(opener.widgetId)
      : null;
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
    const next = resolveOverlayOpener(opener, fallback);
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
