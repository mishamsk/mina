import { type RefObject, useLayoutEffect, useState } from "react";

import { usePaper } from "./use-paper";

export interface ElementSize {
  readonly height: number;
  readonly width: number;
}

/**
 * The content box of an element, measured before the first paint, on every resize and at once when the page is laid out
 * for paper; null until it is attached.
 */
export const useElementSize = (
  ref: RefObject<HTMLElement | null>,
): ElementSize | null => {
  const paper = usePaper();
  const [size, setSize] = useState<ElementSize | null>(null);
  useLayoutEffect(() => {
    const element = ref.current;
    if (!element) return;
    const measure = () => {
      const { clientHeight: height, clientWidth: width } = element;
      setSize((last) =>
        last?.height === height && last.width === width
          ? last
          : { height, width },
      );
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [ref, paper]);
  return size;
};
