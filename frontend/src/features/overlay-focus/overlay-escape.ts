import { isInRowOf, overlaySelector } from "./overlay-opener";

// A picker or sheet may give up its dialog role to the list inside it, so its slot names it. A type-ahead picker leaves
// focus in its field, which then stands for it.
const escapeOwnerSelector = `${overlaySelector}, [data-slot='popover-content'], [data-slot='select-content'], [role='combobox'][aria-expanded='true']`;

/** A detail that opens as focus walks the rows leaves focus on its row, which then stands for it. */
const isSourceOfAnotherOverlay = (
  target: Element,
  own: Element | null,
): boolean =>
  Array.from(
    document.querySelectorAll<HTMLElement>("[data-focus-row-source]"),
  ).some((overlay) => overlay !== own && isInRowOf(overlay, target));

/** Whether Escape was pressed inside an overlay other than `own`, or on the row it opened from, which then answers it. */
export const escapeBelongsToAnotherOverlay = (
  event: KeyboardEvent,
  own: Element | null,
): boolean =>
  event.target instanceof Element &&
  !own?.contains(event.target) &&
  (event.target.closest(escapeOwnerSelector) !== null ||
    isSourceOfAnotherOverlay(event.target, own));
