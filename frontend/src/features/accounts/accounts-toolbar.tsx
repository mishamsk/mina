import {
  Cancel,
  ChevronDown,
  Circle,
  Eye,
  EyeOff,
  Search,
} from "pixelarticons/react";
import { useCallback, useEffect, useRef, useState } from "react";
import type { SetURLSearchParams } from "react-router";

import type { AccountType } from "@/api";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { useListSearchShortcuts } from "@/features/app-shell";
import type { WidgetUrl } from "@/features/widget-url";
import type { AccountListWidgetConfig } from "@/models/page-definition";

import {
  type AccountListFilters,
  accountTypes,
  readAccountListFilters,
  writeAccountListFlag,
  writeAccountListSearch,
  writeAccountListTypes,
} from "./account-list-filters";

const accountTypeLabels: Readonly<Record<AccountType, string>> = {
  flow: "Flow",
  owned: "Owned",
  party: "Party",
  system: "System",
};

interface AccountsToolbarProps {
  readonly config: AccountListWidgetConfig;
  readonly filters: AccountListFilters;
  readonly searchInputId: string;
  readonly setSearchParams: SetURLSearchParams;
  readonly typeInputId: string;
  readonly widgetUrl: WidgetUrl;
}

export const AccountsToolbar = ({
  config,
  filters: { hideZeroBalances, includeHidden, search, typeFilter },
  searchInputId,
  setSearchParams,
  typeInputId,
  widgetUrl,
}: AccountsToolbarProps) => {
  useListSearchShortcuts();
  const [searchInputDraft, setSearchInputDraft] = useState<
    string | undefined
  >();
  const requestedSearchRef = useRef(search.trim());
  const searchInputValue = searchInputDraft ?? search;

  useEffect(() => {
    requestedSearchRef.current = search.trim();
  }, [search]);

  useEffect(() => {
    const releaseSearchInputDraft = () => {
      setSearchInputDraft(undefined);
    };
    window.addEventListener("popstate", releaseSearchInputDraft);
    return () => {
      window.removeEventListener("popstate", releaseSearchInputDraft);
    };
  }, []);

  const writeSearch = useCallback(
    (nextSearch: string) => {
      const normalizedSearch = nextSearch.trim();
      if (normalizedSearch === requestedSearchRef.current) {
        return;
      }
      requestedSearchRef.current = normalizedSearch;
      setSearchParams((current) =>
        writeAccountListSearch(current, widgetUrl, config, normalizedSearch),
      );
    },
    [config, setSearchParams, widgetUrl],
  );

  const setSearch = useCallback(
    (nextSearch: string) => {
      setSearchInputDraft(nextSearch);
      writeSearch(nextSearch);
    },
    [writeSearch],
  );

  const commitSearch = useCallback(
    (nextSearch: string) => {
      setSearchInputDraft(undefined);
      writeSearch(nextSearch);
    },
    [writeSearch],
  );

  const toggleTypeFilter = useCallback(
    (type: AccountType) => {
      setSearchParams((current) => {
        const selectedTypes = new Set(
          readAccountListFilters(current, widgetUrl, config).typeFilter,
        );
        if (selectedTypes.has(type)) {
          selectedTypes.delete(type);
        } else {
          selectedTypes.add(type);
        }
        return writeAccountListTypes(current, widgetUrl, config, [
          ...selectedTypes,
        ]);
      });
    },
    [config, setSearchParams, widgetUrl],
  );

  const setHideZeroBalances = (nextHideZeroBalances: boolean) => {
    setSearchParams((current) =>
      writeAccountListFlag(
        current,
        widgetUrl,
        config,
        "nonzero",
        nextHideZeroBalances,
      ),
    );
  };

  const typeFilterLabel =
    typeFilter.length === 0
      ? "All types"
      : typeFilter.map((type) => accountTypeLabels[type]).join(", ");

  const setIncludeHidden = useCallback(
    (nextIncludeHidden: boolean) => {
      setSearchParams((current) =>
        writeAccountListFlag(
          current,
          widgetUrl,
          config,
          "hidden",
          nextIncludeHidden,
        ),
      );
    },
    [config, setSearchParams, widgetUrl],
  );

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
            placeholder="Full account path"
            value={searchInputValue}
            onFocus={(event) => {
              setSearchInputDraft(event.currentTarget.value);
            }}
            onBlur={(event) => {
              commitSearch(event.currentTarget.value);
            }}
            onChange={(event) => {
              setSearch(event.target.value);
            }}
          />
        </div>
      </div>

      <div className="flex flex-col gap-1">
        <label
          htmlFor={typeInputId}
          className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
        >
          Type
        </label>
        <Popover modal>
          <Tooltip label={typeFilterLabel} asChild>
            <PopoverTrigger asChild>
              <Button
                id={typeInputId}
                type="button"
                variant="outline"
                size="lg"
                aria-label={`Type: ${typeFilterLabel}`}
                className="min-w-32 justify-between"
              >
                <span className="max-w-48 truncate">{typeFilterLabel}</span>
                <ChevronDown aria-hidden="true" data-icon="inline-end" />
              </Button>
            </PopoverTrigger>
          </Tooltip>
          <PopoverContent
            compactBack
            aria-label="Account types"
            className="w-48 space-y-1 p-2"
          >
            {accountTypes.map((type) => {
              const selected = typeFilter.includes(type);
              return (
                <label
                  key={type}
                  className="flex min-h-8 cursor-pointer items-center gap-3 px-2 font-mono text-sm hover:bg-[var(--color-interactive-bright)]"
                >
                  <Checkbox
                    checked={selected}
                    onCheckedChange={() => {
                      toggleTypeFilter(type);
                    }}
                  />
                  {accountTypeLabels[type]}
                </label>
              );
            })}
          </PopoverContent>
        </Popover>
      </div>

      <Tooltip
        label={
          hideZeroBalances
            ? "Show zero-standing owned and party accounts"
            : "Hide zero-standing owned and party accounts"
        }
        asChild
      >
        <Button
          type="button"
          variant="outline"
          size="icon-lg"
          aria-label="Hide zero-standing accounts"
          aria-pressed={hideZeroBalances}
          className="aria-pressed:bg-[var(--table-header)]"
          onClick={() => {
            setHideZeroBalances(!hideZeroBalances);
          }}
        >
          {hideZeroBalances ? (
            <Cancel aria-hidden="true" data-icon="zero-standing-hidden" />
          ) : (
            <Circle aria-hidden="true" data-icon="zero-standing-shown" />
          )}
        </Button>
      </Tooltip>

      <Tooltip
        label={
          includeHidden ? "Hide hidden accounts" : "Include hidden accounts"
        }
        asChild
      >
        <Button
          type="button"
          variant="outline"
          size="lg"
          aria-label="Include hidden"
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
          Include hidden
        </Button>
      </Tooltip>
    </div>
  );
};
