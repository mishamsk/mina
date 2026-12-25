import { useCallback, useContext, useEffect, useMemo, useState } from "react";

import { apiErrorMessage, getMember, type Member } from "@/api";
import {
  type WidgetControls,
  WidgetDefaultsPendingContext,
} from "@/features/widget-url";
import {
  addRequiredTransactionFilterMembership,
  addTransactionFilterMembership,
  type TransactionFilters,
  withoutTransactionFilterMembership,
} from "@/models/transaction-filters";
import type {
  TransactionSort,
  TransactionSortDirection,
} from "@/models/transaction-sorting";
import { markTransactionFilterPagesStale } from "@/store";

import {
  listParamNames,
  prefillTransactionListUrl,
  pushTransactionList,
  readTransactionFiltersFromSearchParams,
  readTransactionPageFromSearchParams,
  type TransactionListConfig,
  writeTransactionFiltersToSearchParams,
} from "./transaction-page-position";

/** Scopes every request to the browser's Member by stable ID, so a rename or reused name never changes its rows. */
export const withMemberScope = (
  memberId: number,
  filters: TransactionFilters,
) =>
  addRequiredTransactionFilterMembership(
    withoutTransactionFilterMembership(filters, "member"),
    "member",
    `#${memberId}`,
    true,
  );

/** The answer to one entry's Member read: the Member, not found, or the failed read's API error. */
interface MemberLookup {
  readonly entry: number;
  readonly member?: Member;
  readonly notFound?: boolean;
  readonly errorMessage?: string;
}

/** The same bare list keys and operations drive both address and session controls. */
export const useTransactionListUrl = (
  config: TransactionListConfig,
  { params, currentParams, setParams }: WidgetControls,
  memberId?: number,
) => {
  const waiting = useContext(WidgetDefaultsPendingContext);
  const defaultsPending = config.form === "full" && waiting;
  // Each bare entry starts a fresh definition read, and a Member browser rereads its Member with it.
  const [entry, setEntry] = useState({ count: 0, pending: defaultsPending });
  if (entry.pending !== defaultsPending)
    setEntry({
      count: defaultsPending ? entry.count + 1 : entry.count,
      pending: defaultsPending,
    });
  const [lookup, setLookup] = useState<MemberLookup>();
  useEffect(() => {
    if (memberId === undefined) return;
    const controller = new AbortController();
    void getMember({
      path: { member_id: memberId },
      signal: controller.signal,
    }).then((result) => {
      if (controller.signal.aborted) return;
      const notFound = result.response?.status === 404;
      setLookup({
        entry: entry.count,
        member: result.data,
        notFound,
        errorMessage:
          result.data || notFound ? undefined : apiErrorMessage(result.error),
      });
    });
    return () => {
      controller.abort();
    };
  }, [entry.count, memberId]);
  const answer = lookup?.entry === entry.count ? lookup : undefined;
  const pending =
    defaultsPending || (memberId !== undefined && !answer?.member);
  // Requests scope by ID; a rename keeps the retained rows while the new name rereads searches that match it.
  const memberScope = memberId === undefined ? undefined : String(memberId);
  const names: readonly string[] = listParamNames[config.form];
  const owned = useCallback(
    (source: URLSearchParams) =>
      new URLSearchParams([...source].filter(([key]) => names.includes(key))),
    [names],
  );
  const list = useMemo(() => owned(params), [owned, params]);
  const prefilled = useMemo(
    () => (pending ? params : prefillTransactionListUrl(params, config)),
    [config, params, pending],
  );
  const ready = !pending && prefilled === params;
  useEffect(() => {
    if (
      prefilled === params ||
      currentParams().toString() !== params.toString()
    )
      return;
    if (config.form === "full") {
      const filters = readTransactionFiltersFromSearchParams(prefilled);
      if (filters.filterText) {
        const { filterText } =
          memberId === undefined ? filters : withMemberScope(memberId, filters);
        if (filterText)
          markTransactionFilterPagesStale(filterText, memberScope);
      }
    }
    setParams(prefilled, { replace: true });
  }, [
    config.form,
    currentParams,
    memberId,
    memberScope,
    params,
    prefilled,
    setParams,
  ]);
  const readFilters = useCallback(
    (source: URLSearchParams) => {
      const filters = readTransactionFiltersFromSearchParams(source);
      return memberId === undefined
        ? filters
        : withoutTransactionFilterMembership(filters, "member");
    },
    [memberId],
  );
  const filters = useMemo(() => readFilters(list), [list, readFilters]);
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
      change: "list" | "page" | "resetPage" = "list",
    ) => {
      if (!ready) return;
      const paging = change === "page";
      if (!paging) {
        editor?.cancelDateJump();
        next.set("page", "1");
      }
      if (!paging || editor?.historical) next.delete("anchor_date");
      editor?.clearTransactionSelection();
      const target = currentParams();
      for (const key of names) target.delete(key);
      for (const [key, value] of owned(next)) target.append(key, value);
      // Commit the requested page before another click reads the footer.
      pushTransactionList(target, setParams, {
        flushSync: paging,
        replace: change === "resetPage",
      });
    };
    const current = () => owned(currentParams());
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
      addEntity: (kind: "category" | "tag" | "member", value: string) =>
        updateFilters(
          addTransactionFilterMembership(readFilters(current()), kind, value),
        ),
      onSearchChange: (search: string) =>
        updateFilters({ ...readFilters(current()), search }),
      onChange: (next: TransactionFilters) => {
        if (canChange()) updateFilters(next);
      },
      onTransactionClassesChange: (classes: TransactionFilters["classes"]) => {
        if (canChange()) updateFilters({ ...readFilters(current()), classes });
      },
      clear: () => {
        const { classes, search } = readFilters(current());
        if (canChange()) updateFilters({ classes, search });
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
    position,
    bare: list.size === 0,
    memberLookup: {
      answered: answer !== undefined,
      errorMessage: lookup?.errorMessage,
      notFound: lookup?.notFound === true,
      retry: () => {
        setEntry((current) => ({ ...current, count: current.count + 1 }));
      },
    },
    memberName: lookup?.member?.name,
    memberScope,
    ready,
  };
};

export type TransactionListActions = ReturnType<
  ReturnType<typeof useTransactionListUrl>["operations"]
>;
