export const compactReferenceTableActionsColumnClassName =
  "w-[5.5rem] wide-tree:w-[clamp(5.5rem,17%,9.25rem)]";

export const compactReferenceTableFrameClassName = "w-full max-w-[56rem]";

export const compactReferenceTableGridClassName =
  "grid-cols-[minmax(0,1fr)_clamp(5.5rem,17%,9.25rem)]";

export const referenceTableFrameClassName =
  "bg-card flex min-h-0 flex-1 flex-col overflow-visible border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)] roomy-shell:overflow-hidden paper:overflow-visible";

export const referenceTableFrameTestId = "reference-table-frame";

export const fixedPageClassName =
  "roomy-shell:relative flex min-h-0 min-w-0 flex-col gap-6 roomy-shell:h-[calc(100svh-2.5rem)] roomy-shell:overflow-clip roomy-shell:box-content roomy-shell:-m-[4px] roomy-shell:p-[4px] paper:m-0 paper:block paper:h-auto paper:overflow-visible paper:p-0";

/**
 * The one element of a fill-capable table that holds its rows, or its loading, error or empty content. In a roomy
 * `fill` widget it reserves the wrapper's `--list-min-height` and scrolls what does not fit, and its zero basis keeps
 * the content's height out of the page. Elsewhere it takes its content's height. Every element between it and the
 * widget wrapper must pass the wrapper's height down, as a growing flex column does.
 */
export const fillScrollerClassName =
  "min-h-0 flex-1 overflow-visible roomy-shell:min-h-[var(--list-min-height,0px)] roomy-shell:overflow-auto roomy-shell:in-data-[widget-fill]:basis-0 paper:basis-auto paper:overflow-visible";

/** The scroller around a card of loading, error or empty content, with room for the card's shadow. */
export const fillStateClassName = `${fillScrollerClassName} roomy-shell:-m-[4px] roomy-shell:box-content roomy-shell:p-[4px]`;
