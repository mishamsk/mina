import type { PageRead } from "@/models/page-definition";
import { getPagesSnapshot, pageReadKey, usePageRecordView } from "@/store";

const usePageVariables = (pageRead: PageRead) =>
  usePageRecordView(pageRead).record?.definition.variables;

/** What a request needs to read a page's names. A change of any variable makes it another request. */
export const usePageNames = (pageRead: PageRead) => ({
  id: pageRead.page_id,
  variables: usePageVariables(pageRead),
});

export type PageNames = ReturnType<typeof usePageNames>;

/** The same for a refresh, which runs outside the widgets it reads for. */
export const getPageNames = (pageRead: PageRead): PageNames => ({
  id: pageRead.page_id,
  variables:
    getPagesSnapshot().records[pageReadKey(pageRead)]?.record?.definition
      .variables,
});

/** The page's filter variable with an ID, undefined for any other ID. */
export const useFilterVariable = (
  pageRead: PageRead,
  id: string | undefined,
) => {
  const named = usePageVariables(pageRead)?.find(
    (variable) => variable.id === id,
  );
  return named?.kind === "filter" ? named : undefined;
};

/** What a block says about a variable it lacks, by the household's name for it. */
export const failureText = (label: string): string =>
  `“${label}” could not be worked out.`;

/**
 * What a block says when its read failed on a variable of the page, undefined for any other error. The error carries
 * only the variable's field, so the label comes from the definition the browser holds.
 */
export const useVariableFailure = (
  pageRead: PageRead,
  error: string | undefined,
): string | undefined => {
  const variables = usePageVariables(pageRead);
  const index = error?.match(/(?:^|")variables\[(\d+)\]\./)?.[1];
  const failed = index && variables?.[Number(index)];
  return failed ? failureText(failed.label) : undefined;
};
