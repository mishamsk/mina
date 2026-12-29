import { apiErrorMessage, listRecurringDefinitions } from "@/api";
import { useListResource } from "@/store";

const definitionsPageSize = 500;
const definitionsLoadAttemptLimit = 3;

const fetchAllRecurringDefinitions = async (q: string) => {
  for (let attempt = 0; attempt < definitionsLoadAttemptLimit; attempt += 1) {
    const firstPage = await listRecurringDefinitions({
      query: {
        limit: definitionsPageSize,
        offset: 0,
        q: q || undefined,
        sort: "next_due_date",
        sort_dir: "asc",
      },
    });
    if (
      !firstPage.data ||
      firstPage.data.recurring_definitions.length >= firstPage.data.total_count
    ) {
      return firstPage;
    }

    const totalCount = firstPage.data.total_count;
    const definitions = [...firstPage.data.recurring_definitions];
    let consistentTotal = true;
    for (
      let offset = definitionsPageSize;
      offset < totalCount;
      offset += definitionsPageSize
    ) {
      const page = await listRecurringDefinitions({
        query: {
          limit: definitionsPageSize,
          offset,
          q: q || undefined,
          sort: "next_due_date",
          sort_dir: "asc",
        },
      });
      if (!page.data) {
        return page;
      }
      if (page.data.total_count !== totalCount) {
        consistentTotal = false;
        break;
      }
      definitions.push(...page.data.recurring_definitions);
    }

    const uniqueDefinitionCount = new Set(
      definitions.map((definition) => definition.recurring_definition_id),
    ).size;
    if (
      consistentTotal &&
      definitions.length === totalCount &&
      uniqueDefinitionCount === totalCount
    ) {
      return {
        ...firstPage,
        data: {
          ...firstPage.data,
          recurring_definitions: definitions,
        },
      };
    }
  }

  throw new Error("Recurring definitions changed while loading.");
};

export const useRecurringDefinitionsResource = (query: string) => {
  const q = query.trim();
  return useListResource(
    "recurring",
    JSON.stringify(q),
    async () => {
      const result = await fetchAllRecurringDefinitions(q);
      if (!result.data) throw new Error(apiErrorMessage(result.error));
      return { definitions: result.data.recurring_definitions };
    },
    (snapshot) => snapshot.definitions.length > 0,
  );
};
