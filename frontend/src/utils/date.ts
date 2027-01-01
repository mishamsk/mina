export const localTodayISODate = (): string => {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
};

export const localYearMonth = (): string => {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  return `${year}-${month}`;
};

export const localCivilDate = (value: string): Date => {
  const [datePart = value] = value.split("T");
  const [year = "0", month = "1", day = "1"] = datePart.split("-");
  return new Date(Number(year), Number(month) - 1, Number(day));
};

export const localCivilDateStartISO = (value: string): string =>
  localCivilDate(value).toISOString();

export const timestampDateValue = (
  value: string | null | undefined,
): string => {
  if (!value) {
    return "";
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }

  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
};

export const formatInstantTimestamp = (value: string): string => {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "medium",
  }).format(date);
};

/** A moment to the minute, for when something was read or ended. */
export const formatInstantDateTime = (value: string): string =>
  new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));

// Formatting in UTC keeps the date's calendar fields fixed, even on days the local zone skips.
const civilFormat = (options: Intl.DateTimeFormatOptions) =>
  new Intl.DateTimeFormat(undefined, { ...options, timeZone: "UTC" });
const monthDay = civilFormat({ day: "numeric", month: "short" });
const fullDate = civilFormat({
  day: "numeric",
  month: "short",
  year: "numeric",
});
const monthYear = civilFormat({ month: "short", year: "numeric" });
const monthName = civilFormat({ month: "short" });

/** `Oct 31` in the current year and `Oct 31, 2025` in any other. */
export const formatLocalCivilDate = (value: string): string => {
  const date = value.slice(0, 10);
  const year = Number(date.slice(0, 4));
  // Intl would render year zero as year 1 without an era.
  if (year === 0) return date;
  const formatter = year === new Date().getFullYear() ? monthDay : fullDate;
  return formatter.format(new Date(date));
};

/** `Oct 31, 2026`, always with the year. */
export const formatFullCivilDate = (value: string): string =>
  fullDate.format(new Date(value.slice(0, 10)));

/** `Jan 1 – Oct 31, 2026`, always with the year. */
export const formatCivilDateRange = (from: string, to: string): string =>
  fullDate.formatRange(new Date(from), new Date(to));

/** `Sep 2026`. */
export const formatCivilMonth = (value: string): string =>
  monthYear.format(new Date(value.slice(0, 10)));

/** `Sep`. */
export const formatCivilMonthName = (value: string): string =>
  monthName.format(new Date(value.slice(0, 10)));

export const formatLocalCivilDateParts = (
  value: string,
): { readonly day: string; readonly year: string } => {
  const date = localCivilDate(value);
  return {
    day: new Intl.DateTimeFormat(undefined, {
      day: "numeric",
      month: "short",
    }).format(date),
    year: new Intl.DateTimeFormat(undefined, {
      year: "numeric",
    }).format(date),
  };
};
