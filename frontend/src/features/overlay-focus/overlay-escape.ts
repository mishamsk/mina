import { overlaySelector } from "./overlay-opener";
import { widgetIdFor } from "./shortcut-widget";

// A picker or sheet may give up its dialog role to the list inside it, so its slot names it.
const escapeOwnerSelector = `${overlaySelector}, [data-slot='popover-content'], [data-slot='select-content']`;

/** A detail that opens as focus walks the rows leaves focus on its row, which then stands for it. */
const isSourceOfAnotherOverlay = (
  target: Element,
  own: Element | null,
): boolean => {
  const row = target.closest<HTMLElement>("[data-focus-row]");
  return (
    row !== null &&
    Array.from(
      document.querySelectorAll<HTMLElement>("[data-focus-row-source]"),
    ).some(
      (overlay) =>
        overlay !== own &&
        overlay.dataset.focusRowSource === row.dataset.focusRow &&
        widgetIdFor(overlay) === widgetIdFor(row),
    )
  );
};

/** Whether Escape was pressed inside an overlay other than `own`, or on the row it opened from, which then answers it. */
export const escapeBelongsToAnotherOverlay = (
  event: KeyboardEvent,
  own: Element | null,
): boolean =>
  event.target instanceof Element &&
  !own?.contains(event.target) &&
  (event.target.closest(escapeOwnerSelector) !== null ||
    isSourceOfAnotherOverlay(event.target, own));
