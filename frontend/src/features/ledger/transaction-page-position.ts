import type { SetURLSearchParams } from "react-router";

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
): string | undefined =>
  readPatternParam(searchParams, "anchor_date", isoDatePattern);

export const readTransactionFiltersFromSearchParams = (
  searchParams: URLSearchParams,
): TransactionFilters => {
  const filterText = searchParams.get("filter");
  return normalizeTransactionFilters({
    classes: readAllowedParams<TransactionClass>(
      searchParams,
      "class",
      transactionClasses,
    ),
    ...(filterText !== null ? { filterText } : {}),
    search: readTextParam(searchParams, "q"),
  });
};

export const readLiveSearchParams = (): URLSearchParams =>
  new URLSearchParams(window.location.search);

/** Transaction detail is exclusive across the page's primary and scoped widget keys. */
export const transactionDetailParams = (params: URLSearchParams) =>
  Array.from(params).filter(([key]) =>
    /^(?:[a-z][a-z0-9_]*\.)?transaction$/.test(key),
  );

/** Back dismisses the top overlay onto the updated list. Keep both writes synchronous. */
export const pushTransactionList = (
  next: URLSearchParams,
  setSearchParams: SetURLSearchParams,
) => {
  const overlay = next.has("entry")
    ? "entry"
    : transactionDetailParams(next)[0]?.[0];
  if (overlay) {
    const background = new URLSearchParams(next);
    background.delete(overlay);
    setSearchParams(background, { replace: true });
  }
  setSearchParams(next);
};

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
    next.delete("anchor_date");
    next.set("page", String(defaultTransactionPage));
  }

  return next;
};

/** Every list parameter of the Transactions browser; overlay parameters such as `transaction` and `entry` are not among them. */
export const transactionListParamNames = [
  "filter",
  "class",
  "q",
  "sort",
  "sortDir",
  "page",
  "pageSize",
  "anchor_date",
] as const;

export const transactionListKey = (params: URLSearchParams): string =>
  JSON.stringify(transactionListParamNames.map((name) => params.getAll(name)));

export const transactionDefaultsLoadingLabel = "Loading transaction defaults";

/** Whether a location carries any Transactions browser list parameter, present-but-empty ones included. */
export const hasTransactionListParams = (params: URLSearchParams): boolean =>
  transactionListParamNames.some((name) => params.has(name));

/**
 * Adds a full Transactions widget's configured list state to a URL that
 * carries none of the list parameters, present-but-empty ones included,
 * keeping every other parameter; otherwise, or when the configuration sets
 * nothing, returns `params` itself.
 */
export const prefillTransactionListUrl = (
  params: URLSearchParams,
  config: TransactionsFullConfig,
): URLSearchParams => {
  if (hasTransactionListParams(params)) {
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
    next.append("class", transactionClass);
  }
  if (filters.filterText !== undefined) {
    next.set("filter", filters.filterText);
  }
  if (filters.search !== undefined) {
    next.set("q", filters.search);
  }
  next.set("page", String(defaultTransactionPage));
  if (sorted) {
    next.set("sort", config.sort ?? defaultTransactionSort);
    next.set("sortDir", config.sort_dir ?? defaultTransactionSortDirection);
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
