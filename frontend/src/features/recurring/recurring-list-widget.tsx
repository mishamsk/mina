import { useCallback, useEffect, useId, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router";

import {
  apiErrorMessage,
  getRecurringDefinition,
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
  readonly definitionId: number;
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
  const [fragmentLookupAttempt, setFragmentLookupAttempt] = useState(0);
  // The fragment opens its editor once per mount or changed target, so list edits that keep it resolve nothing again.
  const definitionId = config.read_only
    ? undefined
    : definitionIdFromFragment(location.hash);
  const resolvedDefinitionRef = useRef<number | undefined>(undefined);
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

  const clearDefinitionFragment = useCallback(() => {
    if (definitionIdFromFragment(window.location.hash) === undefined) return;
    setFragmentLookupFailure(undefined);
    void navigate({ search: window.location.search }, { replace: true });
  }, [navigate]);

  useEffect(() => {
    if (definitionId === undefined) {
      resolvedDefinitionRef.current = undefined;
      return;
    }
    if (commandPaletteOpen || resolvedDefinitionRef.current === definitionId)
      return;
    let active = true;
    void getRecurringDefinition({
      path: { recurring_definition_id: definitionId },
    }).then((result) => {
      if (!active) return;
      resolvedDefinitionRef.current = definitionId;
      if (!result.data && result.response?.status !== 404) {
        setFragmentLookupFailure({
          definitionId,
          message: apiErrorMessage(
            result.error,
            "Recurring definition could not be loaded.",
          ),
        });
        return;
      }
      if (!result.data) {
        setNotice((current) => ({
          id: (current?.id ?? 0) + 1,
          message: "Recurring definition is no longer available.",
          tone: "error",
        }));
        clearDefinitionFragment();
        return;
      }
      const row =
        document.getElementById(`definition-${definitionId}`) ?? undefined;
      if (!openEditRecurringDefinitionEditor(result.data, row))
        clearDefinitionFragment();
      else if (row) revealRecurringDefinitionActionRow(row);
    });
    return () => {
      active = false;
    };
  }, [
    clearDefinitionFragment,
    commandPaletteOpen,
    definitionId,
    fragmentLookupAttempt,
  ]);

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
                if (openNewRecurringDefinitionEditor(opener))
                  clearDefinitionFragment();
              },
            }
      }
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>{toolbar}</WidgetToolbar>
      {fragmentLookupFailure &&
      fragmentLookupFailure.definitionId === definitionId ? (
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
              resolvedDefinitionRef.current = undefined;
              setFragmentLookupAttempt((current) => current + 1);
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
                    if (openEditRecurringDefinitionEditor(definition, opener))
                      clearDefinitionFragment();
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
