import { InfoBox } from "pixelarticons/react";
import { useId, useRef, useState } from "react";

import type {
  FlowSelection,
  FlowSelector,
  HouseholdFlowInflationDisclosure,
} from "@/api";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { entireGroupLabel } from "@/features/ledger";

const inflationSourceLabels: Record<
  NonNullable<HouseholdFlowInflationDisclosure["source"]>,
  string
> = { "bls-cpi-u": "CPI-U" };

const inflationCaption = ({
  source,
  area_label,
  base_period,
  first,
  last,
}: HouseholdFlowInflationDisclosure): string => {
  if (source === null || area_label === null) {
    return "Real dollars · no CPI geography chosen";
  }
  const index = `${inflationSourceLabels[source]} ${area_label}`;
  if (first === null || last === null) {
    return `Real dollars · ${index} · CPI index not loaded`;
  }
  return `${base_period} dollars · ${index} · CPI ${first} through ${last}`;
};

const TermList = ({
  label,
  terms,
}: {
  readonly label: string;
  readonly terms: readonly { readonly key: string; readonly text: string }[];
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
        {terms.map(({ key, text }) => (
          <li key={key} className="wrap-anywhere">
            {text}
          </li>
        ))}
      </ul>
    </div>
  );
};

const selectorTerm = ({ id, fqn }: FlowSelector) =>
  id === undefined
    ? { key: `path:${fqn}`, text: entireGroupLabel(fqn) }
    : { key: `id:${id}`, text: fqn };

const ScopeDetails = ({
  filterLabel,
  metric,
  scope,
}: {
  readonly filterLabel: string | undefined;
  readonly metric: string;
  readonly scope: FlowSelection;
}) => {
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
    <div className="space-y-2 not-first:border-t not-first:border-[var(--hairline)] not-first:pt-2">
      <p className="font-semibold">
        {metric}
        {intent
          ? ` · ${intent === "expense" ? "Expenses" : "Income"} only`
          : null}
      </p>
      {lists.map(([label, selectors]) => (
        <TermList
          key={label}
          label={label}
          terms={selectors.map(selectorTerm)}
        />
      ))}
      {filterLabel ? (
        <TermList
          label="Filter"
          terms={[{ key: "filter", text: filterLabel }]}
        />
      ) : null}
    </div>
  );
};

/**
 * Marks a report that is adjusted for inflation or narrowed by selectors, an explicit intent or a filter of its page, and
 * reveals how on hover or activation.
 */
export const FlowReportDetails = ({
  filterLabel,
  inflation,
  metric,
  scope,
}: {
  readonly filterLabel: string | undefined;
  readonly inflation: HouseholdFlowInflationDisclosure | undefined;
  readonly metric: string;
  readonly scope: FlowSelection | undefined;
}) => {
  const descriptionId = useId();
  const [open, setOpen] = useState(false);
  // Closing leaves this as it was, so focus returns to the trigger only from a pinned popover.
  const [pinned, setPinned] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  if (!inflation && !scope) return null;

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
        aria-label="Report details"
        aria-describedby={descriptionId}
        className="text-muted-foreground relative grid size-6 shrink-0 place-items-center after:absolute after:-inset-2"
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
        <InfoBox aria-hidden="true" className="size-4" />
        <span id={descriptionId} className="sr-only">
          {inflation && scope
            ? "Real dollars and custom selection"
            : inflation
              ? "Real dollars"
              : "Custom selection"}
        </span>
      </PopoverTrigger>
      <PopoverContent
        ref={contentRef}
        aria-label="Report details"
        data-hover-preview={pinned ? undefined : true}
        // The bottom clears the compact toolbar, which paints above popovers.
        collisionPadding={{ bottom: 112, left: 16, right: 16 }}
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
        {inflation ? (
          <p className="text-xs">{inflationCaption(inflation)}</p>
        ) : null}
        {scope ? (
          <ScopeDetails
            filterLabel={filterLabel}
            metric={metric}
            scope={scope}
          />
        ) : null}
      </PopoverContent>
    </Popover>
  );
};
