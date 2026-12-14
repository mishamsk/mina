import type { TransactionClass } from "@/api";
import type { WidgetUrl } from "@/features/widget-url";
import type { TransactionsFullConfig } from "@/models/page-definition";
import {
  normalizeTransactionFilters,
  transactionClasses,
  transactionFilterRows,
  type TransactionFilters,
  withTransactionFilterEntityScope,
  withTransactionFilterRows,
} from "@/models/transaction-filters";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
  type TransactionSort,
  type TransactionSortDirection,
  transactionSortDirectionOptions,
  transactionSortOptions,
} from "@/models/transaction-sorting";

export const defaultTransactionPage = 1;
export const defaultTransactionPageSize = 50;
export const transactionPageSizeOptions = [25, 50, 100] as const;
export const transactionPageSizes = new Set<number>(transactionPageSizeOptions);

const filterParamNames = [
  "account",
  "amountMax",
  "amountMin",
  "amountUsdMax",
  "amountUsdMin",
  "category",
  "categoryPrefix",
  "class",
  "currency",
  "filter",
  "lifecycle",
  "initiatedFrom",
  "initiatedTo",
  "member",
  "q",
  "role",
  "shape",
  "settlement",
  "tag",
  "tagPrefix",
] as const;

const isoDatePattern = /^\d{4}-\d{2}-\d{2}$/;

export const parsePositiveInteger = (
  value: string | null,
  fallback: number,
): number => {
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed < 1) {
    return fallback;
  }
  return parsed;
};

export const normalizeTransactionPageSize = (pageSize: number): number =>
  transactionPageSizes.has(pageSize) ? pageSize : defaultTransactionPageSize;

export const transactionOffsetFromPage = (
  page: number,
  pageSize: number,
): number => (page - 1) * pageSize;

export const transactionPageFromOffset = (
  offset: number,
  pageSize: number,
): number => Math.floor(offset / pageSize) + 1;

export const readTransactionPageFromSearchParams = (
  searchParams: URLSearchParams,
): {
  readonly page: number;
  readonly pageSize: number;
  readonly sort: TransactionSort;
  readonly sortDirection: TransactionSortDirection;
} => {
  const page = parsePositiveInteger(
    searchParams.get("page"),
    defaultTransactionPage,
  );
  const requestedPageSize = parsePositiveInteger(
    searchParams.get("pageSize"),
    defaultTransactionPageSize,
  );
  const requestedSort = searchParams.get("sort");
  const requestedSortDirection = searchParams.get("sortDir");
  return {
    page,
    pageSize: normalizeTransactionPageSize(requestedPageSize),
    sort: transactionSortOptions.includes(requestedSort as TransactionSort)
      ? (requestedSort as TransactionSort)
      : defaultTransactionSort,
    sortDirection: transactionSortDirectionOptions.includes(
      requestedSortDirection as TransactionSortDirection,
    )
      ? (requestedSortDirection as TransactionSortDirection)
      : defaultTransactionSortDirection,
  };
};

const readAllowedValues = <T extends string>(
  values: readonly string[],
  allowed: readonly T[],
): readonly T[] => {
  const allowedSet = new Set<T>(allowed);
  return values.filter((value): value is T => allowedSet.has(value as T));
};

const readPatternParam = (
  searchParams: URLSearchParams,
  name: string,
  pattern: RegExp,
): string | undefined => {
  const value = searchParams.get(name)?.trim();
  return value && pattern.test(value) ? value : undefined;
};

const readTextParam = (
  searchParams: URLSearchParams,
  name: string,
): string | undefined => {
  const value = searchParams.get(name)?.trim();
  return value ? value : undefined;
};

export const readTransactionAnchorDateFromSearchParams = (
  searchParams: URLSearchParams,
): string | undefined =>
  readPatternParam(searchParams, "anchor_date", isoDatePattern);

export const readTransactionFiltersFromSearchParams = (
  searchParams: URLSearchParams,
): TransactionFilters => {
  const filterText = searchParams.get("filter");
  return normalizeTransactionFilters({
    classes: readAllowedValues<TransactionClass>(
      searchParams.getAll("class"),
      transactionClasses,
    ),
    ...(filterText !== null ? { filterText } : {}),
    search: readTextParam(searchParams, "q"),
  });
};

export const readLiveSearchParams = (): URLSearchParams =>
  new URLSearchParams(window.location.search);

