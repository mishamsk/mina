import { useRef } from "react";

import {
  BarSwatch,
  type SeriesSlot,
  slotStyle,
} from "@/components/chart-parts";
import { Tooltip } from "@/components/tooltip";
import { useElementSize } from "@/hooks/use-element-size";

export interface ShareStripEntry {
  readonly amount: string;
  readonly exact: string;
  readonly key: string;
  readonly light: boolean;
  readonly name: string;
  /** Its length, in percent of the strip. */
  readonly percent: number;
  readonly share: string;
  /** Absent for an amount that is not drawn. */
  readonly slot?: SeriesSlot;
}

const entryWidth = 150;

/** The most columns, whole, half or a third of the entries, that leave each entry its width. */
const legendColumns = (entries: number, width: number): number =>
  [entries, Math.ceil(entries / 2), Math.ceil(entries / 3)].find(
    (columns) => width / columns >= entryWidth,
  ) ?? 1;

/** A single bar of shares, whose legend carries the amounts. */
export const ShareStrip = ({
  entries,
}: {
  readonly entries: readonly ShareStripEntry[];
}) => {
  const holder = useRef<HTMLUListElement>(null);
  const width = useElementSize(holder)?.width ?? 0;
  const drawn = entries.filter(({ percent }) => percent > 0);
  const listed = [
    ...entries.filter(({ slot }) => slot),
    ...entries.filter(({ slot }) => !slot),
  ];
  return (
    <div className="font-mono text-xs">
      <div className="paper:h-6.5 flex h-8" aria-hidden="true">
        {drawn.map(({ exact, key, light, name, percent, share, slot }) => (
          <Tooltip key={key} asChild label={`${name} · ${exact}`}>
            <span
              className="@container flex h-full items-center justify-center font-semibold"
              style={{ width: `${percent}%`, ...slotStyle(slot, light) }}
            >
              <span
                className={
                  "hidden @min-[2.4rem]:inline " + (light ? "" : "text-white")
                }
              >
                {share}
              </span>
            </span>
          </Tooltip>
        ))}
      </div>
      <ul
        ref={holder}
        className="paper:mt-2 paper:gap-y-1.5 mt-3 grid gap-x-4 gap-y-3"
        style={{
          gridTemplateColumns: `repeat(${legendColumns(entries.length, width)}, minmax(0, 1fr))`,
        }}
      >
        {listed.map(({ amount, exact, key, light, name, share, slot }) => (
          <li key={key}>
            <span className="flex items-center gap-2 wrap-anywhere">
              <BarSwatch light={light} slot={slot} />
              {name}
            </span>
            <Tooltip label={exact} triggerLabel={`${name}: ${exact}`}>
              <span className="flex items-baseline gap-1.5">
                <span className="paper:text-lg text-xl font-semibold tabular-nums">
                  {amount}
                </span>
                <span className="text-muted-foreground">{share}</span>
              </span>
            </Tooltip>
          </li>
        ))}
      </ul>
    </div>
  );
};
