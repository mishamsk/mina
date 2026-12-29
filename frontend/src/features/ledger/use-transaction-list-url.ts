import { useCallback, useEffect, useMemo } from "react";

import type { WidgetControls } from "@/features/widget-url";
import {
  addTransactionFilterMembership,
  emptyTransactionFilters,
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
  writeTransactionFiltersToSearchParams,
} from "./transaction-page-position";

const filterParams = (filters: TransactionFilters) =>
  writeTransactionFiltersToSearchParams(new URLSearchParams(), filters, {
    resetPage: false,
  }).toString();

/** The same bare list keys and operations drive both address and session controls. */
export const useTransactionListUrl = (
  config: TransactionListConfig,
  {
    params,
    currentParams,
    setParams,
    setParamsInPlace,
    defaultsPending,
  }: WidgetControls,
) => {
  const names: readonly string[] = listParamNames[config.form];
  const owned = useCallback(
    (source: URLSearchParams) =>
      new URLSearchParams([...source].filter(([key]) => names.includes(key))),
    [names],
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
  const filters = useMemo(
    () => readTransactionFiltersFromSearchParams(list),
    [list],
  );
  const configured = useMemo(
    () =>
      readTransactionFiltersFromSearchParams(
        prefillTransactionListUrl(new URLSearchParams(), config),
      ),
    [config],
  );
  // A bare address stands for the configured list until prefill writes it.
  const intended = list.size === 0 ? configured : filters;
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
      for (const key of names) target.delete(key);
      for (const [key, value] of owned(next)) target.append(key, value);
      // Commit the requested page before another click reads the footer.
      setParams(target, {
        flushSync: paging,
        replace: change === "resetPage",
      });
    };
    const current = () => owned(currentParams());
    const currentFilters = () =>
      readTransactionFiltersFromSearchParams(current());
    const canChange = () => ready && (!editor || editor.canChangeList());
    const updateFilters = (next: TransactionFilters) =>
      write(
        writeTransactionFiltersToSearchParams(current(), next, {
          resetPage: false,
        }),
      );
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
      onChange: (next: TransactionFilters) => {
        if (canChange()) updateFilters(next);
      },
      onTransactionClassesChange: (classes: TransactionFilters["classes"]) => {
        if (canChange()) updateFilters({ ...currentFilters(), classes });
      },
      clear: () => {
        const { classes, search } = currentFilters();
        if (canChange()) updateFilters({ classes, search });
      },
      /** Clears the expression, the search and the classes, keeping the sort. */
      clearAll: () => {
        if (canChange()) updateFilters(emptyTransactionFilters);
      },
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
  return {
    operations,
    filters,
    intended,
    differs: filterParams(intended) !== filterParams(configured),
    position,
    bare: list.size === 0,
    ready,
  };
};

export type TransactionListActions = ReturnType<
  ReturnType<typeof useTransactionListUrl>["operations"]
>;