export const writeTransactionFiltersToSearchParams = (
  searchParams: URLSearchParams,
  filters: Partial<TransactionFilters>,
  options: { readonly resetPage?: boolean } = {},
): URLSearchParams => {
  const normalized = normalizeTransactionFilters(filters);
  const next = new URLSearchParams(searchParams);

  for (const name of filterParamNames) {
    next.delete(name);
  }

  for (const transactionClass of normalized.classes) {
    next.append("class", transactionClass);
  }
  const setIfPresent = (name: string, value: string | undefined) => {
    if (value !== undefined) {
      next.set(name, value);
    }
  };
  setIfPresent("filter", normalized.filterText);
  setIfPresent("q", normalized.search);

  if (options.resetPage ?? true) {
    next.set("page", String(defaultTransactionPage));
  }

  return next;
};

export interface TransactionListPosition {
  readonly anchorDate?: string;
  readonly page: number;
  readonly pageSize: number;
  readonly sort: TransactionSort;
  readonly sortDirection: TransactionSortDirection;
}

/** One transaction browser's URL state: effective reads and writes that preserve every parameter the browser does not own. */
export interface TransactionListUrl {
  readonly readFilters: (params: URLSearchParams) => TransactionFilters;
  /** Writes the filters and returns to the first page. */
  readonly writeFilters: (
    params: URLSearchParams,
    filters: Partial<TransactionFilters>,
  ) => URLSearchParams;
  readonly readPosition: (params: URLSearchParams) => TransactionListPosition;
  /** Writes both page and page size explicitly. */
  readonly writePage: (
    params: URLSearchParams,
    page: number,
    pageSize: number,
  ) => URLSearchParams;
  readonly writeAnchorDate: (
    params: URLSearchParams,
    anchorDate: string | undefined,
  ) => URLSearchParams;
  /** Writes one sort choice, dropping the date anchor and returning to the first page. */
  readonly writeSort: (
    params: URLSearchParams,
    sort: TransactionSort,
    sortDirection: TransactionSortDirection,
  ) => URLSearchParams;
}

/** Unprefixed list parameters without configured defaults, as member drill-downs and fresh Transactions links use them. */
export const routeTransactionListUrl: TransactionListUrl = {
  readFilters: readTransactionFiltersFromSearchParams,
  writeFilters: (params, filters) =>
    writeTransactionFiltersToSearchParams(params, filters),
  readPosition: (params) => ({
    ...readTransactionPageFromSearchParams(params),
    anchorDate: readTransactionAnchorDateFromSearchParams(params),
  }),
  writePage: (params, page, pageSize) => {
    const next = new URLSearchParams(params);
    next.set("page", String(page));
    next.set("pageSize", String(pageSize));
    return next;
  },
  writeAnchorDate: (params, anchorDate) => {
    const next = new URLSearchParams(params);
    if (anchorDate === undefined) {
      next.delete("anchor_date");
    } else {
      next.set("anchor_date", anchorDate);
    }
    return next;
  },
  writeSort: (params, sort, sortDirection) => {
    const next = new URLSearchParams(params);
    next.delete("anchor_date");
    next.set("page", String(defaultTransactionPage));
    next.set("sort", sort);
    next.set("sortDir", sortDirection);
    return next;
  },
};

const filterClearedParamName = "filterCleared";

/** Valid classes in picker order; an empty selection is one empty value, which clears configured classes. */
const transactionClassValues = (
  values: readonly string[],
): readonly string[] => {
  const selected = new Set(values);
  const classes = transactionClasses.filter((transactionClass) =>
    selected.has(transactionClass),
  );
  return classes.length > 0 ? classes : [""];
};

/** The configured expression as written and, when chips can edit it, as the chip editor rewrites it, so editing back to the configured chips returns to the default. */
const configuredFilterSources = (
  filter: string | undefined,
): ReadonlySet<string> => {
  if (filter === undefined) {
    return new Set();
  }
  const configured = normalizeTransactionFilters({ filterText: filter });
  const rows = transactionFilterRows(configured);
  const rewritten = rows
    ? withTransactionFilterRows(configured, rows).filterText
    : undefined;
  return new Set(rewritten === undefined ? [filter] : [filter, rewritten]);
};

/**
 * The full Transactions widget's list parameters, scoped by `widgetUrl`: an
 * absent parameter means the configured default, a present one wins, and
 * writes omit values that match their defaults. `filterCleared=true` without
 * `filter` clears a configured expression.
 */
