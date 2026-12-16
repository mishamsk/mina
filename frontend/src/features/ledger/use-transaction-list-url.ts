import { createContext, useContext, useEffect, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { TransactionsFullConfig } from "@/models/page-definition";

import {
  prefillTransactionListUrl,
  readLiveSearchParams,
} from "./transaction-page-position";

export const TransactionPrefillPendingContext = createContext(false);

export const useTransactionListUrl = (config: TransactionsFullConfig) => {
  const pending = useContext(TransactionPrefillPendingContext);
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
      setSearchParams(prefilled, { replace: true });
    }
  }, [locationSearchParams, prefilled, setSearchParams]);
  return { searchParams: locationSearchParams, setSearchParams, ready };
};
