import { useContext, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router";

import { apiErrorMessage, getMember, type Member } from "@/api";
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

/**
 * The full browser's URL, prefilled from its configuration on a bare entry. A Member browser also reads its Member by
 * ID on mount and on each bare entry, and waits for that read as it waits for the fresh definition.
 */
export const useTransactionListUrl = (
  config: TransactionsFullConfig,
  memberId?: number,
) => {
  const defaultsPending = useContext(WidgetDefaultsPendingContext);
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
        const { filterText } =
          memberId === undefined ? filters : withMemberScope(memberId, filters);
        if (filterText)
          markTransactionFilterPagesStale(filterText, memberScope);
      }
      setSearchParams(prefilled, { replace: true });
    }
  }, [locationSearchParams, memberId, memberScope, prefilled, setSearchParams]);
  return {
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
    searchParams: locationSearchParams,
    setSearchParams,
    ready,
  };
};
