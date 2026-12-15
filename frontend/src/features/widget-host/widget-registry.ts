import type { ComponentType } from "react";

import { AccountListWidget } from "@/features/accounts";
import { CategoryListWidget } from "@/features/categories";
import { HouseholdFlowWidget } from "@/features/entity-overviews";
import { TransactionsWidget } from "@/features/ledger";
import { MemberListWidget } from "@/features/members";
import { BalancesWidget, MonthPulseWidget } from "@/features/overview";
import { RecurringListWidget } from "@/features/recurring";
import { TagListWidget } from "@/features/tags";
import { TemplateListWidget } from "@/features/templates";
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
  category_list: CategoryListWidget,
  flow_report: HouseholdFlowWidget,
  month_pulse: MonthPulseWidget,
  member_list: MemberListWidget,
  recurring_list: RecurringListWidget,
  tag_list: TagListWidget,
  template_list: TemplateListWidget,
  transactions: TransactionsWidget,
};
