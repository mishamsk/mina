import type { ComponentType } from "react";

import { AccountListWidget } from "@/features/accounts";
import { HouseholdFlowWidget } from "@/features/entity-overviews";
import { TransactionsWidget } from "@/features/ledger";
import { BalancesWidget, MonthPulseWidget } from "@/features/overview";
import { RecurringListWidget } from "@/features/recurring";
import type {
  WidgetConfig,
  WidgetKind,
  WidgetProps,
} from "@/models/page-definition";

type WidgetRegistry = {
  readonly [TKind in WidgetKind]: ComponentType<
    WidgetProps<WidgetConfig<TKind>>
  >;
};

/** The only place the host learns widget kinds; each kind belongs to the feature that owns its product area. */
export const widgetRegistry: WidgetRegistry = {
  account_list: AccountListWidget,
  balances: BalancesWidget,
  flow_report: HouseholdFlowWidget,
  month_pulse: MonthPulseWidget,
  recurring_list: RecurringListWidget,
  transactions: TransactionsWidget,
};
