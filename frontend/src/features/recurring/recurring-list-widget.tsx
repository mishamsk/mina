import { useEffect, useId, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router";

import {
  apiErrorMessage,
  getRecurringDefinition,
  type RecurringDefinition,
  type RecurringListWidgetConfig,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import { WidgetToolbar } from "@/features/app-shell";
import {
  readReferenceListFilters,
  referenceKeys,
  ReferenceToolbar,
} from "@/features/reference";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetControls } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
import {
  canLaunchEditor,
  openEditRecurringDefinitionEditor,
  openNewRecurringDefinitionEditor,
  useCommandPaletteOpen,
} from "@/store";

import {
  RecurringPageContent,
  revealRecurringDefinitionActionRow,
} from "./recurring-page-content";
import { useRecurringDefinitionsResource } from "./use-recurring-definitions-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
  readonly tone: "error" | "success";
}

interface FragmentLookupFailure {
  readonly fragmentNavigation: string;
  readonly message: string;
}

const definitionIdFromFragment = (hash: string): number | undefined => {
  const match = /^#definition-([1-9][0-9]*)$/.exec(hash);
  return match ? Number(match[1]) : undefined;
};

export const RecurringListWidget = ({
  config,
  pageRead,
  widgetId,
}: WidgetProps<RecurringListWidgetConfig>) => {
  const searchInputId = useId();
  const location = useLocation();
  const navigate = useNavigate();
  const controls = useWidgetControls(pageRead, widgetId);
  const { search, defaultSearch } = readReferenceListFilters(controls, config);
  const [searchToolbarGeneration, setSearchToolbarGeneration] = useState(0);
  const recurringDefinitions = useRecurringDefinitionsResource(search);
  const commandPaletteOpen = useCommandPaletteOpen();
  const [notice, setNotice] = useState<Notice | undefined>();
  const [fragmentLookupFailure, setFragmentLookupFailure] =
    useState<FragmentLookupFailure>();
  const [fragmentLookupRetryVersion, setFragmentLookupRetryVersion] =
    useState(0);
  const handledFragmentNavigationRef = useRef<string | undefined>(undefined);
  const deferredFragmentNavigationRef = useRef<string | undefined>(undefined);
  // Focusing before navigation commits would seed the draft with the old search.
  const focusAfterClear = useRef(false);
  useEffect(() => {
    if (!focusAfterClear.current || search !== "") {
      return;
    }
    focusAfterClear.current = false;
    const searchField = document.getElementById(searchInputId);
    const target =
      searchField && searchField.getClientRects().length > 0
        ? searchField
        : document.querySelector<HTMLElement>(
            "[data-mobile-table-controls-trigger]",
          );
    target?.focus({ preventScroll: true });
  }, [search, searchInputId]);

  useEffect(() => {
    if (config.read_only) return;
    const definitionId = definitionIdFromFragment(location.hash);
    if (definitionId === undefined) {
      handledFragmentNavigationRef.current = undefined;
      deferredFragmentNavigationRef.current = undefined;
      return;
    }
    const fragmentNavigation = `${location.key}:${location.hash}`;
    if (handledFragmentNavigationRef.current === fragmentNavigation) {
      return;
    }
    if (commandPaletteOpen) {
      deferredFragmentNavigationRef.current = fragmentNavigation;
      return;
    }
    if (
      recurringDefinitions.loading ||
      recurringDefinitions.errorMessage ||
      !recurringDefinitions.snapshot
    ) {
      return;
    }
    const snapshotDefinition = recurringDefinitions.snapshot.definitions.find(
      (candidate) => candidate.recurring_definition_id === definitionId,
    );
    let active = true;
    let frame: number | undefined;
    let deferredFrame: number | undefined;
    const showUnavailableDefinition = () => {
      handledFragmentNavigationRef.current = fragmentNavigation;
      deferredFragmentNavigationRef.current = undefined;
      frame = window.requestAnimationFrame(() => {
        setFragmentLookupFailure(undefined);
        setNotice((current) => ({
          id: (current?.id ?? 0) + 1,
          message: "Recurring definition is no longer available.",
          tone: "error",
        }));
        void navigate(
          { pathname: location.pathname, search: location.search },
          { replace: true },
        );
      });
    };
    const scheduleLinkedEditor = (definition: RecurringDefinition) => {
      const openLinkedEditor = () => {
        if (!active) {
          return;
        }
        setFragmentLookupFailure(undefined);
        handledFragmentNavigationRef.current = fragmentNavigation;
        deferredFragmentNavigationRef.current = undefined;
        // A fragment never replaces an open definition editor either.
        if (!canLaunchEditor("definition", { relaunch: false })) {
          void navigate(
            { pathname: location.pathname, search: location.search },
            { replace: true },
          );
          return;
        }
        const opener = document.getElementById(`definition-${definitionId}`);
        if (opener instanceof HTMLElement) {
          revealRecurringDefinitionActionRow(opener);
        }
        openEditRecurringDefinitionEditor(
          definition,
          opener instanceof HTMLElement ? opener : undefined,
        );
      };
      frame = window.requestAnimationFrame(() => {
        if (deferredFragmentNavigationRef.current === fragmentNavigation) {
          deferredFrame = window.requestAnimationFrame(openLinkedEditor);
          return;
        }
        openLinkedEditor();
      });
    };
    if (snapshotDefinition) {
      scheduleLinkedEditor(snapshotDefinition);
    } else if (!search.trim()) {
      showUnavailableDefinition();
    } else {
      void getRecurringDefinition({
        path: { recurring_definition_id: definitionId },
      }).then((result) => {
        if (!active) {
          return;
        }
        if (!result.data && result.response?.status === 404) {
          showUnavailableDefinition();
          return;
        }
        if (!result.data) {
          setFragmentLookupFailure({
            fragmentNavigation,
            message: apiErrorMessage(
              result.error,
              "Recurring definition could not be loaded.",
            ),
          });
          return;
        }
        scheduleLinkedEditor(result.data);
      });
    }
    return () => {
      active = false;
      if (frame !== undefined) {
        window.cancelAnimationFrame(frame);
      }
      if (deferredFrame !== undefined) {
        window.cancelAnimationFrame(deferredFrame);
      }
    };
  }, [
    commandPaletteOpen,
    config.read_only,
    location.hash,
    location.key,
    location.pathname,
    location.search,
    navigate,
    recurringDefinitions.errorMessage,
    recurringDefinitions.loading,
    recurringDefinitions.snapshot,
    fragmentLookupRetryVersion,
    search,
  ]);

  const clearDefinitionFragment = () => {
    if (definitionIdFromFragment(location.hash) === undefined) {
      return;
    }
    setFragmentLookupFailure(undefined);
    void navigate(
      { pathname: location.pathname, search: location.search },
      { replace: true },
    );
  };

  const showNotice = (message: string) => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
      tone: "success",
    }));
  };

  const toolbar = (
    <ReferenceToolbar
      includeHidden={false}
      search={search}
      searchDraftResetVersion={searchToolbarGeneration}
      searchInputId={searchInputId}
      searchPlaceholder="Full definition path"
      controls={controls}
      defaultSearch={defaultSearch}
      showIncludeHiddenToggle={false}
    />
  );
  return (
    <WidgetFrame
      title="Recurring"
      add={
        config.read_only
          ? undefined
          : {
              label: "New definition",
              onAdd: (opener) => {
                clearDefinitionFragment();
                openNewRecurringDefinitionEditor(opener);
              },
            }
      }
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      {fragmentLookupFailure?.fragmentNavigation ===
      `${location.key}:${location.hash}` ? (
        <div
          className="border-destructive bg-card flex flex-wrap items-center justify-between gap-3 border-2 p-3 shadow-[var(--shadow-pixel)]"
          role="alert"
        >
          <div>
            <p className="text-destructive font-semibold">
              Recurring definition could not be loaded.
            </p>
            <p className="text-muted-foreground text-sm">
              {fragmentLookupFailure.message}
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setFragmentLookupFailure(undefined);
              setFragmentLookupRetryVersion((current) => current + 1);
            }}
          >
            Retry
          </Button>
        </div>
      ) : null}
      <div className="flex min-h-0 flex-1 flex-col">
        <RecurringPageContent
          errorMessage={recurringDefinitions.errorMessage}
          filtered={search.trim() !== ""}
          loading={recurringDefinitions.loading}
          onClearFilter={() => {
            focusAfterClear.current = true;
            controls.setParams((current) =>
              controls.write(
                current,
                referenceKeys.search,
                [""],
                [defaultSearch],
              ),
            );
            setSearchToolbarGeneration((current) => current + 1);
          }}
          editor={
            config.read_only
              ? undefined
              : {
                  onEdit: (definition, opener) => {
                    if (!canLaunchEditor("definition")) return;
                    clearDefinitionFragment();
                    openEditRecurringDefinitionEditor(definition, opener);
                  },
                  onNotice: showNotice,
                }
          }
          retry={recurringDefinitions.retry}
          whenSettled={recurringDefinitions.whenSettled}
          snapshot={recurringDefinitions.snapshot}
        />
      </div>
      <Toast
        key={notice?.id ?? "empty"}
        className={
          notice?.tone === "error"
            ? "text-destructive"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
    </WidgetFrame>
  );
};
