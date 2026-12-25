import { useEffect } from "react";
import { useLocation } from "react-router";

import { ReferenceDrilldownSkeleton } from "@/features/reference";
import { setLastTransactionsPageSearch } from "@/store";

import { StoredPage } from "./page-shell";
import { useBrowserPageDefinition } from "./stored-page-widgets";

export const TransactionsPage = () => {
  const location = useLocation();
  const page = useBrowserPageDefinition(
    "transactions",
    new URLSearchParams(location.search),
  );

  useEffect(() => {
    setLastTransactionsPageSearch(location.search);
  }, [location.search]);

  return (
    <StoredPage
      pageId="transactions"
      resource={page}
      reserveEyebrow
      reserveToolbar
      fallbackTitle="Transactions"
      titleId="transactions-title"
      skeleton={<ReferenceDrilldownSkeleton />}
    />
  );
};
