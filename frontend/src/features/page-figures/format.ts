import type { FigureFormat, SqlWidgetColumn, SqlWidgetConfig } from "@/api";
import { formatDecimalAmount } from "@/features/ledger";
import { currencyDisplayMarker } from "@/utils/currency";
import {
  formatCivilMonth,
  formatCivilMonthName,
  formatLocalCivilDate,
} from "@/utils/date";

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

const dateFormats: readonly FigureFormat[] = ["date", "month", "month_name"];

/** The formats of a result's columns. One that does not take its column's type, left from another query, is absent. */
export const fittingFormats = (
  formats: SqlWidgetConfig["formats"] = {},
  columns: readonly SqlWidgetColumn[],
): Readonly<Record<string, FigureFormat>> =>
  Object.fromEntries(
    columns.flatMap(({ name, type }) => {
      const format = formats[name];
      if (!format) return [];
      const fits = dateFormats.includes(format)
        ? type === "date"
        : isNumeric(type);
      return fits ? [[name, format]] : [];
    }),
  );

/** A grouped number with every digit; Intl takes a decimal string without losing any. */
export const numberText = (value: string): string =>
  numbers.format(value as `${number}`);

/** Mina's exact amount with its marker, `19,604.72 $`. */
const exactAmount = (value: string, positiveSign = false): string =>
  `${formatDecimalAmount(value, "USD", { positiveSign })} ${currencyDisplayMarker("USD")}`;

/** Puts the sign of `rounded`, a true minus, before text written without one. Zero takes none. */
const signed = (rounded: number, text: string, plus = false): string =>
  rounded < 0 ? `−${text}` : plus && rounded > 0 ? `+${text}` : text;

/** The nearest whole number, with a half going away from zero on either side of it. */
const nearest = (value: number): number =>
  Math.sign(value) * Math.round(Math.abs(value));

const units = [
  { size: 1, suffix: "" },
  { size: 1000, suffix: "k" },
  { size: 1_000_000, suffix: "M" },
] as const;

/**
 * An absolute value rounded first and only then given its unit, so 999,950 is 1.0M and never 1,000.0k. It keeps one
 * decimal with a unit and none without. A tight one also drops the decimal from ten of a unit up.
 */
const compactDigits = (
  absolute: number,
  tight = false,
): {
  readonly decimals: 0 | 1;
  readonly rounded: number;
  readonly size: number;
  readonly suffix: string;
} => {
  for (const { size, suffix } of units) {
    const tenth = Math.round(absolute / (size / 10)) / 10;
    const decimals = size > 1 && !(tight && tenth >= 10) ? 1 : 0;
    const rounded = decimals ? tenth : Math.round(absolute / size);
    if (rounded < 1000 || suffix === "M") {
      return { decimals, rounded, size, suffix };
    }
  }
  return { decimals: 0, rounded: absolute, size: 1, suffix: "" };
};

const compact = (absolute: number, tight = false): string => {
  const { decimals, rounded, suffix } = compactDigits(absolute, tight);
  return `${(decimals ? tenths : wholeNumbers).format(rounded)}${suffix}`;
};

/** `$18.4k`, `$1.2M`, `$412`, `−$800`. A value that rounds to zero takes no sign. */
const compactAmount = (value: number, plus = false): string =>
  signed(nearest(value), `$${compact(Math.abs(value))}`, plus);

const percent = (value: number): string => {
  const rounded = nearest(value);
  return signed(rounded, `${wholeNumbers.format(Math.abs(rounded))}%`);
};

const signedPercent = (value: number): string => {
  const rounded = nearest(value * 10);
  return signed(rounded, `${tenths.format(Math.abs(rounded) / 10)}%`, true);
};

const instantWithEra = new Intl.DateTimeFormat(undefined, {
  era: "short",
  year: "numeric",
  month: "numeric",
  day: "numeric",
  hour: "numeric",
  minute: "numeric",
  second: "numeric",
});

const localInstant = (value: string): string => {
  const date = new Date(value);
  return date.getFullYear() <= 0
    ? instantWithEra.format(date)
    : date.toLocaleString();
};

/**
 * One figure as its author's format writes it. Without one, or with one that does not take the type, an integer reads as
 * plain digits, a decimal as a grouped number, a date as a civil date, a point in time in the browser's time zone and
 * anything else as written.
 */
export const formatFigure = (
  value: string,
  type: FigureType,
  format?: FigureFormat,
): string => {
  if (type === "date") {
    if (format === "month_name") return formatCivilMonthName(value);
    return format === "month"
      ? formatCivilMonth(value)
      : formatLocalCivilDate(value);
  }
  if (type === "instant") return localInstant(value);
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
  /** A round value beside the plot, empty for one that its few digits would have to round. */
  readonly axis: (value: number) => string;
  /** The compact figure of a legend. */
  readonly compact: (value: number) => string;
  /** The exact value in the tooltip. */
  readonly exact: (value: string) => string;
  /** The value on a bar, as short as it reads. The axis carries its unit. */
  readonly label: (value: number) => string;
}

/** A compact number without a symbol. Small ones that are not whole keep three digits: `7.5k`, `412`, `0.25`. */
const compactNumber = (value: number, tight = false): string => {
  const absolute = Math.abs(value);
  return signed(
    value,
    absolute < 1000 && !Number.isInteger(value)
      ? smallNumbers.format(absolute)
      : compact(absolute, tight),
  );
};

/** Trims the decimal of a round value: `7.5k`, `20k`. One it cannot write without rounding gets an empty text. */
const tick = (
  value: number,
  write: (digits: string) => string = String,
): string => {
  const absolute = Math.abs(value);
  const { rounded, size, suffix } = compactDigits(absolute);
  const written = suffix
    ? Math.round(rounded * size)
    : Number(absolute.toPrecision(3));
  if (written !== absolute) return "";
  const digits = suffix
    ? numbers.format(rounded)
    : smallNumbers.format(absolute);
  return signed(value, write(`${digits}${suffix}`));
};

/**
 * A chart's reading of one series. An amount is compact beside the plot and exact in the tooltip, whichever amount format
 * its column has.
 */
export const seriesFormat = (format?: FigureFormat): SeriesFormat => {
  switch (format) {
    case "usd":
    case "usd_compact":
    case "usd_compact_signed": {
      const plus = format === "usd_compact_signed";
      return {
        axis: (value) => tick(value, (digits) => `$${digits}`),
        compact: (value) => compactAmount(value, plus),
        exact: (value) => exactAmount(value, plus),
        label: (value) =>
          signed(nearest(value), compact(Math.abs(value), true), plus),
      };
    }
    case "pct":
    case "pct_signed": {
      const exact = (value: string) => formatFigure(value, "decimal", format);
      return {
        axis: (value) => tick(value, (digits) => `${digits}%`),
        compact: (value) => exact(String(value)),
        exact,
        label: (value) => exact(String(value)),
      };
    }
    default:
      return {
        axis: (value) => tick(value),
        compact: (value) => compactNumber(value),
        exact: numberText,
        label: (value) => compactNumber(value, true),
      };
  }
};
