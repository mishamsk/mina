import {
  Archive,
  Chart,
  Close,
  Logout,
  Menu,
  Reload,
  Search,
  SettingsCog2,
  Trash,
  WarningDiamond,
} from "pixelarticons/react";
import type { ComponentType, Ref, SVGProps } from "react";
import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  Link,
  NavLink,
  Outlet,
  type To,
  useBlocker,
  useLocation,
  useNavigate,
  useSearchParams,
} from "react-router";

import { fetchTransactionById } from "@/api";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { ErrorState } from "@/components/error-state";
import { isPlainLinkClick } from "@/components/link-activation";
import {
  MobileTableControlsProvider,
  MobileTableControlsTrigger,
} from "@/components/mobile-table-controls";
import {
  MobileTableEditPanelProvider,
  MobileTableEditPanelTrigger,
} from "@/components/mobile-table-edit-panel";
import { Toast } from "@/components/toast";
import { focusWithoutTooltip, Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Separator } from "@/components/ui/separator";
import { CommandPalette } from "@/features/command-palette";
import { BalanceStrip } from "@/features/featured-balances";
import {
  captureTransactionEntryLaunchContext,
  EntryModal,
  FqnPath,
  newEntryDate,
  refreshAfterTransactionWrite,
  refreshLedgerLookups,
  transactionActionApplicability,
  transactionEntrySavedEvent,
  useKnownEntities,
  useLedgerLookupsResource,
} from "@/features/ledger";
import { useReviewCount } from "@/features/match-links";
import {
  captureOverlayOpener,
  type OverlayOpener,
  restoreOverlayOpener,
} from "@/features/overlay-focus";
import { refreshPageNotices } from "@/features/page-definitions";
import {
  providerNeedsAttention,
  refreshProviderStatus,
  useProviderStatus,
} from "@/features/provider-status";
import {
  DefinitionEditorPanel,
  refreshAfterRecurringDefinitionMutation,
} from "@/features/recurring";
import {
  refreshAfterTemplateMutation,
  TemplateEditorModal,
} from "@/features/templates";
import { transactionDetailParams } from "@/features/widget-url";
import { cn } from "@/lib/utils";
import type { TransactionEntryType } from "@/models/ui-state";
import {
  canLaunchEditor,
  closeCommandPalette,
  closeRecurringDefinitionEditor,
  closeTemplateEditor,
  closeTransactionEntryPanel,
  failTransactionEntryRoute,
  getCommandPaletteSnapshot,
  getEditorGuardSnapshot,
  getPageInstance,
  leavesPageInstance,
  loadTransactionEntryRoute,
  logoutAuthentication,
  openCommandPalette,
  openKeyboardShortcuts,
  openTransactionEntryPanel,
  openTransactionEntryRoute,
  resolveTransactionEntryRoute,
  setSidebarCollapsed,
  settleTransactionEntryDate,
  toggleCommandPalette,
  transactionEntryWillOpenEvent,
  upsertTransactionTemplate,
  useAuthenticationView,
  useCommandPaletteOpen,
  useEditorNavigation,
  useLastTransactionsPageSearch,
  usePageInstanceKey,
  usePageRecords,
  usePreferencesView,
  useRecurringDefinitionEditorLaunch,
  useTemplateEditorView,
  useTransactionEntryPanelView,
} from "@/store";

import {
  activeItems,
  destinationEntities,
  DestinationEntitiesContext,
  menuItems,
  type PathLabel,
} from "./destinations";
import {
  hasActiveOverlay,
  hasHelpBlockingOverlay,
  isEditableTarget,
  isListSearchFocusInsideDialog,
  matchesListSearchShortcut,
  resolveVisibleListSearchInput,
} from "./global-shortcuts";
import { KeyboardShortcutsDialog } from "./keyboard-shortcuts-dialog";
import { useShell } from "./shell-context";

type PixelIcon = ComponentType<SVGProps<SVGSVGElement>>;

interface NavItem {
  readonly accountPath?: string;
  readonly active?: boolean;
  /** Marks the entry, and says why. */
  readonly attention?: string;
  readonly customTitle?: boolean;
  readonly pathLabel?: PathLabel;
  readonly icon: PixelIcon;
  readonly label: string;
  readonly to: To;
  /** How much waits there; nothing shows at zero. */
  readonly waiting?: number;
}

const createEntryTypes: Readonly<Record<string, TransactionEntryType>> = {
  exchange: "exchange",
  income: "income",
  journal: "advanced",
  refund: "refund",
  spend: "spend",
  transfer: "transfer",
};

const savedEntryPattern = /^(duplicate|edit|split):([1-9]\d*)$/;

const navLinkClass = ({ collapsed }: { collapsed: boolean }) =>
  cn(
    "font-heading flex h-9 items-center gap-3 border-2 border-transparent px-2 text-sm font-semibold text-[var(--frame-muted)] uppercase",
    "hover:border-[var(--border-ink)] hover:bg-[var(--sidebar-accent)] hover:text-[var(--frame-foreground)]",
    "aria-[current=page]:border-[var(--border-ink)] aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground aria-[current=page]:shadow-[var(--shadow-chip)] aria-[current=page]:hover:bg-primary aria-[current=page]:hover:text-primary-foreground",
    collapsed && "justify-center px-0",
  );

/** The control a shortcut launches from. */
const focusedElement = () =>
  document.activeElement instanceof HTMLElement
    ? document.activeElement
    : undefined;

