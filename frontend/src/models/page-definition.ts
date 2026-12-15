import type {
  CategoryEconomicIntent,
  HouseholdFlowReportQuery,
  ListAccountsQuery,
  ListCategoriesQuery,
  ListMembersQuery,
  ListRecurringDefinitionsData,
  ListTagsQuery,
  ListTransactionsQuery,
  ListTransactionTemplatesQuery,
} from "@/api";

/**
 * Coarse width hint: `full` (default) takes a whole row; adjacent `wide` and
 * `narrow` widgets share one row on wide viewports in a 3:2 proportion.
 */
export type WidgetWidth = "full" | "narrow" | "wide";

interface PageWidgetOf<TKind extends string, TConfig extends object> {
  /** Unique within the page, matching `^[a-z][a-z0-9_]*$`; keys the widget's state, URL parameters and errors. */
  readonly id: string;
  readonly kind: TKind;
  readonly width?: WidgetWidth;
  readonly config: TConfig;
}

/** The household flow report's request configuration, every field optional and named as the request names it. */
export type FlowReportWidgetConfig = HouseholdFlowReportQuery;

/** The account list's server filters, named as the account list request names them, plus its zero-standing presentation filter. */
export type AccountListWidgetConfig = Readonly<
  Pick<ListAccountsQuery, "account_type" | "include_hidden" | "q">
> & {
  /** Hides owned and party accounts whose primary native standings are all zero. */
  readonly hide_zero_balances?: boolean;
};

export type CategoryListWidgetConfig = Readonly<
  Pick<ListCategoriesQuery, "q" | "include_hidden">
> & {
  readonly economic_intent?: CategoryEconomicIntent;
};

export type TagListWidgetConfig = Readonly<
  Pick<ListTagsQuery, "q" | "include_hidden">
>;

export type MemberListWidgetConfig = Readonly<
  Pick<ListMembersQuery, "include_hidden" | "q">
>;
export type RecurringListWidgetConfig = Readonly<
  Pick<NonNullable<ListRecurringDefinitionsData["query"]>, "q">
>;
export type TemplateListWidgetConfig = Readonly<
  Pick<ListTransactionTemplatesQuery, "q">
>;

export type EmptyWidgetConfig = Readonly<Record<string, never>>;

/** Read-only recent lines link to Transactions on Overview and open detail in place in full-width Category and Tag previews. */
export interface TransactionsPreviewConfig {
  readonly form: "preview";
  /** Number of rows. */
  readonly limit: number;
}

/**
 * The full browser with detail and Edit mode, its fields named as the
 * transaction list request names them. The widget writes them into a URL that
 * carries no list parameter. A page has at most one, as its primary widget.
 */
export type TransactionsFullConfig = Readonly<
  Pick<
    ListTransactionsQuery,
    "filter" | "search" | "sort" | "sort_dir" | "transaction_class"
  >
> & {
  readonly form: "full";
};

export type TransactionsWidgetConfig =
  TransactionsFullConfig | TransactionsPreviewConfig;

/** A page widget as plain JSON data: a kind plus that kind's configuration. */
export type PageWidget =
  | PageWidgetOf<"account_list", AccountListWidgetConfig>
  | PageWidgetOf<"account_register", EmptyWidgetConfig>
  | PageWidgetOf<"account_summary", EmptyWidgetConfig>
  | PageWidgetOf<"balances", EmptyWidgetConfig>
  | PageWidgetOf<"category_list", CategoryListWidgetConfig>
  | PageWidgetOf<"flow_report", FlowReportWidgetConfig>
  | PageWidgetOf<"member_list", MemberListWidgetConfig>
  | PageWidgetOf<"month_pulse", EmptyWidgetConfig>
  | PageWidgetOf<"recurring_list", RecurringListWidgetConfig>
  | PageWidgetOf<"tag_list", TagListWidgetConfig>
  | PageWidgetOf<"template_list", TemplateListWidgetConfig>
  | PageWidgetOf<"transactions", TransactionsWidgetConfig>;

export type WidgetKind = PageWidget["kind"];

