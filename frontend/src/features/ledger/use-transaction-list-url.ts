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
import { evictTransactionFilterPages, getPagesSnapshot } from "@/store";

import {
  prefillTransactionListUrl,
  readLiveSearchParams,
  readTransactionFiltersFromSearchParams,
} from "./transaction-page-position";

export const withMemberScope = (name: string, filters: TransactionFilters) =>
  addRequiredTransactionFilterMembership(
    withoutTransactionFilterMembership(filters, "member"),
    "member",
    name,
  );

export const useTransactionListUrl = (
  config: TransactionsFullConfig,
  member?: Member,
) => {
  const memberScope = member && JSON.stringify([member.member_id, member.name]);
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
      const record =
        getPagesSnapshot().records[member ? "member" : "transactions"]?.record;
      if (
        record?.notices.some(
          (n) =>
            n.widget_id === record.definition.primary_widget &&
            n.field === "filter",
        )
      ) {
        const filters = readTransactionFiltersFromSearchParams(prefilled);
        const { filterText } = member
          ? withMemberScope(member.name, filters)
          : filters;
        if (filterText) evictTransactionFilterPages(filterText, memberScope);
      }
      setSearchParams(prefilled, { replace: true });
    }
  }, [locationSearchParams, member, memberScope, prefilled, setSearchParams]);
  return {
    memberScope,
    searchParams: locationSearchParams,
    setSearchParams,
    ready,
  };
};
