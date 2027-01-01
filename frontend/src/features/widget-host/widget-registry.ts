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
import { InputControlWidget } from "@/features/input-control";
import {
  DividerWidget,
  GroupWidget,
  MarkdownWidget,
} from "@/features/layout-widgets";
import { listParamNames, TransactionsWidget } from "@/features/ledger";
import { matchLinksParamNames, MatchLinksWidget } from "@/features/match-links";
import { MemberListWidget } from "@/features/members";
import { BalancesWidget, MonthPulseWidget } from "@/features/overview";
import { StatWidget } from "@/features/page-figures";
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
  group: { render: GroupWidget },
  input: { render: InputControlWidget },
  markdown: { render: MarkdownWidget },
  match_links: {
    render: MatchLinksWidget,
    address: () => ({ params: matchLinksParamNames }),
  },
  month_pulse: { render: MonthPulseWidget },
  member_list: { render: MemberListWidget, address: list(referenceParamNames) },
  period_control: { render: PeriodControlWidget },
  recurring_list: {
    render: RecurringListWidget,
    address: list(searchParamNames),
  },
  sql: { render: SqlWidget },
  stat: { render: StatWidget },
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
            wait: "visit",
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

/**
 * What a kind changes about its place in a row, the header band or a sheet: a table's controls move to the compact
 * Controls sheet, no control takes room on paper, and a divider ends its row and its sheet.
 */
export const widgetPlacement: { readonly [TKind in WidgetKind]?: string } = {
  controls: "compact-shell:hidden paper:hidden",
  // It takes back the margin of the row above, or a full sheet would leave it a blank one of its own.
  divider: "paper:-mt-2.5 paper:mb-0 paper:basis-full paper:break-after-page",
  period_control: "paper:hidden",
};
