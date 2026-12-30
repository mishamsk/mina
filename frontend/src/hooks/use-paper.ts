import { useSyncExternalStore } from "react";
import { flushSync } from "react-dom";

let paper = false;
const listeners = new Set<() => void>();
const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

/** Whether the page is laid out for paper, which it is only while the browser prints it. */
export const usePaper = () => useSyncExternalStore(subscribe, () => paper);

const lay = (next: boolean) => {
  document.documentElement.classList.toggle("paper", next);
  flushSync(() => {
    paper = next;
    for (const listener of listeners) listener();
  });
};

/**
 * Lays every page out for paper while the browser prints. The browser takes the document as it stands when `beforeprint`
 * returns, so the `paper` class goes on first and everything measured, the charts above all, is redrawn in the same turn.
 */
export const watchPrinting = () => {
  window.addEventListener("beforeprint", () => lay(true));
  window.addEventListener("afterprint", () => lay(false));
};
