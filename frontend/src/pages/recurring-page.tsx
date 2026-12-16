import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { usePageDefinition } from "@/features/page-definitions";
import { ReferenceDrilldownSkeleton } from "@/features/reference";

import { StoredPageWidgets } from "./stored-page-widgets";

export const RecurringPage = () => {
  const page = usePageDefinition("recurring");
  const definition = page.status === "ready" ? page.definition : undefined;
  // Header slots exist only for a primary widget to fill; without one the widgets render their controls inline.
  const offersHeaderSlots = definition?.primary_widget !== undefined;
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );

  return (
    <section className={fixedPageClassName} aria-labelledby="recurring-title">
      <PageHeader
        title={definition?.title ?? "Recurring"}
        titleClassName={
          page.status === "ready" && page.source === "override"
            ? "wrap-anywhere normal-case!"
            : undefined
        }
        titleId="recurring-title"
        eyebrow="Ledger"
        help={
          <PageHelp label="Recurring help">
            Manage recurring transaction definitions. Expected transactions
            appear inline in Transactions.
          </PageHelp>
        }
        actions={
          offersHeaderSlots ? (
            <div ref={setActionsSlot} className="contents" />
          ) : undefined
        }
        toolbarLoading={page.status === "loading"}
        toolbar={
          offersHeaderSlots ? (
            <div ref={setToolbarSlot} className="contents" />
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
