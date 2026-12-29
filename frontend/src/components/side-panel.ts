/** The frame of an edit panel or a move dialog: above transaction detail, and clear of the compact toolbar. */
export const sidePanelClassName =
  "bg-card compact-shell:bottom-[calc(4.75rem+env(safe-area-inset-bottom))] fixed top-4 right-4 bottom-4 z-50 flex w-[min(520px,calc(100vw-2rem))] max-w-full flex-col border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]";

/** The frame's header, above the body that scrolls; making it sticky would let WebKit draw it over that body. */
export const sidePanelHeaderClassName =
  "flex shrink-0 items-start justify-between gap-3 border-b-2 border-[var(--border-ink)] p-4";
