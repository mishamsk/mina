import { type RefObject, useLayoutEffect, useState } from "react";

export interface ElementSize {
  readonly height: number;
  readonly width: number;
}

/** The content box of an element, measured before the first paint and on every resize; null until it is attached. */
export const useElementSize = (
  ref: RefObject<HTMLElement | null>,
): ElementSize | null => {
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
  }, [ref]);
  return size;
};
