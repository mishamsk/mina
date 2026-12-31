import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
} from "react";

import {
  filterVariable,
  namesRead,
  type PageNames,
  usePageNames,
} from "@/features/page-names";
import type { WidgetControls } from "@/features/widget-url";
import type { PageRead } from "@/models/page-definition";
import {
  addTransactionFilterMembership,
  emptyTransactionFilters,
  filterVariables,
  namedFilterVariable,
  normalizeTransactionFilters,
  type TransactionFilters,
} from "@/models/transaction-filters";
import type {
  TransactionSort,
  TransactionSortDirection,
} from "@/models/transaction-sorting";

import {
  listParamNames,
  prefillTransactionListUrl,
  readTransactionFiltersFromSearchParams,
  readTransactionPageFromSearchParams,
  type TransactionListConfig,
  transactionListKey,
  writeTransactionFiltersToSearchParams,
} from "./transaction-page-position";

const filterParams = (filters: TransactionFilters) =>
  writeTransactionFiltersToSearchParams(new URLSearchParams(), filters, {
    resetPage: false,
  }).toString();

/** What a filter says: the expression of the page's filter it names, or its own. */
const filterExpression = (
  variables: PageNames["variables"],
  filterText: string | undefined,
) =>
  filterVariable(variables, namedFilterVariable(filterText))?.expression ??
  filterText;

/**
 * The same bare list keys and operations drive both address and session controls. A configured filter that names one of
 * the page's filters stays that name in them, so the list follows the variable until someone edits the filter.
 */