export type WidgetConfig<TKind extends WidgetKind> = Extract<
  PageWidget,
  { readonly kind: TKind }
>["config"];

/** A page as plain JSON data: an identity, a heading and an ordered list of widgets. */
export interface PageDefinition {
  readonly id: string;
  readonly title: string;
  /** Id of the widget that owns the page's unprefixed URL parameters. */
  readonly primary_widget?: string;
  readonly widgets: readonly PageWidget[];
}

/** Everything a widget receives. */
export interface WidgetProps<TConfig> {
  readonly config: TConfig;
  readonly pageId: string;
  readonly widgetId: string;
}

/** Mina's default Overview. */
export const overviewPageDefinition: PageDefinition = {
  id: "overview",
  title: "Overview",
  widgets: [
    { id: "flow", kind: "flow_report", config: {} },
    { id: "balances", kind: "balances", config: {} },
    { id: "month_pulse", kind: "month_pulse", width: "narrow", config: {} },
    {
      id: "recent_activity",
      kind: "transactions",
      width: "wide",
      config: { form: "preview", limit: 8 },
    },
  ],
};

/** Mina's default Accounts. */
export const accountsPageDefinition: PageDefinition = {
  id: "accounts",
  title: "Accounts",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "account_list", config: {} }],
};

export const categoriesPageDefinition: PageDefinition = {
  id: "categories",
  title: "Categories",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "category_list", config: {} }],
};

export const tagsPageDefinition: PageDefinition = {
  id: "tags",
  title: "Tags",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "tag_list", config: {} }],
};

export const membersPageDefinition: PageDefinition = {
  id: "members",
  title: "Members",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "member_list", config: {} }],
};

export const templatesPageDefinition: PageDefinition = {
  id: "templates",
  title: "Templates",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "template_list", config: {} }],
};

/** Mina's default Transactions. */
export const transactionsPageDefinition: PageDefinition = {
  id: "transactions",
  title: "Transactions",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "transactions", config: { form: "full" } }],
};

/** Mina's default Recurring page. */
export const recurringPageDefinition: PageDefinition = {
  id: "recurring",
  title: "Recurring",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "recurring_list", config: {} }],
};

export const accountPageDefinition: PageDefinition = {
  id: "account",
  title: "Account",
  primary_widget: "register",
  widgets: [
    { id: "summary", kind: "account_summary", config: {} },
    { id: "register", kind: "account_register", config: {} },
  ],
};

export const accountGroupPageDefinition: PageDefinition = {
  id: "account_group",
  title: "Account group",
  primary_widget: "register",
  widgets: [
    { id: "summary", kind: "account_summary", config: {} },
    { id: "register", kind: "account_register", config: {} },
  ],
};

export const categoryPageDefinition: PageDefinition = {
  id: "category",
  title: "Category",
  widgets: [
    { id: "flow", kind: "flow_report", config: {} },
    {
      id: "recent",
      kind: "transactions",
      config: { form: "preview", limit: 8 },
    },
  ],
};

export const categoryGroupPageDefinition: PageDefinition = {
  id: "category_group",
  title: "Category group",
  widgets: [
    { id: "flow", kind: "flow_report", config: {} },
    {
      id: "recent",
      kind: "transactions",
      config: { form: "preview", limit: 8 },
    },
  ],
};

export const tagPageDefinition: PageDefinition = {
  id: "tag",
  title: "Tag",
  widgets: [
    { id: "flow", kind: "flow_report", config: {} },
    {
      id: "recent",
      kind: "transactions",
      config: { form: "preview", limit: 8 },
    },
  ],
};

export const tagGroupPageDefinition: PageDefinition = {
  id: "tag_group",
  title: "Tag group",
  widgets: [
    { id: "flow", kind: "flow_report", config: {} },
    {
      id: "recent",
      kind: "transactions",
      config: { form: "preview", limit: 8 },
    },
  ],
};

export const memberPageDefinition: PageDefinition = {
  id: "member",
  title: "Member",
  primary_widget: "list",
  widgets: [{ id: "list", kind: "transactions", config: { form: "full" } }],
};
