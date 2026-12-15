import { useEffect, useMemo } from "react";
import { useSearchParams } from "react-router";

import type { TransactionsFullConfig } from "@/models/page-definition";

import {
  prefillTransactionListUrl,
  readLiveSearchParams,
} from "./transaction-page-position";

export const useTransactionListUrl = (config: TransactionsFullConfig) => {
  const [locationSearchParams, setSearchParams] = useSearchParams();
  // Reads the prefilled location in this render so the first request already uses the configured values.
  const searchParams = useMemo(
    () => prefillTransactionListUrl(locationSearchParams, config),
    [config, locationSearchParams],
  );
  useEffect(() => {
    const current = readLiveSearchParams();
    const prefilled = prefillTransactionListUrl(current, config);
    if (prefilled !== current) {
      setSearchParams(prefilled, { replace: true });
    }
  }, [config, locationSearchParams, setSearchParams]);
  return [searchParams, setSearchParams] as const;
};
