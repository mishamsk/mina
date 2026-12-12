import type {
  HouseholdFlowDataset,
  HouseholdFlowInflationDisclosure,
  HouseholdFlowSelection,
} from "@/api";
import { householdFlowSelectionFromDataset } from "@/api";

const disclosureFields = [
  "source",
  "area",
  "area_label",
  "base_period",
  "first",
  "last",
  "retrieved_at",
] as const satisfies readonly (keyof HouseholdFlowInflationDisclosure)[];

const inflationDisclosureChanged = (
  previous: HouseholdFlowInflationDisclosure | undefined,
  next: HouseholdFlowInflationDisclosure | undefined,
): boolean =>
  previous === undefined || next === undefined
    ? previous !== next
    : disclosureFields.some((field) => previous[field] !== next[field]);

/**
 * Fetches a flow report for a page that displays `displayed`. When the
 * response carries a different inflation disclosure than the displayed
 * dataset while contributors are excluded, the ranked universe changed, so the
 * report is fetched once more with no excluded contributors.
 */
export const fetchFlowReportForDisplayed = async <
  Selection extends HouseholdFlowSelection | undefined,
  Result extends { readonly data?: unknown },
>(
  displayed: HouseholdFlowDataset | undefined,
  selection: Selection,
  fetch: (
    selection: NoInfer<Selection> | HouseholdFlowSelection,
  ) => Promise<Result>,
  datasetOf: (data: NonNullable<Result["data"]>) => HouseholdFlowDataset,
): Promise<Result> => {
  const result = await fetch(selection);
  if (!displayed || result.data === undefined || result.data === null) {
    return result;
  }
  const dataset = datasetOf(result.data);
  if (
    dataset.configuration.excluded_contributor_ids.length === 0 ||
    !inflationDisclosureChanged(displayed.inflation, dataset.inflation)
  ) {
    return result;
  }
  return fetch({
    ...householdFlowSelectionFromDataset(dataset),
    excludedContributorIds: [],
  });
};
