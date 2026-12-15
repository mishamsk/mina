import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { WidgetHost } from "@/features/widget-host";
import { recurringPageDefinition } from "@/models/page-definition";

// Header slots exist only for a primary widget to fill; without one the widgets render their controls inline.
const offersHeaderSlots = recurringPageDefinition.primary_widget !== undefined;

export const RecurringPage = () => {
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );

  return (
    <section className={fixedPageClassName} aria-labelledby="recurring-title">
      <PageHeader
        title={recurringPageDefinition.title}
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
        toolbar={
          offersHeaderSlots ? (
            <div ref={setToolbarSlot} className="contents" />
          ) : undefined
        }
      />

      <PageHeaderSlotsContext
        value={offersHeaderSlots ? headerSlots : undefined}
      >
        <WidgetHost definition={recurringPageDefinition} />
      </PageHeaderSlotsContext>
    </section>
  );
};
