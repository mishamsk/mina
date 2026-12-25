import type { AccountListWidgetConfig, AccountType } from "@/api";
import type { WidgetControls } from "@/features/widget-url";

/** Picker order; URL and control type selections follow it. */
export const accountTypes: readonly AccountType[] = [
  "owned",
  "party",
  "flow",
  "system",
];

export interface AccountListFilters {
  readonly hideZeroBalances: boolean;
  readonly includeHidden: boolean;
  /** Raw search text; requests and control writes trim it. */
  readonly search: string;
  /** Selected types in picker order; empty means all types. */
  readonly typeFilter: readonly AccountType[];
}

type FlagParameter = "hidden" | "nonzero";

/** Valid types as a set in picker order; unknown values and duplicates drop out. */
const canonicalTypes = (values: readonly string[]): readonly AccountType[] => {
  const selected = new Set(values);
  return accountTypes.filter((type) => selected.has(type));
};

// An empty selection or search is written as one empty value, which clears a configured default.
const typeValues = (types: readonly string[]): readonly string[] => {
  const canonical = canonicalTypes(types);
  return canonical.length > 0 ? canonical : [""];
};

const flagValues = (enabled: boolean): readonly string[] => [
  enabled ? "true" : "false",
];

const searchValues = (search: string): readonly string[] => [search.trim()];

const accountListDefaults = (
  config: AccountListWidgetConfig,
): Readonly<Record<FlagParameter | "q" | "type", readonly string[]>> => ({
  hidden: flagValues(config.include_hidden ?? false),
  nonzero: flagValues(config.hide_zero_balances ?? false),
  q: searchValues(config.q ?? ""),
  type: typeValues(config.account_type ?? []),
});

/** The list's filters: explicit parameters, otherwise the widget configuration. */
export const readAccountListFilters = (
  params: URLSearchParams,
  controls: WidgetControls,
  config: AccountListWidgetConfig,
): AccountListFilters => {
  const defaults = accountListDefaults(config);
  return {
    hideZeroBalances:
      controls.read(params, "nonzero", defaults.nonzero)[0] === "true",
    includeHidden:
      controls.read(params, "hidden", defaults.hidden)[0] === "true",
    search: controls.read(params, "q", defaults.q)[0] ?? "",
    typeFilter: canonicalTypes(controls.read(params, "type", defaults.type)),
  };
};

export const writeAccountListTypes = (
  params: URLSearchParams,
  controls: WidgetControls,
  config: AccountListWidgetConfig,
  types: readonly AccountType[],
): URLSearchParams =>
  controls.write(
    params,
    "type",
    typeValues(types),
    accountListDefaults(config).type,
  );

export const writeAccountListFlag = (
  params: URLSearchParams,
  controls: WidgetControls,
  config: AccountListWidgetConfig,
  name: FlagParameter,
  enabled: boolean,
): URLSearchParams =>
  controls.write(
    params,
    name,
    flagValues(enabled),
    accountListDefaults(config)[name],
  );

export const writeAccountListSearch = (
  params: URLSearchParams,
  controls: WidgetControls,
  config: AccountListWidgetConfig,
  search: string,
): URLSearchParams =>
  controls.write(
    params,
    "q",
    searchValues(search),
    accountListDefaults(config).q,
  );
export const accountListParamNames = Object.keys(accountListDefaults({}));
