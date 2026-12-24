import { useEffect, useMemo, useState } from "react";
import { useLocation } from "react-router";

import {
  PageHeader,
  pageHeaderProps,
  PageHeaderSlotsContext,
} from "@/features/app-shell";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import { setLastTransactionsPageSearch } from "@/store";

import {
  screenPageClassName,
  StoredPageWidgets,
  useBrowserPageDefinition,
} from "./stored-page-widgets";

export const TransactionsPage = () => {
  const location = useLocation();
  const { page } = useBrowserPageDefinition(
    "transactions",
    new URLSearchParams(location.search),
  );
  const definition = page.status === "ready" ? page.definition : undefined;
  // The toolbar slot exists only for a primary widget to fill; without one the widgets render their controls inline.
  const offersHeaderSlots = definition?.primary_widget !== undefined;
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(() => ({ toolbar: toolbarSlot }), [toolbarSlot]);

  useEffect(() => {
    setLastTransactionsPageSearch(location.search);
  }, [location.search]);

  return (
    <section
      className={screenPageClassName}
      aria-labelledby="transactions-title"
      data-transaction-detail-restore-target
      tabIndex={-1}
    >
      <PageHeader
        title={definition?.title ?? "Transactions"}
        titleClassName={
          page.status === "ready" && page.source === "override"
            ? "wrap-anywhere normal-case!"
            : undefined
        }
        titleId="transactions-title"
        {...pageHeaderProps(definition?.header, definition?.title)}
        reserveEyebrow={page.status === "loading"}
        toolbarLoading={page.status === "loading"}
        toolbar={
          offersHeaderSlots ? (
            <div
              ref={setToolbarSlot}
              className="contents"
              data-widget-slot-for={definition?.primary_widget}
            />
          ) : undefined
        }
      />

      <PageHeaderSlotsContext
        value={offersHeaderSlots ? headerSlots : undefined}
      >
        <StoredPageWidgets
          resource={page}
          skeleton={<ReferenceDrilldownSkeleton />}
        />
      </PageHeaderSlotsContext>
    </section>
  );
};
