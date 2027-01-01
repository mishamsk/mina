import {
  Archive,
  Chart,
  Check,
  EyeOff,
  Folder,
  Hash,
  InfoBox,
  Plus,
  SettingsCog2,
  User,
  Wallet,
} from "pixelarticons/react";
import {
  type ComponentType,
  type KeyboardEvent,
  type ReactNode,
  type SVGProps,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  parsePath,
  resolvePath,
  type To,
  useLocation,
  useNavigate,
} from "react-router";
import { caseFold } from "unicode-case-folding";

import {
  type AccountSearchItem,
  allTransactionLifecycles,
  apiErrorMessage,
  type CategorySearchItem,
  fetchTransactionPage,
  getTransactionTemplate,
  type MemberSearchItem,
  searchAccounts,
  searchCategories,
  searchMembers,
  searchTags,
  searchTransactionTemplates,
  startDatabaseBackupRun,
  type TagSearchItem,
  type Transaction,
  type TransactionTemplateSearchItem,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Tooltip } from "@/components/tooltip";
import { Kbd } from "@/components/ui/kbd";
import { Skeleton } from "@/components/ui/skeleton";
import {
  commandDestinations,
  DestinationEntitiesContext,
} from "@/features/app-shell/destinations";
import { useShell } from "@/features/app-shell/shell-context";
import {
  accountTransactionsUrl,
  AmountText,
  buildLookupMaps,
  captureTransactionEntryLaunchContext,
  ClassIcon,
  displayAmountKey,
  displayStatusLabel,
  formatInitiatedDate,
  FqnPath,
  lineDisplayAmounts,
  lineMemo,
  lineStatus,
  MorePartsIndicator,
  refreshLedgerLookups,
  StatusIcon,
  transactionAccountFqnContext,
  transactionClassLabel,
  transactionHasMoreParts,
  transactionPartsLabel,
} from "@/features/ledger";
import { formatDecimalAmount } from "@/features/ledger/format";
import { useReviewCount } from "@/features/match-links";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import {
  startExchangeRateLoad,
  startInflationIndexLoad,
} from "@/features/report-loads";
import { useTransactionTemplatesResource } from "@/features/templates/use-transaction-templates-resource";
import { useElementOverflow } from "@/hooks/use-element-overflow";
import { cn } from "@/lib/utils";
import {
  defaultTransactionSort,
  defaultTransactionSortDirection,
} from "@/models/transaction-sorting";
import type { TransactionEntryType } from "@/models/ui-state";
import {
  closeCommandPalette,
  getTransactionEntryPanelSnapshot,
  leavesPageInstance,
  openKeyboardShortcuts,
  openTransactionEntryPanel,
  openTransactionEntryTemplate,
  setTransactionEditModeEnabled,
  toggleTransactionEditMode,
  useCommandPaletteView,
  useLastTransactionsPageSearch,
  useLedgerLookupsView,
  useTransactionEditModeAvailable,
} from "@/store";
import { currencyDisplayMarker } from "@/utils/currency";

type PixelIcon = ComponentType<SVGProps<SVGSVGElement>>;

type CommandGroup =
  | "Accounts"
  | "Actions"
  | "Categories"
  | "Members"
  | "Navigation"
  | "New transaction"
  | "Tags";

interface CommandItem {
  readonly accessibleLabel?: string;
  /** Runs with the control the palette opened from, which the overlay it opens returns to. */
  readonly action?: (opener: HTMLElement | undefined) => void;
  readonly alternateAction?: { readonly label: string; readonly to: To };
  readonly defaultActionLabel?: string;
  readonly detail?: string;
  readonly group: CommandGroup;
  readonly hiddenLabel?: string;
  readonly icon: PixelIcon;
  readonly id: string;
  readonly keywords?: readonly string[];
  readonly label: string;
  readonly renderLabel?: ReactNode;
  readonly serverRanked?: boolean;
  readonly shortcut?: readonly string[];
  readonly to?: To;
}

interface GroupedCommandItems {
  readonly group: CommandGroup;
  readonly items: readonly CommandItem[];
}

interface PaletteSearchState {
  readonly commandId?: string;
  readonly transactionIndex?: number;
  readonly query: string;
}

interface PaletteNotice {
  readonly id: number;
  readonly kind: "error" | "success";
  readonly message: string;
}

interface EntitySearchState {
  readonly accounts: readonly AccountSearchItem[];
  readonly categories: readonly CategorySearchItem[];
  readonly errorMessage: string | undefined;
  readonly limit: number;
  readonly loading: boolean;
  readonly members: readonly MemberSearchItem[];
  readonly query: string;
  readonly tags: readonly TagSearchItem[];
  readonly templates: readonly TransactionTemplateSearchItem[];
}

interface TransactionSearchState {
  readonly errorMessage: string | undefined;
  readonly loading: boolean;
  readonly query: string;
  readonly transactions: readonly Transaction[];
}

type RankedTemplateLeaf = TransactionTemplateSearchItem & {
  readonly kind: "leaf";
  readonly transaction_template_id: number;
};

const isRankedTemplateLeaf = (
  item: TransactionTemplateSearchItem,
): item is RankedTemplateLeaf =>
  item.kind === "leaf" && item.transaction_template_id !== undefined;

const commandGroups: readonly CommandGroup[] = [
  "Navigation",
  "New transaction",
  "Accounts",
  "Categories",
  "Tags",
  "Members",
  "Actions",
];
const defaultEntityResultLimit = 8;
// Exact command-row pitch: 40px row plus 4px gap.
const entityResultRowHeightPx = 44;
const entitySearchDebounceMs = 180;
const maxEntityResultLimit = 500;
const transactionResultLimit = 20;
const transactionSearchDebounceMs = 180;
const commandSkeletonRows = [0, 1, 2, 3] as const;
const transactionResultGridClass =
  "grid min-w-0 grid-cols-[3.75rem_1.5rem_minmax(0,1fr)_minmax(0,8rem)] items-start gap-2 px-2 sm:grid-cols-[4.5rem_1.75rem_2.5rem_minmax(0,1fr)_minmax(0,clamp(7rem,28vw,14rem))] sm:gap-3 sm:px-3";

const commandOptionId = (commandId: string): string =>
  `command-palette-option-${encodeURIComponent(commandId)}`;

const transactionOptionId = (transactionId: number): string =>
  `command-palette-transaction-${transactionId}`;

const pageAliases: Readonly<Record<string, readonly string[]>> = {
  transactions: ["ledger", "activity"],
  accounts: ["chart of accounts"],
  review: ["match links", "bank lines"],
  templates: ["transaction templates", "reusable"],
};

const normalizeSearch = (value: string): string =>
  value.trim().toLocaleLowerCase();