export const configuredTransactionListUrl = (
  widgetUrl: WidgetUrl,
  config: TransactionsFullConfig,
): TransactionListUrl => {
  const defaultClasses = transactionClassValues(config.transaction_class ?? []);
  const defaultSearch = [config.search?.trim() ?? ""];
  const defaultSort = config.sort ?? defaultTransactionSort;
  const defaultSortDirection =
    config.sort_dir ?? defaultTransactionSortDirection;
  const configuredSources = configuredFilterSources(config.filter);
  const isConfiguredSource = (filterText: string | undefined): boolean =>
    filterText === undefined
      ? config.filter === undefined
      : configuredSources.has(filterText);
  const first = (params: URLSearchParams, name: string): string | undefined =>
    widgetUrl.read(params, name, [])[0];
  const remove = (params: URLSearchParams, name: string): URLSearchParams =>
    first(params, name) === undefined
      ? params
      : widgetUrl.write(params, name, [], []);
  const set = (
    params: URLSearchParams,
    name: string,
    values: readonly string[],
  ): URLSearchParams => widgetUrl.write(params, name, values, []);
  const writeAnchorDate = (
    params: URLSearchParams,
    anchorDate: string | undefined,
  ): URLSearchParams =>
    anchorDate === undefined
      ? remove(params, "anchor_date")
      : set(params, "anchor_date", [anchorDate]);

  return {
    readFilters: (params) => {
      const filterText =
        first(params, "filter") ??
        (first(params, filterClearedParamName) === "true"
          ? undefined
          : config.filter);
      return normalizeTransactionFilters({
        classes: readAllowedValues(
          widgetUrl.read(params, "class", defaultClasses),
          transactionClasses,
        ),
        ...(filterText !== undefined ? { filterText } : {}),
        search: widgetUrl.read(params, "q", defaultSearch)[0],
      });
    },
    writeFilters: (params, filters) => {
      const normalized = normalizeTransactionFilters(filters);
      let next = params;
      for (const name of [...filterParamNames, filterClearedParamName]) {
        next = remove(next, name);
      }
      next = widgetUrl.write(
        next,
        "class",
        transactionClassValues(normalized.classes),
        defaultClasses,
      );
      if (!isConfiguredSource(normalized.filterText)) {
        next =
          normalized.filterText === undefined
            ? set(next, filterClearedParamName, ["true"])
            : set(next, "filter", [normalized.filterText]);
      }
      next = widgetUrl.write(
        next,
        "q",
        [normalized.search ?? ""],
        defaultSearch,
      );
      return set(next, "page", [String(defaultTransactionPage)]);
    },
    readPosition: (params) => {
      // An absent key means its configured default; an invalid one keeps the route's fallback.
      const requestedSort = first(params, "sort") ?? defaultSort;
      const requestedSortDirection =
        first(params, "sortDir") ?? defaultSortDirection;
      const sort = transactionSortOptions.includes(
        requestedSort as TransactionSort,
      )
        ? (requestedSort as TransactionSort)
        : defaultTransactionSort;
      const sortDirection = transactionSortDirectionOptions.includes(
        requestedSortDirection as TransactionSortDirection,
      )
        ? (requestedSortDirection as TransactionSortDirection)
        : defaultTransactionSortDirection;
      const anchorDate = first(params, "anchor_date")?.trim();
      return {
        // Only initiated-date descending order accepts an anchor; the browser removes an incompatible one from the URL.
        anchorDate:
          anchorDate &&
          isoDatePattern.test(anchorDate) &&
          sort === "initiated_date" &&
          sortDirection === "desc"
            ? anchorDate
            : undefined,
        page: parsePositiveInteger(
          first(params, "page") ?? null,
          defaultTransactionPage,
        ),
        pageSize: normalizeTransactionPageSize(
          parsePositiveInteger(
            first(params, "pageSize") ?? null,
            defaultTransactionPageSize,
          ),
        ),
        sort,
        sortDirection,
      };
    },
    writePage: (params, page, pageSize) =>
      set(set(params, "page", [String(page)]), "pageSize", [String(pageSize)]),
    writeAnchorDate,
    writeSort: (params, sort, sortDirection) => {
      const next = set(writeAnchorDate(params, undefined), "page", [
        String(defaultTransactionPage),
      ]);
      return sort === defaultSort && sortDirection === defaultSortDirection
        ? remove(remove(next, "sort"), "sortDir")
        : set(set(next, "sort", [sort]), "sortDir", [sortDirection]);
    },
  };
};

export const accountTransactionsUrl = (account: number | string): string => {
  const filters: TransactionFilters =
    typeof account === "number"
      ? {
          classes: [],
          expression: {
            kind: "term",
            field: "account",
            operator: ":",
            value: `#${account}`,
            entityId: true,
          },
        }
      : withTransactionFilterEntityScope(
          { classes: [] },
          "account",
          account,
          true,
        );
  return `/transactions?${writeTransactionFiltersToSearchParams(new URLSearchParams(), filters).toString()}`;
};
