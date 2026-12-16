import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import type { SetURLSearchParams } from "react-router";

import type { TransactionPageParams } from "@/api";
import type { TransactionFilters } from "@/models/transaction-filters";
import { transactionFilterSignature } from "@/models/transaction-filters";

import {
  defaultTransactionPage,
  hasTransactionListParams,
  readTransactionFiltersFromSearchParams,
  readTransactionPageFromSearchParams,
  transactionPageFromOffset,
} from "./transaction-page-position";
import { jumpToTransactionDatePage } from "./use-transactions-resource";

const isoDatePattern = /^\d{4}-\d{2}-\d{2}$/;

const formatLocalDate = (date: Date): string =>
  [date.getFullYear(), date.getMonth() + 1, date.getDate()]
    .map((part, index) =>
      index === 0
        ? String(part).padStart(4, "0")
        : String(part).padStart(2, "0"),
    )
    .join("-");

const todayLocalDate = (): string => formatLocalDate(new Date());

const shiftLocalDate = (anchorDate: string, days: -1 | 1): string => {
  const [year = 0, month = 1, day = 1] = anchorDate.split("-").map(Number);
  const localDate = new Date(0);
  localDate.setFullYear(year, month - 1, day);
  localDate.setDate(localDate.getDate() + days);
  return formatLocalDate(localDate);
};

interface UseTransactionDateJumpOptions {
  readonly blocked: boolean;
  readonly canChangeList: () => boolean;
  readonly locationKey: string;
  readonly anchorDate?: string;
  readonly page: number;
  readonly pageSize: number;
  readonly params: TransactionPageParams;
  readonly readFiltersFromSearchParams?: (
    searchParams: URLSearchParams,
  ) => TransactionFilters;
  readonly setSearchParams: SetURLSearchParams;
}

export interface TransactionDateJumpAnchor {
  readonly date: string;
  readonly page: number;
}

export const useTransactionDateJump = ({
  anchorDate,
  blocked,
  canChangeList,
  locationKey,
  page,
  pageSize,
  params,
  readFiltersFromSearchParams = readTransactionFiltersFromSearchParams,
  setSearchParams,
}: UseTransactionDateJumpOptions) => {
  const [dateJumpValue, setDateJumpValue] = useState(anchorDate ?? "");
  const [dateJumpLoading, setDateJumpLoading] = useState(false);
  const [renderedLocation, setRenderedLocation] = useState(locationKey);
  const [dateJumpAnchor, setDateJumpAnchor] = useState<
    TransactionDateJumpAnchor | undefined
  >(() => (anchorDate ? { date: anchorDate, page } : undefined));
  const activeDateJumpIdRef = useRef(0);

  const restoreFocus = useRef<HTMLButtonElement | undefined>(undefined);
  useEffect(() => {
    if (!dateJumpLoading) {
      restoreFocus.current?.focus();
      restoreFocus.current = undefined;
    }
  }, [dateJumpLoading]);

  if (renderedLocation !== locationKey) {
    setRenderedLocation(locationKey);
    setDateJumpValue(anchorDate ?? "");
    setDateJumpAnchor((current) => {
      if (!anchorDate) {
        return undefined;
      }
      return current?.date === anchorDate
        ? current
        : { date: anchorDate, page };
    });
  }

  useLayoutEffect(() => {
    return () => {
      activeDateJumpIdRef.current += 1;
      setDateJumpLoading(false);
    };
  }, [blocked, locationKey]);

  const cancelDateJump = useCallback(() => {
    activeDateJumpIdRef.current += 1;
    setDateJumpLoading(false);
    setDateJumpAnchor(undefined);
    const current = new URLSearchParams(window.location.search);
    if (current.has("anchor_date")) {
      current.delete("anchor_date");
      if (!hasTransactionListParams(current))
        current.set("page", String(defaultTransactionPage));
      setSearchParams(current, { replace: true });
      return true;
    }
    return false;
  }, [setSearchParams]);

  const jumpToDate = useCallback(
    async (anchorDate: string, trigger?: HTMLButtonElement) => {
      if (blocked || !canChangeList() || !isoDatePattern.test(anchorDate)) {
        return;
      }

      const jumpId = activeDateJumpIdRef.current + 1;
      activeDateJumpIdRef.current = jumpId;
      const startingPage = page;
      const startingPageSize = pageSize;
      const startingFilterSignature = transactionFilterSignature(
        params.filters,
      );
      let applied = false;
      setDateJumpLoading(true);
      try {
        const result = await jumpToTransactionDatePage(
          {
            ...params,
            anchorDate,
            offset: 0,
          },
          () => activeDateJumpIdRef.current === jumpId && canChangeList(),
        );
        if (!result) {
          return;
        }

        const landedPage = transactionPageFromOffset(result.offset, pageSize);
        setSearchParams((current) => {
          const currentPage = readTransactionPageFromSearchParams(current);
          const currentFilterSignature = transactionFilterSignature(
            readFiltersFromSearchParams(current),
          );
          if (
            activeDateJumpIdRef.current !== jumpId ||
            currentPage.page !== startingPage ||
            currentPage.pageSize !== startingPageSize ||
            currentFilterSignature !== startingFilterSignature
          ) {
            return current;
          }

          const next = new URLSearchParams(current);
          next.set("page", String(landedPage));
          next.set("pageSize", String(pageSize));
          next.set("anchor_date", anchorDate);
          applied = true;
          return next;
        });
        if (applied) {
          setDateJumpAnchor({ date: anchorDate, page: landedPage });
        }
      } finally {
        if (activeDateJumpIdRef.current === jumpId) {
          if (applied || canChangeList()) restoreFocus.current = trigger;
          setDateJumpLoading(false);
        }
      }
    },
    [
      blocked,
      canChangeList,
      page,
      pageSize,
      params,
      readFiltersFromSearchParams,
      setSearchParams,
    ],
  );

  const jumpToAdjacentDate = useCallback(
    (days: -1 | 1, trigger: HTMLButtonElement) => {
      const nextDate = shiftLocalDate(dateJumpValue || todayLocalDate(), days);
      setDateJumpValue(nextDate);
      void jumpToDate(nextDate, trigger);
    },
    [dateJumpValue, jumpToDate],
  );

  const jumpToToday = useCallback(
    (trigger: HTMLButtonElement) => {
      const today = todayLocalDate();
      setDateJumpValue(today);
      void jumpToDate(today, trigger);
    },
    [jumpToDate],
  );

  return {
    cancelDateJump,
    dateJumpAnchor,
    dateJumpLoading,
    dateJumpValue,
    jumpToAdjacentDate,
    jumpToDate,
    jumpToToday,
    setDateJumpValue,
  };
};
