import { type KeyboardEvent, useCallback, useRef } from "react";

/**
 * Recharts retains cursor coordinates when a chart's data moves, so a chart remounts on a new axis by its key. The
 * returned ref keeps focus across that remount, only if it was on the old chart.
 */
export const useChartFocus = () => {
  const restoreFocus = useRef(false);
  return useCallback((svg: SVGSVGElement | null) => {
    if (!svg) return;
    if (restoreFocus.current) {
      // Let the automatic axis width settle before focus places the cursor.
      requestAnimationFrame(() => {
        if (document.activeElement === document.body) {
          svg.focus({ preventScroll: true });
        }
      });
    }
    return () => {
      restoreFocus.current = document.activeElement === svg;
    };
  }, []);
};

/** Recharts gives an active hover priority over the arrow keys, so a key first ends the hover. */
export const endHoverOnArrowKey = (event: KeyboardEvent) => {
  if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
    event.target.dispatchEvent(new MouseEvent("mouseout", { bubbles: true }));
  }
};