const SidebarLink = ({
  collapsed,
  item,
  onNavigate,
}: {
  readonly collapsed: boolean;
  readonly item: NavItem;
  readonly onNavigate?: () => void;
}) => {
  const Anchor = item.active === undefined ? NavLink : Link;
  const waiting = item.waiting ? `${item.waiting} waiting` : undefined;
  const markClassName = cn(
    "text-foreground grid h-5 min-w-5 shrink-0 place-items-center border border-[var(--border-ink)] bg-[var(--color-class-adjustment-bright)]",
    collapsed ? "absolute -top-1 -right-1" : "ml-auto",
  );
  const navLink = (
    <Anchor
      aria-current={item.active ? "page" : undefined}
      className={cn(
        navLinkClass({ collapsed }),
        item.pathLabel && !collapsed && "h-auto min-h-9",
        (item.attention || waiting) && "relative",
      )}
      to={item.to}
      onClick={(event) => {
        if (isPlainLinkClick(event)) onNavigate?.();
      }}
    >
      <item.icon className="size-4 shrink-0" aria-hidden="true" />
      {item.pathLabel && !collapsed ? (
        <FqnPath
          value={item.label}
          focusable={false}
          collapseAncestors={item.pathLabel === "compact"}
          truncate={false}
          className="block normal-case"
          ancestorClassName="break-normal wrap-anywhere text-inherit"
          leafClassName="font-bold break-normal wrap-anywhere text-inherit"
        />
      ) : (
        <span
          className={cn(
            collapsed && "sr-only",
            item.customTitle && "min-w-0 truncate normal-case",
          )}
        >
          {item.label}
        </span>
      )}
      {item.attention ? (
        <span className={markClassName}>
          <WarningDiamond className="size-4" aria-hidden="true" />
          <span className="sr-only">{item.attention}</span>
        </span>
      ) : null}
      {waiting ? (
        <span className={cn(markClassName, "px-1 font-mono text-xs")}>
          <span>
            {item.waiting}
            <span className="sr-only"> waiting</span>
          </span>
        </span>
      ) : null}
    </Anchor>
  );
  const detail = item.attention ?? waiting ?? item.accountPath;

  return collapsed ||
    item.attention ||
    (item.customTitle && !item.pathLabel) ? (
    <Tooltip
      label={
        detail && detail !== item.label
          ? `${item.label} · ${detail}`
          : item.label
      }
      asChild
    >
      {navLink}
    </Tooltip>
  ) : (
    navLink
  );
};

const CommandPaletteButton = ({
  collapsed,
  onOpen = openCommandPalette,
}: {
  readonly collapsed: boolean;
  readonly onOpen?: () => void;
}) => {
  const [hovered, setHovered] = useState(false);
  const button = (
    <Button
      type="button"
      variant="outline"
      className={cn("w-full", collapsed && "px-0")}
      aria-label="Command palette"
      onClick={onOpen}
      onPointerEnter={() => setHovered(true)}
      onPointerLeave={() => setHovered(false)}
    >
      <Search aria-hidden="true" />
      <span className={cn(collapsed && "sr-only")}>Command palette</span>
    </Button>
  );

  return (
    <Tooltip
      label={
        collapsed && !hovered
          ? "Command palette"
          : "Command palette · Cmd/Ctrl+K (outside editors and overlays)"
      }
      className="w-full"
      asChild
      hoverOnly={!collapsed}
    >
      {button}
    </Tooltip>
  );
};

const LogoutButton = ({
  buttonRef,
  collapsed,
  pending,
  onLogout,
}: {
  readonly buttonRef: Ref<HTMLButtonElement>;
  readonly collapsed: boolean;
  readonly pending: boolean;
  readonly onLogout: () => void;
}) => {
  const label = pending ? "Logging out…" : "Log out";
  const button = (
    <Button
      ref={buttonRef}
      type="button"
      variant="outline"
      className={cn("w-full", collapsed && "px-0")}
      aria-label={label}
      disabled={pending}
      onClick={onLogout}
    >
      <Logout aria-hidden="true" />
      <span className={cn(collapsed && "sr-only")} aria-live="polite">
        {label}
      </span>
    </Button>
  );

  return collapsed || pending ? (
    <Tooltip label={label} className="w-full" asChild={!pending}>
      {button}
    </Tooltip>
  ) : (
    button
  );
};

