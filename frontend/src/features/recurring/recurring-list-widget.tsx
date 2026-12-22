import { Plus } from "pixelarticons/react";
import { useEffect, useRef, useState } from "react";
import {
  createSearchParams,
  type SetURLSearchParams,
  useLocation,
  useNavigate,
  useSearchParams,
} from "react-router";

import {
  apiErrorMessage,
  getRecurringDefinition,
  type RecurringDefinition,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { Button } from "@/components/ui/button";
import {
  useControlsInHeader,
  WidgetActions,
  WidgetToolbar,
} from "@/features/app-shell";
import { referenceKeys, ReferenceToolbar } from "@/features/reference";
import { useWidgetUrl } from "@/features/widget-url";
import type {
  RecurringListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import {
  canLaunchEditor,
  openEditRecurringDefinitionEditor,
  openNewRecurringDefinitionEditor,
  useCommandPaletteOpen,
  useRecurringDefinitionEditorView,
  useTemplateEditorView,
  useTransactionEntryPanelStore,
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
  widgetId,
}: WidgetProps<RecurringListWidgetConfig>) => {
  const controlsInHeader = useControlsInHeader();
  const location = useLocation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const widgetUrl = useWidgetUrl(widgetId);
  const defaultSearch = config.q?.trim() ?? "";
  const search =
    widgetUrl.read(searchParams, referenceKeys.search, [defaultSearch])[0] ??
    "";
  const [searchToolbarGeneration, setSearchToolbarGeneration] = useState(0);
  const recurringDefinitions = useRecurringDefinitionsResource(search);
  const commandPaletteOpen = useCommandPaletteOpen();
  const recurringDefinitionEditor = useRecurringDefinitionEditorView();
  const entryOpen = useTransactionEntryPanelStore((state) => state.open);
  const templateEditor = useTemplateEditorView();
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
    const searchField = document.getElementById("recurring-search");
    const target =
      searchField && searchField.getClientRects().length > 0
        ? searchField
        : document.querySelector<HTMLElement>(
            "[data-mobile-table-controls-trigger]",
          );
    target?.focus({ preventScroll: true });
  }, [search]);

  const writeSearch = (value: string) => {
    const next = widgetUrl.write(
      searchParams,
      referenceKeys.search,
      [value],
      [defaultSearch],
    );
    void navigate({
      pathname: location.pathname,
      hash: location.hash,
      search: next.toString(),
    });
  };

  // The search-only toolbar emits an unscoped q and omits it when cleared.
  const setToolbarParams: SetURLSearchParams = (init) => {
    const params = createSearchParams(
      typeof init === "function" ? init(searchParams) : init,
    );
    writeSearch(params.get(referenceKeys.search) ?? "");
  };

  useEffect(() => {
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
    if (
      entryOpen ||
      commandPaletteOpen ||
      recurringDefinitionEditor.open ||
      templateEditor.open
    ) {
      deferredFragmentNavigationRef.current = fragmentNavigation;
      return;
    }
    if (recurringDefinitions.loading || !recurringDefinitions.snapshot) {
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
        const opener = document.getElementById(`definition-${definitionId}`);
        if (opener instanceof HTMLElement) {
          revealRecurringDefinitionActionRow(opener);
        }
        handledFragmentNavigationRef.current = fragmentNavigation;
        deferredFragmentNavigationRef.current = undefined;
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
    entryOpen,
    commandPaletteOpen,
    location.hash,
    location.key,
    location.pathname,
    location.search,
    navigate,
    recurringDefinitionEditor.open,
    recurringDefinitions.loading,
    recurringDefinitions.snapshot,
    fragmentLookupRetryVersion,
    search,
    templateEditor.open,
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

  const newDefinitionAction = (
    <Button
      type="button"
      onClick={(event) => {
        clearDefinitionFragment();
        openNewRecurringDefinitionEditor(event.currentTarget);
      }}
    >
      <Plus aria-hidden="true" />
      New definition
    </Button>
  );
  const toolbar = (
    <ReferenceToolbar
      includeHidden={false}
      search={search}
      searchDraftResetVersion={searchToolbarGeneration}
      searchInputId="recurring-search"
      searchPlaceholder="Full definition path"
      setSearchParams={setToolbarParams}
      showIncludeHiddenToggle={false}
    />
  );
  const body = (
    <>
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
            writeSearch("");
            setSearchToolbarGeneration((current) => current + 1);
          }}
          onEdit={(definition, opener) => {
            if (!canLaunchEditor("definition")) return;
            clearDefinitionFragment();
            openEditRecurringDefinitionEditor(definition, opener);
          }}
          onNotice={showNotice}
          refresh={recurringDefinitions.refresh}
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
    </>
  );

  return controlsInHeader ? (
    <>
      <WidgetActions>{newDefinitionAction}</WidgetActions>
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      {body}
    </>
  ) : (
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <WidgetToolbar>{toolbar}</WidgetToolbar>
        {newDefinitionAction}
      </div>
      {body}
    </div>
  );
};
