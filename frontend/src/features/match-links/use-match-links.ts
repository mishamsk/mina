import {
  apiErrorMessage,
  listMatchLinks,
  listTransactions,
  type MatchLink,
  type MatchLinkState,
} from "@/api";
import { refreshWidgetResources, useListResource } from "@/store";

/** The most links one read returns. */
const maxPageSize = 500;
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
      const links: MatchLink[] = [];
      let totalCount: number;
      do {
        const { data, error } = await listMatchLinks({
          query: {
            limit: Math.min(query.limit - links.length, maxPageSize),
            offset: links.length,
            state: query.state,
            transaction_id: query.transactionId,
          },
        });
        if (!data) throw new Error(apiErrorMessage(error));
        links.push(...data.match_links);
        totalCount = data.total_count;
      } while (links.length < Math.min(query.limit, totalCount));
      return { links, totalCount };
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
