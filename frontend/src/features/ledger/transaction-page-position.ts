import type { TransactionClass } from "@/api";
import type { TransactionsFullConfig } from "@/models/page-definition";
import {
  normalizeTransactionFilters,
  transactionClasses,
  type TransactionFilters,
  withTransactionFilterEntityScope,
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

/** Maps a list parameter name to its URL key, such as a widget's scoped name. */
export type TransactionListParamName = (name: string) => string;

const unscopedParamName: TransactionListParamName = (name) => name;

/** Every list parameter a transaction browser owns; overlay parameters such as `transaction` and `entry` are not among them. */
const transactionListParamNames = [
  "filter",
  "class",
  "q",
  "sort",
  "sortDir",
  "page",
  "pageSize",
  "anchor_date",
] as const;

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
  paramName: TransactionListParamName = unscopedParamName,
): {
  readonly page: number;
  readonly pageSize: number;
  readonly sort: TransactionSort;
  readonly sortDirection: TransactionSortDirection;
} => {
  const page = parsePositiveInteger(
    searchParams.get(paramName("page")),
    defaultTransactionPage,
  );
  const requestedPageSize = parsePositiveInteger(
    searchParams.get(paramName("pageSize")),
    defaultTransactionPageSize,
  );
  const requestedSort = searchParams.get(paramName("sort"));
  const requestedSortDirection = searchParams.get(paramName("sortDir"));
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

const readAllowedParams = <T extends string>(
  searchParams: URLSearchParams,
  name: string,
  allowed: readonly T[],
): readonly T[] => {
  const allowedSet = new Set<T>(allowed);
  return searchParams
    .getAll(name)
    .filter((value): value is T => allowedSet.has(value as T));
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
  paramName: TransactionListParamName = unscopedParamName,
): string | undefined =>
  readPatternParam(searchParams, paramName("anchor_date"), isoDatePattern);

export const readTransactionFiltersFromSearchParams = (
  searchParams: URLSearchParams,
  paramName: TransactionListParamName = unscopedParamName,
): TransactionFilters => {
  const filterText = searchParams.get(paramName("filter"));
  return normalizeTransactionFilters({
    classes: readAllowedParams<TransactionClass>(
      searchParams,
      paramName("class"),
      transactionClasses,
    ),
    ...(filterText !== null ? { filterText } : {}),
    search: readTextParam(searchParams, paramName("q")),
  });
};

export const readLiveSearchParams = (): URLSearchParams =>
  new URLSearchParams(window.location.search);

export const writeTransactionFiltersToSearchParams = (
  searchParams: URLSearchParams,
  filters: Partial<TransactionFilters>,
  options: {
    readonly paramName?: TransactionListParamName;
    readonly resetPage?: boolean;
  } = {},
): URLSearchParams => {
  const paramName = options.paramName ?? unscopedParamName;
  const normalized = normalizeTransactionFilters(filters);
  const next = new URLSearchParams(searchParams);

  for (const name of filterParamNames) {
    next.delete(paramName(name));
  }

  for (const transactionClass of normalized.classes) {
    next.append(paramName("class"), transactionClass);
  }
  const setIfPresent = (name: string, value: string | undefined) => {
    if (value !== undefined) {
      next.set(paramName(name), value);
    }
  };
  setIfPresent("filter", normalized.filterText);
  setIfPresent("q", normalized.search);

  if (options.resetPage ?? true) {
    next.set(paramName("page"), String(defaultTransactionPage));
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

/** One transaction browser's list URL state under one parameter naming; writes preserve every parameter the browser does not own. */
export interface TransactionListUrl {
  readonly readFilters: (params: URLSearchParams) => TransactionFilters;
  /** Writes the filters and returns to the first page. */
  readonly writeFilters: (
    params: URLSearchParams,
    filters: Partial<TransactionFilters>,
  ) => URLSearchParams;
  readonly readPosition: (params: URLSearchParams) => TransactionListPosition;
  /** Writes both page and page size. */
  readonly writePage: (
    params: URLSearchParams,
    page: number,
    pageSize: number,
  ) => URLSearchParams;
  readonly writeAnchorDate: (
    params: URLSearchParams,
    anchorDate: string | undefined,
  ) => URLSearchParams;
  /** Writes both sort keys, dropping the date anchor and returning to the first page. */
  readonly writeSort: (
    params: URLSearchParams,
    sort: TransactionSort,
    sortDirection: TransactionSortDirection,
  ) => URLSearchParams;
}

/** The Transactions list URL semantics with every list parameter named through `paramName`. */
export const transactionListUrl = (
  paramName: TransactionListParamName = unscopedParamName,
): TransactionListUrl => {
  const writeAnchorDate = (
    params: URLSearchParams,
    anchorDate: string | undefined,
  ): URLSearchParams => {
    const next = new URLSearchParams(params);
    if (anchorDate === undefined) {
      next.delete(paramName("anchor_date"));
    } else {
      next.set(paramName("anchor_date"), anchorDate);
    }
    return next;
  };
  return {
    readFilters: (params) =>
      readTransactionFiltersFromSearchParams(params, paramName),
    writeFilters: (params, filters) =>
      writeTransactionFiltersToSearchParams(params, filters, { paramName }),
    readPosition: (params) => ({
      ...readTransactionPageFromSearchParams(params, paramName),
      anchorDate: readTransactionAnchorDateFromSearchParams(params, paramName),
    }),
    writePage: (params, page, pageSize) => {
      const next = new URLSearchParams(params);
      next.set(paramName("page"), String(page));
      next.set(paramName("pageSize"), String(pageSize));
      return next;
    },
    writeAnchorDate,
    writeSort: (params, sort, sortDirection) => {
      const next = writeAnchorDate(params, undefined);
      next.set(paramName("page"), String(defaultTransactionPage));
      next.set(paramName("sort"), sort);
      next.set(paramName("sortDir"), sortDirection);
      return next;
    },
  };
};

/** Unprefixed list parameters, as Transactions links, member drill-downs and a primary full widget use them. */
export const routeTransactionListUrl = transactionListUrl();

/**
 * Adds a full widget's configured list state to a URL that carries none of its
 * list parameters, present-but-empty ones included, keeping every other
 * parameter; otherwise, or when the configuration sets nothing, returns
 * `params` itself.
 */
export const prefillTransactionListUrl = (
  params: URLSearchParams,
  paramName: TransactionListParamName,
  config: TransactionsFullConfig,
): URLSearchParams => {
  if (transactionListParamNames.some((name) => params.has(paramName(name)))) {
    return params;
  }
  const filters = normalizeTransactionFilters({
    classes: config.transaction_class ?? [],
    ...(config.filter !== undefined ? { filterText: config.filter } : {}),
    search: config.search,
  });
  const sorted = config.sort !== undefined || config.sort_dir !== undefined;
  if (
    filters.classes.length === 0 &&
    filters.filterText === undefined &&
    filters.search === undefined &&
    !sorted
  ) {
    return params;
  }
  const next = new URLSearchParams(params);
  for (const transactionClass of filters.classes) {
    next.append(paramName("class"), transactionClass);
  }
  if (filters.filterText !== undefined) {
    next.set(paramName("filter"), filters.filterText);
  }
  if (filters.search !== undefined) {
    next.set(paramName("q"), filters.search);
  }
  next.set(paramName("page"), String(defaultTransactionPage));
  if (sorted) {
    next.set(paramName("sort"), config.sort ?? defaultTransactionSort);
    next.set(
      paramName("sortDir"),
      config.sort_dir ?? defaultTransactionSortDirection,
    );
  }
  return next;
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
