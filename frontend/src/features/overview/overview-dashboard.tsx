import { HouseholdFlowWidget } from "@/features/entity-overviews";
import { TransactionPreviewWidget } from "@/features/ledger";

import { BalancesWidget } from "./balances-widget";
import { MonthPulseWidget } from "./month-pulse-widget";

const flowConfig = {};

export const OverviewDashboard = () => (
  <>
    <HouseholdFlowWidget
      config={flowConfig}
      pageId="overview"
      widgetId="flow"
    />
    <BalancesWidget />
    <section className="grid gap-6 xl:grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)]">
      <MonthPulseWidget />
      <TransactionPreviewWidget limit={8} />
    </section>
  </>
);