const normalizePathname = (pathname: string): string =>
  pathname === "/" ? pathname : pathname.replace(/\/+$/, "");

const commandMatches = (command: CommandItem, query: string): boolean => {
  if (command.serverRanked) {
    return true;
  }
  if (!query) {
    return true;
  }

  const haystack = [command.label, ...(command.keywords ?? [])]
    .join(" ")
    .toLocaleLowerCase();
  if (command.group === "Navigation") {
    return haystack.replace(/ +/g, " ").includes(query.replace(/ +/g, " "));
  }
  return haystack.includes(query);
};

const transactionDetailSearch = (
  transactionId: number,
  search: string,
): string => {
  const params = new URLSearchParams(search);
  params.set("transaction", String(transactionId));
  return `?${params.toString()}`;
};

const applyEntityResultLimit = (
  groups: readonly (readonly CommandItem[])[],
  limit: number,
): readonly CommandItem[] => groups.flat().slice(0, limit);

const groupCommands = (
  commands: readonly CommandItem[],
): readonly GroupedCommandItems[] =>
  commandGroups
    .map((group) => ({
      group,
      items: commands.filter((command) => command.group === group),
    }))
    .filter((group) => group.items.length > 0);

const focusableSelector = [
  "a[href]",
  "button:not([disabled])",
  "input:not([disabled])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "[tabindex]:not([tabindex='-1'])",
].join(",");

const CommandPaletteResultsSkeleton = () => (
  <div
    className="flex flex-col gap-3"
    role="status"
    aria-label="Loading command results"
  >
    <section>
      <Skeleton className="mx-2 mb-1 h-4 w-28" />
      <div className="flex flex-col gap-1">
        {commandSkeletonRows.map((row) => (
          <div
            key={row}
            className="flex items-center gap-3 border-2 border-transparent px-3 py-2"
          >
            <Skeleton className="size-4 shrink-0" />
            <Skeleton className="h-5 min-w-0 flex-1" />
            <Skeleton className="h-4 w-20" />
          </div>
        ))}
      </div>
    </section>
  </div>
);

const TransactionSearchResultsSkeleton = () => (
  <div
    className="flex flex-col gap-2"
    role="status"
    aria-label="Loading transaction results"
  >
    <Skeleton className="mx-2 mb-1 h-4 w-36" />
    {commandSkeletonRows.map((row) => (
      <div
        key={row}
        className={cn(
          transactionResultGridClass,
          "border-2 border-transparent py-2",
        )}
      >
        <Skeleton className="h-5 w-14" />
        <Skeleton className="size-5" />
        <Skeleton className="hidden size-5 sm:block" />
        <div className="grid gap-1">
          <Skeleton className="h-5 w-3/4" />
          <Skeleton className="h-4 w-1/2" />
        </div>
        <Skeleton className="h-7 w-20 justify-self-end sm:w-24" />
      </div>
    ))}
  </div>
);

const TransactionResultAmounts = ({
  deemphasized,
  transaction,
}: {
  readonly deemphasized: boolean;
  readonly transaction: Transaction;
}) => {
  const amounts = lineDisplayAmounts(transaction);
  const hasMoreParts = transactionHasMoreParts(transaction);
  return (
    <>
      {amounts.map((amount, index) => (
        <AmountText
          key={`${displayAmountKey(amount)}:${index}`}
          amount={amount}
          chip
          overflowTooltip
          className={cn(
            "min-w-0",
            deemphasized && "text-muted-foreground bg-card",
          )}
          positiveSign={
            transaction.transaction_class !== "transfer" &&
            transaction.transaction_class !== "currency_exchange"
          }
          tone="neutral"
          truncate
        />
      ))}
      {hasMoreParts ? <MorePartsIndicator transaction={transaction} /> : null}
    </>
  );
};

const transactionResultAmountLabel = (
  transaction: Transaction,
): string | undefined => {
  const amounts = lineDisplayAmounts(transaction);
  if (amounts.length === 0) {
    return undefined;
  }

  const positiveSign =
    transaction.transaction_class !== "transfer" &&
    transaction.transaction_class !== "currency_exchange";
  return amounts
    .map(
      (amount) =>
        `${formatDecimalAmount(amount.amount, amount.currency, {
          positiveSign,
        })} ${currencyDisplayMarker(amount.currency)}`,
    )
    .join(", ");
};

const transactionResultOptionLabel = (
  transaction: Transaction,
  displayTitleContext: string,
  memo: string | undefined,
  displayStatus: ReturnType<typeof lineStatus>,
): string => {
  const amountLabel = transactionResultAmountLabel(transaction);
  const partAmountsLabel = transactionHasMoreParts(transaction)
    ? transactionPartsLabel(transaction)
    : undefined;
  return [
    `Transaction ${formatInitiatedDate(transaction.initiated_date)}`,
    displayTitleContext,
    `class ${transactionClassLabel(transaction.transaction_class)}`,
    displayStatus ? `status ${displayStatusLabel(displayStatus)}` : undefined,
    amountLabel ? `amount ${amountLabel}` : undefined,
    partAmountsLabel
      ? `more transaction parts, all parts ${partAmountsLabel}`
      : undefined,
    memo ? `memo ${memo}` : undefined,
  ]
    .filter((part): part is string => Boolean(part))
    .join(", ");
};

