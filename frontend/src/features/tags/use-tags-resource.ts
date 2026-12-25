import {
  apiErrorMessage,
  fetchTagsPage,
  type TagsManagementParams,
} from "@/api";
import { refreshLedgerLookups } from "@/features/ledger";
import { refreshOverview } from "@/features/overview";
import { refreshManagementLists, useListResource } from "@/store";

const normalizedTagsPageParams = (
  params: TagsManagementParams,
): TagsManagementParams => ({
  includeHidden: params.includeHidden,
  q: params.q.trim(),
});

const tagsPageKey = (params: TagsManagementParams): string =>
  `${params.includeHidden ? "hidden" : "visible"}:${params.q.toLowerCase()}`;

export const useTagsResource = (requested: TagsManagementParams) => {
  const params = normalizedTagsPageParams(requested);
  return useListResource(
    "tags",
    tagsPageKey(params),
    async () => {
      const result = await fetchTagsPage(params);
      if (!result.tags.data)
        throw new Error(apiErrorMessage(result.tags.error));
      if (!result.groups.data)
        throw new Error(apiErrorMessage(result.groups.error));
      return { tags: result.tags.data.tags, groups: result.groups.data.groups };
    },
    (snapshot) => snapshot.tags.length > 0,
  );
};

export const refreshTagsAfterMutation = async (): Promise<void> => {
  await Promise.all([
    refreshManagementLists(),
    refreshLedgerLookups(),
    refreshOverview(),
  ]);
};
