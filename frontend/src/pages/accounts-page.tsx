import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsContext } from "@/features/app-shell";
import { WidgetHost } from "@/features/widget-host";
import { accountsPageDefinition } from "@/models/page-definition";

// Header slots exist only for a primary widget to fill; without one the widgets render their controls inline.
const offersHeaderSlots = accountsPageDefinition.primary_widget !== undefined;

export const AccountsPage = () => {
  const [actionsSlot, setActionsSlot] = useState<HTMLDivElement | null>(null);
  const [toolbarSlot, setToolbarSlot] = useState<HTMLDivElement | null>(null);
  const headerSlots = useMemo(
    () => ({ actions: actionsSlot, toolbar: toolbarSlot }),
    [actionsSlot, toolbarSlot],
  );

  return (
    <section className={fixedPageClassName} aria-labelledby="accounts-title">
      <PageHeader
        title={accountsPageDefinition.title}
        titleId="accounts-title"
        eyebrow="Chart of accounts"
        help={
          <PageHelp label="Accounts help">
            Hierarchical account paths, types, currencies, balances, and hidden
            state.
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
        <WidgetHost definition={accountsPageDefinition} />
      </PageHeaderSlotsContext>
    </section>
  );
};
