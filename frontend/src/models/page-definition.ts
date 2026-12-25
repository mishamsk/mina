import type {
  AccountRegisterWidgetConfig,
  AccountSummaryWidgetConfig,
  CategoryEconomicIntent,
  HouseholdFlowReportQuery,
  ListAccountsQuery,
  ListCategoriesQuery,
  ListMembersQuery,
  ListRecurringDefinitionsData,
  ListTagsQuery,
  ListTransactionsQuery,
  ListTransactionTemplatesQuery,
  MarkdownWidgetConfig,
  PageHeader,
  PageScope,
  PageScopeEntityKind,
  PageWidgetScope,
  SqlWidgetConfig,
  TransactionsPreviewWidgetConfig,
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
  /** `header` places a controls widget in the header band; omitted, it sits in the page. */
  readonly area?: "header";
  /** Plain-text heading replacing the kind's own; omitted, the kind's own heading, which `markdown`, `sql` and `controls` lack. */
  readonly title?: string;
  /** Whether the widget draws its heading; omitted means it does. */
  readonly show_header?: boolean;
  /** Whether a list or full browser draws its own add button; omitted means it does. */
  readonly show_add?: boolean;
  /** Whether a full-width table takes the leftover screen height; omitted means it keeps its natural height. */
  readonly fill?: boolean;
  /** The controls widget a table draws its search and filter row in; omitted, it draws none. */
  readonly controls?: string;
  /** `shell` inherits the page scope and `fixed` names one entity; omitted means the kind's default. */
  readonly scope?: PageWidgetScope;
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

/** Read-only newest lines: `compact` (default) links to Transactions, and `table` opens detail in place from its Category or Tag overview. */
export type TransactionsPreviewConfig =
  Readonly<TransactionsPreviewWidgetConfig>;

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
  | PageWidgetOf<"account_register", AccountRegisterWidgetConfig>
  | PageWidgetOf<"account_summary", AccountSummaryWidgetConfig>
  | PageWidgetOf<"balances", EmptyWidgetConfig>
  | PageWidgetOf<"category_list", CategoryListWidgetConfig>
  | PageWidgetOf<"controls", EmptyWidgetConfig>
  | PageWidgetOf<"divider", EmptyWidgetConfig>
  | PageWidgetOf<"flow_report", FlowReportWidgetConfig>
  | PageWidgetOf<"markdown", MarkdownWidgetConfig>
  | PageWidgetOf<"member_list", MemberListWidgetConfig>
  | PageWidgetOf<"month_pulse", EmptyWidgetConfig>
  | PageWidgetOf<"recurring_list", RecurringListWidgetConfig>
  | PageWidgetOf<"sql", SqlWidgetConfig>
  | PageWidgetOf<"tag_list", TagListWidgetConfig>
  | PageWidgetOf<"template_list", TemplateListWidgetConfig>
  | PageWidgetOf<"transactions", TransactionsWidgetConfig>;

export type WidgetKind = PageWidget["kind"];

export type WidgetConfig<TKind extends WidgetKind> = Extract<
  PageWidget,
  { readonly kind: TKind }
>["config"];

/** A page as plain JSON data: an identity, a heading, an optional header, an optional shell scope and ordered widgets. */
export interface PageDefinition {
  readonly id: string;
  readonly title: string;
  /** The header's one configured button, when it has one. */
  readonly header?: PageHeader;
  /** The entity a detail page takes from its URL, or one an Overview or custom page fixes; other pages omit it. */
  readonly scope?: PageScope;
  /** Id of the widget that owns the page's unprefixed URL parameters. */
  readonly primary_widget?: string;
  readonly widgets: readonly PageWidget[];
}

/** One entity input a widget resolved, from a fixed scope or the page address: a leaf or member by ID, or a group by path. */
export type ResolvedScope =
  | {
      readonly entity_kind: PageScopeEntityKind;
      readonly scope_kind: "leaf";
      readonly id: number;
    }
  | {
      readonly entity_kind: Exclude<PageScopeEntityKind, "member">;
      readonly scope_kind: "group";
      readonly path: string;
    };

/** Everything a widget receives. */
export interface WidgetProps<TConfig> {
  readonly config: TConfig;
  readonly pageId: string;
  /** The declared binding: `shell` inherits the page scope, `fixed` names its own entity; a bound widget never widens without its entity. */
  readonly scope?: PageWidgetScope;
  readonly widgetId: string;
}