export const useTransactionListUrl = (
  pageRead: PageRead,
  config: TransactionListConfig,
  {
    params,
    currentParams,
    setParams,
    setParamsInPlace,
    defaultsPending,
  }: WidgetControls,
) => {
  const keys: readonly string[] = listParamNames[config.form];
  const names = usePageNames(pageRead);
  const { variables } = names;
  const owned = useCallback(
    (source: URLSearchParams) =>
      new URLSearchParams([...source].filter(([key]) => keys.includes(key))),
    [keys],
  );
  const list = useMemo(() => owned(params), [owned, params]);
  const prefilled = useMemo(
    () =>
      defaultsPending ? params : prefillTransactionListUrl(params, config),
    [config, params, defaultsPending],
  );
  const ready = !defaultsPending && prefilled === params;
  useEffect(() => {
    if (
      prefilled === params ||
      currentParams().toString() !== params.toString()
    )
      return;
    setParamsInPlace(prefilled);
  }, [currentParams, params, prefilled, setParamsInPlace]);
  const readFilters = useCallback(
    (source: URLSearchParams): TransactionFilters => {
      const written = readTransactionFiltersFromSearchParams(source);
      const filterText = filterExpression(variables, written.filterText);
      return filterText === written.filterText
        ? written
        : normalizeTransactionFilters({
            classes: written.classes,
            filterText,
            search: written.search,
          });
    },
    [variables],
  );
  const filters = useMemo(() => readFilters(list), [list, readFilters]);
  const configured = useMemo(
    () => prefillTransactionListUrl(new URLSearchParams(), config),
    [config],
  );
  // A bare address stands for the configured list until prefill writes it.
  const intendedList = list.size === 0 ? configured : list;
  const intended = useMemo(
    () => readFilters(intendedList),
    [intendedList, readFilters],
  );
  const position = readTransactionPageFromSearchParams(list);
  const { sort, sortDirection, pageSize } = position;
  const operations = (editor?: {
    canChangeList: () => boolean;
    cancelDateJump: () => void;
    clearTransactionSelection: () => void;
    historical?: boolean;
    pagingDisabledReason?: string;
  }) => {
    const write = (
      next: URLSearchParams,
      change: "list" | "page" | "resetPage" | "reset" = "list",
    ) => {
      if (!ready) return;
      const paging = change === "page";
      if (!paging) {
        editor?.cancelDateJump();
        if (change !== "reset") next.set("page", "1");
      }
      if (!paging || editor?.historical) next.delete("anchor_date");
      editor?.clearTransactionSelection();
      const target = currentParams();
      for (const key of keys) target.delete(key);
      for (const [key, value] of owned(next)) target.append(key, value);
      // The same list again is no step of its own in the history.
      if (transactionListKey(target) === transactionListKey(currentParams()))
        return;
      // Commit the requested page before another click reads the footer.
      setParams(target, {
        flushSync: paging,
        replace: change === "resetPage",
      });
    };
    const current = () => owned(currentParams());
    const currentFilters = () => readFilters(current());
    const canChange = () => ready && (!editor || editor.canChangeList());
    const updateFilters = (next: TransactionFilters) => {
      const params = writeTransactionFiltersToSearchParams(current(), next, {
        resetPage: false,
      });
      // A filter that still says the same stays as it was written, a name included.
      const written = current().get("filter");
      if (written !== null && next.filterText === currentFilters().filterText)
        params.set("filter", written);
      write(params);
    };
    const onChange = (next: TransactionFilters) => {
      if (canChange()) updateFilters(next);
    };
    const setSort = (
      field: TransactionSort,
      direction: TransactionSortDirection,
    ) => {
      if (!canChange() || (field === sort && direction === sortDirection))
        return;
      const next = current();
      next.set("sort", field);
      next.set("sortDir", direction);
      write(next);
    };
    return {
      canChange,
      resetPage: () => {
        const next = current();
        if (canChange() && readTransactionPageFromSearchParams(next).page !== 1)
          write(next, "resetPage");
      },
      /** Applies the filter again once what it names has changed. */
      reapplyFilter: () => onChange(currentFilters()),
      /** Drops every list parameter, so the table starts again from its configuration. */
      reset: () => {
        if (canChange()) write(new URLSearchParams(), "reset");
      },
      addEntity: (kind: "category" | "tag" | "member", value: string) =>
        updateFilters(
          addTransactionFilterMembership(currentFilters(), kind, value),
        ),
      onSearchChange: (search: string) =>
        updateFilters({ ...currentFilters(), search }),
      onChange,
      onTransactionClassesChange: (classes: TransactionFilters["classes"]) => {
        if (canChange()) updateFilters({ ...currentFilters(), classes });
      },
      clear: () => {
        const { classes, search } = currentFilters();
        if (canChange()) updateFilters({ classes, search });
      },
      /** Clears the expression, the search and the classes, keeping the sort. */
      clearAll: () => onChange(emptyTransactionFilters),
      onSortChange: (field: TransactionSort) => setSort(field, sortDirection),
      onSortDirectionChange: (direction: TransactionSortDirection) =>
        setSort(sort, direction),
      onPageChange: (page: number) => {
        if (!canChange() || editor?.pagingDisabledReason) return;
        const next = current();
        next.set("page", String(page));
        next.set("pageSize", String(pageSize));
        write(next, "page");
      },
      onPageSizeChange: (size: number) => {
        if (!canChange()) return;
        const next = current();
        next.set("pageSize", String(size));
        write(next);
      },
    };
  };
  /** What the filter as written asks for under the names: its expression and all that one reads. */
  const asks = (under: PageNames) => {
    const expression = filterExpression(
      under.variables,
      list.get("filter") ?? undefined,
    );
    return JSON.stringify([
      expression,
      namesRead(under, filterVariables(expression)),
    ]);
  };
  return {
    asks,
    names,
    operations,
    filters,
    intended,
    differs:
      filterParams(readTransactionFiltersFromSearchParams(intendedList)) !==
      filterParams(readTransactionFiltersFromSearchParams(configured)),
    position,
    bare: list.size === 0,
    ready,
  };
};

type TransactionList = ReturnType<typeof useTransactionListUrl>;
export type TransactionListActions = ReturnType<TransactionList["operations"]>;

/** A change of an input or a variable is a change of the filter that reads it, and goes the way of an edited one. */
export const useFilterNamesChange = (
  { asks, names }: TransactionList,
  actions: TransactionListActions,
) => {
  const seen = useRef(names);
  useLayoutEffect(() => {
    if (asks(seen.current) !== asks(names)) {
      if (!actions.canChange()) return;
      actions.reapplyFilter();
    }
    seen.current = names;
  });
};
