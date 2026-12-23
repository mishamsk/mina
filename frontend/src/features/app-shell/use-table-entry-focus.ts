import { useContext, useMemo } from "react";
import { useLocation } from "react-router";

import { transactionDetailParams } from "@/features/ledger/transaction-page-position";
import { WidgetIdContext } from "@/features/overlay-focus";
import { PrimaryWidgetContext } from "@/features/widget-url";
import type { RovingRowsEntryFocus } from "@/hooks/use-roving-rows";

import { hasActiveOverlay } from "./global-shortcuts";

const routeHasPendingFocusOwner = (): boolean => {
  const searchParams = new URLSearchParams(window.location.search);
  return (
    searchParams.has("entry") ||
    transactionDetailParams(searchParams).length > 0
  );
};

const isAppNavigationControl = (element: HTMLElement): boolean =>
  Boolean(
    element.closest("aside[aria-label='Primary'] a[href]") ||
    element.closest("[data-mobile-app-toolbar] [aria-label='Navigation']"),
  );

const isTableEntryFocusEligible = (): boolean => {
  if (routeHasPendingFocusOwner() || hasActiveOverlay()) return false;

  const activeElement = document.activeElement;
  if (!activeElement || activeElement === document.body) {
    return true;
  }
  if (!(activeElement instanceof HTMLElement)) return false;
  if (activeElement.matches("main h1[tabindex='-1']")) return true;
  if (isAppNavigationControl(activeElement)) return true;
  return false;
};

/** A table's page-entry focus attempt; a hosted table takes one only as its page's primary widget. */
export const useTableEntryFocus = ({
  identity,
  initialResultReady,
  rowIndex,
}: {
  readonly identity?: string;
  readonly initialResultReady: boolean;
  readonly rowIndex?: number;
}): RovingRowsEntryFocus | undefined => {
  const location = useLocation();
  const widgetId = useContext(WidgetIdContext);
  const primary = useContext(PrimaryWidgetContext);
  const entryIdentity = identity
    ? `${location.pathname}:${identity}`
    : location.pathname;
  const takesEntry = widgetId === undefined || widgetId === primary;

  return useMemo(
    () =>
      takesEntry
        ? {
            identity: entryIdentity,
            initialResultReady,
            isEligible: isTableEntryFocusEligible,
            rowIndex,
          }
        : undefined,
    [entryIdentity, initialResultReady, rowIndex, takesEntry],
  );
};
