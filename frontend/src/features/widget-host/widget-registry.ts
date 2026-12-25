import type { ComponentType } from "react";

import {
  AccountListWidget,
  AccountRegisterWidget,
  AccountSummaryWidget,
} from "@/features/accounts";
import { CategoryListWidget } from "@/features/categories";
import { FlowReportWidget } from "@/features/entity-overviews";
import { DividerWidget, MarkdownWidget } from "@/features/layout-widgets";
import { TransactionsWidget } from "@/features/ledger";
import { MemberListWidget } from "@/features/members";
import { BalancesWidget, MonthPulseWidget } from "@/features/overview";
import { PeriodControlWidget } from "@/features/period-control";
import { RecurringListWidget } from "@/features/recurring";
import { SqlWidget } from "@/features/sql-widget";
import { TagListWidget } from "@/features/tags";
import { TemplateListWidget } from "@/features/templates";
import { ControlsWidget } from "@/features/widget-frame";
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
  account_register: AccountRegisterWidget,
  account_summary: AccountSummaryWidget,
  balances: BalancesWidget,
  category_list: CategoryListWidget,
  controls: ControlsWidget,
  divider: DividerWidget,
  flow_report: FlowReportWidget,
  markdown: MarkdownWidget,
  month_pulse: MonthPulseWidget,
  member_list: MemberListWidget,
  period_control: PeriodControlWidget,
  recurring_list: RecurringListWidget,
  sql: SqlWidget,
  tag_list: TagListWidget,
  template_list: TemplateListWidget,
  transactions: TransactionsWidget,
};

/** A row moved to the compact Controls sheet reserves no place in a shared row or the header band. */
export const widgetPlacement = (kind: WidgetKind) =>
  widgetRegistry[kind] === ControlsWidget ? "compact-shell:hidden" : undefined;
