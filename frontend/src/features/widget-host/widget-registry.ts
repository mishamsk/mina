import type { ComponentType } from "react";

import type { PageDefinition } from "@/api";
import {
  accountListParamNames,
  AccountListWidget,
  AccountRegisterWidget,
  AccountSummaryWidget,
  registerParamNames,
} from "@/features/accounts";
import { CategoryListWidget } from "@/features/categories";
import { FlowReportWidget } from "@/features/entity-overviews";
import { DividerWidget, MarkdownWidget } from "@/features/layout-widgets";
import { TransactionsWidget } from "@/features/ledger";
import { listParamNames } from "@/features/ledger/transaction-page-position";
import { MemberListWidget } from "@/features/members";
import { BalancesWidget, MonthPulseWidget } from "@/features/overview";
import { PeriodControlWidget } from "@/features/period-control";
import { RecurringListWidget } from "@/features/recurring";
import {
  categoryParamNames,
  referenceParamNames,
  searchParamNames,
} from "@/features/reference";
import { SqlWidget } from "@/features/sql-widget";
import { TagListWidget } from "@/features/tags";
import { TemplateListWidget } from "@/features/templates";
import { ControlsWidget } from "@/features/widget-frame";
import type {
  WidgetConfig,
  WidgetKind,
  WidgetProps,
} from "@/models/page-definition";

export interface AddressOwner {
  readonly params: readonly string[];
  readonly wait?: "mount" | "visit";
}

type WidgetRegistry = {
  readonly [K in WidgetKind]: {
    readonly render: ComponentType<WidgetProps<WidgetConfig<K>>>;
    readonly address?: (config: WidgetConfig<K>) => AddressOwner;
  };
};

const list = (params: readonly string[]) => (): AddressOwner => ({
  params,
  wait: "mount",
});
const noAddress: AddressOwner = { params: [] };

/** Each kind owns its rendering and what it does as its page's primary widget. */
export const widgetRegistry: WidgetRegistry = {
  account_list: {
    render: AccountListWidget,
    address: list(accountListParamNames),
  },
  account_register: {
    render: AccountRegisterWidget,
    address: () => ({ params: registerParamNames }),
  },
  account_summary: { render: AccountSummaryWidget },
  balances: { render: BalancesWidget },
  category_list: {
    render: CategoryListWidget,
    address: list(categoryParamNames),
  },
  controls: { render: ControlsWidget },
  divider: { render: DividerWidget },
  flow_report: { render: FlowReportWidget },
  markdown: { render: MarkdownWidget },
  month_pulse: { render: MonthPulseWidget },
  member_list: { render: MemberListWidget, address: list(referenceParamNames) },
  period_control: { render: PeriodControlWidget },
  recurring_list: {
    render: RecurringListWidget,
    address: list(searchParamNames),
  },
  sql: { render: SqlWidget },
  tag_list: { render: TagListWidget, address: list(referenceParamNames) },
  template_list: {
    render: TemplateListWidget,
    address: list(searchParamNames),
  },
  transactions: {
    render: TransactionsWidget,
    address: ({ form }) =>
      form === "preview"
        ? noAddress
        : {
            params: listParamNames[form],
            wait: form === "full" ? "visit" : undefined,
          },
  },
};

const ownerFor = <K extends WidgetKind>(kind: K, config: WidgetConfig<K>) =>
  widgetRegistry[kind].address?.(config) ?? noAddress;

export const addressOwner = (definition: PageDefinition): AddressOwner => {
  const primary = definition.widgets.find(
    (widget) => widget.id === definition.primary_widget,
  );
  return primary ? ownerFor(primary.kind, primary.config) : noAddress;
};

/** A row moved to the compact Controls sheet reserves no place in a shared row or the header band. */
export const widgetPlacement = (kind: WidgetKind) =>
  widgetRegistry[kind].render === ControlsWidget
    ? "compact-shell:hidden"
    : undefined;
