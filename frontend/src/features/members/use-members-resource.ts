import {
  apiErrorMessage,
  fetchMembersPage,
  type MembersManagementParams,
} from "@/api";
import {
  refreshLedgerLookups,
  refreshTransactionPreviews,
} from "@/features/ledger";
import {
  invalidateTransactionPages,
  refreshManagementLists,
  useListResource,
} from "@/store";

const normalizedMembersPageParams = (
  params: MembersManagementParams,
): MembersManagementParams => ({
  includeHidden: params.includeHidden,
  q: params.q.trim(),
});

const membersPageKey = (params: MembersManagementParams): string =>
  `${params.includeHidden ? "hidden" : "visible"}:${params.q.toLowerCase()}`;

export const useMembersResource = (requested: MembersManagementParams) => {
  const params = normalizedMembersPageParams(requested);
  return useListResource(
    "members",
    membersPageKey(params),
    async () => {
      const result = await fetchMembersPage(params);
      if (!result.data) throw new Error(apiErrorMessage(result.error));
      return { members: result.data.members };
    },
    (snapshot) => snapshot.members.length > 0,
  );
};

export const refreshMembersAfterMutation = async (options?: {
  readonly invalidateTransactions?: boolean;
}): Promise<void> => {
  if (options?.invalidateTransactions) invalidateTransactionPages();
  await Promise.all([
    refreshManagementLists(),
    refreshLedgerLookups(),
    refreshTransactionPreviews(),
  ]);
};
