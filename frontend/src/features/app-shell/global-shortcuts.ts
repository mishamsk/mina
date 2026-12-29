import { resolveShortcutWidget, widgetIdFor } from "@/features/overlay-focus";
import { getEditorGuardSnapshot, type ShortcutGroup } from "@/store";

/** A popover shown only while the pointer rests on its trigger is a hint, not an overlay. */
export const modalOverlaySelector =
  "[role='alertdialog'], [role='dialog'][aria-modal='true'], [data-global-shortcut-blocking-overlay], [data-recurring-definition-editor], [data-page-help-content], [data-slot='popover-content']:not([data-hover-preview]), [data-slot='select-content'][data-state='open']";

export const isVisibleOverlay = (element: Element): boolean =>
  element instanceof HTMLElement && element.getClientRects().length > 0;

const hasOverlayBesides = (skipped?: Element | null): boolean =>
  Array.from(document.querySelectorAll(modalOverlaySelector)).some(
    (element) => element !== skipped && isVisibleOverlay(element),
  );

/** `launching` names the editor a shortcut opens; any other open editor is left to the guard, which refuses and refocuses it. */
export const hasActiveOverlay = (launching?: string): boolean => {
  const editor = getEditorGuardSnapshot().editor;
  return hasOverlayBesides(
    launching !== undefined && editor && editor.id !== launching
      ? editor.root.current
      : undefined,
  );
};

/** Help opens from inside any editor; every other overlay, the editor's own popovers and confirmations included, blocks it. */
export const hasHelpBlockingOverlay = (): boolean =>
  hasOverlayBesides(getEditorGuardSnapshot().editor?.root.current);

export const isEditableTarget = (target: EventTarget | null): boolean =>
  target instanceof HTMLElement &&
  (target.matches("input, textarea, select") || target.isContentEditable);

export const matchesListSearchShortcut = (event: KeyboardEvent): boolean =>
  (event.key === "/" &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.altKey &&
    !event.shiftKey) ||
  (event.key.toLocaleLowerCase() === "f" &&
    (event.metaKey || event.ctrlKey) &&
    !event.altKey &&
    event.shiftKey);

export const resolveVisibleListSearchInput = (
  source: Element | null,
): HTMLInputElement | undefined => {
  const { widgetId, primary } = resolveShortcutWidget(source);
  const inputs = Array.from(
    document.querySelectorAll<HTMLInputElement>("[data-list-search-input]"),
  ).filter(
    (input) =>
      !input.matches(":disabled") &&
      !input.closest("[inert]") &&
      input.checkVisibility({ visibilityProperty: true }),
  );
  if (!document.querySelector("[data-widget-id]")) return inputs[0];
  const searchFor = (id: string | undefined) =>
    id ? inputs.find((input) => widgetIdFor(input) === id) : undefined;
  return searchFor(widgetId) ?? searchFor(primary);
};

export const isListSearchFocusInsideDialog = (): boolean =>
  Boolean(document.activeElement?.closest("[role='dialog']"));

export const globalShortcutGroup: ShortcutGroup = {
  id: "global",
  title: "Global",
  order: 0,
  shortcuts: [
    { id: "palette", keys: ["Mod", "K"], label: "Open command palette" },
    { id: "new", keys: ["n"], label: "New transaction" },
    {
      id: "new-tab",
      keys: ["n", "s"],
      label: "New transaction on a tab",
      detail:
        "n then s, i, r, t, e, or a for Spend, Income, Refund, Transfer, Exchange, or Advanced.",
    },
    { id: "help", keys: ["?"], label: "Keyboard shortcuts" },
    { id: "close", keys: ["Esc"], label: "Close the topmost overlay" },
  ],
};