const HouseholdNavigation = ({
  collapsed,
  onNavigate,
}: {
  collapsed: boolean;
  onNavigate?: () => void;
}) => {
  const { data, errorDetails, pending, retry } = useShell();
  const search = useLastTransactionsPageSearch();
  const location = useLocation();
  const answerEntity = useContext(DestinationEntitiesContext);
  const reviewCount = useReviewCount();
  if (!data && !collapsed)
    return (
      <ErrorState
        details={errorDetails ?? "Unknown error"}
        message="Navigation could not be loaded."
        onRetry={retry}
        pending={pending}
      />
    );
  if (!data)
    return (
      <Tooltip label="Navigation could not be loaded. Retry navigation" asChild>
        <Button
          variant="outline"
          disabled={pending}
          onClick={retry}
          aria-label="Retry navigation"
        >
          <Reload aria-hidden="true" />
        </Button>
      </Tooltip>
    );
  const nav = data.navigation.effective;
  const items = menuItems(data, search, answerEntity);
  const active = activeItems(items, location);
  return (
    <>
      <nav className="flex flex-col gap-1">
        {items.map(({ item, link, warning: message }, index) => {
          if (item.kind === "separator") {
            return item.label && !collapsed ? (
              <p
                key={index}
                className={cn(
                  "font-heading px-2 pt-3 pb-1 text-xs font-bold break-words text-[var(--frame-muted)]",
                  !data.navigation.value && "uppercase",
                )}
              >
                {item.label}
              </p>
            ) : (
              <div key={index} className="py-2">
                <Separator className="bg-[var(--frame-muted)]" />
                {item.label && <span className="sr-only">{item.label}</span>}
              </div>
            );
          }
          if (!link) {
            return collapsed ? (
              <Tooltip key={index} label={message ?? ""} asChild>
                <span
                  tabIndex={0}
                  className="text-destructive flex h-9 shrink-0 items-center justify-center"
                >
                  <WarningDiamond className="size-4" aria-hidden="true" />
                  <span className="sr-only">{message}</span>
                </span>
              </Tooltip>
            ) : (
              <p
                key={index}
                className="border-destructive bg-card text-destructive border-2 p-2 text-xs font-semibold wrap-anywhere"
              >
                {message}
              </p>
            );
          }
          return (
            <SidebarLink
              key={index}
              collapsed={collapsed}
              onNavigate={onNavigate}
              item={{
                icon: link.icon,
                active: active[index] ?? false,
                accountPath: link.accountPath,
                label: link.label,
                customTitle: link.customTitle,
                pathLabel: link.pathLabel,
                to: link.to,
                waiting: link.role === "review" ? reviewCount : undefined,
              }}
            />
          );
        })}
      </nav>
      {nav.show_featured_balances && (
        <BalanceStrip collapsed={collapsed} onNavigate={onNavigate} />
      )}
    </>
  );
};
const UtilityNavigation = ({
  collapsed,
  onNavigate,
}: {
  readonly collapsed: boolean;
  readonly onNavigate?: () => void;
}) => {
  const needsAttention = providerNeedsAttention(useProviderStatus());
  return (
    <nav className="flex flex-col gap-1">
      <SidebarLink
        collapsed={collapsed}
        item={{ icon: Chart, label: "Status", to: "/status" }}
        onNavigate={onNavigate}
      />
      <SidebarLink
        collapsed={collapsed}
        item={{
          attention: needsAttention
            ? "A bank connection needs attention"
            : undefined,
          icon: SettingsCog2,
          label: "Settings",
          to: "/settings",
        }}
        onNavigate={onNavigate}
      />
    </nav>
  );
};

const NavigationSections = ({
  collapsed,
  logoutButtonRef,
  logoutPending,
  onLogout,
  onNavigate,
  onOpenCommandPalette,
  showLogout,
}: {
  readonly collapsed: boolean;
  readonly logoutButtonRef: Ref<HTMLButtonElement>;
  readonly logoutPending: boolean;
  readonly onLogout: () => void;
  readonly onNavigate?: () => void;
  readonly onOpenCommandPalette?: () => void;
  readonly showLogout: boolean;
}) => (
  <div className="flex min-h-0 flex-1 flex-col">
    <div className="flex min-h-0 flex-1 scroll-py-1 flex-col gap-5 overflow-y-auto p-3">
      <div className="flex flex-col gap-2">
        <CommandPaletteButton
          collapsed={collapsed}
          onOpen={onOpenCommandPalette}
        />
      </div>

      <HouseholdNavigation collapsed={collapsed} onNavigate={onNavigate} />
    </div>
    <div
      className={cn(
        "flex shrink-0 flex-col gap-3 p-3 pt-0",
        showLogout &&
          "compact-shell:[@media(max-height:24rem)]:grid compact-shell:[@media(max-height:24rem)]:grid-cols-2 compact-shell:[@media(max-height:24rem)]:gap-1 compact-shell:[@media(max-height:24rem)]:pb-1",
      )}
    >
      <Separator className="col-span-full" />
      <UtilityNavigation collapsed={collapsed} onNavigate={onNavigate} />
      {showLogout ? (
        <LogoutButton
          buttonRef={logoutButtonRef}
          collapsed={collapsed}
          pending={logoutPending}
          onLogout={onLogout}
        />
      ) : null}
    </div>
  </div>
);

