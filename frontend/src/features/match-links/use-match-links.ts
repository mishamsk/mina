import {
  apiErrorMessage,
  listMatchLinks,
  listTransactions,
  type MatchLinkState,
} from "@/api";
import { refreshWidgetResources, useListResource } from "@/store";

const reviewListFilter = "bank_line:unreconciled and lifecycle:active";

/** Reads again every mounted list of match links and the count of what waits on Review. */
export const refreshReview = (): Promise<void> =>
  refreshWidgetResources(["matchLinks", "reviewCount"]);

/** Match links, newest first, by state or by the transaction that holds one of their records. */
export const useMatchLinks = (query: {
  readonly limit: number;
  readonly state?: MatchLinkState;
  readonly transactionId?: number;
}) =>
  useListResource(
    "matchLinks",
    JSON.stringify(query),
    async () => {
      const { data, error } = await listMatchLinks({
        query: {
          limit: query.limit,
          state: query.state,
          transaction_id: query.transactionId,
        },
      });
      if (!data) throw new Error(apiErrorMessage(error));
      return { links: data.match_links, totalCount: data.total_count };
    },
    ({ links }) => links.length > 0,
  );

/** How many proposed match links and transactions of the review list wait; zero until both reads have answered. */
export const useReviewCount = (enabled = true): number => {
  const { snapshot } = useListResource(
    "reviewCount",
    reviewListFilter,
    async () => {
      const [links, lines] = await Promise.all([
        listMatchLinks({ query: { limit: 1, state: "proposed" } }),
        listTransactions({ query: { filter: reviewListFilter, limit: 1 } }),
      ]);
      if (!links.data || !lines.data)
        throw new Error(apiErrorMessage(links.error ?? lines.error));
      return { count: links.data.total_count + lines.data.total_count };
    },
    () => true,
    enabled,
  );
  return snapshot?.count ?? 0;
};
