import type { FigureFormat, SqlWidgetColumn } from "@/api";
import { formatDecimalAmount } from "@/features/ledger";
import { currencyDisplayMarker } from "@/utils/currency";
import { formatCivilMonth, formatLocalCivilDate } from "@/utils/date";

type FigureType = SqlWidgetColumn["type"];

const numbers = new Intl.NumberFormat(undefined, { maximumFractionDigits: 8 });
const wholeNumbers = new Intl.NumberFormat(undefined, {
  maximumFractionDigits: 0,
});
const tenths = new Intl.NumberFormat(undefined, {
  maximumFractionDigits: 1,
  minimumFractionDigits: 1,
});
const smallNumbers = new Intl.NumberFormat(undefined, {
  maximumSignificantDigits: 3,
});

export const isNumeric = (type: FigureType): boolean =>
  type === "integer" || type === "decimal";

/** A grouped number with every digit; Intl takes a decimal string without losing any. */
export const numberText = (value: string): string =>
  numbers.format(value as `${number}`);

/** Mina's exact amount with its marker, `19,604.72 $`. */
const exactAmount = (value: string, positiveSign = false): string =>
  `${formatDecimalAmount(value, "USD", { positiveSign })} ${currencyDisplayMarker("USD")}`;

/** Puts the sign of `rounded`, a true minus, before text written without one. Zero takes none. */
const signed = (rounded: number, text: string, plus = false): string =>
  rounded < 0 ? `−${text}` : plus && rounded > 0 ? `+${text}` : text;

/**
 * An absolute value rounded first and only then given its unit, so 999,950 is 1.0 M and never 1,000.0 k. `value` counts
 * tenths of the unit, or whole ones without a unit.
 */
const compactUnit = (
  absolute: number,
): { readonly unit: "" | "k" | "M"; readonly value: number } => {
  if (Math.round(absolute) < 1000) {
    return { unit: "", value: Math.round(absolute) };
  }
  const thousands = Math.round(absolute / 100);
  return thousands < 10_000
    ? { unit: "k", value: thousands }
    : { unit: "M", value: Math.round(absolute / 100_000) };
};

/** `$18.4k`, `$1.2M`, `$412`, `−$800`. */
const compactAmount = (value: number, plus = false): string => {
  const { unit, value: rounded } = compactUnit(Math.abs(value));
  const text = unit
    ? `$${tenths.format(rounded / 10)}${unit}`
    : `$${wholeNumbers.format(rounded)}`;
  return signed(value < 0 ? -rounded : rounded, text, plus);
};

const percent = (value: number): string => {
  const rounded = Math.round(Math.abs(value));
  return signed(
    value < 0 ? -rounded : rounded,
    `${wholeNumbers.format(rounded)}%`,
  );
};

const signedPercent = (value: number): string => {
  const rounded = Math.round(Math.abs(value) * 10);
  return signed(
    value < 0 ? -rounded : rounded,
    `${tenths.format(rounded / 10)}%`,
    true,
  );
};

/**
 * One figure as its author's format writes it. Without one, or with one that does not take the type, an integer reads as
 * plain digits, a decimal as a grouped number, a date as a civil date and anything else as written.
 */
export const formatFigure = (
  value: string,
  type: FigureType,
  format?: FigureFormat,
): string => {
  if (type === "date") {
    return format === "month"
      ? formatCivilMonth(value)
      : formatLocalCivilDate(value);
  }
  if (!isNumeric(type)) return value;
  switch (format) {
    case "usd":
      return exactAmount(value);
    case "usd_compact":
      return compactAmount(Number(value));
    case "usd_compact_signed":
      return compactAmount(Number(value), true);
    case "pct":
      return percent(Number(value));
    case "pct_signed":
      return signedPercent(Number(value));
    case "number":
      return numberText(value);
    default:
      return type === "integer" ? value : numberText(value);
  }
};

/** How one numeric series reads in a chart. */
export interface SeriesFormat {
  /** A round value beside the plot. */
  readonly axis: (value: number) => string;
  /** The exact value in the tooltip. */
  readonly exact: (value: string) => string;
}

const isAmount = (format: FigureFormat | undefined): boolean =>
  format === "usd" ||
  format === "usd_compact" ||
  format === "usd_compact_signed";

/** Trims the decimal of a round value and keeps small ones to three digits: `7.5k`, `20k`, `0.25`. */
const compactTick = (value: number): string => {
  const { unit, value: rounded } = compactUnit(value);
  return unit
    ? `${numbers.format(rounded / 10)}${unit}`
    : smallNumbers.format(value);
};

/**
 * A chart's reading of one series. An amount is compact beside the plot and exact in the tooltip, whichever amount format
 * its column has.
 */
export const seriesFormat = (format?: FigureFormat): SeriesFormat => {
  if (isAmount(format)) {
    return {
      axis: (value) => signed(value, `$${compactTick(Math.abs(value))}`),
      exact: (value) => exactAmount(value, format === "usd_compact_signed"),
    };
  }
  if (format === "pct" || format === "pct_signed") {
    return {
      axis: (value) =>
        signed(value, `${smallNumbers.format(Math.abs(value))}%`),
      exact: (value) => formatFigure(value, "decimal", format),
    };
  }
  return { axis: (value) => numbers.format(value), exact: numberText };
};