const ShellFrame = () => {
  const {
    preferences: { sidebarCollapsed },
  } = usePreferencesView();
  const authentication = useAuthenticationView();
  const commandPaletteOpen = useCommandPaletteOpen();
  const entryModal = useTransactionEntryPanelView();
  const definitionLaunch = useRecurringDefinitionEditorLaunch();
  const templateEditor = useTemplateEditorView();
  const [logoutPending, setLogoutPending] = useState(false);
  const [logoutError, setLogoutError] = useState<string>();
  const desktopLogoutButtonRef = useRef<HTMLButtonElement>(null);
  const desktopNavigationRef = useRef<HTMLElement>(null);
  const mobileLogoutButtonRef = useRef<HTMLButtonElement>(null);
  const mobileNavigationButtonRef = useRef<HTMLButtonElement>(null);
  const lastNavigationFocusSurfaceRef = useRef<"compact" | "roomy" | undefined>(
    undefined,
  );
  const [mobileNavigationOpen, setMobileNavigationOpen] = useState(false);
  const [entrySaveNotice, setEntrySaveNotice] = useState<
    | {
        readonly avoidDetailActions?: boolean;
        readonly id: number;
        readonly message: string;
        readonly tone?: "error" | "success";
      }
    | undefined
  >();
  const entrySaveNoticeIdRef = useRef(0);
  const lookups = useLedgerLookupsResource(
    entryModal.open || templateEditor.open,
  );
  const location = useLocation();
  const navigate = useNavigate();
  const pageInstanceKey = usePageInstanceKey();
  const pageRecords = usePageRecords();
  // A create launch opens once its date is settled, because the panel fills blank dates only as it initializes.
  const entryDateUnsettled =
    entryModal.open && entryModal.initiatedDate === undefined;
  const entryDate = entryDateUnsettled
    ? newEntryDate(location, pageRecords)
    : entryModal.initiatedDate;
  useLayoutEffect(() => {
    if (entryDateUnsettled && entryDate !== undefined)
      settleTransactionEntryDate(entryDate);
  }, [entryDate, entryDateUnsettled]);
  const editorNavigation = useEditorNavigation();
  const editorBlocker = useBlocker(({ currentLocation, nextLocation }) => {
    const editor = getEditorGuardSnapshot().editor;
    return (
      Boolean(editor?.dirty || editor?.saving) &&
      leavesPageInstance(currentLocation, nextLocation)
    );
  });
  const discardPromptOpen =
    editorBlocker.state === "blocked" &&
    editorNavigation.dirtyLabel !== undefined &&
    !editorNavigation.saving;
  const keepEditingOpenerRef = useRef<OverlayOpener | undefined>(undefined);
  const keepEditingRef = useRef(false);

  useLayoutEffect(() => {
    if (discardPromptOpen) {
      const control = document.activeElement;
      keepEditingOpenerRef.current =
        getEditorGuardSnapshot().editor?.root.current?.contains(control)
          ? captureOverlayOpener(control)
          : undefined;
      return;
    }
    // The prompt closes when the router's reset commits, so Keep editing refocuses only once it stops trapping focus.
    if (!keepEditingRef.current) return;
    keepEditingRef.current = false;
    const editor = getEditorGuardSnapshot().editor;
    const opener = keepEditingOpenerRef.current;
    if (editor)
      window.requestAnimationFrame(() =>
        window.requestAnimationFrame(() => {
          if (opener) restoreOverlayOpener(opener);
          else editor.focus();
        }),
      );
  }, [discardPromptOpen]);

  useEffect(() => {
    // A held navigation with nothing left to protect is released and the page stays, as when a save ends unchanged or under the prompt.
    if (
      editorBlocker.state === "blocked" &&
      editorNavigation.dirtyLabel === undefined &&
      !editorNavigation.saving
    )
      editorBlocker.reset();
  }, [editorBlocker, editorNavigation.dirtyLabel, editorNavigation.saving]);

  useLayoutEffect(() => {
    // The page this commit shows has published its instance since the render read the key.
    if (
      !definitionLaunch ||
      definitionLaunch.originKey === getPageInstance()?.key
    )
      return;
    closeRecurringDefinitionEditor();
    window.requestAnimationFrame(() => {
      if (document.activeElement !== document.body) return;
      focusWithoutTooltip(
        document.querySelector<HTMLElement>("main h1[tabindex='-1']"),
        { preventScroll: true },
      );
    });
  }, [definitionLaunch, location, pageInstanceKey]);
  const [searchParams, setSearchParams] = useSearchParams();
  const entryParam =
    location.pathname === "/" ? null : searchParams.get("entry");
  const previousEntryParamRef = useRef(entryParam);
  const closingEntryRef = useRef(false);
  const openingEntryUrlRef = useRef(false);
  const historyEntryClosePendingRef = useRef(false);
  const entryCloseRequestRef = useRef<(() => void) | null>(null);
  const entryDetailParamRef = useRef(
    entryParam ? transactionDetailParams(searchParams)[0] : null,
  );

  useEffect(() => {
    let compactNavigationWasVisible = Boolean(
      mobileNavigationButtonRef.current?.getClientRects().length,
    );
    const trackNavigationFocus = (event: FocusEvent) => {
      const target =
        event.target instanceof HTMLElement ? event.target : undefined;
      if (
        target === mobileNavigationButtonRef.current ||
        target?.closest("[data-mobile-navigation-content]")
      ) {
        lastNavigationFocusSurfaceRef.current = "compact";
        return;
      }
      if (target && desktopNavigationRef.current?.contains(target)) {
        lastNavigationFocusSurfaceRef.current = "roomy";
        return;
      }
      if (target !== document.body) {
        lastNavigationFocusSurfaceRef.current = undefined;
      }
    };
    const visibleRoomyNavigationTarget = () => {
      const currentPageLink =
        desktopNavigationRef.current?.querySelector<HTMLElement>(
          "[aria-current='page']",
        );
      if (currentPageLink?.getClientRects().length) return currentPageLink;
      const commandPaletteButton =
        desktopNavigationRef.current?.querySelector<HTMLElement>(
          "button[aria-label='Command palette']",
        );
      return commandPaletteButton?.getClientRects().length
        ? commandPaletteButton
        : undefined;
    };
    const closeOnEscape = (event: KeyboardEvent) => {
      if (
        !mobileNavigationOpen ||
        event.key !== "Escape" ||
        event.defaultPrevented
      ) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      setMobileNavigationOpen(false);
    };
    const handOffBreakpointFocus = () => {
      const compactNavigationIsVisible = Boolean(
        mobileNavigationButtonRef.current?.getClientRects().length,
      );
      if (compactNavigationIsVisible === compactNavigationWasVisible) return;
      compactNavigationWasVisible = compactNavigationIsVisible;
      const previousSurface = lastNavigationFocusSurfaceRef.current;
      const destinationSurface = compactNavigationIsVisible
        ? "compact"
        : "roomy";
      if (!compactNavigationIsVisible && mobileNavigationOpen) {
        setMobileNavigationOpen(false);
      }
      if (!previousSurface || previousSurface === destinationSurface) return;
      const activeElement =
        document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
      const activeElementIsVisible = Boolean(
        activeElement &&
        activeElement !== document.body &&
        activeElement.getClientRects().length,
      );
      const activeElementWasOnPreviousSurface =
        previousSurface === "compact"
          ? activeElement === mobileNavigationButtonRef.current ||
            Boolean(activeElement?.closest("[data-mobile-navigation-content]"))
          : Boolean(
              activeElement &&
              desktopNavigationRef.current?.contains(activeElement),
            );
      if (activeElementIsVisible && !activeElementWasOnPreviousSurface) return;
      window.requestAnimationFrame(() => {
        const focusTarget = compactNavigationIsVisible
          ? mobileNavigationButtonRef.current
          : visibleRoomyNavigationTarget();
        focusWithoutTooltip(focusTarget, {
          preventScroll: compactNavigationIsVisible,
        });
        lastNavigationFocusSurfaceRef.current = destinationSurface;
      });
    };
    document.addEventListener("focusin", trackNavigationFocus, {
      capture: true,
    });
    window.addEventListener("keydown", closeOnEscape, { capture: true });
    window.addEventListener("resize", handOffBreakpointFocus);
    return () => {
      document.removeEventListener("focusin", trackNavigationFocus, {
        capture: true,
      });
      window.removeEventListener("keydown", closeOnEscape, { capture: true });
      window.removeEventListener("resize", handOffBreakpointFocus);
    };
  }, [mobileNavigationOpen]);

  useEffect(() => {
    const markEntryUrlOpening = () => {
      openingEntryUrlRef.current = true;
    };
    window.addEventListener(transactionEntryWillOpenEvent, markEntryUrlOpening);
    return () => {
      window.removeEventListener(
        transactionEntryWillOpenEvent,
        markEntryUrlOpening,
      );
    };
  }, []);

  useEffect(() => {
    if (!logoutPending && logoutError && !commandPaletteOpen) {
      const target = [
        mobileLogoutButtonRef.current,
        desktopLogoutButtonRef.current,
      ].find((button) => button && button.getClientRects().length > 0);
      focusWithoutTooltip(target, { preventScroll: true });
    }
  }, [commandPaletteOpen, logoutError, logoutPending]);

  const handleLogout = () => {
    setLogoutPending(true);
    setLogoutError(undefined);
    void logoutAuthentication().then((error) => {
      setLogoutPending(false);
      if (error) {
        setLogoutError(error);
      }
    });
  };

  const openCommandPaletteFromMobileNavigation = () => {
    setMobileNavigationOpen(false);
    window.setTimeout(() => {
      // The button that asked closed with the navigation, so the palette opens from the navigation's own trigger.
      focusWithoutTooltip(mobileNavigationButtonRef.current);
      openCommandPalette();
    });
  };

  useEffect(() => {
    if (
      closingEntryRef.current &&
      !previousEntryParamRef.current &&
      !entryParam &&
      entryModal.open
    ) {
      closingEntryRef.current = false;
    }
    if (
      closingEntryRef.current ||
      (previousEntryParamRef.current && !entryParam) ||
      !entryModal.open ||
      !entryModal.requestedEntry ||
      entryParam === entryModal.requestedEntry
    ) {
      return;
    }
    openingEntryUrlRef.current = true;
    setSearchParams(
      (current) => {
        const next = new URLSearchParams(current);
        next.set("entry", entryModal.requestedEntry!);
        return next;
      },
      { replace: Boolean(entryParam) },
    );
  }, [entryModal.open, entryModal.requestedEntry, entryParam, setSearchParams]);

  useEffect(() => {
    const previousEntryParam = previousEntryParamRef.current;
    previousEntryParamRef.current = entryParam;
    if (openingEntryUrlRef.current) {
      if (entryParam !== entryModal.requestedEntry) {
        return;
      }
      openingEntryUrlRef.current = false;
    }
    if (entryParam && entryParam !== previousEntryParam) {
      entryDetailParamRef.current = transactionDetailParams(searchParams)[0];
    }
    if (!entryParam) {
      if (historyEntryClosePendingRef.current) {
        return;
      }
      closingEntryRef.current = false;
      entryDetailParamRef.current = null;
      if (previousEntryParam || entryModal.open) {
        closeTransactionEntryPanel();
      }
      return;
    }

    historyEntryClosePendingRef.current = false;
    if (closingEntryRef.current) {
      return;
    }

    const routeAlreadyOpen =
      entryModal.requestedEntry === entryParam && entryModal.open;
    if (routeAlreadyOpen) {
      return;
    }
    const removeEntryParam = () => {
      setSearchParams(
        (current) => {
          const next = new URLSearchParams(current);
          next.delete("entry");
          return next;
        },
        { replace: true },
      );
    };
    if (!canLaunchEditor("entry")) {
      removeEntryParam();
      return;
    }

    if (entryParam === "new") {
      openTransactionEntryRoute(
        entryParam,
        undefined,
        captureTransactionEntryLaunchContext(),
      );
      return;
    }
    if (entryParam.startsWith("new:")) {
      const initialTab = createEntryTypes[entryParam.slice(4)];
      if (initialTab) {
        openTransactionEntryRoute(
          entryParam,
          initialTab,
          captureTransactionEntryLaunchContext(),
        );
        return;
      }
    }

    const match = savedEntryPattern.exec(entryParam);
    if (!match) {
      removeEntryParam();
      return;
    }

    const type = match[1] as "duplicate" | "edit" | "split";
    const transactionId = Number(match[2]);
    loadTransactionEntryRoute(
      entryParam,
      () => {
        void fetchTransactionById(transactionId).then((result) => {
          if (
            result.data &&
            !result.data.tombstoned_at &&
            transactionActionApplicability(result.data)[type]
          ) {
            resolveTransactionEntryRoute(entryParam, {
              transaction: result.data,
              type,
            });
            return;
          }
          const action = {
            edit: "Edit",
            split: "Split",
            duplicate: "Duplicate",
          }[type];
          failTransactionEntryRoute(
            entryParam,
            result.response?.status === 404 || result.data?.tombstoned_at
              ? "This transaction could not be found."
              : `This transaction is unavailable for ${action}.`,
          );
        });
      },
      captureTransactionEntryLaunchContext(),
    );
  }, [
    entryModal.open,
    entryModal.requestedEntry,
    entryParam,
    searchParams,
    setSearchParams,
  ]);

  const closeEntryModal = useCallback(() => {
    openingEntryUrlRef.current = false;
    closingEntryRef.current = true;
    previousEntryParamRef.current = null;
    historyEntryClosePendingRef.current = false;
    // Flush after closing the store so a reopen cannot see the old entry URL.
    closeTransactionEntryPanel();
    setSearchParams(
      () => {
        const next = new URLSearchParams(window.location.search);
        next.delete("entry");
        if (
          entryDetailParamRef.current &&
          !transactionDetailParams(next).length
        ) {
          next.set(...entryDetailParamRef.current);
        }
        return next;
      },
      { flushSync: true, replace: true },
    );
  }, [setSearchParams]);

  useEffect(() => {
    const closeEntryAfterHistoryNavigation = () => {
      if (new URL(window.location.href).searchParams.has("entry")) {
        return;
      }
      if (
        !entryModal.open ||
        !entryModal.requestedEntry ||
        !entryCloseRequestRef.current
      ) {
        return;
      }
      openingEntryUrlRef.current = false;
      closingEntryRef.current = false;
      historyEntryClosePendingRef.current = true;
      setSearchParams(
        () => {
          const next = new URLSearchParams(window.location.search);
          next.set("entry", entryModal.requestedEntry!);
          return next;
        },
        { replace: true },
      );
      entryCloseRequestRef.current();
    };
    window.addEventListener("popstate", closeEntryAfterHistoryNavigation);
    return () => {
      window.removeEventListener("popstate", closeEntryAfterHistoryNavigation);
    };
  }, [entryModal.open, entryModal.requestedEntry, setSearchParams]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.key.toLocaleLowerCase() !== "k" ||
        event.altKey ||
        event.shiftKey ||
        (!event.metaKey && !event.ctrlKey)
      ) {
        return;
      }
      const commandPaletteOpen = getCommandPaletteSnapshot().open;
      if (!commandPaletteOpen && hasActiveOverlay()) {
        event.preventDefault();
        return;
      }

      event.preventDefault();
      toggleCommandPalette();
    };

    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      window.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        !matchesListSearchShortcut(event) ||
        isEditableTarget(event.target) ||
        isListSearchFocusInsideDialog() ||
        hasActiveOverlay()
      ) {
        return;
      }
      const input = resolveVisibleListSearchInput(document.activeElement);
      if (!input) return;

      event.preventDefault();
      input.focus();
      input.select();
    };

    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      window.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, []);

  useEffect(() => {
    const tabs: Readonly<Record<string, TransactionEntryType>> = {
      s: "spend",
      i: "income",
      r: "refund",
      t: "transfer",
      e: "exchange",
      a: "advanced",
    };
    let timer: number | undefined;
    const cancel = () => {
      window.clearTimeout(timer);
      timer = undefined;
    };
    const open = (tab: TransactionEntryType | undefined) => {
      cancel();
      if (hasActiveOverlay("entry") || isEditableTarget(document.activeElement))
        return;
      openTransactionEntryPanel(
        focusedElement(),
        tab,
        captureTransactionEntryLaunchContext(),
      );
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (timer !== undefined) {
        if (["Meta", "Control", "Alt", "Shift"].includes(event.key)) return;
        if (hasActiveOverlay("entry") || isEditableTarget(event.target)) {
          cancel();
          return;
        }
        if (event.key === "Escape") {
          event.preventDefault();
          event.stopPropagation();
          cancel();
          return;
        }
        const tab = tabs[event.key.toLowerCase()];
        if (
          tab &&
          !event.metaKey &&
          !event.ctrlKey &&
          !event.altKey &&
          !event.shiftKey
        ) {
          event.preventDefault();
          event.stopPropagation();
          open(tab);
        } else {
          open("spend");
        }
        return;
      }
      if (
        event.key.toLowerCase() !== "n" ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        event.shiftKey ||
        hasActiveOverlay("entry") ||
        isEditableTarget(event.target)
      ) {
        return;
      }
      event.preventDefault();
      timer = window.setTimeout(() => open(undefined), 200);
    };
    window.addEventListener("keydown", onKeyDown, true);
    window.addEventListener("blur", cancel);
    window.addEventListener("visibilitychange", cancel);
    return () => {
      window.removeEventListener("keydown", onKeyDown, true);
      window.removeEventListener("blur", cancel);
      window.removeEventListener("visibilitychange", cancel);
      cancel();
    };
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.key !== "?" ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        hasHelpBlockingOverlay() ||
        isEditableTarget(event.target)
      )
        return;
      event.preventDefault();
      openKeyboardShortcuts(focusedElement());
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  return (
    <div className="bg-background text-foreground paper:min-h-0 min-h-svh">
      <aside
        ref={desktopNavigationRef}
        className={cn(
          "roomy-shell:flex paper:hidden fixed inset-y-0 left-0 z-10 hidden flex-col border-r-2 border-[var(--border-ink)] bg-[var(--frame)] text-[var(--frame-foreground)] shadow-[var(--shadow-pixel)]",
          sidebarCollapsed ? "w-[76px]" : "w-64",
        )}
        aria-label="Primary"
      >
        <div
          className={cn(
            "flex h-16 items-center gap-3 border-b-2 border-[var(--border-ink)] px-3",
            sidebarCollapsed && "justify-center px-2",
          )}
        >
          <Archive
            className="size-6 shrink-0 text-[var(--color-class-adjustment-bright)]"
            aria-hidden="true"
          />
          <span
            className={cn(
              "text-pixel text-base leading-none",
              sidebarCollapsed && "sr-only",
            )}
          >
            Mina
          </span>
        </div>

        <NavigationSections
          collapsed={sidebarCollapsed}
          logoutButtonRef={desktopLogoutButtonRef}
          logoutPending={logoutPending}
          onLogout={handleLogout}
          showLogout={authentication.phase === "authenticated"}
        />

        <div className="border-t-2 border-[var(--border-ink)] p-3">
          <Tooltip
            label={sidebarCollapsed ? "Expand sidebar" : "Collapse sidebar"}
            asChild
          >
            <Button
              type="button"
              variant="outline"
              size={sidebarCollapsed ? "icon" : "default"}
              className="w-full"
              aria-expanded={!sidebarCollapsed}
              aria-label={
                sidebarCollapsed ? "Expand sidebar" : "Collapse sidebar"
              }
              onClick={() => {
                setSidebarCollapsed(!sidebarCollapsed);
              }}
            >
              {sidebarCollapsed ? (
                <Menu aria-hidden="true" />
              ) : (
                <Close aria-hidden="true" />
              )}
              <span className={cn(sidebarCollapsed && "sr-only")}>
                {sidebarCollapsed ? "Expand" : "Collapse"}
              </span>
            </Button>
          </Tooltip>
        </div>
      </aside>

      <main
        className={cn(
          "paper:m-0 paper:min-h-0 paper:w-[calc(10.2in-2px)] paper:bg-none paper:p-0 paper:transition-none roomy-shell:px-8 roomy-shell:pb-3 min-h-svh bg-[var(--ground)] bg-[linear-gradient(90deg,rgb(237_234_247_/_4%)_1px,transparent_1px),linear-gradient(180deg,rgb(237_234_247_/_4%)_1px,transparent_1px)] bg-[size:16px_16px] px-5 pt-7 pb-[calc(5.5rem+env(safe-area-inset-bottom))] transition-[margin] duration-150 ease-[steps(2)]",
          sidebarCollapsed ? "roomy-shell:ml-[76px]" : "roomy-shell:ml-64",
        )}
      >
        <MobileTableControlsProvider>
          <MobileTableEditPanelProvider>
            <div className="paper:block paper:max-w-none mx-auto flex w-full max-w-7xl flex-col gap-6">
              <Outlet />
            </div>
            <div
              className={cn(
                "roomy-shell:hidden fixed inset-x-0 bottom-0 z-40 grid auto-cols-fr grid-flow-col gap-2 border-t-2 border-[var(--border-ink)] bg-[var(--frame)] px-3 pt-2 pb-[max(0.75rem,env(safe-area-inset-bottom))]",
                (commandPaletteOpen ||
                  entryModal.open ||
                  templateEditor.open) &&
                  "hidden",
              )}
              data-mobile-app-toolbar
            >
              <Popover
                open={mobileNavigationOpen}
                onOpenChange={setMobileNavigationOpen}
              >
                <PopoverTrigger asChild>
                  <Button
                    ref={mobileNavigationButtonRef}
                    type="button"
                    variant="outline"
                    className="h-11 min-w-0 justify-center bg-[var(--card)] text-[var(--foreground)] shadow-[var(--shadow-pixel)] data-[state=open]:bg-[var(--color-class-adjustment-bright)] data-[state=open]:shadow-[var(--shadow-pixel)]"
                    aria-label="Navigation"
                  >
                    <Menu aria-hidden="true" />
                    Navigation
                  </Button>
                </PopoverTrigger>
                <PopoverContent
                  compactBack={false}
                  side="top"
                  align="start"
                  sideOffset={10}
                  aria-label="Navigation"
                  data-mobile-navigation-content
                  className="flex max-h-[var(--radix-popover-content-available-height)] w-[min(20rem,calc(100vw-2rem))] flex-col overflow-hidden bg-[var(--frame)] p-0 text-[var(--frame-foreground)]"
                >
                  <div className="flex h-14 shrink-0 items-center gap-3 border-b-2 border-[var(--border-ink)] px-3">
                    <Archive
                      className="size-6 shrink-0 text-[var(--color-class-adjustment-bright)]"
                      aria-hidden="true"
                    />
                    <span className="text-pixel text-base leading-none">
                      Mina
                    </span>
                    <Button
                      type="button"
                      variant="outline"
                      className="ml-auto"
                      aria-label="Close navigation"
                      onClick={() => {
                        setMobileNavigationOpen(false);
                      }}
                    >
                      <Close aria-hidden="true" />
                      Close
                    </Button>
                  </div>
                  <NavigationSections
                    collapsed={false}
                    logoutButtonRef={mobileLogoutButtonRef}
                    logoutPending={logoutPending}
                    onLogout={handleLogout}
                    onNavigate={() => {
                      setMobileNavigationOpen(false);
                    }}
                    onOpenCommandPalette={
                      openCommandPaletteFromMobileNavigation
                    }
                    showLogout={authentication.phase === "authenticated"}
                  />
                </PopoverContent>
              </Popover>
              <MobileTableEditPanelTrigger />
              <MobileTableControlsTrigger />
            </div>
          </MobileTableEditPanelProvider>
        </MobileTableControlsProvider>
      </main>
      <CommandPalette />
      <KeyboardShortcutsDialog />
      {discardPromptOpen && (
        <ConfirmationDialog
          confirmIcon={<Trash aria-hidden="true" />}
          confirmLabel="Discard changes"
          cancelLabel="Keep editing"
          errorMessage={undefined}
          open
          pending={false}
          pendingLabel="Saving"
          title={`Discard ${editorNavigation.dirtyLabel} changes?`}
          onConfirm={editorBlocker.proceed}
          onOpenChange={(open) => {
            if (open) return;
            keepEditingRef.current = true;
            editorBlocker.reset();
            if (commandPaletteOpen) closeCommandPalette();
          }}
        >
          <p>
            Your unsaved {editorNavigation.dirtyLabel} changes will be lost.
          </p>
        </ConfirmationDialog>
      )}
      {definitionLaunch && definitionLaunch.originKey === pageInstanceKey ? (
        <DefinitionEditorPanel
          key={definitionLaunch.key}
          definition={definitionLaunch.definition}
          initialRecords={definitionLaunch.initialRecords}
          onClose={() => {
            // A navigation held during a save goes on instead, and the editor closes without touching its fragment.
            if (editorBlocker.state === "blocked") {
              closeRecurringDefinitionEditor();
              editorBlocker.proceed();
              return;
            }
            if (/^#definition-[1-9][0-9]*$/.test(location.hash)) {
              void navigate(
                { pathname: location.pathname, search: location.search },
                { replace: true },
              );
            }
            closeRecurringDefinitionEditor();
          }}
          onNotice={(message, tone = "success") => {
            entrySaveNoticeIdRef.current += 1;
            setEntrySaveNotice({
              avoidDetailActions:
                transactionDetailParams(searchParams).length > 0,
              id: entrySaveNoticeIdRef.current,
              message,
              tone,
            });
          }}
          onSaved={() => {
            refreshPageNotices();
            return refreshAfterRecurringDefinitionMutation();
          }}
          opener={definitionLaunch.opener}
        />
      ) : null}
      {templateEditor.launch ? (
        <TemplateEditorModal
          key={templateEditor.launch.key}
          launch={templateEditor.launch}
          loadingLookups={lookups.loading}
          lookups={lookups.snapshot}
          lookupsErrorMessage={lookups.errorMessage}
          open={templateEditor.open}
          onClose={closeTemplateEditor}
          onLookupsRetry={refreshLedgerLookups}
          onSaved={(message, template) => {
            const avoidDetailActions =
              transactionDetailParams(searchParams).length > 0;
            upsertTransactionTemplate(template);
            const noticeId = ++entrySaveNoticeIdRef.current;
            setEntrySaveNotice({
              avoidDetailActions,
              id: noticeId,
              message,
              tone: "success",
            });
            void refreshAfterTemplateMutation().then((refreshed) => {
              if (!refreshed && entrySaveNoticeIdRef.current === noticeId) {
                entrySaveNoticeIdRef.current += 1;
                setEntrySaveNotice({
                  avoidDetailActions,
                  id: entrySaveNoticeIdRef.current,
                  message: `${message} Template choices could not be refreshed.`,
                  tone: "error",
                });
              }
            });
          }}
        />
      ) : null}
      <EntryModal
        errorMessage={entryModal.errorMessage}
        globalNotice={logoutError}
        initiatedDate={entryDate ?? undefined}
        initialTab={entryModal.initialTab}
        initialTemplate={entryModal.initialTemplate}
        launch={entryModal.launch}
        loading={entryModal.loading}
        loadingCreate={entryModal.requestedEntry?.startsWith("duplicate:")}
        lookups={lookups.snapshot}
        lookupsErrorMessage={lookups.errorMessage}
        notice={entrySaveNotice}
        open={entryModal.open && entryDate !== undefined}
        recentTransactions={entryModal.recentTransactions}
        requestCloseRef={entryCloseRequestRef}
        opener={entryModal.opener}
        onClose={closeEntryModal}
        onGlobalNoticeDismiss={() => {
          setLogoutError(undefined);
        }}
        onLookupsRetry={refreshLedgerLookups}
        onNoticeDismiss={() => {
          setEntrySaveNotice(undefined);
        }}
        onSaved={async (transaction, context) => {
          const publishedTransaction =
            context.operation === "refreshed"
              ? (await fetchTransactionById(transaction.transaction_id)).data
              : transaction;
          if (publishedTransaction) {
            window.dispatchEvent(
              new CustomEvent(transactionEntrySavedEvent, {
                detail: publishedTransaction,
              }),
            );
          }
          await refreshAfterTransactionWrite(
            [publishedTransaction ?? transaction],
            context.operation === "refreshed"
              ? [...(context.previousTransactions ?? []), transaction]
              : context.previousTransactions,
          );
          if (context.operation === "refreshed") {
            return;
          }
          entrySaveNoticeIdRef.current += 1;
          setEntrySaveNotice({
            id: entrySaveNoticeIdRef.current,
            message:
              context.operation === "updated"
                ? "Transaction updated."
                : "Transaction saved.",
            tone: "success",
          });
        }}
      />
      {!entryModal.open && !templateEditor.open ? (
        <Toast
          key={entrySaveNotice?.id ?? "empty"}
          className={
            entrySaveNotice?.tone === "error"
              ? "text-destructive"
              : "text-[var(--color-money-in)]"
          }
          containerClassName={
            entrySaveNotice?.avoidDetailActions
              ? "compact-shell:bottom-auto top-20 bottom-auto"
              : undefined
          }
          message={entrySaveNotice?.message}
          onDismiss={() => {
            setEntrySaveNotice(undefined);
          }}
        />
      ) : null}
      {!entryModal.open && !templateEditor.open ? (
        <Toast
          containerClassName="compact-shell:bottom-[calc(7.75rem+env(safe-area-inset-bottom))] bottom-16 z-[80]"
          className="text-destructive"
          message={logoutError}
          onDismiss={() => {
            setLogoutError(undefined);
          }}
        />
      ) : null}
    </div>
  );
};

/** The shell asks once for every entity its destinations name, for the menu, the palette and the landing. */
export const AppShell = () => {
  const { data } = useShell();
  const answerEntity = useKnownEntities(destinationEntities(data));
  useEffect(() => {
    void refreshProviderStatus();
  }, []);
  return (
    <DestinationEntitiesContext value={answerEntity}>
      <ShellFrame />
    </DestinationEntitiesContext>
  );
};
