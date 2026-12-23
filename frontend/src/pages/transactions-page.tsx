import { useEffect, useMemo, useState } from "react";
import { useLocation } from "react-router";

import { PageHelp } from "@/components/page-help";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { ReferenceDrilldownSkeleton } from "@/features/reference";
import { PageCommandsContext, usePageCommands } from "@/features/widget-frame";
import { setLastTransactionsPageSearch } from "@/store";

import { PageHeaderAction } from "./page-header-action";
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
  const action = definition?.header?.action;
  // The toolbar slot exists only for a primary widget to fill; without one the widgets render their controls inline.
  const offersHeaderSlots = definition?.primary_widget !== undefined;
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: null, toolbar: toolbarSlot }),
    [toolbarSlot],
  );
  const { commands, registry } = usePageCommands();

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
        eyebrow="Ledger"
        help={
          <PageHelp label="Transactions help">
            Read-only transaction lines open full detail on click, Enter, or
            Space. Edit mode adds quick changes and eligible amount inputs.
          </PageHelp>
        }
        actions={
          action ? (
            <PageHeaderAction action={action} commands={commands} />
          ) : undefined
        }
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

      <PageCommandsContext value={registry}>
        <PageHeaderSlotsContext
          value={offersHeaderSlots ? headerSlots : undefined}
        >
          <StoredPageWidgets
            resource={page}
            skeleton={<ReferenceDrilldownSkeleton />}
          />
        </PageHeaderSlotsContext>
      </PageCommandsContext>
    </section>
  );
};
