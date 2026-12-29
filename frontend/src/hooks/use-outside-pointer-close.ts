import { type RefObject, useEffect } from "react";

/** Everything the app stacks above a side panel; `data-modal-overlay` marks a backdrop, which carries no role. */
const defaultFloatingOverlaySelectors = [
  "[role='dialog']",
  "[role='alertdialog']",
  "[data-modal-overlay]",
  "[data-slot='popover-content']",
  "[data-picker-portal]",
  "[data-slot='select-content']",
  "[data-slot='toast']",
  "[data-slot='tooltip-content']",
] as const;

const isInsidePortalSafeElement = (
  target: Node,
  selectors: readonly string[],
): boolean => {
  if (!(target instanceof Element)) {
    return false;
  }
  return target.closest(selectors.join(",")) !== null;
};

export const useOutsidePointerClose = <T extends HTMLElement>({
  floatingOverlaySelectors = [],
  onOutsideClose,
  ref,
}: {
  readonly floatingOverlaySelectors?: readonly string[];
  readonly onOutsideClose: () => void;
  readonly ref: RefObject<T | null>;
}) => {
  useEffect(() => {
    const onPointerDown = (event: PointerEvent) => {
      const panel = ref.current;
      const target = event.target;
      if (!panel || !(target instanceof Node)) {
        return;
      }
      const safeSelectors = [
        ...defaultFloatingOverlaySelectors,
        ...floatingOverlaySelectors,
      ];
      if (
        panel.contains(target) ||
        isInsidePortalSafeElement(target, safeSelectors)
      ) {
        return;
      }
      onOutsideClose();
    };

    document.addEventListener("pointerdown", onPointerDown, {
      capture: true,
    });
    return () => {
      document.removeEventListener("pointerdown", onPointerDown, {
        capture: true,
      });
    };
  }, [floatingOverlaySelectors, onOutsideClose, ref]);
};
