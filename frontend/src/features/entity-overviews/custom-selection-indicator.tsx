import { Filter } from "pixelarticons/react";
import { useId, useRef, useState } from "react";

import type { FlowSelection, FlowSelector } from "@/api";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { entireGroupLabel } from "@/features/ledger";

const SelectorList = ({
  label,
  selectors,
}: {
  readonly label: string;
  readonly selectors: readonly FlowSelector[];
}) => {
  const headingId = useId();
  return (
    <div>
      <h3
        id={headingId}
        className="text-muted-foreground text-xs font-bold uppercase"
      >
        {label}
      </h3>
      <ul aria-labelledby={headingId}>
        {selectors.map(({ id, fqn }) => (
          <li
            key={id === undefined ? `path:${fqn}` : `id:${id}`}
            className="wrap-anywhere"
          >
            {id === undefined ? entireGroupLabel(fqn) : fqn}
          </li>
        ))}
      </ul>
    </div>
  );
};

/** Marks a report narrowed by selectors or an explicit intent and reveals them on hover or activation. */
export const CustomSelectionIndicator = ({
  metric,
  scope,
}: {
  readonly metric: string;
  readonly scope: FlowSelection | undefined;
}) => {
  const [open, setOpen] = useState(false);
  // Closing leaves this as it was, so focus returns to the trigger only from a pinned popover.
  const [pinned, setPinned] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  if (!scope) return null;
  const { economic_intent: intent } = scope;
  const lists = (
    [
      ["Included Categories", scope.include_categories],
      ["Excluded Categories", scope.exclude_categories],
      ["Included Tags", scope.include_tags],
      ["Excluded Tags", scope.exclude_tags],
    ] as const
  ).filter(([, selectors]) => selectors.length > 0);

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        if (next) setPinned(true);
        setOpen(next);
      }}
    >
      <PopoverTrigger
        ref={triggerRef}
        type="button"
        className="text-muted-foreground mt-1 flex min-h-6 w-fit items-center gap-1.5 font-mono text-xs"
        onPointerEnter={(event) => {
          if (event.pointerType !== "mouse" || open) return;
          setPinned(false);
          setOpen(true);
        }}
        onPointerLeave={() => {
          if (!pinned) setOpen(false);
        }}
        onClick={(event) => {
          if (!open || pinned) return;
          // Activating a hovered popover pins it instead of toggling it closed, and takes focus as opening it does.
          event.preventDefault();
          setPinned(true);
          contentRef.current?.focus();
        }}
      >
        <Filter aria-hidden="true" className="size-4 shrink-0" />
        Custom selection
      </PopoverTrigger>
      <PopoverContent
        ref={contentRef}
        aria-label="Report selection"
        // Clears the compact bottom toolbar, which paints above popovers.
        collisionPadding={{ bottom: 112 }}
        className="max-h-[min(24rem,var(--radix-popover-content-available-height))] max-w-[calc(100vw-2rem)] space-y-2 overflow-y-auto font-mono text-sm"
        // The trigger is not outside, so closing after it was focused or pressed still returns focus to it.
        onInteractOutside={(event) => {
          if (triggerRef.current?.contains(event.target as Node))
            event.preventDefault();
        }}
        onOpenAutoFocus={(event) => {
          if (!pinned) event.preventDefault();
        }}
        onCloseAutoFocus={(event) => {
          if (!pinned) event.preventDefault();
        }}
      >
        <p className="font-semibold">
          {metric}
          {intent
            ? ` · ${intent === "expense" ? "Expenses" : "Income"} only`
            : null}
        </p>
        {lists.map(([label, selectors]) => (
          <SelectorList key={label} label={label} selectors={selectors} />
        ))}
      </PopoverContent>
    </Popover>
  );
};
