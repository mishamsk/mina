import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { type SetURLSearchParams, useLocation } from "react-router";

import type { Transaction } from "@/api";
import { apiErrorMessage, fetchTransactionById } from "@/api";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
  WidgetIdContext,
} from "@/features/overlay-focus";
import { transactionDetailParams } from "@/features/widget-url";

import { readLiveSearchParams } from "./transaction-page-position";

const parseOptionalPositiveInteger = (
  value: string | null,
): number | undefined => {
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed < 1) {
    return undefined;
  }
  return parsed;
};

export const transactionEntrySavedEvent = "mina:transaction-entry-saved";

interface FetchedTransactionDetail {
  readonly errorMessage: string | undefined;
  readonly transaction: Transaction | undefined;
  readonly transactionId: number;
}

interface ResponseLocalDetail {
  /** The read its record comes from. */
  readonly generation: number | undefined;
  readonly locationKey: string;
  readonly navigationPending: boolean;
  readonly transaction: Transaction;
}

interface UseTransactionDetailOptions {
  /** The URL parameter holding the selected transaction; the unprefixed `transaction` unless a widget scopes it. */
  readonly detailKey: string;
  /** The read `transactions` come from, for a list whose projections offer actions. */
  readonly generation?: number;
  readonly lookupsLoaded: boolean;
  readonly onFetchedTransaction?: (transaction: Transaction) => void;
  readonly searchParams: URLSearchParams;
  readonly setSearchParams: SetURLSearchParams;
  readonly transactions: readonly Transaction[] | undefined;
}