export const CommandPalette = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { open } = useCommandPaletteView();
  const transactionEditModeAvailable = useTransactionEditModeAvailable();
  const lookups = useLedgerLookupsView();
  const { data: shell } = useShell();
  const answerEntity = useContext(DestinationEntitiesContext);
  const lastTransactionsPageSearch = useLastTransactionsPageSearch();
  const dialogRef = useRef<HTMLDivElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const resultsViewportRef = useRef<HTMLDivElement | null>(null);
  const restoreFocusRef = useRef<OverlayOpener | null>(null);
  const handOnOpenerRef = useRef(false);
  const openCycleRef = useRef(0);
  const wasOpenRef = useRef(false);
  const lookupRefreshCycleRef = useRef<number | undefined>(undefined);
  const entitySearchRequestRef = useRef(0);
  const transactionSearchRequestRef = useRef(0);
  const activationGenerationRef = useRef(0);
  const [searchState, setSearchState] = useState<PaletteSearchState>({
    query: "",
  });
  const [notice, setNotice] = useState<PaletteNotice | undefined>();
  const [entityResultLimit, setEntityResultLimit] = useState(
    defaultEntityResultLimit,
  );
  const [entitySearch, setEntitySearch] = useState<EntitySearchState>({
    accounts: [],
    categories: [],
    errorMessage: undefined,
    limit: defaultEntityResultLimit,
    loading: false,
    members: [],
    query: "",
    tags: [],
    templates: [],
  });
  const [transactionSearch, setTransactionSearch] =
    useState<TransactionSearchState>({
      errorMessage: undefined,
      loading: false,
      query: "",
      transactions: [],
    });
  const templatesResource = useTransactionTemplatesResource(open);
  const reviewCount = useReviewCount(open);
  const templates = useMemo(
    () => templatesResource.snapshot?.templates ?? [],
    [templatesResource.snapshot],
  );
  const lookupMaps = useMemo(
    () => buildLookupMaps(lookups.snapshot),
    [lookups.snapshot],
  );
  const query = searchState.query;
  const transactionSearchMode = query.startsWith("'");
  const transactionQuery = transactionSearchMode ? query.slice(1) : "";

  const showNotice = useCallback(
    (message: string, kind: PaletteNotice["kind"]) => {
      setNotice((current) => ({
        id: (current?.id ?? 0) + 1,
        kind,
        message,
      }));
    },
    [],
  );

  const dismissNotice = useCallback(() => {
    setNotice(undefined);
  }, []);

  const openEntryCommand = useCallback(
    (entryType: TransactionEntryType, opener: HTMLElement | undefined) => {
      openTransactionEntryPanel(
        opener,
        entryType,
        captureTransactionEntryLaunchContext(),
      );
    },
    [],
  );

  const openTemplateCommand = useCallback(
    async (templateID: number, opener: HTMLElement | undefined) => {
      const activationGeneration = activationGenerationRef.current;
      const entrySnapshot = getTransactionEntryPanelSnapshot();
      const launchContext = captureTransactionEntryLaunchContext();
      const result = await getTransactionTemplate({
        path: { transaction_template_id: templateID },
      });
      if (
        activationGeneration !== activationGenerationRef.current ||
        entrySnapshot !== getTransactionEntryPanelSnapshot()
      ) {
        return;
      }
      if (!result.data) {
        showNotice(
          `Template could not be opened: ${apiErrorMessage(result.error)}`,
          "error",
        );
        return;
      }
      openTransactionEntryTemplate(opener, result.data, launchContext);
    },
    [showNotice],
  );

  const runDatabaseBackup = useCallback(async () => {
    const result = await startDatabaseBackupRun();
    if (result.data) {
      showNotice(
        `Database backup started: run ${result.data.operation_run_id}.`,
        "success",
      );
      return;
    }
    showNotice(
      `Database backup failed: ${apiErrorMessage(result.error)}`,
      "error",
    );
  }, [showNotice]);

  const runExchangeRateLoading = useCallback(async () => {
    const result = await startExchangeRateLoad();
    if (result.data) {
      showNotice(
        `Exchange-rate reload started: run ${result.data.operation_run_id}.`,
        "success",
      );
      return;
    }
    showNotice(
      `Exchange-rate reload failed: ${apiErrorMessage(result.error)}`,
      "error",
    );
  }, [showNotice]);

  const runInflationIndexLoading = useCallback(async () => {
    const result = await startInflationIndexLoad();
    if (result.data) {
      showNotice(
        `Inflation index reload started: run ${result.data.operation_run_id}.`,
        "success",
      );
      return;
    }
    showNotice(
      `Inflation index reload failed: ${apiErrorMessage(result.error)}`,
      "error",
    );
  }, [showNotice]);

  const commands = useMemo<readonly CommandItem[]>(() => {
    if (transactionSearchMode) {
      return [];
    }

    const pageCommands: CommandItem[] = [
      {
        group: "Navigation",
        icon: Chart,
        id: "page-status",
        keywords: ["health"],
        label: "Status",
        to: "/status",
      },
      {
        group: "Navigation",
        icon: SettingsCog2,
        id: "page-settings",
        keywords: ["configuration", "preferences"],
        label: "Settings",
        to: "/settings",
      },
    ];

    if (shell)
      for (const { item, link } of commandDestinations(
        shell,
        lastTransactionsPageSearch,
        answerEntity,
      )) {
        if (!link) continue;
        pageCommands.push({
          id: "page-" + JSON.stringify(item),
          group: "Navigation",
          label: link.label,
          detail:
            link.role === "review" && reviewCount > 0
              ? `${reviewCount} waiting`
              : undefined,
          keywords: link.role && pageAliases[link.role],
          icon: link.icon,
          to: link.to,
        });
      }
    pageCommands.sort((a, b) => {
      const left = caseFold(a.label),
        right = caseFold(b.label);
      if (left !== right) return left < right ? -1 : 1;
      return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
    });
    const entryCommands: readonly CommandItem[] = [
      {
        action: (opener) => {
          openEntryCommand("spend", opener);
        },
        group: "New transaction",
        shortcut: ["n", "s"],
        icon: Plus,
        id: "entry-spend",
        keywords: ["spend", "expense"],
        label: "New spend",
      },
      {
        action: (opener) => {
          openEntryCommand("income", opener);
        },
        group: "New transaction",
        shortcut: ["n", "i"],
        icon: Plus,
        id: "entry-income",
        keywords: ["income"],
        label: "New income",
      },
      {
        action: (opener) => {
          openEntryCommand("refund", opener);
        },
        group: "New transaction",
        shortcut: ["n", "r"],
        icon: Plus,
        id: "entry-refund",
        keywords: ["refund"],
        label: "New refund",
      },
      {
        action: (opener) => {
          openEntryCommand("transfer", opener);
        },
        group: "New transaction",
        shortcut: ["n", "t"],
        icon: Plus,
        id: "entry-transfer",
        keywords: ["transfer"],
        label: "New transfer",
      },
      {
        action: (opener) => {
          openEntryCommand("exchange", opener);
        },
        group: "New transaction",
        shortcut: ["n", "e"],
        icon: Plus,
        id: "entry-exchange",
        keywords: ["exchange", "currency", "fx"],
        label: "New exchange",
      },
      {
        action: (opener) => {
          openEntryCommand("advanced", opener);
        },
        group: "New transaction",
        shortcut: ["n", "a"],
        icon: Plus,
        id: "entry-advanced",
        keywords: ["advanced", "journal"],
        label: "New advanced entry",
      },
    ];
    const normalizedQuery = normalizeSearch(query);
    const entitySearchCurrent =
      entitySearch.query === query && entitySearch.limit === entityResultLimit;
    const rankedTemplateItems = normalizedQuery
      ? entitySearchCurrent
        ? entitySearch.templates.filter(isRankedTemplateLeaf)
        : []
      : templates.map<RankedTemplateLeaf>((template) => ({
          fqn: template.fqn,
          kind: "leaf",
          title: template.name,
          transaction_template_id: template.transaction_template_id,
        }));
    const templateCommands: readonly CommandItem[] = rankedTemplateItems.map(
      (item) => {
        const templateID = item.transaction_template_id;
        return {
          accessibleLabel: `Use ${item.fqn}`,
          action: (opener) => {
            void openTemplateCommand(templateID, opener);
          },
          detail: "Template",
          group: "New transaction",
          icon: Plus,
          id: `entry-template-${templateID}`,
          keywords: [item.fqn, item.title, "template"],
          label: `Use ${item.fqn}`,
          renderLabel: (
            <span className="flex min-w-0 items-center">
              <span className="shrink-0">Use&nbsp;</span>
              <FqnPath
                value={item.fqn}
                focusable={false}
                className="min-w-0 flex-1 text-sm"
              />
            </span>
          ),
          serverRanked: Boolean(normalizedQuery),
        };
      },
    );

    const actionCommands: readonly CommandItem[] = [
      {
        action: openKeyboardShortcuts,
        group: "Actions",
        icon: InfoBox,
        id: "action-keyboard-shortcuts",
        keywords: ["help", "keys", "hotkeys"],
        label: "Keyboard shortcuts",
        shortcut: ["?"],
      },
      ...(transactionEditModeAvailable
        ? [
            {
              action: toggleTransactionEditMode,
              group: "Actions" as const,
              icon: Check,
              id: "action-toggle-transaction-edit-mode",
              keywords: ["transactions", "selection"],
              label: "Toggle transaction edit mode",
            },
          ]
        : []),
      {
        action: () => {
          void runDatabaseBackup();
        },
        group: "Actions",
        icon: Archive,
        id: "action-database-backup",
        keywords: ["backup", "database"],
        label: "Run database backup",
      },
      {
        action: () => {
          void runExchangeRateLoading();
        },
        group: "Actions",
        icon: Chart,
        id: "action-exchange-rates",
        keywords: ["exchange", "rates", "reload"],
        label: "Reload exchange rates",
      },
      {
        action: () => {
          void runInflationIndexLoading();
        },
        group: "Actions",
        icon: Chart,
        id: "action-inflation-index",
        keywords: ["inflation", "cpi", "index", "reload"],
        label: "Reload inflation index",
      },
    ];

    if (!normalizedQuery) {
      return [
        ...pageCommands,
        ...entryCommands,
        ...templateCommands,
        ...actionCommands,
      ];
    }

    const accountCommands = (
      entitySearchCurrent ? entitySearch.accounts : []
    ).map<CommandItem>((item) => ({
      accessibleLabel:
        item.kind === "leaf"
          ? `Account ${item.fqn}`
          : `Account group ${item.fqn}`,
      defaultActionLabel:
        item.kind === "leaf" ? "opens account" : "opens account group",
      alternateAction: {
        label: "opens filtered Transactions",
        to: accountTransactionsUrl(
          item.kind === "leaf" ? item.account_id! : item.fqn,
        ),
      },
      detail: item.kind === "leaf" ? "Account" : "Account group",
      group: "Accounts",
      hiddenLabel: item.is_hidden
        ? item.kind === "leaf"
          ? "Hidden account"
          : "Hidden account group"
        : undefined,
      icon: item.kind === "leaf" ? Wallet : Folder,
      id:
        item.kind === "leaf"
          ? `account-${item.account_id}`
          : `account-group-${item.fqn}`,
      label: item.fqn,
      renderLabel: (
        <FqnPath value={item.fqn} focusable={false} className="text-sm" />
      ),
      serverRanked: true,
      to:
        item.kind === "leaf"
          ? `/accounts/${item.account_id}`
          : {
              pathname: "/accounts/group",
              search: `?prefix=${encodeURIComponent(item.fqn)}`,
            },
    }));
    const categoryCommands = (
      entitySearchCurrent ? entitySearch.categories : []
    ).map<CommandItem>((item) => ({
      accessibleLabel:
        item.kind === "leaf"
          ? `Category ${item.fqn}${item.is_hidden ? ", hidden" : ""}`
          : `Category group ${item.fqn}${item.is_hidden ? ", hidden" : ""}`,
      detail: item.kind === "leaf" ? "Category" : "Category group",
      group: "Categories",
      hiddenLabel: item.is_hidden
        ? item.kind === "leaf"
          ? "Hidden category"
          : "Hidden category group"
        : undefined,
      icon: Folder,
      id:
        item.kind === "leaf"
          ? `category-${item.category_id}`
          : `category-group-${item.fqn}`,
      label: item.fqn,
      renderLabel: (
        <FqnPath value={item.fqn} focusable={false} className="text-sm" />
      ),
      serverRanked: true,
      to:
        item.kind === "leaf"
          ? `/categories/${item.category_id}`
          : {
              pathname: "/categories/group",
              search: `?prefix=${encodeURIComponent(item.fqn)}`,
            },
    }));
    const tagCommands = (
      entitySearchCurrent ? entitySearch.tags : []
    ).map<CommandItem>((item) => ({
      accessibleLabel:
        item.kind === "leaf"
          ? `Tag ${item.fqn}${item.is_hidden ? ", hidden" : ""}`
          : `Tag group ${item.fqn}${item.is_hidden ? ", hidden" : ""}`,
      detail: item.kind === "leaf" ? "Tag" : "Tag group",
      group: "Tags",
      hiddenLabel: item.is_hidden
        ? item.kind === "leaf"
          ? "Hidden tag"
          : "Hidden tag group"
        : undefined,
      icon: item.kind === "leaf" ? Hash : Folder,
      id: item.kind === "leaf" ? `tag-${item.tag_id}` : `tag-group-${item.fqn}`,
      label: item.fqn,
      renderLabel: (
        <FqnPath value={item.fqn} focusable={false} className="text-sm" />
      ),
      serverRanked: true,
      to:
        item.kind === "leaf"
          ? `/tags/${item.tag_id}`
          : {
              pathname: "/tags/group",
              search: `?prefix=${encodeURIComponent(item.fqn)}`,
            },
    }));
    const memberCommands = (
      entitySearchCurrent ? entitySearch.members : []
    ).map<CommandItem>((item) => ({
      accessibleLabel: `Member ${item.title}${item.is_hidden ? ", hidden" : ""}`,
      detail: "Member",
      group: "Members",
      hiddenLabel: item.is_hidden ? "Hidden member" : undefined,
      icon: User,
      id: `member-${item.member_id}`,
      label: item.title,
      serverRanked: true,
      to: `/members/${item.member_id}`,
    }));
    const entityCommands = applyEntityResultLimit(
      [accountCommands, categoryCommands, tagCommands, memberCommands],
      entityResultLimit,
    );

    return [
      ...pageCommands,
      ...entryCommands,
      ...templateCommands,
      ...entityCommands,
      ...actionCommands,
    ];
  }, [
    entityResultLimit,
    entitySearch,
    shell,
    lastTransactionsPageSearch,
    answerEntity,
    reviewCount,
    openEntryCommand,
    openTemplateCommand,
    query,
    runDatabaseBackup,
    runExchangeRateLoading,
    runInflationIndexLoading,
    transactionSearchMode,
    transactionEditModeAvailable,
    templates,
  ]);

  const visibleCommands = useMemo(() => {
    if (transactionSearchMode) {
      return [];
    }

    const normalizedQuery = normalizeSearch(query);
    return commands.filter((command) =>
      commandMatches(command, normalizedQuery),
    );
  }, [commands, query, transactionSearchMode]);
  const entitySearchCurrent =
    entitySearch.query === query && entitySearch.limit === entityResultLimit;
  const entitySearchLoading =
    Boolean(query.trim()) &&
    !transactionSearchMode &&
    (!entitySearchCurrent || entitySearch.loading);
  const entitySearchErrorMessage = entitySearchCurrent
    ? entitySearch.errorMessage
    : undefined;
  const transactionSearchCurrent = transactionSearch.query === transactionQuery;
  const transactionSearchLoading =
    Boolean(transactionQuery.trim()) &&
    (!transactionSearchCurrent || transactionSearch.loading);
  const transactionSearchErrorMessage = transactionSearchCurrent
    ? transactionSearch.errorMessage
    : undefined;
  const transactionResults = transactionSearchCurrent
    ? transactionSearch.transactions
    : [];
  const resultCount = transactionSearchMode
    ? transactionResults.length
    : visibleCommands.length;
  // Ranked results can arrive between a keyboard selection and Enter.
  const activeIndex = transactionSearchMode
    ? Math.min(searchState.transactionIndex ?? 0, Math.max(0, resultCount - 1))
    : Math.max(
        0,
        visibleCommands.findIndex(
          (command) => command.id === searchState.commandId,
        ),
      );
  const { ref: pageTitleRef, isOverflowing: pageTitleTruncated } =
    useElementOverflow<HTMLSpanElement>(0);
  const {
    element: titleRibbon,
    ref: titleRibbonRef,
    isOverflowing: titleRibbonScrollable,
  } = useElementOverflow<HTMLDivElement>();
  const groupedCommands = useMemo(
    () => (transactionSearchMode ? [] : groupCommands(visibleCommands)),
    [transactionSearchMode, visibleCommands],
  );
  const activeCommand = transactionSearchMode
    ? undefined
    : visibleCommands[activeIndex];
  const activeTransaction = transactionSearchMode
    ? transactionResults[activeIndex]
    : undefined;
  const activeDescendantId = transactionSearchMode
    ? activeTransaction
      ? transactionOptionId(activeTransaction.transaction_id)
      : undefined
    : activeCommand
      ? commandOptionId(activeCommand.id)
      : undefined;
  const hasCommandResults = groupedCommands.length > 0;
  const hasTransactionResults = transactionResults.length > 0;
  const hasPaletteResults = transactionSearchMode
    ? hasTransactionResults
    : hasCommandResults;

  const close = useCallback(() => {
    closeCommandPalette();
  }, []);

  const commandIsCurrent = useCallback(
    (to: To): boolean => {
      const target = typeof to === "string" ? parsePath(to) : to;
      return (
        normalizePathname(location.pathname) ===
          normalizePathname(target.pathname ?? location.pathname) &&
        location.search === (target.search ?? "")
      );
    },
    [location.pathname, location.search],
  );

  useLayoutEffect(() => {
    activationGenerationRef.current += 1;
  }, [location.key]);

  const activateCommand = useCallback(
    (command: CommandItem | undefined, alternate: boolean) => {
      if (!command) {
        return;
      }
      activationGenerationRef.current += 1;

      if (command.action) {
        const opener = restoreFocusRef.current?.element;
        closeCommandPalette();
        command.action(opener);
        return;
      }
      const to =
        alternate && command.alternateAction
          ? command.alternateAction.to
          : command.to;
      if (to) {
        const isCurrent = commandIsCurrent(to);
        if (!isCurrent) {
          // Another page takes focus itself; new content on this one is met at its primary widget.
          restoreFocusRef.current = leavesPageInstance(
            location,
            resolvePath(to, location.pathname),
          )
            ? null
            : captureOverlayOpener(undefined);
          setTransactionEditModeEnabled(false);
        }
        closeCommandPalette();
        if (!isCurrent) {
          // Commit a bare re-entry before the previous controls can take input.
          void navigate(to, { flushSync: to === location.pathname });
        }
        return;
      }
      closeCommandPalette();
    },
    [commandIsCurrent, location, navigate],
  );

  const activateTransaction = useCallback(
    (transaction: Transaction | undefined) => {
      if (!transaction) {
        return;
      }

      activationGenerationRef.current += 1;
      const target = {
        pathname: "/transactions",
        search: transactionDetailSearch(
          transaction.transaction_id,
          lastTransactionsPageSearch,
        ),
      };
      if (leavesPageInstance(location, target)) restoreFocusRef.current = null;
      else handOnOpenerRef.current = true;
      closeCommandPalette();
      setTransactionEditModeEnabled(false);
      void navigate(target);
    },
    [lastTransactionsPageSearch, location, navigate],
  );

  useEffect(() => {
    if (open && !wasOpenRef.current) {
      activationGenerationRef.current += 1;
      openCycleRef.current += 1;
      setSearchState({ query: "" });
      setEntitySearch({
        accounts: [],
        categories: [],
        errorMessage: undefined,
        limit: entityResultLimit,
        loading: false,
        members: [],
        query: "",
        tags: [],
        templates: [],
      });
      setTransactionSearch({
        errorMessage: undefined,
        loading: false,
        query: "",
        transactions: [],
      });
    }
    wasOpenRef.current = open;
  }, [entityResultLimit, open]);

  useLayoutEffect(() => {
    if (!open || !resultsViewportRef.current) {
      return;
    }

    const viewport = resultsViewportRef.current;
    const updateLimit = () => {
      const contentHeight = Math.max(0, viewport.clientHeight - 16);
      if (contentHeight === 0) {
        return;
      }
      const nextLimit = Math.min(
        maxEntityResultLimit,
        Math.max(1, Math.floor(contentHeight / entityResultRowHeightPx)),
      );
      setEntityResultLimit((current) =>
        current === nextLimit ? current : nextLimit,
      );
    };

    updateLimit();
    const observer = new ResizeObserver(updateLimit);
    observer.observe(viewport);
    return () => {
      observer.disconnect();
    };
  }, [open]);

  useEffect(() => {
    const trimmedQuery = query.trim();
    if (!open || transactionSearchMode || !trimmedQuery) {
      entitySearchRequestRef.current += 1;
      return;
    }

    const requestId = entitySearchRequestRef.current + 1;
    entitySearchRequestRef.current = requestId;
    const timer = window.setTimeout(() => {
      if (entitySearchRequestRef.current !== requestId) {
        return;
      }

      setEntitySearch((current) => ({
        accounts:
          current.query === query && current.limit === entityResultLimit
            ? current.accounts
            : [],
        categories:
          current.query === query && current.limit === entityResultLimit
            ? current.categories
            : [],
        errorMessage: undefined,
        limit: entityResultLimit,
        loading: true,
        members:
          current.query === query && current.limit === entityResultLimit
            ? current.members
            : [],
        query,
        tags:
          current.query === query && current.limit === entityResultLimit
            ? current.tags
            : [],
        templates:
          current.query === query && current.limit === entityResultLimit
            ? current.templates
            : [],
      }));

      const searchQuery = {
        context: "navigation" as const,
        include_hidden: true,
        limit: entityResultLimit,
        q: trimmedQuery,
      };
      void Promise.all([
        searchAccounts({ query: searchQuery }),
        searchCategories({ query: searchQuery }),
        searchTags({ query: searchQuery }),
        searchMembers({ query: searchQuery }),
        searchTransactionTemplates({
          query: {
            context: "navigation",
            limit: entityResultLimit,
            q: trimmedQuery,
          },
        }),
      ])
        .then(([accounts, categories, tags, members, templateResults]) => {
          if (entitySearchRequestRef.current !== requestId) {
            return;
          }

          const errorMessages = [
            accounts,
            categories,
            tags,
            members,
            templateResults,
          ]
            .filter((result) => !result.data)
            .map((result) => apiErrorMessage(result.error));
          setEntitySearch({
            accounts: accounts.data?.items ?? [],
            categories: categories.data?.items ?? [],
            errorMessage:
              errorMessages.length > 0
                ? `Some entity results are unavailable: ${[...new Set(errorMessages)].join(" ")}`
                : undefined,
            limit: entityResultLimit,
            loading: false,
            members: members.data?.items ?? [],
            query,
            tags: tags.data?.items ?? [],
            templates: templateResults.data?.items ?? [],
          });
        })
        .catch(() => {
          if (entitySearchRequestRef.current !== requestId) {
            return;
          }
          setEntitySearch({
            accounts: [],
            categories: [],
            errorMessage: "Unable to search entities.",
            limit: entityResultLimit,
            loading: false,
            members: [],
            query,
            tags: [],
            templates: [],
          });
        });
    }, entitySearchDebounceMs);

    return () => {
      window.clearTimeout(timer);
    };
  }, [entityResultLimit, open, query, transactionSearchMode]);

  useEffect(() => {
    if (!open || !transactionSearchMode) {
      transactionSearchRequestRef.current += 1;
      return;
    }

    const trimmedQuery = transactionQuery.trim();
    const requestId = transactionSearchRequestRef.current + 1;
    transactionSearchRequestRef.current = requestId;

    if (!trimmedQuery) {
      return;
    }

    const timer = window.setTimeout(() => {
      if (transactionSearchRequestRef.current !== requestId) {
        return;
      }

      setTransactionSearch((current) => ({
        errorMessage: undefined,
        loading: true,
        query: transactionQuery,
        transactions:
          current.query === transactionQuery ? current.transactions : [],
      }));

      void fetchTransactionPage({
        filters: {
          filterText: allTransactionLifecycles,
          search: transactionQuery,
        },
        limit: transactionResultLimit,
        offset: 0,
        sort: defaultTransactionSort,
        sortDirection: defaultTransactionSortDirection,
      })
        .then((result) => {
          if (transactionSearchRequestRef.current !== requestId) {
            return;
          }

          if (result.data) {
            setTransactionSearch({
              errorMessage: undefined,
              loading: false,
              query: transactionQuery,
              transactions: result.data.transactions,
            });
            return;
          }

          setTransactionSearch({
            errorMessage: apiErrorMessage(result.error),
            loading: false,
            query: transactionQuery,
            transactions: [],
          });
        })
        .catch(() => {
          if (transactionSearchRequestRef.current !== requestId) {
            return;
          }

          setTransactionSearch({
            errorMessage: "Unable to search transactions.",
            loading: false,
            query: transactionQuery,
            transactions: [],
          });
        });
    }, transactionSearchDebounceMs);

    return () => {
      window.clearTimeout(timer);
    };
  }, [open, transactionQuery, transactionSearchMode]);

  useEffect(() => {
    if (
      !open ||
      !transactionSearchMode ||
      lookups.snapshot ||
      lookups.loading ||
      lookupRefreshCycleRef.current === openCycleRef.current
    ) {
      return;
    }

    lookupRefreshCycleRef.current = openCycleRef.current;
    void refreshLedgerLookups();
  }, [lookups.loading, lookups.snapshot, open, transactionSearchMode]);

  useLayoutEffect(() => {
    if (!open) {
      return;
    }

    restoreFocusRef.current = captureOverlayOpener(document.activeElement);

    inputRef.current?.focus({ preventScroll: true });
  }, [open]);

  // Resizing can remove the focused ribbon or its only tab stop.
  useLayoutEffect(() => {
    if (!open || titleRibbonScrollable) return;
    const active = document.activeElement;
    if (active === document.body || active === titleRibbon) {
      inputRef.current?.focus({ preventScroll: true });
    }
  }, [open, titleRibbon, titleRibbonScrollable]);

  useLayoutEffect(() => {
    if (open || openCycleRef.current === 0) {
      return;
    }

    const opener = restoreFocusRef.current;
    const handOn = handOnOpenerRef.current;
    restoreFocusRef.current = null;
    handOnOpenerRef.current = false;
    if (opener) restoreOverlayOpener(opener, { handOn });
  }, [open]);

  useEffect(() => {
    if (!open || !activeDescendantId) {
      return;
    }

    const activeOption = document.getElementById(activeDescendantId);
    if (
      !(activeOption instanceof HTMLElement) ||
      !resultsViewportRef.current?.contains(activeOption)
    ) {
      return;
    }

    activeOption.scrollIntoView({ block: "nearest" });
  }, [activeDescendantId, activeIndex, open]);

  const handleDialogKeyDownCapture = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      close();
      return;
    }

    if (event.key !== "Tab") {
      return;
    }

    const focusableElements = Array.from(
      dialogRef.current?.querySelectorAll<HTMLElement>(focusableSelector) ?? [],
    ).filter((element) => element.offsetParent !== null);
    if (focusableElements.length === 0) {
      return;
    }

    event.preventDefault();
    const activeIndex = focusableElements.findIndex(
      (element) => element === document.activeElement,
    );
    const nextIndex = event.shiftKey
      ? activeIndex <= 0
        ? focusableElements.length - 1
        : activeIndex - 1
      : activeIndex < 0 || activeIndex === focusableElements.length - 1
        ? 0
        : activeIndex + 1;
    focusableElements[nextIndex]?.focus();
  };

  const handleInputKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (!event.nativeEvent.isComposing && event.key === " " && query === "") {
      event.preventDefault();
      setSearchState({ query: "'" });
      return;
    }

    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const index =
        event.key === "ArrowDown"
          ? Math.min(activeIndex + 1, resultCount - 1)
          : Math.max(activeIndex - 1, 0);
      if (resultCount)
        setSearchState(
          transactionSearchMode
            ? { query, transactionIndex: index }
            : { query, commandId: visibleCommands[index]?.id },
        );
      return;
    }

    if (event.key === "Enter") {
      event.preventDefault();
      if (transactionSearchMode) {
        activateTransaction(activeTransaction);
        return;
      }
      activateCommand(activeCommand, event.metaKey || event.ctrlKey);
    }
  };

  return (
    <>
      {open ? (
        <div
          // Above the working panels (z-50) and below the modals (z-70).
          className="fixed inset-0 z-60 flex items-start justify-center bg-[color-mix(in_srgb,var(--frame),transparent_55%)] px-4 pt-[12svh]"
          role="presentation"
          data-modal-overlay
          onMouseDown={(event) => {
            if (event.target === event.currentTarget) {
              event.preventDefault();
              close();
            }
          }}
        >
          <div
            className="flex max-h-[84svh] w-full max-w-2xl flex-col shadow-[var(--shadow-pixel)]"
            ref={dialogRef}
            role="dialog"
            aria-modal="true"
            aria-labelledby="command-palette-title"
            tabIndex={-1}
            onKeyDownCapture={handleDialogKeyDownCapture}
          >
            {/* Reserve ribbon space even when neither actions nor a title are shown. */}
            <div className="bg-card text-foreground flex h-[min(38rem,72svh)] max-h-[calc(84svh-6rem)] min-h-0 w-full shrink-0 flex-col border-2 border-[var(--border-ink)]">
              <div className="bg-card sticky top-0 z-10 flex shrink-0 flex-col gap-3 border-b-2 border-[var(--border-ink)] p-4">
                <div className="flex items-center justify-between gap-4">
                  <h2
                    id="command-palette-title"
                    className="font-heading text-base font-bold uppercase"
                  >
                    Command Palette
                  </h2>
                  <Kbd>Cmd/Ctrl K</Kbd>
                </div>
                <input
                  ref={inputRef}
                  type="search"
                  autoComplete="off"
                  role="combobox"
                  aria-label="Command search"
                  aria-autocomplete="list"
                  aria-controls={
                    hasPaletteResults ? "command-palette-results" : undefined
                  }
                  aria-describedby={
                    activeCommand?.alternateAction
                      ? "command-palette-action-ribbon"
                      : undefined
                  }
                  aria-expanded={hasPaletteResults}
                  aria-activedescendant={
                    hasPaletteResults ? activeDescendantId : undefined
                  }
                  className="bg-card text-foreground placeholder:text-muted-foreground h-10 border-2 border-[var(--border-ink)] px-3 font-mono text-sm shadow-[var(--shadow-chip)]"
                  placeholder={
                    transactionSearchMode
                      ? "' search transactions"
                      : "Type a command or page"
                  }
                  value={query}
                  onChange={(event) => {
                    setSearchState({ query: event.target.value });
                  }}
                  onKeyDown={handleInputKeyDown}
                />
              </div>
              <div
                ref={resultsViewportRef}
                className="min-h-0 flex-1 overflow-y-auto p-2"
              >
                {transactionSearchMode ? (
                  <>
                    {transactionSearchLoading ? (
                      <TransactionSearchResultsSkeleton />
                    ) : transactionSearchErrorMessage ? (
                      <div
                        className="bg-muted text-destructive px-3 py-4 font-mono text-sm"
                        role="alert"
                      >
                        {transactionSearchErrorMessage}
                      </div>
                    ) : transactionResults.length === 0 ? (
                      <div className="bg-muted text-muted-foreground px-3 py-4 font-mono text-sm">
                        {transactionQuery.trim()
                          ? "No matching transactions."
                          : "Type after the apostrophe to search transactions."}
                      </div>
                    ) : (
                      <div
                        id="command-palette-results"
                        role="listbox"
                        aria-label="Transaction search results"
                        className="flex flex-col gap-1"
                      >
                        {transactionResults.map((transaction, index) => {
                          const active = index === activeIndex;
                          const memo = lineMemo(transaction);
                          const displayStatus = lineStatus(transaction);
                          const amountDeemphasized =
                            displayStatus === "expected" ||
                            displayStatus === "pending" ||
                            displayStatus === "mixed" ||
                            displayStatus === "cancelled";
                          const lineInactive = displayStatus === "cancelled";
                          const displayTitleContext =
                            transactionAccountFqnContext(
                              transaction,
                              lookupMaps,
                            );
                          const optionLabel = transactionResultOptionLabel(
                            transaction,
                            displayTitleContext,
                            memo,
                            displayStatus,
                          );
                          return (
                            <button
                              key={transaction.transaction_id}
                              id={transactionOptionId(
                                transaction.transaction_id,
                              )}
                              type="button"
                              role="option"
                              aria-selected={active}
                              className={cn(
                                transactionResultGridClass,
                                "h-24 w-full shrink-0 border-2 border-transparent py-2 text-left font-mono text-sm",
                                active &&
                                  "border-[var(--border-ink)] bg-[var(--color-interactive-bright)] shadow-[var(--shadow-chip)]",
                                lineInactive &&
                                  "text-muted-foreground line-through",
                              )}
                              onClick={() => {
                                activateTransaction(transaction);
                              }}
                              aria-label={optionLabel}
                            >
                              <span className="text-muted-foreground shrink-0 text-xs">
                                {formatInitiatedDate(
                                  transaction.initiated_date,
                                )}
                              </span>
                              <ClassIcon
                                focusable={false}
                                transactionClass={transaction.transaction_class}
                              />
                              <span className="hidden h-6 w-10 shrink-0 place-items-center sm:grid">
                                {displayStatus ? (
                                  <StatusIcon
                                    focusable={false}
                                    status={displayStatus}
                                  />
                                ) : null}
                              </span>
                              <span
                                className="grid min-w-0 gap-0.5"
                                data-testid="transaction-result-description"
                              >
                                <Tooltip
                                  focusable={false}
                                  label={displayTitleContext}
                                  className="block min-w-0"
                                >
                                  <span className="line-clamp-2 font-semibold [overflow-wrap:anywhere] whitespace-normal">
                                    {transaction.display_title}
                                  </span>
                                </Tooltip>
                                {memo ? (
                                  <Tooltip
                                    focusable={false}
                                    label={memo}
                                    className="block min-w-0"
                                  >
                                    <span className="text-muted-foreground line-clamp-2 text-xs [overflow-wrap:anywhere] whitespace-normal">
                                      {memo}
                                    </span>
                                  </Tooltip>
                                ) : null}
                              </span>
                              <span
                                className="flex min-w-0 flex-nowrap justify-end gap-1 overflow-hidden"
                                data-testid="transaction-result-amounts"
                              >
                                <TransactionResultAmounts
                                  deemphasized={amountDeemphasized}
                                  transaction={transaction}
                                />
                              </span>
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </>
                ) : groupedCommands.length === 0 ? (
                  entitySearchLoading ? (
                    <CommandPaletteResultsSkeleton />
                  ) : (
                    <div
                      className={cn(
                        "bg-muted px-3 py-4 font-mono text-sm",
                        entitySearchErrorMessage
                          ? "text-destructive"
                          : "text-muted-foreground",
                      )}
                      role={entitySearchErrorMessage ? "alert" : undefined}
                    >
                      {entitySearchErrorMessage ?? "No commands found."}
                    </div>
                  )
                ) : (
                  <>
                    <div
                      id="command-palette-results"
                      role="listbox"
                      aria-label="Command results"
                      className="flex flex-col gap-3"
                    >
                      {groupedCommands.map((group) => (
                        <div
                          key={group.group}
                          role="group"
                          aria-label={group.group}
                        >
                          <h3
                            role="presentation"
                            className="font-heading text-muted-foreground px-2 pb-1 text-xs font-semibold uppercase"
                          >
                            {group.group}
                          </h3>
                          <div className="flex flex-col gap-1">
                            {group.items.map((command) => {
                              const index = visibleCommands.indexOf(command);
                              const active = index === activeIndex;
                              const Icon = command.icon;
                              return (
                                <button
                                  key={command.id}
                                  id={commandOptionId(command.id)}
                                  onMouseDown={(event) =>
                                    event.preventDefault()
                                  }
                                  onFocus={() =>
                                    setSearchState({
                                      commandId: command.id,
                                      query,
                                    })
                                  }
                                  type="button"
                                  role="option"
                                  aria-selected={active}
                                  className={cn(
                                    "flex h-10 w-full shrink-0 items-center gap-3 border-2 border-transparent px-3 py-2 text-left font-mono text-sm",
                                    active &&
                                      "border-[var(--border-ink)] bg-[var(--color-interactive-bright)] shadow-[var(--shadow-chip)]",
                                  )}
                                  onKeyDown={(event) => {
                                    if (event.key === "Enter") {
                                      event.preventDefault();
                                      activateCommand(
                                        command,
                                        event.metaKey || event.ctrlKey,
                                      );
                                    }
                                  }}
                                  onClick={(event) => {
                                    activateCommand(
                                      command,
                                      event.metaKey || event.ctrlKey,
                                    );
                                  }}
                                  aria-label={command.accessibleLabel}
                                >
                                  <Icon
                                    className="size-4 shrink-0"
                                    aria-hidden="true"
                                  />
                                  <span className="min-w-0 flex-1 font-semibold">
                                    <span
                                      ref={
                                        active && command.group === "Navigation"
                                          ? pageTitleRef
                                          : undefined
                                      }
                                      className="block truncate"
                                    >
                                      {command.renderLabel ?? command.label}
                                    </span>
                                  </span>
                                  {command.hiddenLabel ? (
                                    <Tooltip
                                      focusable={false}
                                      label={command.hiddenLabel}
                                      className="text-foreground inline-flex shrink-0"
                                    >
                                      <span
                                        aria-label={command.hiddenLabel}
                                        className="inline-flex"
                                      >
                                        <EyeOff
                                          aria-hidden="true"
                                          className="size-4"
                                        />
                                      </span>
                                    </Tooltip>
                                  ) : null}
                                  {command.shortcut?.map((key) => (
                                    <Kbd key={key}>{key}</Kbd>
                                  ))}
                                  {command.detail ? (
                                    <span className="text-muted-foreground ml-auto text-xs">
                                      {command.detail}
                                    </span>
                                  ) : null}
                                  {command.to &&
                                  commandIsCurrent(command.to) ? (
                                    <span className="text-muted-foreground ml-auto text-xs">
                                      Current
                                    </span>
                                  ) : null}
                                </button>
                              );
                            })}
                          </div>
                        </div>
                      ))}
                    </div>
                    {entitySearchLoading ? (
                      <div
                        className="bg-muted text-muted-foreground mt-3 px-3 py-2 font-mono text-sm"
                        role="status"
                      >
                        Searching entities…
                      </div>
                    ) : null}
                    {entitySearchErrorMessage ? (
                      <div
                        className="bg-muted text-destructive mt-3 px-3 py-2 font-mono text-sm"
                        role="alert"
                      >
                        {entitySearchErrorMessage}
                      </div>
                    ) : null}
                  </>
                )}
              </div>
            </div>
            {activeCommand?.group === "Navigation" && pageTitleTruncated ? (
              <div
                key={activeCommand.id}
                ref={titleRibbonRef}
                tabIndex={titleRibbonScrollable ? 0 : -1}
                onMouseDown={(event) => event.preventDefault()}
                data-testid="command-palette-page-title"
                className="text-foreground max-h-24 shrink-0 overflow-y-auto border-2 border-t-0 border-[var(--border-ink)] bg-[var(--band)] px-3 py-1 font-mono text-xs font-semibold wrap-anywhere"
              >
                {activeCommand.label}
              </div>
            ) : null}
            {activeCommand?.alternateAction ? (
              <div
                id="command-palette-action-ribbon"
                data-testid="command-palette-action-ribbon"
                className="text-foreground flex shrink-0 flex-wrap items-center gap-x-2 gap-y-2 border-2 border-t-0 border-[var(--border-ink)] bg-[var(--band)] px-3 py-2 font-mono text-xs uppercase"
              >
                <span className="inline-flex items-center gap-1 whitespace-nowrap">
                  <Kbd>Enter</Kbd> {activeCommand.defaultActionLabel}
                </span>
                <span aria-hidden="true" className="text-muted-foreground">
                  {" "}
                  ·{" "}
                </span>
                <span className="inline-flex items-center gap-1 whitespace-nowrap">
                  <Kbd>Mod</Kbd> <Kbd>Enter</Kbd>{" "}
                  {activeCommand.alternateAction.label}
                </span>
              </div>
            ) : null}
          </div>
        </div>
      ) : null}
      <Toast
        key={notice?.id ?? "empty"}
        className={
          notice?.kind === "error"
            ? "text-destructive"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={dismissNotice}
      />
    </>
  );
};
