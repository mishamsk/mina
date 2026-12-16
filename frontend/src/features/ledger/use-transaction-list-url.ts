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
  // Reads the prefilled location in this render so the first request already uses the configured values.
  const searchParams = useMemo(
    () =>
      pending
        ? locationSearchParams
        : prefillTransactionListUrl(locationSearchParams, config),
    [config, locationSearchParams, pending],
  );
  useEffect(() => {
    if (pending) return;
    const current = readLiveSearchParams();
    const prefilled = prefillTransactionListUrl(current, config);
    if (prefilled !== current) {
      setSearchParams(prefilled, { replace: true });
    }
  }, [config, locationSearchParams, pending, setSearchParams]);
  return [searchParams, setSearchParams] as const;
};
