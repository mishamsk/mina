// IBM Plex Mono advances 0.6em a character, so the width of 12px chart text is arithmetic and needs no measuring.
const characterWidth = 7.2;

export const chartTextWidth = (text: string): number =>
  text.length * characterWidth;

export const longestTextWidth = (texts: readonly string[]): number =>
  Math.max(0, ...texts.map(chartTextWidth));

/** Cuts a text to the characters a width holds, three at least. */
export const clipChartText = (text: string, width: number): string => {
  const characters = Math.max(3, Math.floor(width / characterWidth));
  return text.length > characters ? `${text.slice(0, characters - 1)}…` : text;
};

/** Round axis values from at or under `low` to at or over `high`, in at most `steps` steps. Zero is always one. */
export const niceTicks = (low: number, high: number, steps = 4): number[] => {
  const bottom = Math.min(0, low);
  const top = Math.max(0, high);
  if (top === bottom) return [0, 1];
  const raw = (top - bottom) / steps;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const step =
    ([1, 2, 2.5, 5, 10].find(
      (multiple) => multiple * magnitude >= raw * (1 - 1e-9),
    ) ?? 10) * magnitude;
  const first = Math.floor(bottom / step + 1e-9);
  const last = Math.ceil(top / step - 1e-9);
  return Array.from({ length: last - first + 1 }, (_, index) =>
    Number(((first + index) * step).toPrecision(10)),
  );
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