export const useTransactionDetail = ({
  detailKey,
  generation,
  lookupsLoaded,
  onFetchedTransaction,
  searchParams,
  setSearchParams,
  transactions,
}: UseTransactionDetailOptions) => {
  const locationKey = useLocation().key;
  const widgetId = useContext(WidgetIdContext);
  const [autoFocusOnTransactionChange, setAutoFocusOnTransactionChange] =
    useState(
      () =>
        parseOptionalPositiveInteger(searchParams.get(detailKey)) !== undefined,
    );
  const [fetchedDetail, setFetchedDetail] =
    useState<FetchedTransactionDetail>();
  const [responseLocalDetail, setResponseLocalDetail] =
    useState<ResponseLocalDetail>();
  const responseLocalDetailRef = useRef(responseLocalDetail);
  const [suppressedDetailFetchId, setSuppressedDetailFetchId] = useState<
    number | undefined
  >();
  const detailOpenerRef = useRef<OverlayOpener | undefined>(undefined);
  const [sourceRowKey, setSourceRowKey] = useState<string>();
  const suppressNextRestoreFocusRef = useRef(false);
  const suppressNextTransactionChangeAutoFocusRef = useRef(false);
  const rowOpenedTransactionIdRef = useRef<number | undefined>(undefined);
  const previousSelectedTransactionIdRef = useRef<number | undefined>(
    undefined,
  );
  const selectedPersistedTransactionId = parseOptionalPositiveInteger(
    searchParams.get(detailKey),
  );
  let currentResponseLocalDetail = responseLocalDetail;
  if (
    currentResponseLocalDetail &&
    currentResponseLocalDetail.locationKey !== locationKey
  ) {
    if (currentResponseLocalDetail.navigationPending) {
      currentResponseLocalDetail = {
        ...currentResponseLocalDetail,
        locationKey,
        navigationPending: false,
      };
      setResponseLocalDetail(currentResponseLocalDetail);
    } else {
      currentResponseLocalDetail = undefined;
      setResponseLocalDetail(undefined);
    }
  }
  const projectedDetail = selectedPersistedTransactionId
    ? undefined
    : currentResponseLocalDetail;
  const selectedResponseLocalDetail = projectedDetail?.transaction;
  const selectedTransactionId =
    selectedResponseLocalDetail?.transaction_id ??
    selectedPersistedTransactionId;
  const selectedTransactionIdRef = useRef(selectedTransactionId);
  const selectedTransactionFromSnapshot = transactions?.find(
    (transaction) => transaction.transaction_id === selectedTransactionId,
  );
  // An open projection follows its occurrence into newer reads and keeps the last one that held it.
  if (
    projectedDetail &&
    selectedTransactionFromSnapshot &&
    (generation ?? 0) > (projectedDetail.generation ?? 0)
  )
    setResponseLocalDetail({
      ...projectedDetail,
      generation,
      transaction: selectedTransactionFromSnapshot,
    });
  const selectedFetchedDetail =
    fetchedDetail?.transactionId === selectedTransactionId
      ? fetchedDetail
      : undefined;
  const transaction =
    selectedResponseLocalDetail ??
    selectedFetchedDetail?.transaction ??
    selectedTransactionFromSnapshot;
  const errorMessage = transaction
    ? undefined
    : selectedFetchedDetail?.errorMessage;
  const detailNeedsFetch = Boolean(
    selectedPersistedTransactionId &&
    selectedPersistedTransactionId !== suppressedDetailFetchId &&
    !selectedTransactionFromSnapshot &&
    !selectedFetchedDetail,
  );
  const loading = detailNeedsFetch || Boolean(transaction && !lookupsLoaded);

  useLayoutEffect(() => {
    responseLocalDetailRef.current = currentResponseLocalDetail;
    selectedTransactionIdRef.current = selectedTransactionId;
  }, [currentResponseLocalDetail, selectedTransactionId]);

  const closeTransactionDetail = useCallback(
    (options: { readonly suppressFetch?: boolean } = {}) => {
      setSuppressedDetailFetchId(
        options.suppressFetch ? selectedPersistedTransactionId : undefined,
      );
      setFetchedDetail(undefined);
      setResponseLocalDetail(undefined);
      setSearchParams(
        (current) => {
          const next = new URLSearchParams(current);
          next.delete(detailKey);
          return next;
        },
        { replace: true },
      );
    },
    [detailKey, selectedPersistedTransactionId, setSearchParams],
  );

  const openTransactionDetail = useCallback(
    (
      nextTransaction: Transaction | number,
      opener?: HTMLElement,
      options: {
        readonly autoFocusOnTransactionChange?: boolean;
        readonly toggle?: boolean;
      } = {},
    ) => {
      const nextTransactionId =
        typeof nextTransaction === "number"
          ? nextTransaction
          : nextTransaction.transaction_id;
      if (
        selectedTransactionId === nextTransactionId &&
        options.toggle !== false
      ) {
        closeTransactionDetail();
        const restoreOpener = opener
          ? captureOverlayOpener(opener)
          : detailOpenerRef.current;
        window.requestAnimationFrame(() => {
          restoreOverlayOpener(restoreOpener);
        });
        return;
      }

      setAutoFocusOnTransactionChange(
        options.autoFocusOnTransactionChange ?? false,
      );
      const next = readLiveSearchParams();
      const details = transactionDetailParams(next);
      for (const [key] of details) next.delete(key);
      rowOpenedTransactionIdRef.current = nextTransactionId;
      detailOpenerRef.current = opener
        ? captureOverlayOpener(opener)
        : undefined;
      setSourceRowKey(detailOpenerRef.current?.rowKey);
      if (
        typeof nextTransaction !== "number" &&
        nextTransaction.transaction_id < 0 &&
        nextTransaction.recurring_definition_id != null
      ) {
        setFetchedDetail(undefined);
        setResponseLocalDetail({
          generation,
          locationKey,
          navigationPending: true,
          transaction: nextTransaction,
        });
        setSearchParams(next, {
          replace: details.length > 0 || selectedTransactionId !== undefined,
        });
        return;
      }
      if (
        selectedTransactionId === nextTransactionId &&
        details.length === 1 &&
        details[0]?.[0] === detailKey &&
        parseOptionalPositiveInteger(details[0][1]) === nextTransactionId
      )
        return;

      setSuppressedDetailFetchId(undefined);
      setResponseLocalDetail(undefined);
      detailOpenerRef.current = captureOverlayOpener(
        opener ?? document.activeElement,
      );
      setSourceRowKey(detailOpenerRef.current.rowKey);
      next.set(detailKey, String(nextTransactionId));
      setSearchParams(next, {
        replace: details.length > 0 || selectedTransactionId !== undefined,
      });
    },
    [
      closeTransactionDetail,
      detailKey,
      generation,
      locationKey,
      selectedTransactionId,
      setSearchParams,
    ],
  );

  const refreshSelectedTransactionDetail = useCallback(
    async (
      transactionId: number,
      nextTransaction?: Transaction,
    ): Promise<Transaction | undefined> => {
      if (selectedTransactionId !== transactionId) {
        return undefined;
      }

      if (nextTransaction) {
        setFetchedDetail({
          errorMessage: undefined,
          transaction: nextTransaction,
          transactionId,
        });
        return nextTransaction;
      }

      const result = await fetchTransactionById(transactionId);
      if (result.data) {
        onFetchedTransaction?.(result.data);
        setFetchedDetail({
          errorMessage: undefined,
          transaction: result.data,
          transactionId,
        });
        return result.data;
      }

      setFetchedDetail({
        errorMessage: apiErrorMessage(result.error),
        transaction: undefined,
        transactionId,
      });
      return undefined;
    },
    [onFetchedTransaction, selectedTransactionId],
  );

  const refreshSelectedProjectedTransactionDetail = useCallback(
    (
      deferredTransactionId: Transaction["transaction_id"],
      recurringDefinitionId: NonNullable<
        Transaction["recurring_definition_id"]
      >,
      refreshedTransactions: readonly Transaction[],
      options: {
        readonly autoFocusOnTransactionChange?: boolean;
        readonly onlyIfSourceSelected?: boolean;
      } = {},
    ) => {
      const currentResponseLocalDetail = responseLocalDetailRef.current;
      if (
        options.autoFocusOnTransactionChange !== undefined &&
        currentResponseLocalDetail?.transaction.recurring_definition_id ===
          recurringDefinitionId &&
        currentResponseLocalDetail.transaction.transaction_id ===
          deferredTransactionId
      ) {
        suppressNextTransactionChangeAutoFocusRef.current =
          !options.autoFocusOnTransactionChange;
        setAutoFocusOnTransactionChange(options.autoFocusOnTransactionChange);
      }
      setResponseLocalDetail((current) => {
        if (
          !current ||
          current.transaction.recurring_definition_id !==
            recurringDefinitionId ||
          (options.onlyIfSourceSelected === true &&
            current.transaction.transaction_id !== deferredTransactionId)
        ) {
          return current;
        }

        const nextTransaction =
          current.transaction.transaction_id === deferredTransactionId
            ? refreshedTransactions.find(
                (candidate) =>
                  candidate.recurring_definition_id === recurringDefinitionId &&
                  candidate.recurring_projection_is_next === true,
              )
            : refreshedTransactions.find(
                (candidate) =>
                  candidate.transaction_id ===
                  current.transaction.transaction_id,
              );
        if (!nextTransaction) {
          suppressNextRestoreFocusRef.current = true;
          return undefined;
        }
        return { ...current, transaction: nextTransaction };
      });
    },
    [],
  );

  const restoreDetailFocus = useCallback((force = false) => {
    if (suppressNextRestoreFocusRef.current && !force) {
      suppressNextRestoreFocusRef.current = false;
      return;
    }
    suppressNextRestoreFocusRef.current = false;
    restoreOverlayOpener(detailOpenerRef.current);
  }, []);

  const isTransactionDetailSelected = useCallback(
    (transactionId: Transaction["transaction_id"]) =>
      selectedTransactionIdRef.current === transactionId,
    [],
  );

  useEffect(
    () => () => {
      selectedTransactionIdRef.current = undefined;
    },
    [],
  );

  useEffect(() => {
    if (
      !selectedPersistedTransactionId ||
      selectedPersistedTransactionId === suppressedDetailFetchId ||
      selectedTransactionFromSnapshot ||
      selectedFetchedDetail
    ) {
      return;
    }

    let active = true;

    void fetchTransactionById(selectedPersistedTransactionId).then((result) => {
      if (!active) {
        return;
      }

      if (result.data) {
        onFetchedTransaction?.(result.data);
        setFetchedDetail({
          errorMessage: undefined,
          transaction: result.data,
          transactionId: selectedPersistedTransactionId,
        });
        return;
      }

      setFetchedDetail({
        errorMessage: apiErrorMessage(result.error),
        transaction: undefined,
        transactionId: selectedPersistedTransactionId,
      });
    });

    return () => {
      active = false;
    };
  }, [
    selectedFetchedDetail,
    selectedTransactionFromSnapshot,
    selectedPersistedTransactionId,
    suppressedDetailFetchId,
    onFetchedTransaction,
  ]);

  useEffect(() => {
    const panelWasOpen = previousSelectedTransactionIdRef.current !== undefined;
    previousSelectedTransactionIdRef.current = selectedTransactionId;
    if (suppressNextTransactionChangeAutoFocusRef.current) {
      suppressNextTransactionChangeAutoFocusRef.current = false;
      return;
    }
    if (!selectedTransactionId) {
      rowOpenedTransactionIdRef.current = undefined;
      return;
    }
    if (rowOpenedTransactionIdRef.current === selectedTransactionId) {
      rowOpenedTransactionIdRef.current = undefined;
      return;
    }
    // The URL changed the selection, from the palette, a link or history. An open panel keeps the control that opened
    // it; one the URL opened belongs to the row of the transaction the URL names.
    if (!panelWasOpen || detailOpenerRef.current?.transactionId !== undefined) {
      const opener = captureOverlayOpener(undefined, {
        transactionId: selectedTransactionId,
        widgetId,
      });
      detailOpenerRef.current = opener;
      setSourceRowKey(opener.rowKey);
    }
    setAutoFocusOnTransactionChange(true);
  }, [selectedTransactionId, widgetId]);

  useEffect(() => {
    const onEntrySaved = (event: Event) => {
      const transaction = (event as CustomEvent<Transaction>).detail;
      if (transaction.transaction_id !== selectedTransactionId) {
        return;
      }
      setFetchedDetail({
        errorMessage: undefined,
        transaction,
        transactionId: transaction.transaction_id,
      });
    };
    window.addEventListener(transactionEntrySavedEvent, onEntrySaved);
    return () => {
      window.removeEventListener(transactionEntrySavedEvent, onEntrySaved);
    };
  }, [selectedTransactionId]);

  return {
    autoFocusOnTransactionChange,
    closeTransactionDetail,
    errorMessage,
    isTransactionDetailSelected,
    loading,
    openTransactionDetail,
    projectionGeneration: projectedDetail?.generation,
    refreshSelectedProjectedTransactionDetail,
    refreshSelectedTransactionDetail,
    restoreDetailFocus,
    selectedTransactionId,
    sourceRowKey,
    transaction,
  };
};
