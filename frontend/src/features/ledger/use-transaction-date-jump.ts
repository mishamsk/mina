import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import type { SetURLSearchParams } from "react-router";

import { refreshListResource, retryListResource } from "@/store/widgets";

import {
  defaultTransactionPage,
  hasTransactionListParams,
  pushTransactionList,
  readLiveSearchParams,
  transactionPageFromOffset,
} from "./transaction-page-position";
import {
  fetchTransactionList,
  type TransactionListRequest,
  transactionListResource,
  transactionRequestKey,
} from "./use-transaction-preview-resource";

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
  readonly params?: TransactionListRequest;
  readonly setSearchParams: SetURLSearchParams;
}

export interface TransactionDateJumpAnchor {
  readonly date: string;
  readonly before?: number;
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
  setSearchParams,
}: UseTransactionDateJumpOptions) => {
  const [dateJumpValue, setDateJumpValue] = useState(anchorDate ?? "");
  const [dateJumpLoading, setDateJumpLoading] = useState(false);
  // A rejected jump stays explained beside the control until the next jump or list change.
  const [dateJumpError, setDateJumpError] = useState<string>();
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

  if (blocked && dateJumpLoading) {
    setDateJumpLoading(false);
    setDateJumpValue(anchorDate ?? "");
  }
  if (renderedLocation !== locationKey) {
    setRenderedLocation(locationKey);
    setDateJumpValue(anchorDate ?? "");
    setDateJumpError(undefined);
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
      if (
        !params ||
        blocked ||
        !canChangeList() ||
        !isoDatePattern.test(anchorDate)
      ) {
        return;
      }

      const jumpId = activeDateJumpIdRef.current + 1;
      activeDateJumpIdRef.current = jumpId;
      let applied = false;
      setDateJumpLoading(true);
      setDateJumpError(undefined);
      try {
        const active = () =>
          activeDateJumpIdRef.current === jumpId && canChangeList();
        const request = { ...params, anchorDate, offset: 0 };
        let result;
        try {
          result = await fetchTransactionList(request);
        } catch (error) {
          if (active()) {
            setDateJumpError(
              error instanceof Error ? error.message : String(error),
            );
            retryListResource("transactionList", transactionRequestKey(params));
          }
          return;
        }
        if (!active()) return;
        const landing = transactionRequestKey({
          ...request,
          offset: result.offset,
        });
        const before = transactionListResource(landing).generation;
        if (landing === transactionRequestKey(params))
          void refreshListResource("transactionList", landing);
        const landedPage = transactionPageFromOffset(result.offset, pageSize);
        const next = readLiveSearchParams();
        next.set("page", String(landedPage));
        next.set("pageSize", String(pageSize));
        next.set("anchor_date", anchorDate);
        pushTransactionList(next, setSearchParams);
        applied = true;
        setDateJumpAnchor({ date: anchorDate, page: landedPage, before });
      } finally {
        if (activeDateJumpIdRef.current === jumpId) {
          if (applied || canChangeList()) restoreFocus.current = trigger;
          setDateJumpLoading(false);
        }
      }
    },
    [blocked, canChangeList, pageSize, params, setSearchParams],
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
    dateJumpError,
    dateJumpLoading,
    dateJumpValue,
    jumpToAdjacentDate,
    jumpToDate,
    jumpToToday,
    setDateJumpValue,
  };
};
