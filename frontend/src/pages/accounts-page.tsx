import { useMemo, useState } from "react";

import { PageHelp } from "@/components/page-help";
import { fixedPageClassName } from "@/components/reference-table-frame";
import { PageHeader, PageHeaderSlotsProvider } from "@/features/app-shell";
import { WidgetHost } from "@/features/widget-host";
import { accountsPageDefinition } from "@/models/page-definition";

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
        actions={<div ref={setActionsSlot} className="contents" />}
        toolbar={<div ref={setToolbarSlot} className="contents" />}
      />

      <PageHeaderSlotsProvider slots={headerSlots}>
        <WidgetHost definition={accountsPageDefinition} />
      </PageHeaderSlotsProvider>
    </section>
  );
};
