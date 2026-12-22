import { useContext, useEffect, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { Member } from "@/api";
import { WidgetDefaultsPendingContext } from "@/features/widget-url";
import type { TransactionsFullConfig } from "@/models/page-definition";
import {
  addRequiredTransactionFilterMembership,
  type TransactionFilters,
  withoutTransactionFilterMembership,
} from "@/models/transaction-filters";
import { markTransactionFilterPagesStale } from "@/store";

import {
  prefillTransactionListUrl,
  readLiveSearchParams,
  readTransactionFiltersFromSearchParams,
} from "./transaction-page-position";

/** Scopes every request to the route's Member by stable ID, so a rename or reused name never changes its rows. */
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

export const useTransactionListUrl = (
  config: TransactionsFullConfig,
  member?: Member,
) => {
  // Requests scope by ID; a rename keeps the retained rows while the new name rereads searches that match it.
  const memberScope = member && String(member.member_id);
  const pending = useContext(WidgetDefaultsPendingContext);
  const [locationSearchParams, setSearchParams] = useSearchParams();
  // Wait through the replacement so every list action starts from the same live URL.
  const prefilled = useMemo(
    () =>
      pending
        ? locationSearchParams
        : prefillTransactionListUrl(locationSearchParams, config),
    [config, locationSearchParams, pending],
  );
  const ready = !pending && prefilled === locationSearchParams;
  useEffect(() => {
    if (
      prefilled !== locationSearchParams &&
      readLiveSearchParams().toString() === locationSearchParams.toString()
    ) {
      const filters = readTransactionFiltersFromSearchParams(prefilled);
      if (filters.filterText) {
        const { filterText } = member
          ? withMemberScope(member.member_id, filters)
          : filters;
        if (filterText)
          markTransactionFilterPagesStale(filterText, memberScope);
      }
      setSearchParams(prefilled, { replace: true });
    }
  }, [locationSearchParams, member, memberScope, prefilled, setSearchParams]);
  return {
    memberName: member?.name,
    memberScope,
    searchParams: locationSearchParams,
    setSearchParams,
    ready,
  };
};
