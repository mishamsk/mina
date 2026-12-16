import { Eye, EyeOff, Search } from "pixelarticons/react";
import { type ReactNode, useState } from "react";
import type { SetURLSearchParams } from "react-router";

import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { useListSearchShortcuts } from "@/features/app-shell";
import { unprefixedUrl, type WidgetUrl } from "@/features/widget-url";
import type {
  CategoryListWidgetConfig,
  TagListWidgetConfig,
} from "@/models/page-definition";

export const readReferenceListFilters = (
  params: URLSearchParams,
  url: WidgetUrl,
  config: CategoryListWidgetConfig | TagListWidgetConfig,
) => {
  const defaultSearch = config.q?.trim() ?? "";
  const defaultIncludeHidden = config.include_hidden ?? false;
  return {
    defaultSearch,
    defaultIncludeHidden,
    includeHidden:
      url.read(params, hiddenKey, [String(defaultIncludeHidden)])[0] === "true",
    search: url.read(params, searchKey, [defaultSearch])[0] ?? "",
  };
};

interface ReferenceToolbarProps {
  readonly widgetUrl?: WidgetUrl;
  readonly defaultSearch?: string;
  readonly defaultIncludeHidden?: boolean;
  readonly extraControls?: ReactNode;
  readonly includeHidden: boolean;
  readonly search: string;
  readonly searchDraftResetVersion?: number;
  readonly searchInputId: string;
  readonly searchPlaceholder: string;
  readonly setSearchParams: SetURLSearchParams;
  readonly showIncludeHiddenToggle?: boolean;
  readonly toggleLabel?: string;
  readonly toggleOffTooltip?: string;
  readonly toggleOnTooltip?: string;
}

export const ReferenceToolbar = ({
  widgetUrl = unprefixedUrl,
  defaultSearch = "",
  defaultIncludeHidden = false,
  extraControls,
  includeHidden,
  search,
  searchDraftResetVersion = 0,
  searchInputId,
  searchPlaceholder,
  setSearchParams,
  showIncludeHiddenToggle = true,
  toggleLabel,
  toggleOffTooltip,
  toggleOnTooltip,
}: ReferenceToolbarProps) => {
  useListSearchShortcuts();
  const [searchInputDraft, setSearchInputDraft] = useState<{
    readonly resetVersion: number;
    readonly value: string | undefined;
  }>({ resetVersion: searchDraftResetVersion, value: undefined });
  const searchInputValue =
    searchInputDraft.resetVersion === searchDraftResetVersion
      ? (searchInputDraft.value ?? search)
      : search;

  const setSearch = (value: string, focused: boolean) => {
    setSearchInputDraft({
      resetVersion: searchDraftResetVersion,
      value: focused ? value : undefined,
    });
    setSearchParams(
      widgetUrl.write(
        new URLSearchParams(window.location.search),
        searchKey,
        [value.trim()],
        [defaultSearch],
      ),
    );
  };

  const setIncludeHidden = (enabled: boolean) => {
    setSearchParams(
      widgetUrl.write(
        new URLSearchParams(window.location.search),
        hiddenKey,
        [String(enabled)],
        [String(defaultIncludeHidden)],
      ),
    );
  };

  const hiddenToggleLabel = toggleLabel ?? "Include hidden";
  const hiddenToggleOffTooltip = toggleOffTooltip ?? hiddenToggleLabel;
  const hiddenToggleOnTooltip = toggleOnTooltip ?? hiddenToggleLabel;

  return (
    <div className="flex flex-wrap items-end gap-3">
      <div className="flex min-w-[16rem] flex-col gap-1">
        <label
          htmlFor={searchInputId}
          className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
        >
          Search
        </label>
        <div className="relative">
          <Search
            aria-hidden="true"
            className="text-muted-foreground pointer-events-none absolute top-1/2 left-2 size-4 -translate-y-1/2"
          />
          <input
            id={searchInputId}
            type="search"
            data-list-search-input
            autoComplete="off"
            className="bg-card text-foreground placeholder:text-muted-foreground h-9 w-full border-2 border-[var(--border-ink)] px-8 font-mono text-sm shadow-[var(--shadow-pixel)]"
            placeholder={searchPlaceholder}
            value={searchInputValue}
            onFocus={(event) => {
              setSearchInputDraft({
                resetVersion: searchDraftResetVersion,
                value: event.currentTarget.value,
              });
            }}
            onBlur={(event) => {
              setSearch(event.currentTarget.value, false);
            }}
            onChange={(event) => {
              setSearch(event.target.value, true);
            }}
          />
        </div>
      </div>

      {extraControls}

      {showIncludeHiddenToggle ? (
        <Tooltip
          label={includeHidden ? hiddenToggleOnTooltip : hiddenToggleOffTooltip}
          asChild
        >
          <Button
            type="button"
            variant="outline"
            size="lg"
            aria-label={hiddenToggleLabel}
            aria-pressed={includeHidden}
            className="aria-pressed:bg-[var(--table-header)]"
            onClick={() => {
              setIncludeHidden(!includeHidden);
            }}
          >
            {includeHidden ? (
              <EyeOff aria-hidden="true" data-icon="inline-start" />
            ) : (
              <Eye aria-hidden="true" data-icon="inline-start" />
            )}
            {hiddenToggleLabel}
          </Button>
        </Tooltip>
      ) : null}
    </div>
  );
};
const searchKey = "q";
const hiddenKey = "hidden";
export const searchParamNames = [searchKey];
export const referenceParamNames = [searchKey, hiddenKey];
export const categoryParamNames = [...referenceParamNames, "economic_intent"];
