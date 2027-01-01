// IBM Plex Mono advances 0.6em a character, so the width of 12px chart text is arithmetic and needs no measuring.
const characterWidth = 7.2;

export const chartTextWidth = (text: string): number =>
  text.length * characterWidth;

export const longestTextWidth = (texts: readonly string[]): number =>
  Math.max(0, ...texts.map(chartTextWidth));

/** The characters a width holds, three at least. */
const charactersIn = (width: number): number =>
  Math.max(3, Math.floor(width / characterWidth));

/** Cuts a text to the characters a width holds. */
export const clipChartText = (text: string, width: number): string => {
  const characters = charactersIn(width);
  return text.length > characters ? `${text.slice(0, characters - 1)}…` : text;
};

/** The one or two lines of a text over a width: it breaks at the last space that fits, else at its first, then clips. */
export const wrapChartText = (
  text: string,
  width: number,
): readonly string[] => {
  const characters = charactersIn(width);
  const fitting = text.lastIndexOf(" ", characters);
  const space = fitting > 0 ? fitting : text.indexOf(" ");
  const lines =
    text.length > characters && space > 0
      ? [text.slice(0, space), text.slice(space + 1)]
      : [text];
  return lines.map((line) => clipChartText(line, width));
};

interface TickOptions {
  /** About how many steps the axis takes. */
  readonly steps?: number;
  /** Whether the axis stands on whole numbers alone. */
  readonly whole?: boolean;
  /** The length of an axis whose labels stand side by side along it. */
  readonly width?: number;
  /** Whether the axis reaches zero, as bars need. Without it the axis starts below its lowest value. */
  readonly zero?: boolean;
}

/**
 * Round axis values around `low` and `high`, as many as leave each label its room. `format` gives an empty text for a
 * value that it cannot write without rounding. No such value is a tick, and no two ticks read alike.
 */
export const axisTicks = (
  low: number,
  high: number,
  format: (value: number) => string,
  { steps = 4, whole = false, width = Infinity, zero = true }: TickOptions = {},
): number[] => {
  // Without zero, a value that never changes stands in the middle of its axis.
  const around = !zero && low === high ? Math.abs(low) / 5 : 0;
  const bottom = zero ? Math.min(0, low) : low - around;
  const top = zero ? Math.max(0, high) : high + around;
  if (!(top > bottom)) return [0, 1];
  const least = ((top - bottom) / steps) * (1 - 1e-9);
  // A quarter step reads as round only from zero.
  const multiples = zero && !whole ? [1, 2, 2.5, 5] : [1, 2, 5];
  for (let size = 10 ** Math.floor(Math.log10(least)); ; size *= 10) {
    for (const multiple of multiples) {
      const step = multiple * size;
      if (step < least || (whole && step < 1)) continue;
      const first =
        zero || bottom === 0
          ? Math.floor(bottom / step + 1e-9)
          : Math.ceil(bottom / step - 1e-9) - 1;
      const last = Math.ceil(top / step - 1e-9);
      const ticks = Array.from({ length: last - first + 1 }, (_, index) =>
        Number(((first + index) * step).toPrecision(10)),
      );
      const labels = ticks.map(format);
      if (labels.includes("") || new Set(labels).size < labels.length) continue;
      const fits =
        ticks.length === 2 ||
        longestTextWidth(labels) + 10 <= width / (ticks.length - 1);
      if (fits) return ticks;
      // An axis across zero has no fewer than these three values. Without room for them it keeps its ends.
      if (first === -1 && last === 1) return ticks.filter((tick) => tick);
    }
  }
};

export type LabelMode = "level" | "upright" | "none";

export const barGap = 4;
const maxBarWidth = 56;

/** The equal widths of the bars that share one category's band. */
export const barWidth = (band: number, bars: number): number =>
  Math.max(
    1,
    Math.floor(
      Math.min(maxBarWidth, (0.82 * band - barGap * (bars - 1)) / bars),
    ),
  );

/** One rule for every value label of an upright chart: level when each fits, upright when one does not, else none. */
export const labelMode = (
  longest: number,
  room: number,
  pitch: number,
): LabelMode => (longest <= room ? "level" : pitch >= 13 ? "upright" : "none");
